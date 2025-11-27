package handler

import (
	"andersonzero0/api-chat-secure/internal/service"
	ws "andersonzero0/api-chat-secure/internal/websocket"
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"
)

type MessageHandler struct {
	msgSvc    service.MessageService
	userSvc   service.UserService
	cryptoSvc service.CryptoService
	hub       *ws.Hub
}

func NewMessageHandler(
	msgSvc service.MessageService,
	userSvc service.UserService,
	cryptoSvc service.CryptoService,
	hub *ws.Hub,
) *MessageHandler {
	return &MessageHandler{
		msgSvc:    msgSvc,
		userSvc:   userSvc,
		cryptoSvc: cryptoSvc,
		hub:       hub,
	}
}

type sendMessageRequest struct {
	ReceiverID string `json:"receiver_id" binding:"required"`
	Content    string `json:"content" binding:"required"`
}

type sendMessageResponse struct {
	MessageID string `json:"message_id"`
	Status    string `json:"status"`
}

func (h *MessageHandler) SendMessage(c *gin.Context) {
	var req sendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	senderID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	receiver, err := h.userSvc.GetUser(c.Request.Context(), req.ReceiverID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "receiver not found"})
		return
	}

	encryptedContent, err := h.cryptoSvc.EncryptMessage(receiver.PublicKey, req.Content)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to encrypt message"})
		return
	}

	messageID, err := h.msgSvc.SendMessage(
		c.Request.Context(),
		senderID.(string),
		req.ReceiverID,
		encryptedContent,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to send message"})
		return
	}

	messagePayload := map[string]interface{}{
		"message_id":  messageID,
		"sender_id":   senderID.(string),
		"receiver_id": req.ReceiverID,
		"content":     encryptedContent,
		"type":        "new_message",
	}

	messageBytes, err := json.Marshal(messagePayload)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to marshal message"})
		return
	}

	status := "sent"
	if h.hub.SendToUser(req.ReceiverID, messageBytes) {
		status = "delivered"
	}

	c.JSON(http.StatusOK, sendMessageResponse{
		MessageID: messageID,
		Status:    status,
	})
}

func (h *MessageHandler) GetConversation(c *gin.Context) {
	otherUserID := c.Param("user_id")
	if otherUserID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user_id is required"})
		return
	}

	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	messages, err := h.msgSvc.GetConversation(c.Request.Context(), userID.(string), otherUserID, 50)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get messages"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"messages": messages})
}
