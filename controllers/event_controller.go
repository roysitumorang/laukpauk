package controllers

import (
	"errors"
	"strings"
	"time"

	"uuid"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/sse"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/middlewares"
	"github.com/roysitumorang/laukpauk/models"
	"github.com/roysitumorang/laukpauk/services"
)

// otpChallengeLength: a code's challenge (helper.RandomString(43) in UserService.StartOtp)
const otpChallengeLength = 43

// eventController serves the event streams (server-sent events), so an app learns of a change at once instead of
// asking every few seconds. A stream only signals: the app then asks the usual endpoint, and keeps that asking as
// its fallback when a stream can't be opened.
type eventController struct {
	eventService        services.EventService
	userService         services.UserService
	jsonWebTokenService services.JsonWebTokenService
}

func NewEventController(
	eventService services.EventService,
	userService services.UserService,
	jsonWebTokenService services.JsonWebTokenService,
) *eventController {
	return &eventController{
		eventService:        eventService,
		userService:         userService,
		jsonWebTokenService: jsonWebTokenService,
	}
}

func (q *eventController) Mount(r fiber.Router) {
	r.Get("/v1/codes/:challenge", q.V1CodeEvents)
	buyerKeyAuth := middlewares.KeyAuthMiddleware(models.RoleBuyer, q.userService, q.jsonWebTokenService)
	r.Post("/v1/buyer/ticket", buyerKeyAuth, q.V1BuyerTicket)
	r.Get("/v1/buyer", q.V1BuyerEvents)
	sellerKeyAuth := middlewares.KeyAuthMiddleware(models.RoleSeller, q.userService, q.jsonWebTokenService)
	r.Post("/v1/seller/ticket", sellerKeyAuth, q.V1SellerTicket)
	r.Get("/v1/seller", q.V1SellerEvents)
}

// V1BuyerTicket answers a ticket that opens one GET /v1/buyer/events of the signed-in buyer within a minute: an
// EventSource can't send the JWT, and a JWT in a URL would end up in logs.
//
//	@Summary		A ticket for the buyer's event stream
//	@Description	A one-time ticket that opens `GET /v1/buyer/events` within a minute: a browser EventSource can't send the JWT,
//	@Description	and a JWT in a URL would end up in logs.
//	@Tags			Events
//	@Produce		json
//	@Security		BearerAuth
//	@Success		201	{object}	helper.Response{data=models.EventTicket}
//	@Failure		401	{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
//	@Router			/v1/buyer/events/ticket [post]
func (q *eventController) V1BuyerTicket(c fiber.Ctx) error {
	return q.ticket(c, models.RoleBuyer)
}

// V1SellerTicket answers a ticket that opens one GET /v1/seller/events of the signed-in seller within a minute.
//
//	@Summary		A ticket for the seller's event stream
//	@Description	A one-time ticket that opens `GET /v1/seller/events` within a minute: a browser EventSource can't send the
//	@Description	JWT, and a JWT in a URL would end up in logs.
//	@Tags			Events
//	@Produce		json
//	@Security		BearerAuth
//	@Success		201	{object}	helper.Response{data=models.EventTicket}
//	@Failure		401	{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
//	@Router			/v1/seller/events/ticket [post]
func (q *eventController) V1SellerTicket(c fiber.Ctx) error {
	return q.ticket(c, models.RoleSeller)
}

