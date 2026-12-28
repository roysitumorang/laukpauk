package services

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"
	"time"
	"uuid"

	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/models"
	"github.com/roysitumorang/laukpauk/repositories"
)

// memoryJobs hands out the jobs that aren't published yet, as the jobs table does.
type memoryJobs struct {
	repositories.JobRepository
	mu   sync.Mutex
	jobs []*models.Job
}

func (q *memoryJobs) PublishJobs(_ context.Context, limit int, _, _ models.NanoTime, publish func([]*models.Job) error) (int, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	batch := q.jobs[:min(limit, len(q.jobs))]
	if len(batch) == 0 {
		return 0, nil
	}
	if err := publish(batch); err != nil {
		return 0, err
	}
	q.jobs = q.jobs[len(batch):]
	return len(batch), nil
}

func (q *memoryJobs) left() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return len(q.jobs)
}

// TestRelay covers brokers that are away: the jobs stay, also when the server stops, and go out in order later.
func TestRelay(t *testing.T) {
	helper.NewLogger()
	repository := &memoryJobs{}
	var want []uuid.UUID
	for range models.JobBatchSize + 5 {
		id := uuid.New()
		want = append(want, id)
		repository.jobs = append(repository.jobs, &models.Job{RecordID: id})
	}
	q := NewJobQueueService(repository)

	// away: nothing is lost by a stop
	stop, cancel := context.WithCancel(t.Context())
	err := q.Relay(stop, func(context.Context, []*models.Job) error {
		cancel()
		return errors.New("no brokers")
	})
	if err != nil || repository.left() != len(want) {
		t.Fatalf("without brokers: %v, %d jobs left of %d", err, repository.left(), len(want))
	}

	// the brokers lost the topics: the caller has to connect again
	if err = q.Relay(t.Context(), func(context.Context, []*models.Job) error { return models.ErrKafkaTopicsGone }); !errors.Is(err, models.ErrKafkaTopicsGone) {
		t.Errorf("topics gone: %v", err)
	}
	if repository.left() != len(want) {
		t.Errorf("topics gone: %d jobs left", repository.left())
	}

	// back: all of them, the earliest first
	var got []uuid.UUID
	stop, cancel = context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	if err = q.Relay(stop, func(_ context.Context, jobs []*models.Job) error {
		for _, job := range jobs {
			got = append(got, job.RecordID)
		}
		if len(got) == len(want) {
			cancel()
		}
		return nil
	}); err != nil || repository.left() != 0 || !slices.Equal(got, want) {
		t.Errorf("back: %v, %d jobs left, %d published", err, repository.left(), len(got))
	}
}

// outcomeJobs records what RunJob does with a job.
type outcomeJobs struct {
	repositories.JobRepository
	job      *models.Job
	err      error
	outcomes []string
}

func (q *outcomeJobs) ClaimJob(context.Context, uuid.UUID, models.NanoTime) (*models.Job, error) {
	return q.job, q.err
}

func (q *outcomeJobs) DeleteJob(context.Context, uuid.UUID) error {
	q.outcomes = append(q.outcomes, "deleted")
	return nil
}

func (q *outcomeJobs) RetryJob(context.Context, uuid.UUID, models.NanoTime, string) error {
	q.outcomes = append(q.outcomes, "retry")
	return nil
}

func (q *outcomeJobs) FailJob(context.Context, uuid.UUID, models.NanoTime, string) error {
	q.outcomes = append(q.outcomes, "failed")
	return nil
}

// TestRunJob: a job is deleted only once it is done, and a second record of it runs nothing.
func TestRunJob(t *testing.T) {
	helper.NewLogger()
	broken := errors.New("broken")
	for name, test := range map[string]struct {
		job      *models.Job
		claimErr error
		handle   func() error
		runs     int
		attempts int
		fails    bool
		outcomes []string
	}{
		"done":            {job: &models.Job{Attempts: 1}, runs: 1, attempts: 1, outcomes: []string{"deleted"}},
		"done already":    {},
		"another has it":  {claimErr: models.ErrJobRunning, fails: true},
		"failed":          {job: &models.Job{Attempts: 2}, handle: func() error { return broken }, runs: 1, attempts: 2, fails: true, outcomes: []string{"retry"}},
		"panic":           {job: &models.Job{Attempts: 1}, handle: func() error { panic("oops") }, runs: 1, attempts: 1, fails: true, outcomes: []string{"retry"}},
		"failed for good": {job: &models.Job{Attempts: models.JobMaxAttempts}, handle: func() error { return broken }, runs: 1, attempts: models.JobMaxAttempts, fails: true, outcomes: []string{"failed"}},
	} {
		repository := &outcomeJobs{job: test.job, err: test.claimErr}
		runs := 0
		attempts, err := NewJobQueueService(repository).RunJob(t.Context(), uuid.New(), func(context.Context, models.TopicPayload) error {
			runs++
			if test.handle != nil {
				return test.handle()
			}
			return nil
		})
		if runs != test.runs || attempts != test.attempts || (err != nil) != test.fails || !slices.Equal(repository.outcomes, test.outcomes) {
			t.Errorf("%s: %d runs, %d attempts, %v, %v", name, runs, attempts, err, repository.outcomes)
		}
	}
}
