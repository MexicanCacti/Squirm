package handlers

import (
	"Squirm/back_end/services"
	"database/sql"
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type WebSocketTicketHandler struct {
	ticketStorage   *services.WebSocketTicketStorage
	chatroomService *services.ChatroomService
}

func NewWebSocketTicketHandler(ticketStorage *services.WebSocketTicketStorage, chatroomService *services.ChatroomService) *WebSocketTicketHandler {
	return &WebSocketTicketHandler{ticketStorage: ticketStorage, chatroomService: chatroomService}
}

func (handler *WebSocketTicketHandler) IssueTicket(ginContext *gin.Context) {
	userID, ok := getAuthenticatedUserID(ginContext)
	if !ok {
		return
	}

	chatroomID, err := strconv.ParseInt(ginContext.Param("id"), 10, 64)

	if err != nil || chatroomID <= 0 {
		ginContext.JSON(http.StatusBadRequest, gin.H{"error": "invalid chatroomID"})
		return
	}

	_, err = handler.chatroomService.GetChatroom(ginContext.Request.Context(), chatroomID)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			ginContext.JSON(http.StatusNotFound, gin.H{
				"error": "chatroom not found",
			})
			return
		}

		ginContext.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to retrieve chatroom",
		})
		return
	}

	ticket, err := handler.ticketStorage.GenerateTicket(userID, chatroomID)
	if err != nil {
		ginContext.JSON(http.StatusInternalServerError, gin.H{"error": "failed to issue websocket ticket"})
		return
	}

	ginContext.Header("Cache-Control", "no-store")
	ginContext.JSON(http.StatusOK, gin.H{"ticket": ticket, "expires_in": 30})
}