// V1BuyerEvents streams the signed-in buyer's events: "transaction" (data models.TransactionEventData) whenever an
// order of theirs changes, so the order screens reload it. Open it with a ticket from POST /v1/buyer/events/ticket;
// a new one is needed to reconnect. The stream ends after 30 minutes, or when the server stops: open another.
// 401: the ticket is unknown, expired or used; 429: the buyer has 5 streams open already.
//
//	@Summary		The buyer's live events
//	@Description	Server-Sent Events: event `transaction` (data `models.TransactionEventData`: the order id, what happened, the
//	@Description	new unread count) whenever one of the buyer's orders changes, so the order screens reload it. Open with
//	@Description	`ticket`; the stream ends after 30 minutes (open another with a new ticket). 401: the ticket is unknown,
//	@Description	expired or used; 429: 5 streams already open.
//	@Tags			Events
//	@Produce		text/event-stream
//	@Param			ticket	query		string			true	"from the matching POST .../events/ticket, valid one minute, once"
//	@Success		200		{string}	string			"event: ..., data: {...}"
//	@Failure		429		{object}	helper.Response	"5 streams already open"
//	@Router			/v1/buyer/events [get]
func (q *eventController) V1BuyerEvents(c fiber.Ctx) error {
	return q.userEvents(c, models.RoleBuyer)
}

// V1SellerEvents streams the signed-in seller's events: "transaction" (data models.TransactionEventData) for a new
// paid order, a cancellation request, a receipt, a complaint and so on, as their notifications. Like
// /v1/buyer/events, with a ticket from POST /v1/seller/events/ticket.
//
//	@Summary		The seller's live events
//	@Description	Server-Sent Events: event `transaction` (data `models.TransactionEventData`: the order id, what happened, the
//	@Description	new unread count) whenever one of the shop's orders needs attention (paid, cancellation requested, received,
//	@Description	complained), like its notifications. Open with `ticket`; the stream ends after 30 minutes (open another with a
//	@Description	new ticket). 401: the ticket is unknown, expired or used; 429: 5 streams already open.
//	@Tags			Events
//	@Produce		text/event-stream
//	@Param			ticket	query		string			true	"from the matching POST .../events/ticket, valid one minute, once"
//	@Success		200		{string}	string			"event: ..., data: {...}"
//	@Failure		429		{object}	helper.Response	"5 streams already open"
//	@Router			/v1/seller/events [get]
func (q *eventController) V1SellerEvents(c fiber.Ctx) error {
	return q.userEvents(c, models.RoleSeller)
}

func (q *eventController) ticket(c fiber.Ctx, role string) error {
	ctx := c.Context()
	ctxt := "EventController-ticket"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	ticket, err := q.eventService.CreateTicket(ctx, role+":"+currentUser.ID.String())
	if err != nil {
		helper.LogError(ctx, err, ctxt, "ErrCreateTicket")
		return helper.NewResponse(fiber.StatusInternalServerError).SetMessage(helper.ErrorMessage(err)).JSON(c)
	}
	return helper.NewResponse(fiber.StatusCreated).SetData(ticket).JSON(c)
}

