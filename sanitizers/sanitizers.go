package sanitizers

import (
	"errors"

	"github.com/gabriel-vasile/mimetype"
	"github.com/gofiber/fiber/v3"
)

var mimeTypes = map[string]struct{}{
	"image/jpeg": {},
	"image/png":  {},
	"image/webp": {},
}

// ValidatePhoto checks that the raw request body is a JPG, PNG or WEBP image
// and returns it with its detected MIME type.
func ValidatePhoto(c fiber.Ctx) ([]byte, string, error) {
	body := c.Body()
	if len(body) == 0 {
		return nil, "", errors.New("photo: is required")
	}
	mtype := mimetype.Detect(body).String()
	if _, ok := mimeTypes[mtype]; !ok {
		return nil, "", errors.New("photo: invalid JPG/PNG/WEBP file")
	}
	return body, mtype, nil
}
