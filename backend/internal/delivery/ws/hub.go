package ws

import (
	"log"
	"net/http"
	"strconv"
	"sync"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

type Hub struct {
	mu      sync.RWMutex
	clients map[uint]*websocket.Conn
}

// NewHub membuat in-memory registry koneksi websocket per user.
func NewHub() *Hub {
	return &Hub{
		clients: map[uint]*websocket.Conn{},
	}
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

// Register mendaftarkan koneksi websocket user ke hub.
func (h *Hub) Register(c *gin.Context) {
	userIDStr := c.Query("user_id")
	userIDRaw, err := strconv.Atoi(userIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "invalid user_id"})
		return
	}
	userID := uint(userIDRaw)

	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}

	// Simpan koneksi aktif untuk user ini.
	h.mu.Lock()
	h.clients[userID] = conn
	h.mu.Unlock()

	// Read loop dipakai untuk menjaga koneksi tetap hidup sampai client disconnect.
	for {
		_, _, err := conn.ReadMessage()
		if err != nil {
			break
		}
	}

	h.mu.Lock()
	delete(h.clients, userID)
	h.mu.Unlock()
	_ = conn.Close()
}

// SendToUser mengirim payload JSON ke user target bila sedang online.
func (h *Hub) SendToUser(userID uint, payload any) {
	h.mu.RLock()
	conn := h.clients[userID]
	h.mu.RUnlock()
	if conn == nil {
		return
	}
	if err := conn.WriteJSON(payload); err != nil {
		log.Printf("ws write failed for user %d: %v", userID, err)
	}
}
