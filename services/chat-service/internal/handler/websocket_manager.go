package handler

import (
	"log"
	"math/rand"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

type WSMessage struct {
	Type string      `json:"type"`
	Data interface{} `json:"data"`
}

type Client struct {
	ID     string
	UserID string
	Conn   *websocket.Conn
	Send   chan *WSMessage
}

type WebSocketManager struct {
	clients    map[string]*Client
	chatRooms  map[string]map[string]*Client
	register   chan *Client
	unregister chan *Client
	broadcast  chan *WSMessage
	mutex      sync.RWMutex
}

func NewWebSocketManager() *WebSocketManager {
	return &WebSocketManager{
		clients:    make(map[string]*Client),
		chatRooms:  make(map[string]map[string]*Client),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		broadcast:  make(chan *WSMessage),
	}
}

func (m *WebSocketManager) Run() {
	for {
		select {
		case client := <-m.register:
			m.mutex.Lock()
			m.clients[client.ID] = client
			m.mutex.Unlock()
			log.Printf("Client %s connected", client.ID)

		case client := <-m.unregister:
			m.mutex.Lock()
			if _, ok := m.clients[client.ID]; ok {
				delete(m.clients, client.ID)
				close(client.Send)

				for chatID, room := range m.chatRooms {
					if _, exists := room[client.ID]; exists {
						delete(room, client.ID)
						if len(room) == 0 {
							delete(m.chatRooms, chatID)
						}
					}
				}
			}
			m.mutex.Unlock()
			log.Printf("Client %s disconnected", client.ID)

		case message := <-m.broadcast:
			m.mutex.RLock()
			for _, client := range m.clients {
				select {
				case client.Send <- message:
				default:
					close(client.Send)
					delete(m.clients, client.ID)
				}
			}
			m.mutex.RUnlock()
		}
	}
}

func (m *WebSocketManager) HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade error: %v", err)
		return
	}

	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		conn.Close()
		return
	}

	client := &Client{
		ID:     generateClientID(),
		UserID: userID,
		Conn:   conn,
		Send:   make(chan *WSMessage, 256),
	}

	m.register <- client

	go m.handleClient(client)
	go m.writeToClient(client)
}

func (m *WebSocketManager) handleClient(client *Client) {
	defer func() {
		m.unregister <- client
		client.Conn.Close()
	}()

	for {
		var msg WSMessage
		err := client.Conn.ReadJSON(&msg)
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket error: %v", err)
			}
			break
		}
		switch msg.Type {
		case "join_chat":
			if data, ok := msg.Data.(map[string]interface{}); ok {
				if chatID, exists := data["chat_id"].(string); exists {
					m.JoinChat(client.ID, chatID)
				}
			}
		case "leave_chat":
			if data, ok := msg.Data.(map[string]interface{}); ok {
				if chatID, exists := data["chat_id"].(string); exists {
					m.LeaveChat(client.ID, chatID)
				}
			}
		case "typing":
			if data, ok := msg.Data.(map[string]interface{}); ok {
				if chatID, exists := data["chat_id"].(string); exists {

					typingMsg := &WSMessage{
						Type: "typing",
						Data: map[string]interface{}{
							"chat_id": chatID,
							"user_id": client.UserID,
							"typing":  data["typing"],
						},
					}
					m.BroadcastToChat(chatID, typingMsg)
				}
			}
		}
	}
}

