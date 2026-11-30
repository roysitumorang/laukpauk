package sanitizers

import (
	"bytes"
	"image"
	"image/png"
	"io"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
)

func TestValidatePhoto(t *testing.T) {
	var pngBody bytes.Buffer
	if err := png.Encode(&pngBody, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	app := fiber.New()
	app.Put("/photo", func(c fiber.Ctx) error {
		_, mimetype, err := ValidatePhoto(c)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).SendString(err.Error())
		}
		return c.SendString(mimetype)
	})
	for name, tc := range map[string]struct {
		body       []byte
		wantStatus int
		wantBody   string
	}{
		"png":   {pngBody.Bytes(), fiber.StatusOK, "image/png"},
		"empty": {nil, fiber.StatusBadRequest, "photo: is required"},
		"json":  {[]byte(`{"photo":"x"}`), fiber.StatusBadRequest, "photo: invalid JPG/PNG/WEBP file"},
	} {
		req := httptest.NewRequest(fiber.MethodPut, "/photo", bytes.NewReader(tc.body))
		req.Header.Set(fiber.HeaderContentType, "application/octet-stream")
		resp, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if resp.StatusCode != tc.wantStatus || string(body) != tc.wantBody {
			t.Errorf("%s: %d %q", name, resp.StatusCode, body)
		}
	}
}
