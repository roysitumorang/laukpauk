package router

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
	"uuid"

	"github.com/goccy/go-json/v2"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/storage/valkey"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/roysitumorang/laukpauk/config"
	"github.com/roysitumorang/laukpauk/externals"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/migrations"
	"github.com/roysitumorang/laukpauk/models"
	"github.com/roysitumorang/laukpauk/repositories"
	"github.com/roysitumorang/laukpauk/services"
	"github.com/twmb/franz-go/pkg/kgo"
	"golang.org/x/sync/errgroup"
)

type Service struct {
	DbRead                    *pgxpool.Pool
	DbWrite                   *pgxpool.Pool
	Migrator                  *migrations.Migrator
	JobQueueDriver            string
	SimilarProductsSource     string
	KafkaClient               *externals.KafkaClient
	KafkaShareWorkers         int // jobs handled at once in a share group (KAFKA_SHARE_WORKERS)
	KafkaRetryClients         []*externals.KafkaClient
	Publisher                 services.Publisher
	JobQueueService           services.JobQueueService
	FcmClient                 *externals.FcmClient
	WhatsappClient            *externals.WhatsappClient
	MessagingChannel          string
	TelegramClient            *externals.TelegramClient
	TelegramService           services.TelegramService
	RoutesApiClient           *externals.RoutesApiClient
	GoogleMapsClient          *externals.GoogleMapsClient
	Storage                   fiber.Storage
	EventService              services.EventService
	UserService               services.UserService
	AccountDeletionService    services.AccountDeletionService
	ProductCategoryService    services.ProductCategoryService
	ProductService            services.ProductService
	ProductVariantService     services.ProductVariantService
	MessageService            services.MessageService
	SettingService            services.SettingService
	DeliveryPlanService       services.DeliveryPlanService
	PointService              services.PointService
	WalletService             services.WalletService
	PayoutService             services.PayoutService
	VoucherService            services.VoucherService
	GiftService               services.GiftService
	PointEarningCapService    services.PointEarningCapService
	SearchService             services.SearchService
	StatisticService          services.StatisticService
	ProductEmbeddingService   services.ProductEmbeddingService
	PointSpendingCapService   services.PointSpendingCapService
	TransactionService        services.TransactionService
	JsonWebTokenService       services.JsonWebTokenService
	NotificationTargetService services.NotificationTargetService
	CartService               services.CartService
	TransactionCounterService services.TransactionCounterService
	DeliveryAddressService    services.DeliveryAddressService
	PaymentChannelService     services.PaymentChannelService
	BannerService             services.BannerService
	NotificationService       services.NotificationService
	RecipeService             services.RecipeService
	RecipeGuideService        services.RecipeGuideService
	RecipeItemService         services.RecipeItemService
	PointEarningService       services.PointEarningService
	PromotionService          services.PromotionService
	ContentService            services.ContentService
	PhotoService              services.PhotoService
}

// CommandLineMaxConnections is the database pool of a command (laukpauk migration, product embed, ...): a few
// connections, whatever DB_MAX_CONNECTIONS says, so a command never competes with the running server for them
const CommandLineMaxConnections = 2

// DefaultShutdownTimeout: how long a stop waits, by default (env SHUTDOWN_TIMEOUT), for running requests, jobs and
// scheduled tasks to finish before the process exits anyway
const DefaultShutdownTimeout = 20 * time.Second

// ShutdownTimeout reads env SHUTDOWN_TIMEOUT (a Go duration such as 20s; DefaultShutdownTimeout when empty)
func ShutdownTimeout() (time.Duration, error) {
	value := os.Getenv("SHUTDOWN_TIMEOUT")
	if value == "" {
		return DefaultShutdownTimeout, nil
	}
	timeout, err := time.ParseDuration(value)
	if err != nil || timeout <= 0 {
		return 0, errors.New("env SHUTDOWN_TIMEOUT must be a positive duration such as 20s")
	}
	return timeout, nil
}

