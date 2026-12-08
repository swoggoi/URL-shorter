package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	core_middleware "url_shorter/internal/core/middleware"
	auth_redis "url_shorter/internal/repository/auth/redis"
	repository_url "url_shorter/internal/repository/url/postgres"
	"url_shorter/internal/repository/url/ratelimit"
	"url_shorter/internal/repository/url/redis"
	user_postgres "url_shorter/internal/repository/user/postgres"
	user_redis "url_shorter/internal/repository/user/redis"
	auth_service "url_shorter/internal/service/auth"
	url_service "url_shorter/internal/service/url"
	user_service "url_shorter/internal/service/user"
	transport_auth "url_shorter/internal/transport/http/auth"
	transport_url "url_shorter/internal/transport/http/url"
	transport_user "url_shorter/internal/transport/http/user"

	rediss "github.com/go-redis/redis"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	rateLimit  int64 = 20
	rateWindow       = time.Minute
)

func getenv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func getenvDuration(key string, fallback time.Duration) time.Duration {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	duration, err := time.ParseDuration(value)
	if err != nil {
		return fallback
	}

	return duration
}

func migrate(ctx context.Context, pool *pgxpool.Pool) {
	queries := []string{
		`ALTER TABLE urls ADD COLUMN IF NOT EXISTS author_user_id INTEGER REFERENCES users(id) ON DELETE CASCADE`,
		`CREATE INDEX IF NOT EXISTS idx_urls_author_user_id ON urls(author_user_id)`,
	}

	for _, query := range queries {
		if _, err := pool.Exec(ctx, query); err != nil {
			log.Printf("migration failed: %v", err)
		}
	}
}

func main() {
	client := rediss.NewClient(&rediss.Options{
		Addr:     getenv("REDIS_ADDR", "localhost:6379"),
		Password: getenv("REDIS_PASSWORD", ""),
		DB:       0,
	})

	pool, err := pgxpool.New(context.Background(),
		getenv(
			"DATABASE_URL",
			"postgres://urlshort:urlshort@localhost:5432/urlshort?sslmode=disable"))
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	migrate(context.Background(), pool)

	urlRepo := repository_url.NewUrlRepository(pool)
	urlRedisRepo := redis.NewUrlRedisRepository(client)

	urlService := url_service.NewUrlsService(urlRepo, urlRedisRepo)

	urlHandler := transport_url.NewHandler(urlService)

	userRepo := user_postgres.NewUserRepositor(pool)
	userRedisRepo := user_redis.NewUserRedisRepository(client)

	usersService := user_service.NewUsersService(userRepo, userRedisRepo)

	userHandler := transport_user.NewHandler(usersService)

	tokenManager := auth_service.NewTokenManager(
		getenv("JWT_SECRET", "dev-secret-change-me"),
		getenvDuration("JWT_ACCESS_TTL", 15*time.Minute),
		getenvDuration("JWT_REFRESH_TTL", 30*24*time.Hour),
	)
	refreshRepo := auth_redis.NewRefreshRepository(client)
	authService := auth_service.NewAuthService(userRepo, refreshRepo, tokenManager)
	authHandler := transport_auth.NewHandler(authService)

	mux := http.NewServeMux()
	urlHandler.RegisterRoutes(mux)
	userHandler.RegisterRoutes(mux)
	authHandler.RegisterRoutes(mux)

	rateLimiter := ratelimit.NewRateLimiter(client, rateLimit, rateWindow)
	handler := core_middleware.ChainMiddleware(
		mux,
		core_middleware.RecoverMiddleware,
		core_middleware.RateLimit(rateLimiter, "/api/"),
		core_middleware.Auth(tokenManager),
	)

	log.Printf("Server starting on :%s", getenv("APP_PORT", "8080"))
	if err := http.ListenAndServe(":"+getenv("APP_PORT", "8080"), handler); err != nil {
		log.Fatal(err)
	}
}
