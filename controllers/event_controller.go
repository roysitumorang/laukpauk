package controllers

import (
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/sse"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/models"
	"github.com/roysitumorang/laukpauk/services"
)

// otpChallengeLength: a code's challenge (helper.RandomString(43) in UserService.StartOtp)
const otpChallengeLength = 43

// eventController serves the event streams (server-sent events), so an app learns of a change at once instead of
// asking every few seconds. A stream only signals: the app then asks the usual endpoint, and keeps that asking as
// its fallback when a stream can't be opened.
type eventController struct {
	eventService services.EventService
	userService  services.UserService
}

func NewEventController(
	eventService services.EventService,
	userService services.UserService,
) *eventController {
	return &eventController{
		eventService: eventService,
		userService:  userService,
	}
}

func (q *eventController) Mount(r fiber.Router) {
	r.Get("/v1/codes/:challenge", q.V1CodeEvents)
}

// eventStream serves handler as an event stream of subscription, closed when the stream ends. The stream runs
// after the request's handlers returned, so what it needs from the request is read first and kept in handler.
func eventStream(c fiber.Ctx, subscription *services.EventSubscription, handler sse.Handler) error {
	return sse.New(sse.Config{
		Retry:             models.EventRetryInterval,
		HeartbeatInterval: models.EventHeartbeatInterval,
		Handler: func(c fiber.Ctx, stream *sse.Stream) error {
			defer subscription.Close()
			return handler(c, stream)
		},
		OnClose: func(fiber.Ctx, error) {
			subscription.Close()
		},
	})(c)
}

// V1CodeEvents streams where a code stands, for the screen showing it (no sign-in: the challenge, known only to that
// screen, is the key). Event "code", data {"state": "waiting" | "confirmed" | "expired" | "mismatch"}: the code's
// state at once, then its change; the stream ends after a final state (any but "waiting"). On "confirmed" the app
// asks its usual check endpoint with the challenge once, which signs in, resets the password and so on. 404: no code
// has the challenge (none asked, or replaced by a newer one); 429: the code has the most streams open already.
//
//	@Summary	A code's events
//	@Tags		events
//	@Produce	text/event-stream
//	@Param		challenge	path		string	true	"the challenge the code came with"
//	@Success	200			{string}	string	"event: code, data: {\"state\": \"confirmed\"}"
//	@Failure	404			{object}	helper.Response
//	@Failure	429			{object}	helper.Response
//	@Router		/v1/events/codes/{challenge} [get]
func (q *eventController) V1CodeEvents(c fiber.Ctx) error {
	ctx := c.Context()
	ctxt := "EventController-V1CodeEvents"
	challenge := c.Params("challenge")
	if len(challenge) != otpChallengeLength {
		return helper.NewResponse(fiber.StatusNotFound).SetMessage("code not found").JSON(c)
	}
	otpChallenge := helper.ComputeHMAC(challenge)
	user, err := q.userService.FindUser(ctx, models.NewUserFilter().WithOtpChallenge(otpChallenge))
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindUser")
		return helper.NewResponse(fiber.StatusInternalServerError).SetMessage(err.Error()).JSON(c)
	}
	if user == nil || user.OtpPurpose == nil {
		return helper.NewResponse(fiber.StatusNotFound).SetMessage("code not found").JSON(c)
	}
	challenge = strings.Clone(challenge)
	subscription, err := q.eventService.Subscribe(
		models.CodeEventChannel(otpChallenge),
		otpChallenge,
		models.MaxCodeEventStreams,
	)
	switch {
	case errors.Is(err, services.ErrTooManyEventStreams):
		return helper.NewResponse(fiber.StatusTooManyRequests).SetMessage(err.Error()).JSON(c)
	case errors.Is(err, services.ErrEventServiceStopped):
		return helper.NewResponse(fiber.StatusServiceUnavailable).SetMessage(err.Error()).JSON(c)
	case err != nil:
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrSubscribe")
		return helper.NewResponse(fiber.StatusInternalServerError).SetMessage(err.Error()).JSON(c)
	}
	return eventStream(c, subscription, func(_ fiber.Ctx, stream *sse.Stream) error {
		return q.codeEvents(stream, subscription, challenge, otpChallenge)
	})
}

// codeEvents: the code's state, then its confirmation or expiry
func (q *eventController) codeEvents(
	stream *sse.Stream,
	subscription *services.EventSubscription,
	challenge,
	otpChallenge string,
) error {
	ctx := stream.Context()
	ctxt := "EventController-codeEvents"
	// the state after subscribing: a code confirmed in between is seen here or as an event
	user, err := q.userService.FindUser(ctx, models.NewUserFilter().WithOtpChallenge(otpChallenge))
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindUser")
		return err
	}
	state := models.OtpStateMismatch
	if user != nil && user.OtpPurpose != nil {
		state = q.userService.CheckOtp(user, *user.OtpPurpose, challenge, time.Now())
	}
	if err = sendCodeState(stream, state.String()); err != nil || state.Final() {
		return err
	}
	expiry := time.NewTimer(time.Until(user.OtpExpiredAt.Time))
	defer expiry.Stop()
	select {
	case event := <-subscription.Events:
		// a code's only event is its confirmation
		return stream.Event(sse.Event{Name: event.Name, Data: event.Data})
	case <-expiry.C:
		return sendCodeState(stream, models.OtpStateExpired.String())
	case <-q.eventService.Done():
		return nil
	case <-stream.Done():
		return stream.Err()
	}
}

func sendCodeState(stream *sse.Stream, state string) error {
	return stream.Event(sse.Event{
		Name: models.EventNameCode,
		Data: models.CodeEventData{State: state},
	})
}