// Close releases what the service holds once it stopped: the Kafka clients, the storage and the database pools
func (q *Service) Close(ctx context.Context) {
	ctxt := "Router-Close"
	// the Kafka clients leave their groups together. A leave during a rebalance (another server joining) waits for
	// it, up to the rebalance timeout: past models.KafkaCloseTimeout the process goes on stopping, and the brokers
	// drop its members when their sessions end.
	kafkaClients := q.KafkaRetryClients
	if q.KafkaClient != nil {
		kafkaClients = append([]*externals.KafkaClient{q.KafkaClient}, kafkaClients...)
	}
	if len(kafkaClients) > 0 {
		var wg sync.WaitGroup
		for _, kafkaClient := range kafkaClients {
			wg.Go(kafkaClient.Close)
		}
		closed := make(chan struct{})
		go func() {
			wg.Wait()
			close(closed)
		}()
		select {
		case <-closed:
		case <-time.After(models.KafkaCloseTimeout):
			helper.Log(ctx, slog.LevelWarn, helper.Sprintf("kafka: leaving the groups takes over %s, stopping without waiting", models.KafkaCloseTimeout), ctxt, "ErrClose")
		}
	}
	if q.Storage != nil {
		if err := q.Storage.Close(); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrClose")
		}
	}
	if q.DbWrite != nil && q.DbWrite != q.DbRead {
		q.DbWrite.Close()
	}
	if q.DbRead != nil {
		q.DbRead.Close()
	}
}

// ReservedConnections are the server's connections PostgreSQL keeps for commands, psql and backups: the server's
// pools may take max_connections minus these
const ReservedConnections = 10

type handlerOptions struct {
	commandLine bool
}

// HandlerOption changes what MakeHandler opens
type HandlerOption func(*handlerOptions)

// ForCommandLine: the handler of a command, not the server: CommandLineMaxConnections connections per pool, shown as
// <app>-cli in pg_stat_activity
func ForCommandLine() HandlerOption {
	return func(q *handlerOptions) {
		q.commandLine = true
	}
}

