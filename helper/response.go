package helper

import (
	"fmt"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/utils/v2"
	"github.com/roysitumorang/laukpauk/config"
	"github.com/roysitumorang/laukpauk/pools"
)

type Response struct {
	// echoes the X-Request-ID header; quote it when reporting a problem
	RequestID string `json:"request_id" msgpack:"request_id" example:"6ba3451b-ac73-483e-8481-2ac53f5e75a2"`
	// the path called
	RequestURL string `json:"request_url" msgpack:"request_url" example:"GET http://localhost:19000/ping"`
	// the HTTP status
	StatusCode int `json:"status_code" msgpack:"status_code" example:"200"`
	// the HTTP status text
	Status string `json:"status" msgpack:"status" example:"OK"`
	// a short note; on errors, what went wrong
	Message string `json:"message" msgpack:"message" example:""`
	// when the answer was made
	Timestamp time.Time `json:"timestamp" msgpack:"timestamp" example:"2025-02-05T12:22:47.608963985+07:00"`
	// time spent
	Latency string `json:"latency" msgpack:"latency" example:"7.746177ms"`
	// the answer; see each route
	Data any `json:"data,omitzero" msgpack:"data,omitempty"`
	// the app's name and version
	App string `json:"app" msgpack:"app" example:"laukpauk"`
}

func NewResponse(statusCode int) *Response {
	return &Response{
		StatusCode: statusCode,
		Status:     utils.StatusMessage(statusCode),
		Timestamp:  time.Now(),
		App:        config.AppName,
	}
}

func (r *Response) SetMessage(message string) *Response {
	if r.StatusCode != fiber.StatusNoContent {
		r.Message = message
	}
	return r
}

func (r *Response) SetData(data any) *Response {
	if r.StatusCode != fiber.StatusNoContent {
		r.Data = data
	}
	return r
}

func (r *Response) JSON(c fiber.Ctx) error {
	if r.StatusCode == fiber.StatusNoContent {
		return r.SendStatus(c)
	}
	sb := pools.BuilderPool.Get()
	defer func() {
		sb.Reset()
		pools.BuilderPool.Put(sb)
	}()
	_, _ = fmt.Fprintf(sb, "%s %s", c.Method(), c.FullURL())
	r.RequestURL = sb.String()
	r.RequestID = ByteSlice2String(c.Response().Header.Peek(fiber.HeaderXRequestID))
	r.Latency = time.Since(c.RequestCtx().Time()).String()
	return c.Status(r.StatusCode).JSON(r)
}

func (r *Response) MsgPack(c fiber.Ctx) error {
	if r.StatusCode == fiber.StatusNoContent {
		return r.SendStatus(c)
	}
	sb := pools.BuilderPool.Get()
	defer func() {
		sb.Reset()
		pools.BuilderPool.Put(sb)
	}()
	_, _ = fmt.Fprintf(sb, "%s %s", c.Method(), c.FullURL())
	r.RequestURL = sb.String()
	r.RequestID = ByteSlice2String(c.Response().Header.Peek(fiber.HeaderXRequestID))
	r.Latency = time.Since(c.RequestCtx().Time()).String()
	return c.Status(r.StatusCode).MsgPack(r)
}

func (r *Response) SendString(c fiber.Ctx, body string) error {
	if r.StatusCode == fiber.StatusNoContent {
		return r.SendStatus(c)
	}
	return c.Status(r.StatusCode).SendString(body)
}

func (r *Response) SendStatus(c fiber.Ctx) error {
	return c.SendStatus(r.StatusCode)
}
