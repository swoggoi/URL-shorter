package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"
	core_middleware "url_shorter/internal/core/middleware"
	repository_url "url_shorter/internal/repository/url/postgres"
	"url_shorter/internal/repository/url/ratelimit"
	"url_shorter/internal/repository/url/redis"
	user_postgres "url_shorter/internal/repository/user/postgres"
	user_redis "url_shorter/internal/repository/user/redis"
	url_service "url_shorter/internal/service/url"
	user_service "url_shorter/internal/service/user"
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

func main() {
	client := rediss.NewClient(&rediss.Options{
		Addr:     getenv("REDIS_ADDR", "localhost:6379"),
		Password: getenv("REDIS_PASSWORD", ""),
		DB:       0,
	})

	pool, err := pgxpool.New(context.Background(), getenv("DATABASE_URL", "postgres://urlshort:urlshort@localhost:5432/urlshort?sslmode=disable"))
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	urlRepo := repository_url.NewUrlRepository(pool)
	urlRedisRepo := redis.NewUrlRedisRepository(client)

	urlService := url_service.NewUrlsService(urlRepo, urlRedisRepo)

	urlHandler := transport_url.NewHandler(urlService)

	userRepo := user_postgres.NewUserRepositor(pool)
	userRedisRepo := user_redis.NewUserRedisRepository(client)

	usersService := user_service.NewUsersService(userRepo, userRedisRepo)

	userHandler := transport_user.NewHandler(usersService)

	mux := http.NewServeMux()
	urlHandler.RegisterRoutes(mux)
	userHandler.RegisterRoutes(mux)

	rateLimiter := ratelimit.NewRateLimiter(client, rateLimit, rateWindow)
	handler := core_middleware.ChainMiddleware(
		mux,
		core_middleware.RateLimit(rateLimiter, "/api/"),
	)

	log.Println("Server starting on :8080")
	if err := http.ListenAndServe(":8080", handler); err != nil {
		log.Fatal(err)
	}

}
