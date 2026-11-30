package main

import (
	"Squirm/back_end/database"
	"Squirm/back_end/handlers"
	"Squirm/back_end/repository"
	"Squirm/back_end/router"
	"Squirm/back_end/services"
	"Squirm/back_end/websocket"
	"fmt"
	"strings"

	"context"
	"errors"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func validateDatabaseURL(connectionString string) error {
	if strings.TrimSpace(connectionString) == "" {
		return errors.New("DATABASE_URL is not configured")
	}

	parsedURL, err := url.Parse(connectionString)
	if err != nil {
		return fmt.Errorf("invalid DATABASE_URL: %w", err)
	}

	if parsedURL.Scheme != "postgres" &&
		parsedURL.Scheme != "postgresql" {
		return errors.New(
			"DATABASE_URL must use postgres:// or postgresql://",
		)
	}

	if parsedURL.Hostname() == "" {
		return errors.New("DATABASE_URL is missing a hostname")
	}

	if parsedURL.User == nil {
		return errors.New("DATABASE_URL is missing database credentials")
	}

	return nil
}

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println(
			"No .env file found; using environment variables",
		)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8000"
	}

	appEnv := os.Getenv("APP_ENV")

	connectionString := os.Getenv("DATABASE_URL")

	if err := validateDatabaseURL(connectionString); err != nil {
		log.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	db, err := database.InitDB(ctx, connectionString)
	if err != nil {
		log.Fatalf("failed to initialize database: %v", err)
	}
	defer db.Close()

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)
	db.SetConnMaxIdleTime(5 * time.Minute)

	chatroomRepository := repository.NewChatroomRepository(db)

	chatroomService := services.NewChatroomService(
		chatroomRepository,
	)

	chatroomHandler := handlers.NewChatroomHandler(
		chatroomService,
	)

	userRepository := repository.NewUserRepository(db)

	userService := services.NewUserService(
		userRepository,
	)

	userHandler := handlers.NewUserHandler(
		userService,
	)

	tokenVerifier, err := services.NewCognitoTokenVerifier(
		os.Getenv("COGNITO_REGION"),
		os.Getenv("COGNITO_USER_POOL_ID"),
		os.Getenv("COGNITO_CLIENT_ID"),
	)

	if err != nil {
		log.Fatalf(
			"failed to initialize Cognito verifier: %v",
			err,
		)
	}

	authenticationService := services.NewAuthenticationService(
		*tokenVerifier,
		userRepository,
	)

	authMiddleware := services.AuthenticationMiddleware(
		authenticationService,
	)

	cognitoUserHandler := handlers.NewCognitoUserHandler(
		authenticationService,
		userService,
	)

	chatroomRegistry := websocket.NewChatroomRegistry()

	webSocketManager := websocket.NewWebSocketManager(
		chatroomRegistry,
		chatroomService,
		userService,
	)

	ticketStorage := services.NewWebSocketTicketStorage()

	webSocketHandler := handlers.NewWebSocketHandler(
		webSocketManager,
		ticketStorage,
	)

	ticketHandler := handlers.NewWebSocketTicketHandler(
		ticketStorage,
		chatroomService,
	)

	if appEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	ginRouter := gin.Default()

	router.RegisterChatroomRoutes(
		ginRouter,
		chatroomHandler,
		webSocketHandler,
		ticketHandler,
		authMiddleware,
	)

	router.RegisterUserRoutes(
		ginRouter,
		userHandler,
		cognitoUserHandler,
		authMiddleware,
	)

	ginRouter.GET("/health", func(ginContext *gin.Context) {
		ginContext.JSON(http.StatusOK, gin.H{
			"status": "healthy",
		})
	})

	ginRouter.GET("/ready", func(ginContext *gin.Context) {
		ctx, cancel := context.WithTimeout(
			ginContext.Request.Context(),
			2*time.Second,
		)
		defer cancel()

		if err := db.PingContext(ctx); err != nil {
			ginContext.JSON(
				http.StatusServiceUnavailable,
				gin.H{"status": "database unavailable"},
			)
			return
		}

		ginContext.JSON(http.StatusOK, gin.H{
			"status": "ready",
		})
	})

	if appEnv == "development" {
		ginRouter.Static("/js", "./front_end/js")

		ginRouter.StaticFile(
			"/",
			"./front_end/index.html",
		)

		ginRouter.StaticFile(
			"/index.html",
			"./front_end/index.html",
		)

		ginRouter.StaticFile(
			"/chatroom.html",
			"./front_end/chatroom.html",
		)

		ginRouter.StaticFile(
			"/callback.html",
			"./front_end/callback.html",
		)
	}

	httpServer := &http.Server{
		Addr:              ":" + port,
		Handler:           ginRouter,
		ReadHeaderTimeout: 10 * time.Second,
	}

	// Listen for termination signals
	shutdownSignal := make(
		chan os.Signal,
		1,
	)

	signal.Notify(
		shutdownSignal,
		syscall.SIGINT,
		syscall.SIGTERM,
	)
	defer signal.Stop(shutdownSignal)

	serverErrors := make(chan error, 1)

	go func() {
		log.Printf(
			"Squirm backend listening on port %s",
			port,
		)

		err := httpServer.ListenAndServe()

		if err != nil &&
			!errors.Is(err, http.ErrServerClosed) {
			serverErrors <- err
		}
	}()

	// Wait for shutdown or server failure.
	select {
	case sig := <-shutdownSignal:
		log.Printf("received shutdown signal: %v", sig)

	case err := <-serverErrors:
		log.Printf("HTTP server failed: %v", err)
	}

	shutdownCtx, shutdownCancel := context.WithTimeout(
		context.Background(),
		15*time.Second,
	)
	defer shutdownCancel()

	// Close active WebSocket connections.
	if err := webSocketManager.Shutdown(shutdownCtx); err != nil {
		log.Printf("WebSocket shutdown error: %v", err)
	}

	// Stop accepting new HTTP connections and
	// wait for ordinary HTTP requests to finish.
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		log.Printf("HTTP shutdown error: %v", err)
	}

	log.Println("Squirm backend stopped")
}
