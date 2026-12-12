package externals

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/govalues/decimal"
)

func TestGoogleMapsClient(t *testing.T) {
	var geocodeQuery, placesKey, placesMask string
	var placesBody map[string]any
	geocodeStatus := "OK"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/geocode":
			geocodeQuery = r.URL.RawQuery
			switch geocodeStatus {
			case "OK":
				_, _ = io.WriteString(w, `{"status":"OK","results":[{"formatted_address":"Jl. Sudirman No.1, Jakarta"},{"formatted_address":"Jakarta"}]}`)
			case "ZERO_RESULTS":
				_, _ = io.WriteString(w, `{"status":"ZERO_RESULTS","results":[]}`)
			default:
				_, _ = io.WriteString(w, `{"status":"REQUEST_DENIED","error_message":"API key not authorized"}`)
			}
		case "/places":
			placesKey, placesMask = r.Header.Get("X-Goog-Api-Key"), r.Header.Get("X-Goog-FieldMask")
			body, _ := io.ReadAll(r.Body)
			_ = json.Unmarshal(body, &placesBody)
			if placesBody["textQuery"] == "gagal" {
				w.WriteHeader(http.StatusForbidden)
				_, _ = io.WriteString(w, `{"error":{"code":403}}`)
				return
			}
			_, _ = io.WriteString(w, `{"places":[
				{"displayName":{"text":"Pasar Baru","languageCode":"id"},"formattedAddress":"Jl. Pasar Baru, Jakarta","location":{"latitude":-6.1659849123456789,"longitude":106.83}},
				{"displayName":{"text":"Tanpa lokasi"},"formattedAddress":"?"}]}`)
		}
	}))
	defer server.Close()
	client := NewGoogleMapsClient(server.URL+"/geocode", server.URL+"/places", "server-key", time.Second)
	ctx := context.Background()

	address, err := client.ReverseGeocode(ctx, decimal.MustParse("-6.2"), decimal.MustParse("106.816666"))
	if err != nil || address != "Jl. Sudirman No.1, Jakarta" {
		t.Errorf("ReverseGeocode = %q, %v", address, err)
	}
	if geocodeQuery != "key=server-key&language=id&latlng=-6.2%2C106.816666" {
		t.Errorf("geocode query = %s", geocodeQuery)
	}
	geocodeStatus = "ZERO_RESULTS"
	if address, err = client.ReverseGeocode(ctx, decimal.Zero, decimal.Zero); err != nil || address != "" {
		t.Errorf("no results = %q, %v", address, err)
	}
	geocodeStatus = "REQUEST_DENIED"
	if _, err = client.ReverseGeocode(ctx, decimal.Zero, decimal.Zero); err == nil {
		t.Error("a denied request was not an error")
	}

	places, err := client.SearchPlaces(ctx, "pasar baru")
	// the coordinates as Google wrote them, every digit kept
	if err != nil || len(places) != 1 || places[0].Name != "Pasar Baru" || places[0].Address != "Jl. Pasar Baru, Jakarta" ||
		places[0].Latitude.String() != "-6.1659849123456789" || places[0].Longitude.String() != "106.83" {
		t.Errorf("SearchPlaces = %+v, %v", places, err)
	}
	if out, _ := json.Marshal(places[0]); string(out) != `{"name":"Pasar Baru","address":"Jl. Pasar Baru, Jakarta","latitude":"-6.1659849123456789","longitude":"106.83"}` {
		t.Errorf("place JSON = %s", out)
	}
	if placesKey != "server-key" || placesMask != "places.displayName,places.formattedAddress,places.location" ||
		placesBody["textQuery"] != "pasar baru" || placesBody["languageCode"] != "id" || placesBody["regionCode"] != "ID" {
		t.Errorf("places request: key %q mask %q body %v", placesKey, placesMask, placesBody)
	}
	if _, err = client.SearchPlaces(ctx, "gagal"); err == nil {
		t.Error("a failed search was not an error")
	}
}
