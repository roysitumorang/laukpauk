package router

import (
	"context"
	"errors"
	"log/slog"
	"math"
	"net/http"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/coregx/coregex"
	"github.com/getsentry/sentry-go"
	"github.com/goccy/go-json/v2"
	"github.com/gofiber/contrib/v3/monitor"
	fibersentry "github.com/gofiber/contrib/v3/sentry"
	"github.com/gofiber/contrib/v3/swaggo"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/adaptor"
	"github.com/gofiber/fiber/v3/middleware/compress"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/etag"
	"github.com/gofiber/fiber/v3/middleware/helmet"
	"github.com/gofiber/fiber/v3/middleware/pprof"
	"github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/gofiber/fiber/v3/middleware/requestid"
	"github.com/gofiber/fiber/v3/middleware/rewrite"
	"github.com/gofiber/fiber/v3/middleware/static"
	"github.com/gofiber/utils/v2"
	"github.com/joho/godotenv"
	"github.com/roysitumorang/laukpauk/config"
	"github.com/roysitumorang/laukpauk/controllers"
	_ "github.com/roysitumorang/laukpauk/docs"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/middlewares"
	"github.com/roysitumorang/laukpauk/models"
	"github.com/roysitumorang/laukpauk/pools"
	slogfiber "github.com/samber/slog-fiber"
	"github.com/shamaton/msgpack/v3"
)

const DefaultPort uint16 = 8080