func MakeHandler(ctx context.Context, opts ...HandlerOption) (*Service, error) {
	ctxt := "Router-MakeHandler"
	var options handlerOptions
	for _, opt := range opts {
		opt(&options)
	}
	maxConns64, err := strconv.ParseInt(os.Getenv("DB_MAX_CONNECTIONS"), 10, 32)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrParseInt")
		return nil, err
	}
	if maxConns64 < 1 {
		return nil, errors.New("db: env DB_MAX_CONNECTIONS requires a positive integer")
	}
	maxConns := int32(maxConns64)
	applicationName := cmp.Or(config.AppName, "laukpauk")
	if options.commandLine {
		maxConns = min(maxConns, CommandLineMaxConnections)
		applicationName += "-cli"
	}
	dbRead, err := config.CreateDbConnection(ctx, os.Getenv("DB_READ_URL"), maxConns, applicationName)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrCreateDbConnection")
		return nil, err
	}
	dbWrite := dbRead
	pools := int32(1)
	if os.Getenv("DB_WRITE_URL") != os.Getenv("DB_READ_URL") {
		if dbWrite, err = config.CreateDbConnection(ctx, os.Getenv("DB_WRITE_URL"), maxConns, applicationName); err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrCreateDbConnection")
			return nil, err
		}
		pools++
	}
	// the server's pools must leave PostgreSQL ReservedConnections of its max_connections (both URLs are taken to
	// reach the same server, the strictest case)
	if !options.commandLine {
		var maxConnections int32
		if err = dbWrite.QueryRow(ctx, "SELECT setting::integer FROM pg_settings WHERE name = 'max_connections'").Scan(&maxConnections); err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
			return nil, err
		}
		if budget := maxConnections - ReservedConnections; maxConns*pools > budget {
			return nil, fmt.Errorf(
				"db: env DB_MAX_CONNECTIONS %d × %d pool(s) exceeds max_connections %d minus %d reserved: set it to at most %d (10 to 20 is plenty)",
				maxConns, pools, maxConnections, ReservedConnections, max(1, budget/pools),
			)
		}
	}
	migrator := migrations.NewMigrator(dbWrite)
	// env JOB_QUEUE_DRIVER: kafka (the default) or postgres, the jobs table
	jobQueueDriver := cmp.Or(os.Getenv("JOB_QUEUE_DRIVER"), models.JobQueueDriverKafka)
	var (
		kafkaClient       *externals.KafkaClient
		kafkaRetryClients []*externals.KafkaClient
		kafkaShareWorkers int
	)
	if jobQueueDriver == models.JobQueueDriverKafka {
		// env KAFKA_CONSUMER: group (the default) or share
		switch kafkaConsumer := cmp.Or(os.Getenv("KAFKA_CONSUMER"), models.KafkaConsumerGroup); kafkaConsumer {
		case models.KafkaConsumerGroup:
			kafkaClient, err = externals.NewKafkaClient(ctx, strings.Split(os.Getenv("KAFKA_BROKERS"), ","))
		case models.KafkaConsumerShare:
			if kafkaShareWorkers, err = models.ParseKafkaShareWorkers(os.Getenv("KAFKA_SHARE_WORKERS")); err == nil {
				kafkaClient, err = externals.NewKafkaShareClient(ctx, strings.Split(os.Getenv("KAFKA_BROKERS"), ","))
			}
		default:
			err = fmt.Errorf("KAFKA_CONSUMER: %q isn't %s or %s", kafkaConsumer, models.KafkaConsumerGroup, models.KafkaConsumerShare)
		}
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrNewKafkaClient")
			return nil, err
		}
		if err = kafkaClient.Ping(ctx); err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrPing")
			return nil, err
		}
		messages := make([]models.TopicPayload, len(models.SliceTopics))
		for i, topic := range models.SliceTopics {
			messages[i] = models.TopicPayload{
				Topic: models.Topic(topic),
			}
		}
		if err = kafkaClient.Publish(ctx, messages...); err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrPublish")
			return nil, err
		}
		// a failed job waits on a retry topic per attempt; an empty payload creates the topic
		for attempts := 1; attempts < models.JobMaxAttempts; attempts++ {
			kafkaRetryClient, err := externals.NewKafkaRetryClient(ctx, strings.Split(os.Getenv("KAFKA_BROKERS"), ","), attempts)
			if err != nil {
				helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrNewKafkaRetryClient")
				return nil, err
			}
			kafkaRetryClients = append(kafkaRetryClients, kafkaRetryClient)
			if err = kafkaClient.PublishTo(ctx, models.KafkaRetryTopic(attempts), models.TopicPayload{}); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrPublishTo")
				return nil, err
			}
		}
	}
	externalApiCallTimeoutDuration, err := time.ParseDuration(os.Getenv("EXTERNAL_API_CALL_TIMEOUT_DURATION"))
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrParseDuration")
		return nil, err
	}
	fcmClient := externals.NewFcmClient(os.Getenv("FIREBASE_PROJECT_ID"), externalApiCallTimeoutDuration)
	whatsappClient := externals.NewWhatsappClient(
		os.Getenv("WHATSAPP_BASE_URL"),
		os.Getenv("WHATSAPP_API_VERSION"),
		os.Getenv("WHATSAPP_PHONE_NUMBER_ID"),
		os.Getenv("WHATSAPP_ACCESS_TOKEN"),
		os.Getenv("WHATSAPP_APP_SECRET"),
		os.Getenv("WHATSAPP_WEBHOOK_VERIFY_TOKEN"),
		externalApiCallTimeoutDuration,
	)
	// env MESSAGING_CHANNEL: where users send their codes and get messages (whatsapp, the default; telegram)
	messagingChannel := cmp.Or(os.Getenv("MESSAGING_CHANNEL"), models.MessagingChannelWhatsapp)
	if !models.ValidMessagingChannel(messagingChannel) {
		return nil, errors.New("env MESSAGING_CHANNEL must be whatsapp or telegram")
	}
	telegramClient := externals.NewTelegramClient(
		os.Getenv("TELEGRAM_BASE_URL"),
		os.Getenv("TELEGRAM_BOT_TOKEN"),
		os.Getenv("TELEGRAM_BOT_USERNAME"),
		os.Getenv("TELEGRAM_WEBHOOK_SECRET_TOKEN"),
		externalApiCallTimeoutDuration,
	)
	if messagingChannel == models.MessagingChannelTelegram {
		for _, key := range []string{"TELEGRAM_BOT_TOKEN", "TELEGRAM_BOT_USERNAME", "TELEGRAM_WEBHOOK_SECRET_TOKEN"} {
			if os.Getenv(key) == "" {
				return nil, fmt.Errorf("env %s is required with MESSAGING_CHANNEL telegram", key)
			}
		}
	}
	googleMapsClient := externals.NewGoogleMapsClient(
		os.Getenv("GOOGLE_GEOCODING_API_ENDPOINT"),
		os.Getenv("GOOGLE_PLACES_API_ENDPOINT"),
		os.Getenv("GOOGLE_API_KEY"),
		externalApiCallTimeoutDuration,
	)
	// the self-hosted embedding model for similar products; none without EMBEDDING_API_ENDPOINT
	var embeddingClient *externals.EmbeddingClient
	if endpoint := os.Getenv("EMBEDDING_API_ENDPOINT"); endpoint != "" {
		// a batch on a CPU takes longer than other calls: EMBEDDING_TIMEOUT_DURATION, else a minute
		embeddingTimeoutDuration, _ := time.ParseDuration(os.Getenv("EMBEDDING_TIMEOUT_DURATION"))
		embeddingClient = externals.NewEmbeddingClient(
			endpoint,
			cmp.Or(os.Getenv("EMBEDDING_MODEL"), "embeddinggemma"),
			os.Getenv("EMBEDDING_API_KEY"),
			cmp.Or(embeddingTimeoutDuration, time.Minute),
		)
	}
	routesApiClient := externals.NewRoutesApiClient(
		os.Getenv("ROUTES_API_ENDPOINT"),
		os.Getenv("GOOGLE_API_KEY"),
		externalApiCallTimeoutDuration,
	)
	// every payment gateway with credentials; PAYMENT_GATEWAY picks the one new orders are paid through
	paymentGateways := map[models.PaymentGateway]externals.PaymentGateway{}
	if os.Getenv("XENDIT_API_KEY") != "" {
		paymentGateways[models.PaymentGatewayXendit] = externals.NewXenditClient(
			os.Getenv("XENDIT_BASE_URL"),
			os.Getenv("XENDIT_API_KEY"),
			os.Getenv("XENDIT_WEBHOOK_TOKEN"),
			externalApiCallTimeoutDuration,
		)
	}
	if os.Getenv("KASERA_PAY_KEY") != "" {
		paymentGateways[models.PaymentGatewayKasera] = externals.NewKaseraClient(
			os.Getenv("KASERA_PAY_BASE_URL"),
			os.Getenv("KASERA_PAY_KEY"),
			os.Getenv("KASERA_PAY_WEBHOOK_SECRET"),
			externalApiCallTimeoutDuration,
		)
	}
	if os.Getenv("DOKU_CLIENT_ID") != "" {
		dokuClient, err := externals.NewDokuClient(
			os.Getenv("DOKU_BASE_URL"),
			os.Getenv("DOKU_CLIENT_ID"),
			os.Getenv("DOKU_SECRET_KEY"),
			os.Getenv("DOKU_PRIVATE_KEY"),
			os.Getenv("DOKU_PUBLIC_KEY"),
			externalApiCallTimeoutDuration,
		)
		if err != nil {
			return nil, err
		}
		paymentGateways[models.PaymentGatewayDoku] = dokuClient
	}
	paymentGateway, ok := models.MapPaymentGateways[strings.ToLower(os.Getenv("PAYMENT_GATEWAY"))]
	if !ok {
		return nil, errors.New("env PAYMENT_GATEWAY: xendit, kasera or doku")
	}
	if _, ok = paymentGateways[paymentGateway]; !ok {
		return nil, fmt.Errorf("env PAYMENT_GATEWAY: %s has no credentials", paymentGateway)
	}
	storage := valkey.New(valkey.Config{
		URL: os.Getenv("REDIS_URL"),
	})
	repositories.SetDbWrite(dbWrite)
	userRepository := repositories.NewUserRepository(dbRead, dbWrite)
	telegramChatRepository := repositories.NewTelegramChatRepository(dbRead, dbWrite)
	productCategoryRepository := repositories.NewProductCategoryRepository(dbRead, dbWrite)
	productRepository := repositories.NewProductRepository(dbRead, dbWrite)
	productVariantRepository := repositories.NewProductVariantRepository(dbRead, dbWrite)
	messageRepository := repositories.NewMessageRepository(dbRead, dbWrite)
	settingRepository := repositories.NewSettingRepository(dbRead, dbWrite)
	deliveryPlanRepository := repositories.NewDeliveryPlanRepository(dbRead, dbWrite)
	pointRepository := repositories.NewPointRepository(dbRead, dbWrite)
	walletRepository := repositories.NewWalletRepository(dbRead, dbWrite)
	payoutRepository := repositories.NewPayoutRepository(dbRead, dbWrite)
	voucherRepository := repositories.NewVoucherRepository(dbRead, dbWrite)
	voucherExcludedProductRepository := repositories.NewVoucherExcludedProductRepository(dbRead, dbWrite)
	pointEarningCapRepository := repositories.NewPointEarningCapRepository(dbRead, dbWrite)
	pointSpendingCapRepository := repositories.NewPointSpendingCapRepository(dbRead, dbWrite)
	transactionRepository := repositories.NewTransactionRepository(dbRead, dbWrite)
	jsonWebTokenRepository := repositories.NewJsonWebTokenRepository(dbRead, dbWrite)
	notificationTargetRepository := repositories.NewNotificationTargetRepository(dbRead, dbWrite)
	cartRepository := repositories.NewCartRepository(dbRead, dbWrite)
	giftRepository := repositories.NewGiftRepository(dbRead, dbWrite)
	transactionCounterRepository := repositories.NewTransactionCounterRepository(dbRead, dbWrite)
	deliveryAddressRepository := repositories.NewDeliveryAddressRepository(dbRead, dbWrite)
	paymentChannelRepository := repositories.NewPaymentChannelRepository(dbRead, dbWrite)
	bannerRepository := repositories.NewBannerRepository(dbRead, dbWrite)
	notificationRepository := repositories.NewNotificationRepository(dbRead, dbWrite)
	recipeRepository := repositories.NewRecipeRepository(dbRead, dbWrite)
	recipeGuideRepository := repositories.NewRecipeGuideRepository(dbRead, dbWrite)
	recipeItemRepository := repositories.NewRecipeItemRepository(dbRead, dbWrite)
	pointEarningRepository := repositories.NewPointEarningRepository(dbRead, dbWrite)
	promotionRepository := repositories.NewPromotionRepository(dbRead, dbWrite)
	promotionItemRepository := repositories.NewPromotionItemRepository(dbRead, dbWrite)
	promotionItemBuyerRepository := repositories.NewPromotionItemBuyerRepository(dbRead, dbWrite)
	contentRepository := repositories.NewContentRepository(dbRead, dbWrite)
	contentItemRepository := repositories.NewContentItemRepository(dbRead, dbWrite)
	photoRepository := repositories.NewPhotoRepository(dbRead, dbWrite)
	searchSynonymRepository := repositories.NewSearchSynonymRepository(dbRead, dbWrite)
	searchMissRepository := repositories.NewSearchMissRepository(dbRead, dbWrite)
	productEmbeddingRepository := repositories.NewProductEmbeddingRepository(dbRead, dbWrite)
	productHistoryRepository := repositories.NewProductHistoryRepository(dbRead, dbWrite)
	searchHistoryRepository := repositories.NewSearchHistoryRepository(dbRead, dbWrite)
	productPairRepository := repositories.NewProductPairRepository(dbRead, dbWrite)
	jobQueueService := services.NewJobQueueService(repositories.NewJobRepository(dbWrite))
	var publisher services.Publisher = jobQueueService
	if kafkaClient != nil {
		publisher = kafkaClient
	}
	// the event streams (server-sent events) of every server get their events through Valkey pub/sub
	eventService := services.NewEventService(services.NewValkeyEventBroker(storage.Conn()))
	userService := services.NewUserService(userRepository, messagingChannel, telegramClient, eventService)
	telegramService := services.NewTelegramService(telegramClient, telegramChatRepository, userService, storage)
	accountDeletionService := services.NewAccountDeletionService(
		userRepository,
		transactionRepository,
		payoutRepository,
		deliveryAddressRepository,
		jsonWebTokenRepository,
		photoRepository,
		settingRepository,
		notificationRepository,
		messageRepository,
		productHistoryRepository,
		searchHistoryRepository,
		telegramChatRepository,
	)
	productCategoryService := services.NewProductCategoryService(productCategoryRepository)
	// env SIMILAR_PRODUCTS_SOURCE: where "Produk Serupa" comes from (embedding, the default; postgres; category)
	similarProductsSource := cmp.Or(os.Getenv("SIMILAR_PRODUCTS_SOURCE"), models.SimilarProductsSourceEmbedding)
	if !models.ValidSimilarProductsSource(similarProductsSource) {
		return nil, errors.New("env SIMILAR_PRODUCTS_SOURCE must be embedding, postgres or category")
	}
	productService := services.NewProductService(productRepository, searchSynonymRepository, productEmbeddingRepository, productHistoryRepository, transactionRepository, productPairRepository, similarProductsSource)
	productVariantService := services.NewProductVariantService(productVariantRepository, productRepository, promotionItemRepository)
	messageService := services.NewMessageService(
		messageRepository,
		publisher,
		whatsappClient,
		os.Getenv("WHATSAPP_ACCOUNT_LOCKED_TEMPLATE_NAME"),
		os.Getenv("WHATSAPP_ACCOUNT_LOCKED_TEMPLATE_LANGUAGE"),
		messagingChannel,
		telegramClient,
		telegramChatRepository,
	)
	settingService := services.NewSettingService(settingRepository, messagingChannel)
	deliveryPlanService := services.NewDeliveryPlanService(deliveryPlanRepository)
	pointService := services.NewPointService(
		pointRepository,
		userRepository,
		transactionRepository,
	)
	walletService := services.NewWalletService(walletRepository, transactionRepository)
	payoutService := services.NewPayoutService(payoutRepository, walletRepository, userRepository, settingRepository)
	voucherService := services.NewVoucherService(voucherRepository, voucherExcludedProductRepository, productRepository)
	pointEarningCapService := services.NewPointEarningCapService(pointEarningCapRepository)
	pointSpendingCapService := services.NewPointSpendingCapService(pointSpendingCapRepository)
	transactionService := services.NewTransactionService(
		transactionRepository,
		transactionCounterRepository,
		cartRepository,
		deliveryPlanRepository,
		deliveryAddressRepository,
		settingRepository,
		voucherRepository,
		giftRepository,
		voucherExcludedProductRepository,
		promotionRepository,
		pointSpendingCapRepository,
		pointEarningCapRepository,
		pointEarningRepository,
		pointRepository,
		walletRepository,
		productVariantRepository,
		paymentChannelRepository,
		userRepository,
		notificationRepository,
		promotionItemRepository,
		promotionItemBuyerRepository,
		productHistoryRepository,
		paymentGateways,
		paymentGateway,
		publisher,
		eventService,
	)
	jsonWebTokenService := services.NewJsonWebTokenService(jsonWebTokenRepository)
	notificationTargetService := services.NewNotificationTargetService(notificationTargetRepository)
	cartService := services.NewCartService(cartRepository, giftRepository, settingRepository)
	giftService := services.NewGiftService(giftRepository)
	transactionCounterService := services.NewTransactionCounterService(transactionCounterRepository)
	deliveryAddressService := services.NewDeliveryAddressService(deliveryAddressRepository)
	paymentChannelService := services.NewPaymentChannelService(paymentChannelRepository, paymentGateway, paymentGateways)
	bannerService := services.NewBannerService(bannerRepository)
	notificationService := services.NewNotificationService(
		notificationRepository,
		notificationTargetRepository,
		userRepository,
		publisher,
		fcmClient,
	)
	recipeService := services.NewRecipeService(recipeRepository)
	recipeGuideService := services.NewRecipeGuideService(recipeGuideRepository)
	recipeItemService := services.NewRecipeItemService(recipeItemRepository)
	pointEarningService := services.NewPointEarningService(pointEarningRepository)
	promotionService := services.NewPromotionService(promotionRepository, promotionItemRepository, productVariantRepository, promotionItemBuyerRepository)
	photoService := services.NewPhotoService(photoRepository)
	searchService := services.NewSearchService(searchSynonymRepository, searchMissRepository, searchHistoryRepository)
	statisticService := services.NewStatisticService(
		repositories.NewStatisticRepository(dbRead, dbWrite),
		transactionRepository,
		userRepository,
		settingRepository,
	)
	productEmbeddingService := services.NewProductEmbeddingService(embeddingClient, productRepository, productEmbeddingRepository)
	return &Service{
		DbRead:                    dbRead,
		DbWrite:                   dbWrite,
		Migrator:                  migrator,
		JobQueueDriver:            jobQueueDriver,
		SimilarProductsSource:     similarProductsSource,
		KafkaClient:               kafkaClient,
		KafkaRetryClients:         kafkaRetryClients,
		KafkaShareWorkers:         kafkaShareWorkers,
		Publisher:                 publisher,
		JobQueueService:           jobQueueService,
		FcmClient:                 fcmClient,
		WhatsappClient:            whatsappClient,
		MessagingChannel:          messagingChannel,
		TelegramClient:            telegramClient,
		TelegramService:           telegramService,
		RoutesApiClient:           routesApiClient,
		GoogleMapsClient:          googleMapsClient,
		Storage:                   storage,
		EventService:              eventService,
		UserService:               userService,
		AccountDeletionService:    accountDeletionService,
		ProductCategoryService:    productCategoryService,
		ProductService:            productService,
		ProductVariantService:     productVariantService,
		MessageService:            messageService,
		SettingService:            settingService,
		DeliveryPlanService:       deliveryPlanService,
		PointService:              pointService,
		WalletService:             walletService,
		PayoutService:             payoutService,
		VoucherService:            voucherService,
		GiftService:               giftService,
		PointEarningCapService:    pointEarningCapService,
		PointSpendingCapService:   pointSpendingCapService,
		TransactionService:        transactionService,
		JsonWebTokenService:       jsonWebTokenService,
		NotificationTargetService: notificationTargetService,
		CartService:               cartService,
		TransactionCounterService: transactionCounterService,
		DeliveryAddressService:    deliveryAddressService,
		PaymentChannelService:     paymentChannelService,
		BannerService:             bannerService,
		NotificationService:       notificationService,
		RecipeService:             recipeService,
		RecipeGuideService:        recipeGuideService,
		RecipeItemService:         recipeItemService,
		PointEarningService:       pointEarningService,
		PromotionService:          promotionService,
		ContentService:            services.NewContentService(contentRepository, contentItemRepository, productRepository),
		PhotoService:              photoService,
		SearchService:             searchService,
		StatisticService:          statisticService,
		ProductEmbeddingService:   productEmbeddingService,
	}, nil
}

