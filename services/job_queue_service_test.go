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

// memoryJobs keeps jobs as the jobs table does: they are deleted once publish succeeds.
type memoryJobs struct {
	repositories.JobRepository
	mu   sync.Mutex
	jobs []*models.Job
}

func (q *memoryJobs) PublishJobs(_ context.Context, limit int, _ models.NanoTime, publish func([]*models.Job) error) (int, error) {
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
