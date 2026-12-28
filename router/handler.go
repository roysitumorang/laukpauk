package router

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"time"
	"uuid"

	"github.com/goccy/go-json/v2"
	"github.com/gofiber/fiber/v3"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/roysitumorang/laukpauk/build"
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
	Kafka                     *config.Kafka // nil with JOB_QUEUE_DRIVER=postgres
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
	if q.Kafka != nil {
		q.Kafka.Disconnect(ctx)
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
	applicationName := cmp.Or(build.AppName, "laukpauk")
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
	// without the kafka driver there are no clients
	var kafka *config.Kafka
	if jobQueueDriver == models.JobQueueDriverKafka {
		if kafka, err = config.NewKafka(); err != nil {
			return nil, err
		}
	}
	externalApiCallTimeout, err := config.NewExternalApiCallTimeout()
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrParseDuration")
		return nil, err
	}
	fcmClient := config.NewFcmClient(externalApiCallTimeout)
	whatsappClient := config.NewWhatsappClient(externalApiCallTimeout)
	messagingChannel, err := config.NewMessagingChannel()
	if err != nil {
		return nil, err
	}
	telegramClient := config.NewTelegramClient(externalApiCallTimeout)
	googleMapsClient := config.NewGoogleMapsClient(externalApiCallTimeout)
	embeddingClient := config.NewEmbeddingClient()
	routesApiClient := config.NewRoutesApiClient(externalApiCallTimeout)
	paymentGateways, paymentGateway, err := config.NewPaymentGateways(externalApiCallTimeout)
	if err != nil {
		return nil, err
	}
	storage := config.NewValkeyStorage()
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
	productService := services.NewProductService(productRepository, searchSynonymRepository, productEmbeddingRepository, productHistoryRepository, transactionRepository, productPairRepository, recipeItemRepository, similarProductsSource)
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
		Kafka:                     kafka,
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

// Consume publishes and handles the queued jobs until stop is done: a job already started finishes (on work, which a
// stop doesn't cancel), no new one starts. Kafka going away never stops the server: the jobs wait in the database.
func (q *Service) Consume(stop, work context.Context) error {
	ctxt := "Router-Consume"
	if q.Kafka == nil {
		return q.JobQueueService.Consume(stop, work, q.handleJob)
	}
	for {
		if err := q.connectKafka(stop); err != nil || stop.Err() != nil {
			return err
		}
		err := q.consumeConnected(stop, work)
		if stop.Err() != nil || !errors.Is(err, models.ErrKafkaTopicsGone) {
			return err
		}
		// the brokers came back empty: the clients would ask for the old topics forever
		helper.Capture(work, slog.LevelError, fmt.Errorf("connecting again: %w", err), ctxt, "ErrConsumeConnected")
		q.Kafka.Disconnect(work)
		select {
		case <-stop.Done():
			return nil
		case <-time.After(models.KafkaPause):
		}
	}
}

// connectKafka tries until the brokers answer or stop is done. It only gives up on brokers that can't do what
// KAFKA_CONSUMER asks for.
func (q *Service) connectKafka(stop context.Context) error {
	ctxt := "Router-ConnectKafka"
	ctx := stop
	var failingSince time.Time
	for {
		err := q.Kafka.Connect(ctx)
		if err == nil {
			if !failingSince.IsZero() {
				helper.Log(ctx, slog.LevelInfo, helper.Sprintf("connected to Kafka after %s", time.Since(failingSince).Round(time.Second)), ctxt, "")
			}
			return nil
		}
		if stop.Err() != nil {
			return nil
		}
		if errors.Is(err, models.ErrKafkaShareGroupsOff) {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrConnect")
			return err
		}
		if failingSince.IsZero() {
			// reported once, however long it takes
			failingSince = time.Now()
			helper.Capture(ctx, slog.LevelError, fmt.Errorf("the server runs without Kafka, jobs wait in the database: %w", err), ctxt, "ErrConnect")
		}
		select {
		case <-stop.Done():
			return nil
		case <-time.After(models.KafkaRetryInterval):
		}
	}
}

