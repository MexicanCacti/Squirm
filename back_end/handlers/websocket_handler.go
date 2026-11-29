package handlers

import (
	"Squirm/back_end/services"
	"Squirm/back_end/websocket"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type WebSocketHandler struct {
	WebSocketManager *websocket.WebSocketManager
	ticketStorage    *services.WebSocketTicketStorage
}

func NewWebSocketHandler(webSocketManager *websocket.WebSocketManager, ticketStorage *services.WebSocketTicketStorage) *WebSocketHandler {
	return &WebSocketHandler{WebSocketManager: webSocketManager, ticketStorage: ticketStorage}
}

func (handler *WebSocketHandler) HandleConnection(ginContext *gin.Context) {
	chatroomID, err := strconv.ParseInt(ginContext.Param("id"), 10, 64)
	if err != nil || chatroomID <= 0 {
		ginContext.JSON(http.StatusBadRequest, gin.H{"error": "invalid chatroomID"})
		return
	}

	ticket := ginContext.Query("ticket")
	if ticket == "" {
		ginContext.JSON(http.StatusUnauthorized, gin.H{"error": "missing websocket ticket"})
		return
	}

	userID, err := handler.ticketStorage.ConsumeTicket(ticket, chatroomID)
	if err != nil {
		ginContext.JSON(http.StatusUnauthorized, gin.H{"error": "invalid/expired websocket ticket"})
		return
	}

	err = handler.WebSocketManager.HandleConnection(ginContext.Writer, ginContext.Request, chatroomID, userID)

	if err != nil {
		if ginContext.Writer.Written() {
			log.Printf("WebSocket connection error: %v", err)
			return
		}

		if errors.Is(err, sql.ErrNoRows) {
			ginContext.JSON(http.StatusNotFound, gin.H{"error": "chatroom not found"})
			return
		}

		ginContext.JSON(http.StatusInternalServerError, gin.H{"error": "can't establish WebSocket connection"})
		return
	}
}
