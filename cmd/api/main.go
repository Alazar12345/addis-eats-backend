package main

import (
	"log/slog"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/Alazar12345/addis-eats-backend/internal/ai"
	"github.com/Alazar12345/addis-eats-backend/internal/auth"
	"github.com/Alazar12345/addis-eats-backend/internal/menu"
	"github.com/Alazar12345/addis-eats-backend/internal/notify"
	"github.com/Alazar12345/addis-eats-backend/internal/order"
	"github.com/Alazar12345/addis-eats-backend/internal/storage"
	"github.com/Alazar12345/addis-eats-backend/internal/stream"
	"github.com/Alazar12345/addis-eats-backend/internal/user"
)

const version = "1.0.0"

// @title           Addis Eats API
// @version         1.0
// @description     REST API for the Addis Eats food delivery platform in Addis Ababa.
// @host            localhost:8080
// @BasePath        /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Enter: Bearer <access_token>

type config struct {
	addr      string
	env       string
	origins   []string
	uploadDir string
}

type application struct {
	config   config
	logger   *slog.Logger
	dishes   menu.DishReader
	orders   order.OrderStore
	users    *user.Store
	tokens   *auth.RefreshStore
	auth     *auth.Manager
	files    storage.Store
	notifier notify.Notifier
	dedup    *notify.DedupStore
	hub      *stream.Hub
	tickets  *stream.TicketStore
	ai       ai.Client
	aiQuota  *ai.QuotaGuard
	wg       sync.WaitGroup
	metrics  *metricsCollector
}

func main() {
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}

	env := os.Getenv("ENV")
	if env == "" {
		env = "development"
	}

	rawOrigins := os.Getenv("CORS_ORIGINS")
	if rawOrigins == "" {
		rawOrigins = "http://localhost:3000"
	}

	uploadDir := os.Getenv("UPLOAD_DIR")
	if uploadDir == "" {
		uploadDir = "./uploads"
	}

	var origins []string
	for _, o := range strings.Split(rawOrigins, ",") {
		if trimmed := strings.TrimSpace(o); trimmed != "" {
			origins = append(origins, trimmed)
		}
	}

	var handler slog.Handler
	if env == "development" {
		handler = slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug})
	} else {
		handler = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})
	}
	logger := slog.New(handler)
	slog.SetDefault(logger)

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		logger.Error("JWT_SECRET environment variable is required")
		os.Exit(1)
	}

	userStore := user.NewStore()
	if err := userStore.Seed(); err != nil {
		logger.Error("failed to seed users", "err", err)
		os.Exit(1)
	}

	fileStore, err := storage.NewLocal(uploadDir)
	if err != nil {
		logger.Error("failed to initialize file store", "err", err)
		os.Exit(1)
	}

	refreshStore := auth.NewRefreshStore()
	authMgr, err := auth.NewManager(jwtSecret, refreshStore)
	if err != nil {
		logger.Error("failed to initialize auth manager", "err", err)
		os.Exit(1)
	}

	app := &application{
		config: config{
			addr:      addr,
			env:       env,
			origins:   origins,
			uploadDir: uploadDir,
		},
		logger:   logger,
		dishes:   menu.NewMemoryStore(),
		orders:   order.NewMemoryStore(),
		users:    userStore,
		tokens:   refreshStore,
		auth:     authMgr,
		files:    fileStore,
		notifier: &notify.LogNotifier{Logger: logger},
		dedup:    notify.NewDedupStore(),
		hub:      stream.NewHub(),
		tickets:  stream.NewTicketStore(30 * time.Second),
		ai:       &ai.StubClient{},
		aiQuota:  ai.NewQuotaGuard(20, 500),
		metrics:  newMetricsCollector(),
	}

	srv := &http.Server{
		Addr:         app.config.addr,
		Handler:      app.routes(),
		IdleTimeout:  time.Minute,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	logger.Info("starting server",
		"addr", app.config.addr,
		"env", app.config.env,
		"version", version,
		"upload_dir", app.config.uploadDir,
	)

	if err := srv.ListenAndServe(); err != nil {
		logger.Error("server stopped unexpectedly", "err", err)
		os.Exit(1)
	}
}
