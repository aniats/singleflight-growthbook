package main

import (
	"context"
	"feature-flags/internal/handlers"
	"feature-flags/internal/models"
	"feature-flags/internal/repository"
	"feature-flags/internal/service"
	"fmt"
	"log"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"github.com/redis/go-redis/v9"
)

type DatabaseConfig struct {
	PostgresURL string
	RedisURL    string
}

func loadDatabaseConfig() *DatabaseConfig {
	return &DatabaseConfig{
		PostgresURL: os.Getenv("DATABASE_URL"),
		RedisURL:    os.Getenv("REDIS_URL"),
	}
}

func setupDatabaseConnections(config *DatabaseConfig) (*sqlx.DB, *redis.Client, error) {
	db, err := sqlx.Connect("postgres", config.PostgresURL)
	if err != nil {
		return nil, nil, err
	}

	redisClient := redis.NewClient(&redis.Options{
		Addr: config.RedisURL,
	})

	ctx := context.Background()
	if err := redisClient.Ping(ctx).Err(); err != nil {
		db.Close()
		return nil, nil, err
	}

	return db, redisClient, nil
}

func initializeServices(db *sqlx.DB, redisClient *redis.Client) *service.SingleFlightFeatureFlagService {
	flagRepo := repository.NewPostgresFeatureFlagRepository(db)
	cacheRepo := repository.NewRedisCacheRepository(redisClient)

	flagService := service.NewFeatureFlagService(flagRepo, cacheRepo)
	singleFlightService := service.NewSingleFlightFeatureFlagService(flagService)

	return singleFlightService
}

func setupRoutes(flagService *service.SingleFlightFeatureFlagService) *gin.Engine {
	router := gin.Default()

	flagHandler := handlers.NewFeatureFlagHandler(flagService)

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"service": "feature-flags",
		})
	})

	api := router.Group("/api/v1")
	{
		flags := api.Group("/flags")
		{
			flags.POST("", flagHandler.CreateFlag)
			flags.GET("", flagHandler.ListFlags)
			flags.GET("/:name", flagHandler.GetFlag)
			flags.PUT("/:name", flagHandler.UpdateFlag)
			flags.DELETE("/:name", flagHandler.DeleteFlag)
			flags.POST("/check", flagHandler.CheckFlag)
		}
	}

	return router
}

func getServerPort() string {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	return port
}

func oldMain() {
	if err := godotenv.Load(); err != nil {
		log.Printf("Warning: Could not load .env file: %v", err)
	}

	config := loadDatabaseConfig()

	db, redisClient, err := setupDatabaseConnections(config)
	if err != nil {
		log.Fatalf("Failed to setup database connections: %v", err)
	}
	defer db.Close()
	defer redisClient.Close()
	log.Println("Database connections established")

	flagService := initializeServices(db, redisClient)
	log.Println("Services initialized")

	router := setupRoutes(flagService)
	log.Println("Routes configured")

	port := getServerPort()
	log.Printf("Starting server on port %s", port)

	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func main() {
	if err := godotenv.Load(); err != nil {
		log.Printf("Warning: Could not load .env file: %v", err)
	}

	test()
}

func test() {
	config := loadDatabaseConfig()

	db, redisClient, err := setupDatabaseConnections(config)
	if err != nil {
		log.Printf("Failed to connect to database: %v", err)
		return
	}
	defer redisClient.Close()

	flagRepo := repository.NewPostgresFeatureFlagRepository(db)
	cacheRepo := repository.NewRedisCacheRepository(redisClient)

	instrumentedFlagRepo := &InstrumentedFlagRepo{flagRepo, 0}
	instrumentedCacheRepo := &InstrumentedCacheRepo{cacheRepo, 0, 0}

	flagService := service.NewFeatureFlagService(instrumentedFlagRepo, instrumentedCacheRepo)
	singleFlightService := service.NewSingleFlightFeatureFlagService(flagService)

	flagName := "singleflight-test-flag-2"

	ctx := context.Background()
	testFlag := models.CreateFlagRequest{
		Name:        flagName,
		Description: "SingleFlight test",
		Enabled:     true,
		Percentage:  0.5,
	}

	redisClient.FlushDB(ctx)

	_, err = flagService.CreateFlag(ctx, testFlag)
	if err != nil {
		fmt.Printf("Flag may already exist: %v\n", err)
	} else {
		fmt.Printf("Created test flag\n")
	}

	instrumentedFlagRepo.GetCount = 0
	instrumentedCacheRepo.GetCount = 0
	instrumentedCacheRepo.SetCount = 0

	numGoroutines := 100
	requestsPerGoroutine := 10

	var successCount, errorCount int64
	var wg sync.WaitGroup
	start := time.Now()

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()

			for j := 0; j < requestsPerGoroutine; j++ {
				userID := fmt.Sprintf("user_%d_%d", workerID, j)

				_, err := singleFlightService.IsEnabled(ctx, userID, flagName)
				if err != nil {
					atomic.AddInt64(&errorCount, 1)
				} else {
					atomic.AddInt64(&successCount, 1)
				}
			}
		}(i)
	}

	wg.Wait()
	duration := time.Since(start)

	success := atomic.LoadInt64(&successCount)
	errors := atomic.LoadInt64(&errorCount)
	total := success + errors

	fmt.Printf("Total requests: %d\n", total)
	fmt.Printf("Actual DB calls: %d\n", instrumentedFlagRepo.GetCount)
	fmt.Printf("Actual cache GETs: %d\n", instrumentedCacheRepo.GetCount)
	fmt.Printf("Actual cache SETs: %d\n", instrumentedCacheRepo.SetCount)
	fmt.Printf("Duration: %v\n", duration)
	fmt.Printf("Throughput: %.2f requests/sec\n", float64(total)/duration.Seconds())

	fmt.Printf("Success rate: %.2f%%\n", float64(success)/float64(total)*100)
}

type InstrumentedFlagRepo struct {
	repository.FeatureFlagRepository
	GetCount int64
}

func (r *InstrumentedFlagRepo) GetByName(ctx context.Context, name string) (*models.FeatureFlag, error) {
	atomic.AddInt64(&r.GetCount, 1)
	fmt.Printf("DB call #%d for flag: %s\n", r.GetCount, name)
	return r.FeatureFlagRepository.GetByName(ctx, name)
}

type InstrumentedCacheRepo struct {
	repository.CacheRepository
	GetCount int64
	SetCount int64
}

func (r *InstrumentedCacheRepo) Get(ctx context.Context, key string) (string, error) {
	atomic.AddInt64(&r.GetCount, 1)
	return r.CacheRepository.Get(ctx, key)
}

func (r *InstrumentedCacheRepo) Set(ctx context.Context, key string, value string, ttl time.Duration) error {
	atomic.AddInt64(&r.SetCount, 1)
	return r.CacheRepository.Set(ctx, key, value, ttl)
}