// HTTPServerMain serves the API until stop is done, then stops gracefully: no new connections, the requests running
// get up to shutdownTimeout to finish. One process: Go already uses every core, and the scheduled tasks, job
// consumers and database pools exist once (prefork copied all of them into every child).
func (q *Service) HTTPServerMain(stop context.Context, logger *slog.Logger, shutdownTimeout time.Duration) error {
	ctx := stop
	ctxt := "Router-HTTPServerMain"
	debug := helper.GetEnv() == "development"
	msgpack.SetDecodedTimeAsLocal()
	app := fiber.New(fiber.Config{
		StrictRouting: true,
		// no flash messages (redirects with data) are used: skip reading their cookie on every request
		DisableFlashMessages: true,
		RegexHandler:         coregex.MustCompile,
		JSONEncoder: func(v any) ([]byte, error) {
			buffer := pools.BufferPool.Get()
			defer func() {
				buffer.Reset()
				pools.BufferPool.Put(buffer)
			}()
			if err := json.MarshalWrite(buffer, v); err != nil {
				return nil, err
			}
			return buffer.Bytes(), nil
		},
		JSONDecoder: func(data []byte, v any) error {
			return json.Unmarshal(data, v)
		},
		MsgPackEncoder: msgpack.Marshal,
		MsgPackDecoder: msgpack.Unmarshal,
		ErrorHandler: func(ctx fiber.Ctx, err error) error {
			statusCode := fiber.StatusInternalServerError
			if e, ok := errors.AsType[*fiber.Error](err); ok {
				statusCode = e.Code
			}
			return helper.NewResponse(statusCode).SetMessage(err.Error()).JSON(ctx)
		},
		TrustProxy: true,
		TrustProxyConfig: fiber.TrustProxyConfig{
			Loopback: true,
			Private:  true,
		},
	})
	basicAuth := middlewares.BasicAuthMiddleware()
	requestLogger := slogfiber.NewWithConfig(
		logger,
		slogfiber.Config{
			WithUserAgent: true,
			WithRequestID: true,
			WithClientIP:  true,
		},
	)
	middlewares := []any{
		recover.New(recover.Config{
			EnableStackTrace: true,
		}),
		// the request log reads the response body, which for an event stream would wait for the stream to end
		// before the stream could even start: event streams aren't logged
		func(c fiber.Ctx) error {
			if models.EventStreamPath(c.Path()) {
				return c.Next()
			}
			return requestLogger(c)
		},
		requestid.New(requestid.Config{
			Next:      nil,
			Header:    fiber.HeaderXRequestID,
			Generator: utils.UUIDv4,
		}),
		compress.New(compress.Config{
			// an event stream is written a little at a time; compressing it would hold its events back
			Next: func(c fiber.Ctx) bool {
				return models.EventStreamPath(c.Path())
			},
		}),
		// an ETag on every GET answer (before compression): a client that sends it back in If-None-Match gets an
		// empty 304 when nothing changed. Photos and assets have their own caching; event streams never end.
		etag.New(etag.Config{
			Next: func(c fiber.Ctx) bool {
				path := c.Path()
				return c.Method() != fiber.MethodGet ||
					models.EventStreamPath(path) ||
					strings.HasPrefix(path, "/images") ||
					strings.HasPrefix(path, "/assets")
			},
		}),
		rewrite.New(rewrite.Config{
			RuleList: []rewrite.Rule{
				{From: "/v1/events/codes/*", To: "/events/v1/codes/$1"},
				{From: "/v1/buyer/events", To: "/events/v1/buyer"},
				{From: "/v1/buyer/events/ticket", To: "/events/v1/buyer/ticket"},
				{From: "/v1/seller/events", To: "/events/v1/seller"},
				{From: "/v1/seller/events/ticket", To: "/events/v1/seller/ticket"},
				{From: "/v1/seller/product_categories", To: "/product_categories/v1/seller"},
				{From: "/v1/seller/product_categories/*", To: "/product_categories/v1/seller/$1"},
				{From: "/v1/seller/product_categories/*/*", To: "/product_categories/v1/seller/$1/$2"},
				{From: "/v1/seller/products", To: "/products/v1/seller"},
				{From: "/v1/seller/products/*", To: "/products/v1/seller/$1"},
				{From: "/v1/seller/products/*/*", To: "/products/v1/seller/$1/$2"},
				{From: "/v1/seller/product_variants", To: "/product_variants/v1/seller"},
				{From: "/v1/seller/product_variants/*", To: "/product_variants/v1/seller/$1"},
				{From: "/v1/seller/vouchers", To: "/vouchers/v1/seller"},
				{From: "/v1/seller/vouchers/*", To: "/vouchers/v1/seller/$1"},
				{From: "/v1/seller/vouchers/*/*", To: "/vouchers/v1/seller/$1/$2"},
				{From: "/v1/seller/gifts", To: "/gifts/v1/seller"},
				{From: "/v1/seller/gifts/*", To: "/gifts/v1/seller/$1"},
				{From: "/v1/seller/delivery_plans", To: "/delivery_plans/v1/seller"},
				{From: "/v1/seller/delivery_plans/*", To: "/delivery_plans/v1/seller/$1"},
				{From: "/v1/seller/delivery_plans/*/*", To: "/delivery_plans/v1/seller/$1/$2"},
				{From: "/v1/buyer/search_histories", To: "/search/v1/buyer/histories"},
				{From: "/v1/buyer/search_histories/*", To: "/search/v1/buyer/histories/$1"},
				{From: "/v1/seller/search_synonyms", To: "/search/v1/seller/synonyms"},
				{From: "/v1/seller/search_synonyms/*", To: "/search/v1/seller/synonyms/$1"},
				{From: "/v1/seller/search_misses", To: "/search/v1/seller/misses"},
				{From: "/v1/seller/search_misses/*", To: "/search/v1/seller/misses/$1"},
				{From: "/v1/seller/dashboard", To: "/statistics/v1/seller/dashboard"},
				{From: "/v1/seller/point_earning_caps", To: "/point_earning_caps/v1/seller"},
				{From: "/v1/seller/point_earning_caps/*", To: "/point_earning_caps/v1/seller/$1"},
				{From: "/v1/seller/point_earning_caps/*/*", To: "/point_earning_caps/v1/seller/$1/$2"},
				{From: "/v1/seller/point_spending_caps", To: "/point_spending_caps/v1/seller"},
				{From: "/v1/seller/point_spending_caps/*", To: "/point_spending_caps/v1/seller/$1"},
				{From: "/v1/seller/point_spending_caps/*/*", To: "/point_spending_caps/v1/seller/$1/$2"},
				{From: "/v1/seller/banners", To: "/banners/v1/seller"},
				{From: "/v1/seller/banners/*", To: "/banners/v1/seller/$1"},
				{From: "/v1/seller/banners/*/*", To: "/banners/v1/seller/$1/$2"},
				{From: "/v1/seller/recipes", To: "/recipes/v1/seller"},
				{From: "/v1/seller/recipes/*", To: "/recipes/v1/seller/$1"},
				{From: "/v1/seller/recipes/*/*", To: "/recipes/v1/seller/$1/$2"},
				{From: "/v1/seller/recipe_guides", To: "/recipe_guides/v1/seller"},
				{From: "/v1/seller/recipe_guides/*", To: "/recipe_guides/v1/seller/$1"},
				{From: "/v1/seller/recipe_items", To: "/recipe_items/v1/seller"},
				{From: "/v1/seller/recipe_items/*", To: "/recipe_items/v1/seller/$1"},
				{From: "/v1/seller/points", To: "/points/v1/seller"},
				{From: "/v1/seller/points/*", To: "/points/v1/seller/$1"},
				{From: "/v1/seller/points/*/*", To: "/points/v1/seller/$1/$2"},
				{From: "/v1/seller/payouts", To: "/payouts/v1/seller"},
				{From: "/v1/seller/payouts/*", To: "/payouts/v1/seller/$1"},
				{From: "/v1/seller/payouts/*/*", To: "/payouts/v1/seller/$1/$2"},
				{From: "/v1/seller/notifications", To: "/notifications/v1/seller"},
				{From: "/v1/seller/notifications/*", To: "/notifications/v1/seller/$1"},
				{From: "/v1/seller/notifications/*/*", To: "/notifications/v1/seller/$1/$2"},
				{From: "/v1/seller/notification_targets", To: "/notification_targets/v1/seller"},
				{From: "/v1/seller/notification_targets/*", To: "/notification_targets/v1/seller/$1"},
				{From: "/v1/seller/transactions", To: "/transactions/v1/seller"},
				{From: "/v1/seller/transactions/*", To: "/transactions/v1/seller/$1"},
				{From: "/v1/seller/transactions/*/*", To: "/transactions/v1/seller/$1/$2"},
				{From: "/v1/seller/users", To: "/users/v1/seller"},
				{From: "/v1/seller/users/*", To: "/users/v1/seller/$1"},
				{From: "/v1/seller/users/*/*", To: "/users/v1/seller/$1/$2"},
				{From: "/v1/seller/setting", To: "/setting/v1/seller"},
				{From: "/v1/seller/promotions", To: "/promotions/v1/seller"},
				{From: "/v1/seller/contents", To: "/contents/v1/seller"},
				{From: "/v1/seller/contents/*", To: "/contents/v1/seller/$1"},
				{From: "/v1/seller/contents/*/*", To: "/contents/v1/seller/$1/$2"},
				{From: "/v1/seller/contents/*/*/*", To: "/contents/v1/seller/$1/$2/$3"},
				{From: "/v1/seller/promotions/*", To: "/promotions/v1/seller/$1"},
				{From: "/v1/seller/promotions/*/*", To: "/promotions/v1/seller/$1/$2"},
				{From: "/v1/seller/promotions/*/*/*", To: "/promotions/v1/seller/$1/$2/$3"},
				{From: "/v1/seller/photos/*", To: "/photos/v1/seller/$1"},
				{From: "/hapus-akun", To: "/users/hapus-akun"},
				{From: "/v1/buyer/geocode", To: "/maps/v1/buyer/geocode"},
				{From: "/v1/buyer/places", To: "/maps/v1/buyer/places"},
				{From: "/v1/buyer/users", To: "/users/v1/buyer"},
				{From: "/v1/buyer/users/*", To: "/users/v1/buyer/$1"},
				{From: "/v1/buyer/users/*/*", To: "/users/v1/buyer/$1/$2"},
				{From: "/v1/buyer/setting", To: "/setting/v1/buyer"},
				{From: "/v1/buyer/notification_targets", To: "/notification_targets/v1/buyer"},
				{From: "/v1/buyer/notification_targets/*", To: "/notification_targets/v1/buyer/$1"},
				{From: "/v1/buyer/product_categories", To: "/product_categories/v1/buyer"},
				{From: "/v1/buyer/products", To: "/products/v1/buyer"},
				{From: "/v1/buyer/products/*", To: "/products/v1/buyer/$1"},
				{From: "/v1/buyer/cart", To: "/cart/v1/buyer"},
				{From: "/v1/buyer/cart/*", To: "/cart/v1/buyer/$1"},
				{From: "/v1/buyer/cart/*/*", To: "/cart/v1/buyer/$1/$2"},
				{From: "/v1/buyer/vouchers", To: "/vouchers/v1/buyer"},
				{From: "/v1/buyer/vouchers/*", To: "/vouchers/v1/buyer/$1"},
				{From: "/v1/buyer/gifts", To: "/gifts/v1/buyer"},
				{From: "/v1/buyer/gifts/*", To: "/gifts/v1/buyer/$1"},
				{From: "/v1/buyer/delivery_plans/*", To: "/delivery_plans/v1/buyer/$1"},
				{From: "/v1/buyer/transactions", To: "/transactions/v1/buyer"},
				{From: "/v1/buyer/transactions/*", To: "/transactions/v1/buyer/$1"},
				{From: "/v1/buyer/transactions/*/*", To: "/transactions/v1/buyer/$1/$2"},
				{From: "/v1/buyer/banners", To: "/banners/v1/buyer"},
				{From: "/v1/buyer/banners/*", To: "/banners/v1/buyer/$1"},
				{From: "/v1/buyer/banners/*/*", To: "/banners/v1/buyer/$1/$2"},
				{From: "/v1/buyer/delivery_addresses", To: "/delivery_addresses/v1/buyer"},
				{From: "/v1/buyer/delivery_addresses/*", To: "/delivery_addresses/v1/buyer/$1"},
				{From: "/v1/buyer/point_earning_caps", To: "/point_earning_caps/v1/buyer"},
				{From: "/v1/buyer/point_spending_caps", To: "/point_spending_caps/v1/buyer"},
				{From: "/v1/buyer/points", To: "/points/v1/buyer"},
				{From: "/v1/buyer/wallets", To: "/wallets/v1/buyer"},
				{From: "/v1/buyer/notifications", To: "/notifications/v1/buyer"},
				{From: "/v1/buyer/notifications/*", To: "/notifications/v1/buyer/$1"},
				{From: "/v1/buyer/payouts", To: "/payouts/v1/buyer"},
				{From: "/v1/buyer/payouts/*", To: "/payouts/v1/buyer/$1"},
				{From: "/v1/buyer/photos/*", To: "/photos/v1/buyer/$1"},
				{From: "/v1/buyer/payment_channels", To: "/payment_channels/v1/buyer"},
				{From: "/v1/payments/*", To: "/payments/v1/$1"},
				// the Telegram bot's webhook under /v1, where reverse proxies already send the API
				{From: "/v1/telegram/webhook", To: "/telegram/v1/webhook"},
				{From: "/v1/payments/*/*", To: "/payments/v1/$1/$2"},
				{From: "/v1/buyer/recipes", To: "/recipes/v1/buyer"},
				{From: "/v1/buyer/recipes/*", To: "/recipes/v1/buyer/$1"},
				{From: "/v1/buyer/promotions", To: "/promotions/v1/buyer"},
				{From: "/v1/buyer/contents", To: "/contents/v1/buyer"},
				{From: "/v1/buyer/contents/*", To: "/contents/v1/buyer/$1"},
				{From: "/v1/buyer/promotions/*", To: "/promotions/v1/buyer/$1"},
			},
		}),
		cors.New(),
		pprof.New(),
		helmet.New(),
	}
	if sentryEnabled := os.Getenv("SENTRY_ENABLED") == "1"; sentryEnabled {
		_ = sentry.Init(sentry.ClientOptions{
			Dsn: os.Getenv("SENTRY_DSN"),
			BeforeSend: func(event *sentry.Event, hint *sentry.EventHint) *sentry.Event {
				return event
			},
			Debug:            true,
			AttachStacktrace: true,
			EnableTracing:    true,
		})
		middlewares = append(
			middlewares,
			fibersentry.New(fibersentry.Config{
				Repanic:         true,
				WaitForDelivery: true,
			}),
		)
	}
	app.Use(middlewares...)
	if debug {
		app.Get("/debug/pprof/*", adaptor.HTTPHandler(http.DefaultServeMux))
		app.Get("/swagger/*", swaggo.HandlerDefault)
	}
	app.Get("/ping", func(c fiber.Ctx) error {
		return helper.NewResponse(fiber.StatusOK).
			SetData(map[string]any{
				"version": config.Version,
				"commit":  config.Commit,
				"build":   config.Build,
				"upsince": config.Now.Format(time.RFC3339),
				"uptime":  time.Since(config.Now).String(),
			}).JSON(c)
	}).
		Get("/metrics", basicAuth, monitor.New(monitor.Config{
			APIOnly: true,
		})).
		Get("/env", basicAuth, func(c fiber.Ctx) error {
			envMap, err := godotenv.Read(".env")
			if err != nil {
				helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRead")
				return helper.NewResponse(fiber.StatusBadRequest).SetMessage(err.Error()).JSON(c)
			}
			envMap["GO_VERSION"] = runtime.Version()
			return helper.NewResponse(fiber.StatusOK).SetData(envMap).JSON(c)
		}).
		Get("/assets*", allowCrossOriginEmbedding, static.New("", static.Config{
			FS: os.DirFS("assets"),
		})).
		Get("/images*", allowCrossOriginEmbedding, static.New("", static.Config{
			FS: os.DirFS("images"),
			// a photo's file name is a new uuid whenever the photo changes, so a file never changes: cache it a year
			MaxAge: 365 * 24 * 60 * 60,
		}))
	controllers.NewProductCategoryController(
		q.ProductCategoryService,
		q.ProductService,
		q.ProductVariantService,
		q.UserService,
		q.JsonWebTokenService,
		q.PhotoService,
		q.SettingService,
	).Mount(app.Group("/product_categories"))
	controllers.NewProductController(
		q.ProductCategoryService,
		q.ProductService,
		q.ProductVariantService,
		q.RecipeItemService,
		q.Storage,
		q.UserService,
		q.JsonWebTokenService,
		q.SettingService,
		q.PhotoService,
		q.SearchService,
	).Mount(app.Group("/products"))
	controllers.NewSearchController(
		q.SearchService,
		q.JsonWebTokenService,
		q.UserService,
	).Mount(app.Group("/search"))
	controllers.NewStatisticController(
		q.StatisticService,
		q.JsonWebTokenService,
		q.UserService,
	).Mount(app.Group("/statistics"))
	controllers.NewProductVariantController(
		q.ProductCategoryService,
		q.ProductService,
		q.ProductVariantService,
		q.RecipeItemService,
		q.UserService,
		q.JsonWebTokenService,
	).Mount(app.Group("/product_variants"))
	controllers.NewDeliveryPlanController(
		q.DeliveryPlanService,
		q.JsonWebTokenService,
		q.UserService,
	).Mount(app.Group("/delivery_plans"))
	controllers.NewPointController(
		q.PointService,
		q.UserService,
		q.JsonWebTokenService,
	).Mount(app.Group("/points"))
	controllers.NewWalletController(
		q.WalletService,
		q.UserService,
		q.JsonWebTokenService,
	).Mount(app.Group("/wallets"))
	controllers.NewPayoutController(
		q.PayoutService,
		q.UserService,
		q.JsonWebTokenService,
	).Mount(app.Group("/payouts"))
	controllers.NewVoucherController(
		q.VoucherService,
		q.JsonWebTokenService,
		q.UserService,
		q.TransactionService,
		q.SettingService,
		q.PhotoService,
	).Mount(app.Group("/vouchers"))
	controllers.NewGiftController(
		q.GiftService,
		q.SettingService,
		q.PhotoService,
		q.JsonWebTokenService,
		q.UserService,
	).Mount(app.Group("/gifts"))
	controllers.NewPointEarningCapController(
		q.PointEarningCapService,
		q.JsonWebTokenService,
		q.UserService,
	).Mount(app.Group("/point_earning_caps"))
	controllers.NewPointSpendingCapController(
		q.PointSpendingCapService,
		q.JsonWebTokenService,
		q.UserService,
	).Mount(app.Group("/point_spending_caps"))
	controllers.NewTransactionController(
		q.TransactionService,
		q.JsonWebTokenService,
		q.Publisher,
		q.UserService,
	).Mount(app.Group("/transactions"))
	controllers.NewNotificationTargetController(
		q.NotificationTargetService,
		q.JsonWebTokenService,
		q.UserService,
	).Mount(app.Group("/notification_targets"))
	controllers.NewCartController(
		q.UserService,
		q.ProductVariantService,
		q.CartService,
		q.JsonWebTokenService,
	).Mount(app.Group("/cart"))
	controllers.NewDeliveryAddressController(
		q.UserService,
		q.DeliveryAddressService,
		q.SettingService,
		q.JsonWebTokenService,
		q.RoutesApiClient,
	).Mount(app.Group("/delivery_addresses"))
	controllers.NewMapController(
		q.UserService,
		q.JsonWebTokenService,
		q.GoogleMapsClient,
	).Mount(app.Group("/maps"))
	controllers.NewSettingController(
		q.UserService,
		q.SettingService,
		q.JsonWebTokenService,
		q.PhotoService,
		q.BannerService,
		q.ProductCategoryService,
		q.ProductService,
		q.ProductVariantService,
		q.VoucherService,
		q.RecipeService,
		q.RecipeItemService,
	).Mount(app.Group("/setting"))
	controllers.NewPaymentController(
		q.TransactionService,
	).Mount(app.Group("/payments"))
	controllers.NewPaymentChannelController(
		q.UserService,
		q.PaymentChannelService,
		q.JsonWebTokenService,
	).Mount(app.Group("/payment_channels"))
	controllers.NewBannerController(
		q.BannerService,
		q.UserService,
		q.JsonWebTokenService,
		q.SettingService,
		q.PhotoService,
	).Mount(app.Group("/banners"))
	controllers.NewUserController(
		q.UserService,
		q.AccountDeletionService,
		q.TransactionService,
		q.JsonWebTokenService,
		q.MessageService,
		q.NotificationService,
		q.Publisher,
		q.SettingService,
		q.PhotoService,
	).Mount(app.Group("/users"))
	controllers.NewNotificationController(
		q.NotificationService,
		q.Publisher,
		q.UserService,
		q.JsonWebTokenService,
		q.PhotoService,
	).Mount(app.Group("/notifications"))
	controllers.NewRecipeController(
		q.RecipeService,
		q.RecipeGuideService,
		q.RecipeItemService,
		q.ProductService,
		q.ProductVariantService,
		q.UserService,
		q.JsonWebTokenService,
		q.SettingService,
		q.PhotoService,
	).Mount(app.Group("/recipes"))
	controllers.NewRecipeGuideController(
		q.RecipeService,
		q.RecipeGuideService,
		q.UserService,
		q.JsonWebTokenService,
	).Mount(app.Group("/recipe_guides"))
	controllers.NewRecipeItemController(
		q.RecipeService,
		q.RecipeItemService,
		q.ProductService,
		q.ProductVariantService,
		q.UserService,
		q.JsonWebTokenService,
	).Mount(app.Group("/recipe_items"))
	controllers.NewPromotionController(
		q.PromotionService,
		q.JsonWebTokenService,
		q.UserService,
		q.TransactionService,
	).Mount(app.Group("/promotions"))
	controllers.NewContentController(
		q.ContentService,
		q.PhotoService,
		q.UserService,
		q.JsonWebTokenService,
	).Mount(app.Group("/contents"))
	controllers.NewWhatsappController(
		q.WhatsappClient,
		q.MessageService,
		q.UserService,
	).Mount(app.Group("/whatsapp"))
	// the Telegram bot's webhook (MESSAGING_CHANNEL telegram), also /v1/telegram/webhook; `laukpauk telegram
	// set_webhook` points the bot at that alias
	if q.MessagingChannel == models.MessagingChannelTelegram {
		controllers.NewTelegramController(
			q.TelegramClient,
			q.TelegramService,
		).Mount(app.Group("/telegram"))
	}
	controllers.NewPhotoController(
		q.PhotoService,
		q.UserService,
		q.JsonWebTokenService,
	).Mount(app.Group("/photos"))
	// the event streams (server-sent events): /v1/events/codes/:challenge, /v1/buyer/events, /v1/seller/events
	controllers.NewEventController(
		q.EventService,
		q.UserService,
		q.JsonWebTokenService,
	).Mount(app.Group("/events"))
	app.Use(func(c fiber.Ctx) error {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(utils.StatusMessage(fiber.StatusNotFound)).
			JSON(c)
	})
	port := DefaultPort
	if envPort, ok := os.LookupEnv("PORT"); ok && envPort != "" {
		if portInt, _ := strconv.Atoi(envPort); portInt >= 0 && portInt <= math.MaxUint16 {
			port = uint16(portInt)
		}
	}
	listenerPort := helper.Sprintf(":%d", port)
	app.Hooks().OnPostShutdown(func(err error) error {
		if err != nil {
			// the requests still running after shutdownTimeout were cut
			helper.Log(context.WithoutCancel(ctx), slog.LevelError, err.Error(), ctxt, "ErrShutdown")
		} else {
			helper.Log(context.WithoutCancel(ctx), slog.LevelInfo, "http: stopped", ctxt, "")
		}
		return nil
	})
	err := app.Listen(listenerPort, fiber.ListenConfig{
		GracefulContext: stop,
		ShutdownTimeout: shutdownTimeout,
	})
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrListen")
	}
	return err
}

// allowCrossOriginEmbedding lets pages on other origins, such as the seller app,
// show these files. helmet answers same-origin for everything else.
func allowCrossOriginEmbedding(c fiber.Ctx) error {
	c.Set("Cross-Origin-Resource-Policy", "cross-origin")
	return c.Next()
}