// Consume handles the queued jobs until stop is done: a job already started finishes (on work, which a stop doesn't
// cancel), no new one starts
func (q *Service) Consume(stop, work context.Context) error {
	if q.JobQueueDriver == models.JobQueueDriverPostgres {
		return q.JobQueueService.Consume(stop, work, q.handleJob)
	}
	var g errgroup.Group
	g.Go(func() error {
		return q.consumeKafka(stop, work)
	})
	for i, kafkaRetryClient := range q.KafkaRetryClients {
		g.Go(func() error {
			return q.consumeKafkaRetries(stop, work, kafkaRetryClient, i+1)
		})
	}
	return g.Wait()
}

// consumeKafka handles the records of the topics, then commits them (in a share group: acknowledges them): records
// polled but not committed when the process stops are consumed again. A failed job goes to the first retry topic.
// Once stop is done it polls no more; the batch being handled finishes and is committed.
func (q *Service) consumeKafka(stop, work context.Context) error {
	ctxt := "Router-ConsumeKafka"
	ctx := work
	defer func() {
		if r := recover(); r != nil {
			err, ok := r.(error)
			if !ok {
				err = fmt.Errorf("%v", r)
			}
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrRecover")
		}
	}()
	for {
		fetches := q.KafkaClient.PollFetches(stop)
		// stopping: what this poll brought isn't committed, so it is consumed again on the next start
		if fetches.IsClientClosed() || stop.Err() != nil {
			return nil
		}
		if errs := fetches.Errors(); len(errs) > 0 {
			err := errors.New(fmt.Sprint(errs))
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrPollFetches")
			return err
		}
		if q.KafkaClient.Share() {
			// KafkaShareWorkers jobs at a time, each acknowledged as it ends; the batch ends with the last one
			var g errgroup.Group
			g.SetLimit(max(1, q.KafkaShareWorkers))
			for _, record := range fetches.Records() {
				g.Go(func() error {
					// a panic hands the job to another server instead of ending this one
					defer func() {
						if r := recover(); r != nil {
							helper.Capture(ctx, slog.LevelError, fmt.Errorf("%v", r), ctxt, "ErrRecover")
							q.KafkaClient.Ack(record, kgo.AckRelease)
						}
					}()
					q.KafkaClient.Ack(record, q.consumeKafkaRecord(ctx, record))
					return nil
				})
			}
			_ = g.Wait()
			// a failed flush isn't fatal: an unacknowledged job is handed out again once its lock ends
			_ = q.KafkaClient.FlushAcks(ctx)
			continue
		}
		for _, record := range fetches.Records() {
			q.consumeKafkaRecord(ctx, record)
		}
		if err := q.KafkaClient.CommitUncommittedOffsets(ctx); err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrCommitUncommittedOffsets")
			return err
		}
		q.KafkaClient.AllowRebalance()
	}
}