// consumeConnected publishes and handles jobs until stop is done or Relay can't go on with this connection
func (q *Service) consumeConnected(stop, work context.Context) error {
	stop, end := context.WithCancel(stop)
	defer end()
	var g errgroup.Group
	g.Go(func() error {
		defer end()
		return q.JobQueueService.Relay(stop, q.publishKafkaJobs)
	})
	g.Go(func() error {
		return q.consumeKafka(stop, work)
	})
	for i, kafkaRetryClient := range q.Kafka.RetryClients {
		g.Go(func() error {
			return q.consumeKafkaRetries(stop, work, kafkaRetryClient, i+1)
		})
	}
	return g.Wait()
}

// publishKafkaJobs sends jobs of the table to their topics
func (q *Service) publishKafkaJobs(ctx context.Context, jobs []*models.Job) error {
	messages := make([]models.TopicPayload, len(jobs))
	for i, job := range jobs {
		messages[i] = job.Payload()
	}
	return q.Kafka.Client.Publish(ctx, "", messages...)
}

// consumeKafka handles the records of the topics, then commits them (in a share group: acknowledges them): records
// polled but not committed when the process stops are consumed again. A failed job goes to the first retry topic.
// Once stop is done it polls no more; the batch being handled finishes and is committed.
func (q *Service) consumeKafka(stop, work context.Context) error {
	ctxt := "Router-ConsumeKafka"
	ctx := work
	for {
		fetches := q.Kafka.Client.PollFetches(stop)
		// stopping: what this poll brought isn't committed, so it is consumed again on the next start
		if fetches.IsClientClosed() || stop.Err() != nil {
			return nil
		}
		reportPollErrors(stop, ctx, fetches, ctxt)
		if q.Kafka.Client.Share() {
			// ShareWorkers jobs at a time, each acknowledged as it ends; the batch ends with the last one
			var g errgroup.Group
			g.SetLimit(max(1, q.Kafka.ShareWorkers))
			for _, record := range fetches.Records() {
				g.Go(func() error {
					q.Kafka.Client.Ack(record, q.consumeKafkaRecord(ctx, record))
					return nil
				})
			}
			_ = g.Wait()
			// a failed flush isn't fatal: an unacknowledged job is handed out again once its lock ends
			_ = q.Kafka.Client.FlushAcks(ctx)
			continue
		}
		for _, record := range fetches.Records() {
			q.consumeKafkaRecord(ctx, record)
		}
		// a failed commit (logged) isn't fatal: the client goes on, and what isn't committed may be consumed again
		_ = q.Kafka.Client.CommitUncommittedOffsets(ctx)
		q.Kafka.Client.AllowRebalance()
	}
}

// consumeKafkaRecord handles a job of the topics; a failed one goes to a retry topic. It answers the share
// group acknowledgement: kgo.AckAccept once handled or waiting on the retry topic, kgo.AckReject when unreadable.
func (q *Service) consumeKafkaRecord(ctx context.Context, record *kgo.Record) kgo.AckStatus {
	ctxt := "Router-ConsumeKafka"
	now := time.Now()
	var message models.TopicPayload
	if err := json.Unmarshal(record.Value, &message); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrUnmarshal")
		return kgo.AckReject
	}
	q.runKafkaJob(ctx, message)
	helper.Log(ctx, slog.LevelInfo, helper.Sprintf("consumed message on topic %s[%d]@%d: %s in %s", record.Topic, record.Partition, record.Offset, record.Value, time.Since(now).String()), ctxt, "")
	return kgo.AckAccept
}

// consumeKafkaRetries handles the jobs of models.KafkaRetryTopic(attempts), each models.JobRetryDelay(attempts) after
// it failed; all of a topic's records wait the same delay, so they come due in order
func (q *Service) consumeKafkaRetries(stop, work context.Context, kafkaRetryClient *externals.KafkaClient, attempts int) error {
	ctx := work
	ctxt := "Router-ConsumeKafkaRetries"
	delay := models.JobRetryDelay(attempts)
	for {
		fetches := kafkaRetryClient.PollFetches(stop)
		if fetches.IsClientClosed() || stop.Err() != nil {
			return nil
		}
		reportPollErrors(stop, ctx, fetches, ctxt)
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
			q.runKafkaJob(ctx, message)
			helper.Log(ctx, slog.LevelInfo, helper.Sprintf("consumed job on topic %s (%s %s) at attempt %d in %s", message.Topic, message.Event, message.ID, attempts+1, time.Since(now)), ctxt, "")
		}
		// a failed commit (logged) isn't fatal: the client goes on, and what isn't committed may be consumed again
		_ = kafkaRetryClient.CommitUncommittedOffsets(ctx)
		kafkaRetryClient.AllowRebalance()
	}
}

