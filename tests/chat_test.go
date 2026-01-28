package tests

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"chat/internal/handlers"
	"chat/internal/models"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	require.NoError(t, err)
	db.Exec("PRAGMA foreign_keys = ON")

	err = db.AutoMigrate(&models.Chat{}, &models.Message{})
	require.NoError(t, err)

	return db
}

func TestChatAPI(t *testing.T) {
	db := setupTestDB(t)
	h := &handlers.Handler{DB: db}

	t.Run("Create Chat - Success & Trimming", func(t *testing.T) {
		body := `{"title": "  Golang Job  "}`
		req := httptest.NewRequest("POST", "/chats/", strings.NewReader(body))
		w := httptest.NewRecorder()

		h.CreateChat(w, req)

		assert.Equal(t, http.StatusCreated, w.Code)

		var chat models.Chat
		err := json.Unmarshal(w.Body.Bytes(), &chat)
		assert.NoError(t, err)
		assert.Equal(t, "Golang Job", chat.Title)
	})

	t.Run("Create Chat - Failure (Too long)", func(t *testing.T) {
		longTitle := strings.Repeat("a", 201)
		body := fmt.Sprintf(`{"title": "%s"}`, longTitle)
		req := httptest.NewRequest("POST", "/chats/", strings.NewReader(body))
		w := httptest.NewRecorder()

		h.CreateChat(w, req)
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("Send Message - 404 for missing chat", func(t *testing.T) {
		req := httptest.NewRequest("POST", "/chats/999/messages/", strings.NewReader(`{"text": "Hi"}`))
		req.SetPathValue("id", "999")
		w := httptest.NewRecorder()

		h.SendMessage(w, req)
		assert.Equal(t, http.StatusNotFound, w.Code)
	})

	t.Run("Get Chat - Ordering and Limit", func(t *testing.T) {

		chat := models.Chat{Title: "Test Chat"}
		db.Create(&chat)

		for i := 1; i <= 5; i++ {
			db.Create(&models.Message{
				ChatID: chat.ID,
				Text:   fmt.Sprintf("Msg %d", i),
			})
		}

		req := httptest.NewRequest("GET", "/chats/1?limit=2", nil)
		req.SetPathValue("id", fmt.Sprint(chat.ID))
		w := httptest.NewRecorder()

		h.GetMessages(w, req)

		var result models.Chat
		json.Unmarshal(w.Body.Bytes(), &result)

		assert.Equal(t, 2, len(result.Messages))
		assert.Equal(t, "Msg 5", result.Messages[0].Text)
	})

	t.Run("Delete Chat - Cascade deletion", func(t *testing.T) {
		chat := models.Chat{Title: "To be deleted"}
		db.Create(&chat)
		db.Create(&models.Message{ChatID: chat.ID, Text: "Goodbye"})

		req := httptest.NewRequest("DELETE", "/chats/1", nil)
		req.SetPathValue("id", fmt.Sprint(chat.ID))
		w := httptest.NewRecorder()

		h.DeleteChat(w, req)

		assert.Equal(t, http.StatusNoContent, w.Code)

		var count int64
		db.Model(&models.Message{}).Where("chat_id = ?", chat.ID).Count(&count)
		assert.Equal(t, int64(0), count)
	})
}