// consumeKafkaRecord handles a job of the topics; a failed one goes to the first retry topic. It answers the share
// group acknowledgement: kgo.AckAccept once handled or waiting on the retry topic, kgo.AckReject when unreadable.
func (q *Service) consumeKafkaRecord(ctx context.Context, record *kgo.Record) kgo.AckStatus {
	ctxt := "Router-ConsumeKafka"
	now := time.Now()
	var message models.TopicPayload
	if err := json.Unmarshal(record.Value, &message); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrUnmarshal")
		return kgo.AckReject
	}
	if err := q.handleJob(ctx, message); err != nil {
		q.retryKafkaJob(ctx, message, 1, err)
	}
	helper.Log(ctx, slog.LevelInfo, helper.Sprintf("consumed message on topic %s[%d]@%d: %s in %s", record.Topic, record.Partition, record.Offset, record.Value, time.Since(now).String()), ctxt, "")
	return kgo.AckAccept
}

// consumeKafkaRetries handles the jobs of models.KafkaRetryTopic(attempts), each models.JobRetryDelay(attempts) after
// it failed; all of a topic's records wait the same delay, so they come due in order
func (q *Service) consumeKafkaRetries(stop, work context.Context, kafkaRetryClient *externals.KafkaClient, attempts int) error {
	ctx := work
	ctxt := "Router-ConsumeKafkaRetries"
	defer func() {
		if r := recover(); r != nil {
			err, ok := r.(error)
			if !ok {
				err = fmt.Errorf("%v", r)
			}
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrRecover")
		}
	}()
	delay := models.JobRetryDelay(attempts)
	for {
		fetches := kafkaRetryClient.PollFetches(stop)
		if fetches.IsClientClosed() || stop.Err() != nil {
			return nil
		}
		if errs := fetches.Errors(); len(errs) > 0 {
			err := errors.New(fmt.Sprint(errs))
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrPollFetches")
			return err
		}
		for _, record := range fetches.Records() {
			var message models.TopicPayload
			if err := json.Unmarshal(record.Value, &message); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrUnmarshal")
				continue
			}
			// the empty payload creating the topic
			if message.ID.Compare(uuid.Nil()) == 0 {
				continue
			}
			if wait := time.Until(record.Timestamp.Add(delay)); wait > 0 {
				timer := time.NewTimer(wait)
				select {
				case <-stop.Done():
					timer.Stop()
					// not committed: consumed again on the next start
					return nil
				case <-timer.C:
				}
			}
			now := time.Now()
			if err := q.handleJob(ctx, message); err != nil {
				q.retryKafkaJob(ctx, message, attempts+1, err)
				continue
			}
			helper.Log(ctx, slog.LevelInfo, helper.Sprintf("consumed job on topic %s (%s %s) at attempt %d in %s", message.Topic, message.Event, message.ID, attempts+1, time.Since(now)), ctxt, "")
		}
		if err := kafkaRetryClient.CommitUncommittedOffsets(ctx); err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrCommitUncommittedOffsets")
			return err
		}
		kafkaRetryClient.AllowRebalance()
	}
}

