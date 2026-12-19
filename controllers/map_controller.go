package controllers

import (
	"log/slog"
	"strings"
	"unicode/utf8"

	"github.com/gofiber/fiber/v3"
	"github.com/govalues/decimal"
	"github.com/roysitumorang/laukpauk/externals"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/middlewares"
	"github.com/roysitumorang/laukpauk/models"
	"github.com/roysitumorang/laukpauk/services"
)

// mapController answers the buyer app's location screens from Google Maps with the server's key: the address at a
// pinned point, and places matching a search. Signed-in buyers only, so the key isn't open to anyone.
type mapController struct {
	userService         services.UserService
	jsonWebTokenService services.JsonWebTokenService
	googleMapsClient    *externals.GoogleMapsClient
}

func NewMapController(
	userService services.UserService,
	jsonWebTokenService services.JsonWebTokenService,
	googleMapsClient *externals.GoogleMapsClient,
) *mapController {
	return &mapController{
		userService:         userService,
		jsonWebTokenService: jsonWebTokenService,
		googleMapsClient:    googleMapsClient,
	}
}

func (q *mapController) Mount(r fiber.Router) {
	buyerKeyAuth := middlewares.KeyAuthMiddleware(models.RoleBuyer, q.userService, q.jsonWebTokenService)
	r.Group("/v1/buyer", buyerKeyAuth).
		Get("/geocode", q.V1BuyerGeocode).
		Get("/places", q.V1BuyerPlaces)
}

// a coordinate's bounds, in degrees
var (
	maxLatitude  = decimal.MustParse("90")
	maxLongitude = decimal.MustParse("180")
)

// V1BuyerGeocode answers {address} at latitude / longitude ("" when Google knows none); 400 for a missing or invalid
// coordinate, 502 when Google fails.
//
//	@Summary		Address at a map pin
//	@Description	The street address at `latitude`/`longitude` (Google Geocoding), shown while the buyer moves the pin. `""`
//	@Description	when Google knows none; 502 when Google fails.
//	@Tags			Addresses
//	@Produce		json
//	@Security		BearerAuth
//	@Param			latitude	query		number	true	"e.g. 3.5952"
//	@Param			longitude	query		number	true	"e.g. 98.6722"
//	@Success		200			{object}	helper.Response{data=models.GeocodeResult}
//	@Failure		400			{object}	helper.Response	"the request can't be read: a missing or invalid field or parameter (message says which)"
//	@Failure		401			{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
//	@Failure		502			{object}	helper.Response	"Google failed"
//	@Router			/v1/buyer/geocode [get]
func (q *mapController) V1BuyerGeocode(c fiber.Ctx) error {
	ctx := c.Context()
	ctxt := "MapController-V1BuyerGeocode"
	latitude, err := decimal.Parse(strings.TrimSpace(c.Query("latitude")))
	if err != nil || latitude.Abs().Cmp(maxLatitude) > 0 {
		return helper.NewResponse(fiber.StatusBadRequest).
			SetMessage("latitude: is invalid").
			JSON(c)
	}
	longitude, err := decimal.Parse(strings.TrimSpace(c.Query("longitude")))
	if err != nil || longitude.Abs().Cmp(maxLongitude) > 0 {
		return helper.NewResponse(fiber.StatusBadRequest).
			SetMessage("longitude: is invalid").
			JSON(c)
	}
	address, err := q.googleMapsClient.ReverseGeocode(ctx, latitude, longitude)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrReverseGeocode")
		return helper.NewResponse(fiber.StatusBadGateway).
			SetMessage(externals.ErrGoogleMaps.Error()).
			JSON(c)
	}
	return helper.NewResponse(fiber.StatusOK).
		SetData(fiber.Map{"address": address}).
		JSON(c)
}

// V1BuyerPlaces answers up to 10 places matching q ({name, address, latitude, longitude}); none for an empty q, 400
// for one longer than 200 characters, 502 when Google fails.
//
//	@Summary		Search places
//	@Description	Up to 10 places matching `q` (Google Places), to jump the map to. 400 for a `q` longer than 200 characters;
//	@Description	502 when Google fails.
//	@Tags			Addresses
//	@Produce		json
//	@Security		BearerAuth
//	@Param			q	query		string	false	"search keyword"
//	@Success		200	{object}	helper.Response{data=[]externals.Place}
//	@Failure		400	{object}	helper.Response	"the request can't be read: a missing or invalid field or parameter (message says which)"
//	@Failure		401	{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
//	@Failure		502	{object}	helper.Response	"Google failed"
//	@Router			/v1/buyer/places [get]
func (q *mapController) V1BuyerPlaces(c fiber.Ctx) error {
	ctx := c.Context()
	ctxt := "MapController-V1BuyerPlaces"
	textQuery := strings.TrimSpace(c.Query("q"))
	if textQuery == "" {
		return helper.NewResponse(fiber.StatusOK).
			SetData([]externals.Place{}).
			JSON(c)
	}
	if utf8.RuneCountInString(textQuery) > 200 {
		return helper.NewResponse(fiber.StatusBadRequest).
			SetMessage("q: is too long").
			JSON(c)
	}
	places, err := q.googleMapsClient.SearchPlaces(ctx, textQuery)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrSearchPlaces")
		return helper.NewResponse(fiber.StatusBadGateway).
			SetMessage(externals.ErrGoogleMaps.Error()).
			JSON(c)
	}
	return helper.NewResponse(fiber.StatusOK).
		SetData(places).
		JSON(c)
}
