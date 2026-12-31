package main

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	"go-travel/internal/adapter/aggregator"
	"go-travel/internal/adapter/countriesnow"
	"go-travel/internal/adapter/countryjson"
	"go-travel/internal/adapter/mock"
	"go-travel/internal/adapter/msp2"
	"go-travel/internal/adapter/opencountries"
	"go-travel/internal/adapter/overpass"
	"go-travel/internal/adapter/regional"
	scraper "go-travel/internal/adapter/scraper"
	"go-travel/internal/adapter/transport"
	"go-travel/internal/adapter/wikivoyage"
	"go-travel/internal/adapter/worldbank"
	"go-travel/internal/broker"
	"go-travel/internal/cache"
	"go-travel/internal/config"
	"go-travel/internal/handler"
	"go-travel/internal/middleware"
	"go-travel/internal/repository"
	"go-travel/internal/service"
)

// swaggerSpec — OpenAPI 3.0 спецификация в формате YAML (встроена в бинарник)

// swaggerUI — HTML страница Swagger UI (встроена в бинарник)
const swaggerUI = `<!DOCTYPE html>
<html lang="ru">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <title>GoTravel API — Swagger UI</title>
  <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5.9.0/swagger-ui.css" />
  <style>body { margin: 0; padding: 0; } #swagger-ui { max-width: 100%; }</style>
</head>
<body>
  <div id="swagger-ui"></div>
  <script src="https://unpkg.com/swagger-ui-dist@5.9.0/swagger-ui-bundle.js" crossorigin></script>
  <script src="https://unpkg.com/swagger-ui-dist@5.9.0/swagger-ui-standalone-preset.js" crossorigin></script>
  <script>
    window.onload = function() {
      SwaggerUIBundle({
        url: "/swagger/doc.yaml",
        dom_id: "#swagger-ui",
        deepLinking: true,
        presets: [
          SwaggerUIBundle.presets.apis,
          SwaggerUIStandalonePreset
        ],
        layout: "StandaloneLayout",
        tryItOutEnabled: true,
        docExpansion: "list"
      });
    };
  </script>
</body>
</html>`

// landingPage is a tiny offline-friendly index shown at "/".
const landingPage = `<!DOCTYPE html>
<html lang="ru">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <title>GoTravel API</title>
  <style>
    :root { color-scheme: dark; }
    * { box-sizing: border-box; }
    body {
      margin: 0; min-height: 100vh; padding: 24px 16px;
      font-family: system-ui, -apple-system, "Segoe UI", sans-serif;
      background: linear-gradient(135deg, #0f2027, #203a43 55%, #2c5364);
      color: #f5f7fa;
    }
    main { max-width: 560px; margin: 0 auto; }
    h1 { margin: 0 0 8px; font-size: 2rem; }
    p { color: #c9d6df; line-height: 1.5; }
    .grid { display: grid; gap: 12px; margin-top: 20px; }
    a.card {
      display: block; padding: 16px 18px; border-radius: 14px;
      background: rgba(255,255,255,.08); border: 1px solid rgba(255,255,255,.14);
      color: #fff; text-decoration: none;
    }
    a.card:active { background: rgba(255,255,255,.16); }
    a.card strong { display: block; font-size: 1.05rem; margin-bottom: 4px; }
    a.card span { color: #aebfca; font-size: .9rem; }
    .note { margin-top: 24px; font-size: .9rem; }
  </style>
</head>
<body>
  <main>
    <h1>GoTravel API</h1>
    <p>Сервис запущен. Откройте нужный раздел:</p>
    <div class="grid">
      <a class="card" href="/swagger/index.html"><strong>Swagger UI</strong><span>Все REST-эндпоинты и примеры запросов</span></a>
      <a class="card" href="/health"><strong>Health</strong><span>Статус сервиса и подключения к БД</span></a>
      <a class="card" href="/api/v1/sources"><strong>Источники</strong><span>Что подключено и какие данные отдаёт</span></a>
      <a class="card" href="/api/v1/destinations?page_size=10"><strong>Направления</strong><span>Первые 10 направлений из каталога</span></a>
      <a class="card" href="/api/v1/tickets?page_size=10"><strong>Билеты</strong><span>Авиа, ЖД и автобусные билеты, перевод RU/EN</span></a>
      <a class="card" href="/api/v1/tickets/russian?page_size=10"><strong>Российские билеты</strong><span>ЖД, авиа и автобусы по России, цены в рублях</span></a>
      <a class="card" href="/admin"><strong>Админ-панель</strong><span>Статистика, безопасность и push</span></a>
    </div>
    <p class="note">С телефона откройте этот же адрес, заменив <code>localhost</code> на IP компьютера в той же Wi-Fi сети.</p>
  </main>
</body>
</html>`