// retryKafkaJob sends a job whose attempts-th run failed to the retry topic of that attempt, or to the dead-letter
// topic after models.JobMaxAttempts
func (q *Service) retryKafkaJob(ctx context.Context, message models.TopicPayload, attempts int, err error) {
	ctxt := "Router-RetryKafkaJob"
	message.Attempts = attempts
	message.Error = err.Error()
	topic := models.KafkaDeadTopic
	if attempts < models.JobMaxAttempts {
		topic = models.KafkaRetryTopic(attempts)
		helper.Log(ctx, slog.LevelError, helper.Sprintf("job on topic %s (%s %s) attempt %d failed: %s", message.Topic, message.Event, message.ID, attempts, err), ctxt, "ErrHandle")
	} else {
		helper.Log(ctx, slog.LevelError, helper.Sprintf("job on topic %s (%s %s) failed for good after %d attempts: %s", message.Topic, message.Event, message.ID, attempts, err), ctxt, "ErrHandle")
	}
	if err := q.KafkaClient.PublishTo(ctx, topic, message); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrPublishTo")
	}
}

// handleJob passes a job of the PostgreSQL queue to its topic's consumer
func (q *Service) handleJob(ctx context.Context, message models.TopicPayload) error {
	return errors.Join(
		q.MessageService.ConsumeMessage(ctx, message.Topic, message),
		q.NotificationService.ConsumeMessage(ctx, message.Topic, message),
	)
}