func (m *WebSocketManager) writeToClient(client *Client) {
	defer client.Conn.Close()

	for {
		select {
		case message, ok := <-client.Send:
			if !ok {
				client.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			if err := client.Conn.WriteJSON(message); err != nil {
				log.Printf("WebSocket write error: %v", err)
				return
			}
		}
	}
}

func (m *WebSocketManager) JoinChat(clientID, chatID string) {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	if m.chatRooms[chatID] == nil {
		m.chatRooms[chatID] = make(map[string]*Client)
		log.Printf("Created new chat room for chat %s", chatID)
	}

	if client, exists := m.clients[clientID]; exists {
		m.chatRooms[chatID][clientID] = client
		log.Printf("Client %s (UserID: %s) joined chat %s. Room now has %d clients",
			clientID, client.UserID, chatID, len(m.chatRooms[chatID]))
	} else {
		log.Printf("Client %s not found when trying to join chat %s", clientID, chatID)
	}
}

func (m *WebSocketManager) LeaveChat(clientID, chatID string) {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	if room, exists := m.chatRooms[chatID]; exists {
		delete(room, clientID)
		if len(room) == 0 {
			delete(m.chatRooms, chatID)
		}
		log.Printf("Client %s left chat %s", clientID, chatID)
	}
}

func (m *WebSocketManager) BroadcastToChat(chatID string, message *WSMessage) {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	log.Printf("Broadcasting message to chat %s. Message type: %s", chatID, message.Type)

	sentCount := 0
	totalClients := 0

	if room, exists := m.chatRooms[chatID]; exists {
		totalClients = len(room)
		log.Printf("Found %d clients in chat room %s", totalClients, chatID)

		for clientID, client := range room {
			select {
			case client.Send <- message:
				sentCount++
				log.Printf("Message sent to client %s (UserID: %s) in chat %s", clientID, client.UserID, chatID)
			default:
				log.Printf("Failed to send message to client %s, removing from room", clientID)
				close(client.Send)
				delete(m.clients, client.ID)
				delete(room, client.ID)
			}
		}
	} else {
		log.Printf("No room found for chat %s", chatID)
	}

	log.Printf("Broadcast completed: %d/%d clients received message for chat %s", sentCount, totalClients, chatID)
}

func (m *WebSocketManager) BroadcastToAllParticipants(chatID string, participantIDs []string, message *WSMessage) {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	log.Printf("Broadcasting message to all participants of chat %s. Participant count: %d", chatID, len(participantIDs))

	sentCount := 0
	totalParticipants := len(participantIDs)

	if room, exists := m.chatRooms[chatID]; exists {
		for clientID, client := range room {
			select {
			case client.Send <- message:
				sentCount++
				log.Printf("Message sent to client %s (UserID: %s) in chat room %s", clientID, client.UserID, chatID)
			default:
				log.Printf("Failed to send message to client %s in chat room, removing from room", clientID)
				close(client.Send)
				delete(m.clients, client.ID)
				delete(room, client.ID)
			}
		}
	}

	for _, participantID := range participantIDs {
		participantFound := false

		if room, exists := m.chatRooms[chatID]; exists {
			for _, client := range room {
				if client.UserID == participantID {
					participantFound = true
					break
				}
			}
		}

		if !participantFound {
			for _, client := range m.clients {
				if client.UserID == participantID {
					select {
					case client.Send <- message:
						sentCount++
						log.Printf("Message sent directly to connected participant %s (not in chat room)", participantID)

						m.JoinChatUnlocked(client.ID, chatID)
					default:
						log.Printf("Failed to send message directly to participant %s", participantID)
					}
					break
				}
			}
		}
	}

	log.Printf("Broadcast completed: %d messages sent for %d participants in chat %s", sentCount, totalParticipants, chatID)
}

func (m *WebSocketManager) JoinChatUnlocked(clientID, chatID string) {
	if m.chatRooms[chatID] == nil {
		m.chatRooms[chatID] = make(map[string]*Client)
		log.Printf("Created new chat room for chat %s", chatID)
	}

	if client, exists := m.clients[clientID]; exists {
		m.chatRooms[chatID][clientID] = client
		log.Printf("Client %s (UserID: %s) auto-joined chat %s. Room now has %d clients",
			clientID, client.UserID, chatID, len(m.chatRooms[chatID]))
	}
}

func generateClientID() string {
	return "client_" + generateRandomString(8)
}

func generateRandomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	rand.Seed(time.Now().UnixNano())
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[rand.Intn(len(charset))]
	}
	return string(b)
}
