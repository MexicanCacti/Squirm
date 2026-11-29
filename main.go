package main

import (
	"Squirm/back_end/database"
	"Squirm/back_end/handlers"
	"Squirm/back_end/repository"
	"Squirm/back_end/router"
	"Squirm/back_end/services"
	"Squirm/back_end/websocket"
	"context"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("failed to load .env file: ", err)
	}
	ctx := context.Background()

	connectionString := os.Getenv("TEST_DATABASE_URL")
	if connectionString == "" {
		log.Fatal("connection string not configured")
	}

	db, err := database.InitDB(ctx, connectionString)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	chatroomRepository := repository.NewChatroomRepository(db)
	chatroomService := services.NewChatroomService(chatroomRepository)
	chatroomHandler := handlers.NewChatroomHandler(chatroomService)

	userRepository := repository.NewUserRepository(db)
	userService := services.NewUserService(userRepository)
	userHandler := handlers.NewUserHandler(userService)

	chatroomRegistry := websocket.NewChatroomRegistry()
	webSocketManager := websocket.NewWebSocketManager(chatroomRegistry, chatroomService, userService)
	ticketStorage := services.NewWebSocketTicketStorage()
	webSocketHandler := handlers.NewWebSocketHandler(webSocketManager, ticketStorage)
	ticketHandler := handlers.NewWebSocketTicketHandler(ticketStorage, chatroomService)

	ginRouter := gin.Default()

	tokenVerifer, err := services.NewCognitoTokenVerifier(os.Getenv("COGNITO_REGION"), os.Getenv("COGNITO_USER_POOL_ID"), os.Getenv("COGNITO_CLIENT_ID"))
	if err != nil {
		log.Fatal(err)
	}

	authenticationService := services.NewAuthenticationService(*tokenVerifer, userRepository)

	authMiddleware := services.AuthenticationMiddleware(authenticationService)
	cognitoUserHandler := handlers.NewCognitoUserHandler(authenticationService, userService)

	router.RegisterChatroomRoutes(ginRouter, chatroomHandler, webSocketHandler, ticketHandler, authMiddleware)
	router.RegisterUserRoutes(ginRouter, userHandler, cognitoUserHandler, authMiddleware)
	ginRouter.Static("/js", "./front_end/js")
	ginRouter.StaticFile("/", "./front_end/index.html")
	ginRouter.StaticFile("/index.html", "./front_end/index.html")
	ginRouter.StaticFile("/chatroom.html", "./front_end/chatroom.html")
	ginRouter.StaticFile("/callback.html", "./front_end/callback.html")
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	if err := ginRouter.Run(":" + port); err != nil {
		log.Fatal(err)
	}
}