func main() {
	configPath := os.Getenv("CONFIG_PATH")
	if configPath == "" {
		configPath = "configs/config.yaml"
	}
	cfg, err := config.Load(configPath)
	if err != nil {
		slog.Error("failed to load config", "err", err)
		os.Exit(1)
	}

	if cfg.App.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	db, err := sqlx.Open("postgres", cfg.DSN())
	if err != nil {
		slog.Error("failed to open db", "err", err)
		os.Exit(1)
	}
	db.SetMaxOpenConns(cfg.DB.MaxOpenConns)
	db.SetMaxIdleConns(cfg.DB.MaxIdleConns)
	db.SetConnMaxLifetime(cfg.ConnMaxLifetimeDuration())
	db.SetConnMaxIdleTime(2 * time.Minute)
	defer db.Close()
	slog.Info("db pool configured",
		"max_open_conns", cfg.DB.MaxOpenConns,
		"max_idle_conns", cfg.DB.MaxIdleConns,
		"conn_max_lifetime", cfg.ConnMaxLifetimeDuration().String(),
	)

	if err := db.Ping(); err != nil {
		slog.Error("failed to ping db", "err", err)
		os.Exit(1)
	}

	repo := repository.NewTravelRepository(db)
	if err := repo.Migrate(context.Background()); err != nil {
		slog.Error("failed to migrate", "err", err)
		os.Exit(1)
	}
	if err := repo.MigrateExtra(context.Background()); err != nil {
		slog.Error("failed to migrate extra", "err", err)
		os.Exit(1)
	}
	if err := repo.MigrateFeatures(context.Background()); err != nil {
		slog.Error("failed to migrate features", "err", err)
		os.Exit(1)
	}

	cacheStore := cache.New(cfg.Redis.Addr, cfg.Redis.Password, cfg.Redis.DB)
	defer cacheStore.Close()

	eventBroker := broker.NewMemoryBroker()
	defer eventBroker.Close()

	mockSrc := mock.NewMockSource(cfg.Mock.BaseURL)
	msp2Src := msp2.NewMSP2Source()
	scraperSrc := scraper.NewCityAPISource()
	countriesNowSrc := countriesnow.NewSource()
	worldBankSrc := worldbank.NewSource()
	countryJSONSrc := countryjson.NewSource()
	openCountriesSrc := opencountries.NewSource()
	wikivoyageSrc := wikivoyage.NewSource()
	overpassSrc := overpass.NewSource()
	flightSrc := transport.NewFlightSource()
	railSrc := transport.NewRailSource()
	hotelSrc := aggregator.NewHotelSource()
	cruiseSrc := aggregator.NewCruiseSource()
	excursionSrc := aggregator.NewExcursionSource()
	busSrc := aggregator.NewBusSource()

	// Real public APIs need no key (Wikivoyage provides real city guides and
	// photos, OpenStreetMap Overpass provides real POIs); synthetic MSP
	// aggregators generate offers locally so most of the catalog works offline
	// as well.
	sources := []service.Source{
		scraperSrc, countriesNowSrc, worldBankSrc, countryJSONSrc, openCountriesSrc,
		wikivoyageSrc, overpassSrc,
		msp2Src, flightSrc, railSrc,
		hotelSrc, cruiseSrc, excursionSrc, busSrc,
	}
	// Regional MSP servers: Russian rail/air/bus tickets, Russian tour offers
	// (resorts, Golden Ring, Baikal, Altai, Karelia, Caucasus) and international
	// transport aggregators (CIS rail, European rail/bus, low-cost, charter and
	// premium flights).
	for _, src := range regional.AllSources() {
		sources = append(sources, src)
	}
	// External MSP/API servers over REST and gRPC. The bundled demo servers
	// speak both protocols so the connectors work out of the box; real
	// partners are configured in integrations.connectors.
	externalSources, integrationMetas, stopIntegrations := setupIntegrations(cfg)
	defer stopIntegrations()
	sources = append(sources, externalSources...)
	if cfg.Mock.Enabled {
		sources = append(sources, mockSrc)
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		if cfg.App.Env == "production" {
			slog.Error("JWT_SECRET must be set in production")
			os.Exit(1)
		}
		jwtSecret = "travel-secret"
		slog.Warn("JWT_SECRET is not set, using insecure development default")
	}
	authMW := middleware.NewAuthMiddleware([]byte(jwtSecret), repo, cfg.Security.AllowHeaderAuth)
	if authMW.HeaderFallbackEnabled() {
		slog.Warn("X-User-Id/X-User-Role fallback is enabled; do not use it in production")
	}

	travelSvc := service.NewTravelService(repo)
	authSvc := service.NewAuthService(repo, jwtSecret, service.AuthOptions{
		MaxFailedLogins: cfg.Security.MaxFailedLogins,
		LockoutWindow:   time.Duration(cfg.Security.LockoutMinutes) * time.Minute,
	})
	cartSvc := service.NewCartService(repo)
	orderSvc := service.NewOrderService(repo)
	paymentSvc := service.NewPaymentService(repo)
	reviewSvc := service.NewReviewService(repo)
	voucherSvc := service.NewVoucherService(repo)
	ticketSvc := service.NewTicketService(repo)
	pushSvc := service.NewPushService(repo)
	featuresSvc := service.NewFeaturesService(repo, pushSvc)
	syncSvc := service.NewSyncService(repo, sources...)
	syncSvc.SetIntegrations(integrationMetas)

	_ = cacheStore
	_ = eventBroker

	h := handler.NewTravelHandler(travelSvc, syncSvc)
	authH := handler.NewAuthHandler(authSvc)
	cartH := handler.NewCartHandler(cartSvc)
	orderH := handler.NewOrderHandler(orderSvc)
	paymentH := handler.NewPaymentHandler(paymentSvc)
	reviewH := handler.NewReviewHandler(reviewSvc)
	voucherH := handler.NewVoucherHandler(voucherSvc)
	ticketH := handler.NewTicketHandler(ticketSvc, travelSvc, voucherSvc)
	pushH := handler.NewPushHandler(pushSvc)
	featuresH := handler.NewFeaturesHandler(featuresSvc)
	adminH := handler.NewAdminHandler(repo, syncSvc, travelSvc, voucherSvc, ticketSvc)

	r := gin.New()
	if err := r.SetTrustedProxies(cfg.Security.TrustedProxies); err != nil {
		slog.Warn("failed to configure trusted proxies", "err", err)
	}
	var globalLimiter, authLimiter *middleware.RateLimiter
	if cfg.RateLimitEnabled() {
		globalLimiter = middleware.NewRateLimiter(cfg.RateLimit.RequestsPerMinute)
		authLimiter = middleware.NewRateLimiter(cfg.RateLimit.AuthRequestsPerMinute)
	}
	r.Use(
		middleware.RequestID(),
		middleware.SecurityHeaders(),
		middleware.CORS(cfg.AllowedOrigins()),
		gin.Logger(),
		gin.Recovery(),
		middleware.AdaptiveRateLimit(globalLimiter, authLimiter),
		authMW.Optional(),
	)

	r.GET("/", func(c *gin.Context) {
		c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(landingPage))
	})

	// Swagger UI — отдаём YAML спецификацию напрямую
	r.GET("/swagger/index.html", func(c *gin.Context) {
		c.Header("Content-Type", "text/html; charset=utf-8")
		c.String(http.StatusOK, swaggerUI)
	})
	r.GET("/swagger/doc.yaml", func(c *gin.Context) {
		c.Data(http.StatusOK, "application/yaml", []byte(swaggerSpec))
	})
	r.GET("/admin", func(c *gin.Context) {
		c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(handler.AdminPanelHTML()))
	})

	h.RegisterRoutes(r, authMW)

	startedAt := time.Now()

	r.GET("/health", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()
		dbStatus := "ok"
		if err := db.PingContext(ctx); err != nil {
			dbStatus = "down"
			slog.Warn("health check: database unreachable", "err", err)
		}
		status := "ok"
		code := http.StatusOK
		if dbStatus != "ok" {
			status = "degraded"
			code = http.StatusServiceUnavailable
		}
		c.JSON(code, gin.H{"success": dbStatus == "ok", "data": gin.H{
			"status":     status,
			"db":         dbStatus,
			"version":    Version,
			"commit":     Commit,
			"build_date": BuildDate,
			"env":        cfg.App.Env,
			"uptime":     time.Since(startedAt).Round(time.Second).String(),
		}})
	})
	r.GET("/version", func(c *gin.Context) {
		c.JSON(200, gin.H{"success": true, "data": gin.H{
			"name": "GoTravel API", "version": Version, "commit": Commit, "build_date": BuildDate, "env": cfg.App.Env,
		}})
	})

	api := r.Group("/api/v1")
	api.Use(middleware.NoStore())
	api.Use(authMW.Optional())
	authH.RegisterRoutes(api, authMW)
	cartH.RegisterRoutes(api)
	orderH.RegisterRoutes(api)
	paymentH.RegisterRoutes(api)
	reviewH.RegisterRoutes(api)
	voucherH.RegisterRoutes(api)
	featuresH.RegisterRoutes(api, authMW)
	ticketH.RegisterRoutes(api)
	pushH.RegisterRoutes(api, authMW)
	adminH.RegisterRoutes(api, authMW.RequireRoles("admin"))

	// Background workers share one context so shutdown cancels both.
	appCtx, stopApp := context.WithCancel(context.Background())
	defer stopApp()

	// Security janitor: expires stale sessions and trims the audit trail.
	go service.StartJanitor(appCtx, repo,
		time.Duration(cfg.Security.SessionCleanupMinutes)*time.Minute,
		time.Duration(cfg.Security.EventRetentionDays)*24*time.Hour,
	)

	// Catalog sync: keeps destinations/tours/tickets fresh from the sources.
	if cfg.SyncEnabled() {
		syncSvc.StartScheduler(appCtx, cfg.SyncInterval(), cfg.Sync.OnStart, cfg.SyncTimeout())
		slog.Info("catalog sync scheduled",
			"interval", cfg.SyncInterval().String(),
			"on_start", cfg.Sync.OnStart,
			"timeout", cfg.SyncTimeout().String(),
			"sources", len(sources),
		)
	}

	// Price alerts: evaluates active user alerts and sends push notifications
	// when a target price is reached or the price drops.
	alertInterval := 5 * time.Minute
	if v := os.Getenv("PRICE_ALERT_INTERVAL"); v != "" {
		if d, err := time.ParseDuration(v); err == nil && d > 0 {
			alertInterval = d
		}
	}
	go service.StartPriceAlertWorker(appCtx, featuresSvc, alertInterval)

	wsHub := handler.NewWSHub()
	go wsHub.Run()
	r.GET("/ws", func(c *gin.Context) {
		wsHub.HandleWS(c.Writer, c.Request)
	})
	r.GET("/ws/events", func(c *gin.Context) {
		wsHub.HandleWS(c.Writer, c.Request)
	})

	srv := &http.Server{
		Addr:         net.JoinHostPort(cfg.App.Host, strconv.Itoa(cfg.App.Port)),
		Handler:      r,
		ReadTimeout:  cfg.AppTimeout(cfg.App.ReadTimeout),
		WriteTimeout: cfg.AppTimeout(cfg.App.WriteTimeout),
	}

	go func() {
		port := strconv.Itoa(cfg.App.Port)
		slog.Info("================================================")
		slog.Info("GoTravel API started", "env", cfg.App.Env, "version", Version, "commit", Commit, "build_date", BuildDate)
		slog.Info("Listen:    " + srv.Addr)
		slog.Info("REST API:  http://localhost:" + port)
		for _, u := range lanURLs(cfg.App.Port) {
			slog.Info("LAN API:   " + u)
		}
		slog.Info("Swagger UI: http://localhost:" + port + "/swagger/index.html")
		slog.Info("WebSocket: ws://localhost:" + port + "/ws/events")
		slog.Info("Health:    http://localhost:" + port + "/health")
		slog.Info("================================================")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("server error", "err", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	slog.Info("shutting down")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("server shutdown error", "err", err)
	}

	slog.Info("server stopped")
}

// lanURLs lists non-loopback IPv4 addresses so the startup log shows the URLs
// that phones and laptops on the same Wi-Fi network can use.
func lanURLs(port int) []string {
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil
	}
	var urls []string
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			var ip net.IP
			switch v := addr.(type) {
			case *net.IPNet:
				ip = v.IP
			case *net.IPAddr:
				ip = v.IP
			}
			if ip == nil || ip.IsLoopback() || ip.To4() == nil || ip.IsLinkLocalUnicast() {
				continue
			}
			urls = append(urls, "http://"+ip.String()+":"+strconv.Itoa(port))
		}
	}
	return urls
}
