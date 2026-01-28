package handlers

import (
	"chat/internal/models"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

func (h *Handler) SendMessage(w http.ResponseWriter, r *http.Request) {
	chatID, _ := strconv.Atoi(r.PathValue("id"))

	var chat models.Chat
	if err := h.DB.First(&chat, chatID).Error; err != nil {
		http.Error(w, "Chat not found", http.StatusNotFound)
		return
	}

	var input models.CreateMessageInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	text := strings.TrimSpace(input.Text)
	if text == "" || len(text) > 5000 {
		http.Error(w, "Text must be 1-5000 chars", http.StatusBadRequest)
		return
	}

	msg := models.Message{ChatID: uint(chatID), Text: text}
	h.DB.Create(&msg)

	renderJSON(w, http.StatusCreated, msg)
}

func (h *Handler) GetMessages(w http.ResponseWriter, r *http.Request) {
	chatID, _ := strconv.Atoi(r.PathValue("id"))
	limitStr := r.URL.Query().Get("limit")
	limit, _ := strconv.Atoi(limitStr)
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	var chat models.Chat
	if err := h.DB.First(&chat, chatID).Error; err != nil {
		http.Error(w, "Chat not found", http.StatusNotFound)
		return
	}

	var messages []models.Message
	h.DB.Where("chat_id = ?", chatID).Order("created_at desc").Limit(limit).Find(&messages)
	chat.Messages = messages

	renderJSON(w, http.StatusOK, chat)
}