// runKafkaJob runs a job. A failed one goes to the retry topic of its attempt, or to the dead-letter topic after
// models.JobMaxAttempts. Its row in the table jobs says what is left to do, so nothing here has to wait for the brokers.
func (q *Service) runKafkaJob(ctx context.Context, message models.TopicPayload) {
	ctxt := "Router-RunKafkaJob"
	// the empty payload creating the topic
	if message.ID.Compare(uuid.Nil()) == 0 {
		return
	}
	if message.JobID.Compare(uuid.Nil()) == 0 {
		q.runKafkaJobWithoutRow(ctx, message)
		return
	}
	attempts, err := q.JobQueueService.RunJob(ctx, message.JobID, q.handleJob)
	if err == nil {
		return
	}
	if attempts == 0 {
		// it did not run. Another worker has it, or had it when it stopped: then its lock times out. Or the database is
		// away: then it is published again later.
		if !errors.Is(err, models.ErrJobRunning) {
			helper.LogError(ctx, err, ctxt, "ErrRunJob")
		}
		return
	}
	message.Attempts = attempts
	message.Error = err.Error()
	if attempts >= models.JobMaxAttempts {
		// its row is kept as failed too
		_ = q.Kafka.Client.Publish(ctx, models.KafkaDeadTopic, message)
		return
	}
	if q.Kafka.Client.Publish(ctx, models.KafkaRetryTopic(attempts), message) == nil {
		q.JobQueueService.RetryPublished(ctx, message.JobID, attempts)
	}
	// without the brokers it stays unpublished in the table: Relay publishes it once it is due
}

// runKafkaJobWithoutRow runs a job that a version before the outbox published. A failed one gets a row, and goes on like
// the others.
func (q *Service) runKafkaJobWithoutRow(ctx context.Context, message models.TopicPayload) {
	ctxt := "Router-RunKafkaJobWithoutRow"
	err := func() (err error) {
		defer func() {
			if r := recover(); r != nil {
				err = fmt.Errorf("panic: %v", r)
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrRecover")
			}
		}()
		return q.handleJob(ctx, message)
	}()
	if err == nil {
		return
	}
	message.Attempts++
	message.Error = err.Error()
	helper.Log(ctx, slog.LevelError, helper.Sprintf("job on topic %s (%s %s) attempt %d failed: %s", message.Topic, message.Event, message.ID, message.Attempts, err), ctxt, "ErrHandle")
	if message.Attempts >= models.JobMaxAttempts {
		_ = q.Kafka.Client.Publish(ctx, models.KafkaDeadTopic, message)
		return
	}
	runAt := time.Now().Add(models.JobRetryDelay(message.Attempts))
	for {
		err := q.JobQueueService.Defer(ctx, runAt, message)
		if err == nil {
			return
		}
		// its record isn't committed before this returns, so a stop doesn't lose it
		helper.LogError(ctx, err, ctxt, "ErrDefer")
		time.Sleep(models.KafkaPause)
	}
}

// reportPollErrors logs what went wrong in a poll and waits a moment (not past stop). It isn't fatal: the client
// connects to the brokers and joins its group again by itself, and the server works on without them.
func reportPollErrors(stop, ctx context.Context, fetches kgo.Fetches, ctxt string) {
	errs := fetches.Errors()
	if len(errs) == 0 {
		return
	}
	helper.Capture(ctx, slog.LevelError, errors.New(fmt.Sprint(errs)), ctxt, "ErrPollFetches")
	select {
	case <-stop.Done():
	case <-time.After(models.KafkaPause):
	}
}

// handleJob passes a job of the PostgreSQL queue to its topic's consumer
func (q *Service) handleJob(ctx context.Context, message models.TopicPayload) error {
	return errors.Join(
		q.MessageService.ConsumeMessage(ctx, message.Topic, message),
		q.NotificationService.ConsumeMessage(ctx, message.Topic, message),
	)
}
