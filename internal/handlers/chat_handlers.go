package handlers

import (
	"chat/internal/models"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

func (h *Handler) CreateChat(w http.ResponseWriter, r *http.Request) {
	var input models.CreateChatInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	title := strings.TrimSpace(input.Title)
	if title == "" || len(title) > 200 {
		http.Error(w, "Title must be 1-200 chars", http.StatusBadRequest)
		return
	}

	chat := models.Chat{Title: title}
	if err := h.DB.Create(&chat).Error; err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	renderJSON(w, http.StatusCreated, chat)
}

func (h *Handler) DeleteChat(w http.ResponseWriter, r *http.Request) {
	chatID, _ := strconv.Atoi(r.PathValue("id"))

	result := h.DB.Delete(&models.Chat{}, chatID)
	if result.RowsAffected == 0 {
		http.Error(w, "Chat not found", http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func renderJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
