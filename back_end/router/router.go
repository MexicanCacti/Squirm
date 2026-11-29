package router

import (
	"Squirm/back_end/handlers"

	"github.com/gin-gonic/gin"
)

func RegisterChatroomRoutes(router *gin.Engine, chatroomHandler *handlers.ChatroomHandler, webSocketHandler *handlers.WebSocketHandler, ticketHandler *handlers.WebSocketTicketHandler, authenticationMiddleware gin.HandlerFunc) {
	chatrooms := router.Group("/chatrooms")

	chatrooms.GET("", chatroomHandler.ListChatrooms)
	chatrooms.GET("/:id", chatroomHandler.GetChatroom)

	authenticated := chatrooms.Group("")
	authenticated.Use(authenticationMiddleware)

	authenticated.POST("", chatroomHandler.CreateChatroom)
	authenticated.DELETE("/:id", chatroomHandler.DeleteChatroom)
	authenticated.POST("/:id/members", chatroomHandler.JoinChatroom)
	authenticated.DELETE("/:id/members/me", chatroomHandler.LeaveChatroom)

	authenticated.POST("/:id/ws-ticket", ticketHandler.IssueTicket)
	chatrooms.GET("/:id/ws", webSocketHandler.HandleConnection)
}

func RegisterUserRoutes(router *gin.Engine, userHandler *handlers.UserHandler, cognitoUserHandler *handlers.CognitoUserHandler, authenticationMiddleware gin.HandlerFunc) {
	users := router.Group("/users")

	users.GET("/:id", userHandler.GetUserProfile)
	users.POST("/link", cognitoUserHandler.LinkUser)

	authenticated := users.Group("")
	authenticated.Use(authenticationMiddleware)

	authenticated.GET("/me", userHandler.GetCurrentUser)
	authenticated.PATCH("/me", userHandler.UpdateCurrentUser)
}