// userEvents spends the ticket and streams its user's events, if the user is still active with role
func (q *eventController) userEvents(c fiber.Ctx, role string) error {
	ctx := c.Context()
	ctxt := "EventController-userEvents"
	invalid := helper.NewResponse(fiber.StatusUnauthorized).SetMessage(services.ErrEventTicketInvalid.Error())
	owner, err := q.eventService.UseTicket(ctx, c.Query("ticket"))
	if errors.Is(err, services.ErrEventTicketInvalid) {
		return invalid.JSON(c)
	}
	if err != nil {
		return helper.NewResponse(fiber.StatusInternalServerError).SetMessage(helper.ErrorMessage(err)).JSON(c)
	}
	ownerRole, ownerID, _ := strings.Cut(owner, ":")
	userID, err := uuid.Parse(ownerID)
	if ownerRole != role || err != nil {
		return invalid.JSON(c)
	}
	user, err := q.userService.FindUser(ctx, models.NewUserFilter().WithUserIDs(userID))
	if errors.Is(err, models.ErrUserNotFound) || (err == nil && (user.Role != role || user.Status != models.UserStatusActive)) {
		return invalid.JSON(c)
	}
	if err != nil {
		return helper.NewResponse(fiber.StatusInternalServerError).SetMessage(helper.ErrorMessage(err)).JSON(c)
	}
	subscription, err := q.eventService.Subscribe(
		models.UserEventChannel(userID),
		userID.String(),
		models.MaxUserEventStreams,
	)
	switch {
	case errors.Is(err, services.ErrTooManyEventStreams):
		return helper.NewResponse(fiber.StatusTooManyRequests).SetMessage(helper.ErrorMessage(err)).JSON(c)
	case errors.Is(err, services.ErrEventServiceStopped):
		return helper.NewResponse(fiber.StatusServiceUnavailable).SetMessage(helper.ErrorMessage(err)).JSON(c)
	case err != nil:
		helper.LogError(ctx, err, ctxt, "ErrSubscribe")
		return helper.NewResponse(fiber.StatusInternalServerError).SetMessage(helper.ErrorMessage(err)).JSON(c)
	}
	return eventStream(c, subscription, func(_ fiber.Ctx, stream *sse.Stream) error {
		lifetime := time.NewTimer(models.EventStreamLifetime)
		defer lifetime.Stop()
		for {
			select {
			case event := <-subscription.Events:
				if err := stream.Event(sse.Event{Name: event.Name, Data: event.Data}); err != nil {
					return err
				}
			case <-lifetime.C:
				return nil
			case <-q.eventService.Done():
				return nil
			case <-stream.Done():
				return stream.Err()
			}
		}
	})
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
//	@Summary		Code state stream
//	@Description	Server-Sent Events for the screen showing a code: event `code` with data `{"state": "waiting" | "confirmed" |
//	@Description	"expired" | "mismatch"}`, at once and on each change; the stream ends after a final state. No sign-in: the
//	@Description	`challenge`, known only to that screen, is the key. After "confirmed", call the matching poll endpoint once to
//	@Description	get its result.
//	@Tags			Events
//	@Produce		text/event-stream
//	@Param			challenge	path		string			true	"the challenge from the code request"
//	@Success		200			{string}	string			"event: ..., data: {...}"
//	@Failure		404			{object}	helper.Response	"not found"
//	@Failure		429			{object}	helper.Response	"too many requests"
//	@Router			/v1/events/codes/{challenge} [get]
func (q *eventController) V1CodeEvents(c fiber.Ctx) error {
	ctx := c.Context()
	ctxt := "EventController-V1CodeEvents"
	challenge := c.Params("challenge")
	if len(challenge) != otpChallengeLength {
		return helper.NewResponse(fiber.StatusNotFound).SetMessage("code not found").JSON(c)
	}
	otpChallenge := helper.ComputeHMAC(challenge)
	user, err := q.userService.FindUser(ctx, models.NewUserFilter().WithOtpChallenge(otpChallenge))
	if err != nil && !errors.Is(err, models.ErrUserNotFound) {
		return helper.NewResponse(fiber.StatusInternalServerError).SetMessage(helper.ErrorMessage(err)).JSON(c)
	}
	if errors.Is(err, models.ErrUserNotFound) || user.OtpPurpose == nil {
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
		return helper.NewResponse(fiber.StatusTooManyRequests).SetMessage(helper.ErrorMessage(err)).JSON(c)
	case errors.Is(err, services.ErrEventServiceStopped):
		return helper.NewResponse(fiber.StatusServiceUnavailable).SetMessage(helper.ErrorMessage(err)).JSON(c)
	case err != nil:
		helper.LogError(ctx, err, ctxt, "ErrSubscribe")
		return helper.NewResponse(fiber.StatusInternalServerError).SetMessage(helper.ErrorMessage(err)).JSON(c)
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
	// the state after subscribing: a code confirmed in between is seen here or as an event
	user, err := q.userService.FindUser(ctx, models.NewUserFilter().WithOtpChallenge(otpChallenge))
	if err != nil && !errors.Is(err, models.ErrUserNotFound) {
		return err
	}
	state := models.OtpStateMismatch
	if err == nil && user.OtpPurpose != nil {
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
