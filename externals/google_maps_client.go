package externals

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"time"

	"github.com/goccy/go-json/jsontext"
	"github.com/goccy/go-json/v2"
	"github.com/govalues/decimal"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/valyala/fasthttp"
)

// GoogleMapsClient calls Google Maps web services with the server's key (GOOGLE_API_KEY), for the buyer app's
// location screens, so the app's own key is only the Maps SDK's (restricted to the app):
//   - reverse geocoding (Geocoding API): the address at a point;
//   - text search (Places API (New), places:searchText): places matching a query.
type GoogleMapsClient struct {
	geocodingEndpoint,
	placesEndpoint,
	apiKey string
	client *fasthttp.Client
}

// Place is a place a text search found; its coordinates are decimals, like every coordinate the backend keeps (as
// JSON strings).
type Place struct {
	// the place's name
	Name string `json:"name" example:"Pasar Petisah"`
	// its address
	Address   string          `json:"address" example:"Jl. Kota Baru III, Medan"`
	Latitude  decimal.Decimal `json:"latitude" example:"3.5913"`
	Longitude decimal.Decimal `json:"longitude" example:"98.6704"`
}

var ErrGoogleMaps = errors.New("google maps: request failed")

// maxPlaces is how many places a search answers at most.
const maxPlaces = 10

func NewGoogleMapsClient(geocodingEndpoint, placesEndpoint, apiKey string, timeout time.Duration) *GoogleMapsClient {
	if geocodingEndpoint == "" {
		geocodingEndpoint = "https://maps.googleapis.com/maps/api/geocode/json"
	}
	if placesEndpoint == "" {
		placesEndpoint = "https://places.googleapis.com/v1/places:searchText"
	}
	return &GoogleMapsClient{
		geocodingEndpoint: geocodingEndpoint,
		placesEndpoint:    placesEndpoint,
		apiKey:            apiKey,
		client: &fasthttp.Client{
			ReadTimeout:  timeout,
			WriteTimeout: timeout,
		},
	}
}

// ReverseGeocode answers the formatted address of the first result at the point, "" when Google knows none.
func (q *GoogleMapsClient) ReverseGeocode(ctx context.Context, latitude, longitude decimal.Decimal) (string, error) {
	ctxt := "GoogleMapsClient-ReverseGeocode"
	query := url.Values{}
	query.Set("latlng", latitude.String()+","+longitude.String())
	query.Set("language", "id")
	query.Set("key", q.apiKey)
	req := fasthttp.AcquireRequest()
	resp := fasthttp.AcquireResponse()
	defer func() {
		fasthttp.ReleaseRequest(req)
		fasthttp.ReleaseResponse(resp)
	}()
	req.SetRequestURI(q.geocodingEndpoint + "?" + query.Encode())
	req.Header.SetMethod(fasthttp.MethodGet)
	if err := q.client.Do(req, resp); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrDo")
		return "", helper.Unexpected(err)
	}
	var response struct {
		Status       string `json:"status"`
		ErrorMessage string `json:"error_message"`
		Results      []struct {
			FormattedAddress string `json:"formatted_address"`
		} `json:"results"`
	}
	if err := json.Unmarshal(resp.Body(), &response); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUnmarshal")
		return "", helper.Unexpected(err)
	}
	switch response.Status {
	case "OK":
		if len(response.Results) > 0 {
			return response.Results[0].FormattedAddress, nil
		}
		return "", nil
	case "ZERO_RESULTS":
		return "", nil
	default:
		err := fmt.Errorf("%w: geocoding %s %s", ErrGoogleMaps, response.Status, response.ErrorMessage)
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrStatus")
		return "", helper.Unexpected(err)
	}
}

// SearchPlaces answers up to 10 places matching the query, in Indonesian, biased to Indonesia.
func (q *GoogleMapsClient) SearchPlaces(ctx context.Context, textQuery string) ([]Place, error) {
	ctxt := "GoogleMapsClient-SearchPlaces"
	body, err := json.Marshal(map[string]any{
		"textQuery":    textQuery,
		"languageCode": "id",
		"regionCode":   "ID",
		"pageSize":     maxPlaces,
	})
	if err != nil {
		return nil, err
	}
	req := fasthttp.AcquireRequest()
	resp := fasthttp.AcquireResponse()
	defer func() {
		fasthttp.ReleaseRequest(req)
		fasthttp.ReleaseResponse(resp)
	}()
	req.SetRequestURI(q.placesEndpoint)
	req.Header.SetMethod(fasthttp.MethodPost)
	req.Header.SetContentType("application/json")
	req.Header.Set("X-Goog-Api-Key", q.apiKey)
	req.Header.Set("X-Goog-FieldMask", "places.displayName,places.formattedAddress,places.location")
	req.SetBodyRaw(body)
	if err = q.client.Do(req, resp); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrDo")
		return nil, helper.Unexpected(err)
	}
	if resp.StatusCode() != fasthttp.StatusOK {
		err = fmt.Errorf("%w: places %d", ErrGoogleMaps, resp.StatusCode())
		helper.Log(ctx, slog.LevelError, err.Error()+" "+string(resp.Body()), ctxt, "ErrStatus")
		return nil, helper.Unexpected(err)
	}
	var response struct {
		Places []struct {
			DisplayName struct {
				Text string `json:"text"`
			} `json:"displayName"`
			FormattedAddress string `json:"formattedAddress"`
			// read as written, never through a float
			Location *struct {
				Latitude  jsontext.Value `json:"latitude"`
				Longitude jsontext.Value `json:"longitude"`
			} `json:"location"`
		} `json:"places"`
	}
	if err = json.Unmarshal(resp.Body(), &response); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUnmarshal")
		return nil, helper.Unexpected(err)
	}
	places := make([]Place, 0, len(response.Places))
	for _, place := range response.Places {
		if place.Location == nil || len(places) == maxPlaces {
			continue
		}
		latitude, errLatitude := decimal.Parse(string(place.Location.Latitude))
		longitude, errLongitude := decimal.Parse(string(place.Location.Longitude))
		if errLatitude != nil || errLongitude != nil {
			helper.Log(ctx, slog.LevelWarn, "unreadable location "+string(place.Location.Latitude)+","+string(place.Location.Longitude), ctxt, "ErrParse")
			continue
		}
		places = append(places, Place{
			Name:      place.DisplayName.Text,
			Address:   place.FormattedAddress,
			Latitude:  latitude,
			Longitude: longitude,
		})
	}
	return places, nil
}
