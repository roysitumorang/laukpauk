package models

import (
	"testing"

	"github.com/goccy/go-json/v2"
)

func TestPhotoURLs(t *testing.T) {
	t.Setenv("DOMAIN", "https://api.laukpauk.id/")
	t.Setenv("PHOTO_DIRECTORY", "images")
	t.Setenv("PHOTO_BASE_URL", "")
	decode := func(v any) map[string]any {
		t.Helper()
		data, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		var m map[string]any
		if err = json.Unmarshal(data, &m); err != nil {
			t.Fatalf("%s: %v", data, err)
		}
		return m
	}
	product := decode(&Product{Name: "Bayam", Photo: "p1.webp", Variants: []*ProductVariant{{ProductPhoto: "p1.webp"}}})
	if product["photo"] != "p1.webp" || product["photo_url"] != "https://api.laukpauk.id/images/p1.webp" || product["name"] != "Bayam" {
		t.Errorf("product = %v", product)
	}
	variants, _ := product["variants"].([]any)
	if len(variants) != 1 || variants[0].(map[string]any)["product_photo_url"] != "https://api.laukpauk.id/images/p1.webp" {
		t.Errorf("nested variant = %v", product["variants"])
	}
	// a value, not only a pointer; and PHOTO_BASE_URL first
	t.Setenv("PHOTO_BASE_URL", "https://img.laukpauk.id")
	if banner := decode(Banner{Photo: "b.webp"}); banner["photo_url"] != "https://img.laukpauk.id/images/b.webp" || banner["photo"] != "b.webp" {
		t.Errorf("banner = %v", banner)
	}
	// an optional photo: null without one
	if n := decode(&Notification{}); n["photo_url"] != nil || n["photo"] != nil {
		t.Errorf("notification without photo = %v", n)
	}
	photo := "n.webp"
	if n := decode(&Notification{Photo: &photo}); n["photo_url"] != "https://img.laukpauk.id/images/n.webp" {
		t.Errorf("notification = %v", n)
	}
	// in a list, as responses carry them
	rows := decode(map[string]any{"rows": []*User{{Photo: "u.webp"}}})["rows"].([]any)
	if rows[0].(map[string]any)["photo_url"] != "https://img.laukpauk.id/images/u.webp" {
		t.Errorf("user row = %v", rows[0])
	}
	if s := decode(&Setting{BuyerDefaultPhoto: "buyer-default.png"}); s["buyer_default_photo_url"] != "https://img.laukpauk.id/images/buyer-default.png" {
		t.Errorf("setting = %v", s)
	}
}
