package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

var (
	upgrader = websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool {
			return true // W produkcji ogranicz do swojej domeny
		},
	}

	// Zarządzanie klientami
	clients     = make(map[*websocket.Conn]ClientInfo)
	clientsLock sync.RWMutex

	// Kanał do broadcastu wiadomości
	broadcast = make(chan BroadcastMessage)
)

type ClientInfo struct {
	Type string // "browser", "esp32", "obs"
	ID   string // opcjonalny identyfikator
}

type BroadcastMessage struct {
	Type       string      // typ wiadomości
	Data       interface{} // dane do wysłania
	TargetType string      // "all", "browser", "esp32", "obs"
}

// HandleWebSocket - główny handler WebSocket
func HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("WebSocket upgrade error:", err)
		return
	}
	defer conn.Close()

	// Rejestruj klienta
	clientInfo := ClientInfo{
		Type: "browser", // domyślnie browser, klient może to zmienić
		ID:   "",
	}
	registerClient(conn, clientInfo)
	defer unregisterClient(conn)

	log.Printf("New WebSocket connection from %s", r.RemoteAddr)

	// Wysłaj powitanie
	sendMessage(conn, WSResponse{
		Type:    "connected",
		Success: true,
		Data:    map[string]string{"message": "Connected to recorder-server"},
	})

	// DODAJ TO:
	// Wyślij aktualny status OBS
	sendMessage(conn, WSResponse{
		Type:    "obs:status",
		Success: true,
		Data:    map[string]bool{"connected": IsOBSConnected()},
	})

	// Czytaj wiadomości od klienta
	for {
		var msg WSMessage
		err := conn.ReadJSON(&msg)
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket error: %v", err)
			}
			break
		}

		log.Printf("Received message: %s from %s", msg.Type, r.RemoteAddr)

		// Obsługa wiadomości
		handleMessage(conn, msg, &clientInfo)
	}
}

// handleMessage - router wiadomości
func handleMessage(conn *websocket.Conn, msg WSMessage, clientInfo *ClientInfo) {
	var response WSResponse

	// Specjalne typy wiadomości
	switch msg.Type {
	case "client:register":
		response = handleClientRegister(conn, msg.Data, clientInfo) // Przekaż conn
	case "client:ping":
		response = WSResponse{Type: "client:pong", Success: true}
	default:
		// Wszystkie operacje CRUD
		response = HandleCRUDMessage(msg)
	}

	// Wyślij odpowiedź do klienta
	sendMessage(conn, response)
}

// handleClientRegister - rejestracja klienta z typem
func handleClientRegister(conn *websocket.Conn, data json.RawMessage, clientInfo *ClientInfo) WSResponse {
	var req struct {
		Type string `json:"type"` // "browser", "esp32", "obs", "overlay"
		ID   string `json:"id"`
	}

	if err := json.Unmarshal(data, &req); err != nil {
		return WSResponse{Type: "client:register", Success: false, Error: err.Error()}
	}

	// Aktualizuj clientInfo (to działa)
	clientInfo.Type = req.Type
	clientInfo.ID = req.ID

	// WAŻNE - zaktualizuj też w mapie clients!
	clientsLock.Lock()
	clients[conn] = *clientInfo
	clientsLock.Unlock()

	log.Printf("Client registered as %s (ID: %s)", req.Type, req.ID)

	return WSResponse{
		Type:    "client:register",
		Success: true,
		Data:    map[string]string{"type": req.Type, "id": req.ID},
	}
}

// registerClient - dodaj klienta do mapy
func registerClient(conn *websocket.Conn, info ClientInfo) {
	clientsLock.Lock()
	defer clientsLock.Unlock()
	clients[conn] = info
	log.Printf("Client registered. Total clients: %d", len(clients))
}

// unregisterClient - usuń klienta z mapy
func unregisterClient(conn *websocket.Conn) {
	clientsLock.Lock()
	defer clientsLock.Unlock()
	delete(clients, conn)
	log.Printf("Client unregistered. Total clients: %d", len(clients))
}

// sendMessage - wyślij wiadomość do konkretnego klienta
func sendMessage(conn *websocket.Conn, msg interface{}) {
	if err := conn.WriteJSON(msg); err != nil {
		log.Printf("Error sending message: %v", err)
	}
}

// BroadcastToClients - wysyła wiadomość do wszystkich klientów lub typu
func BroadcastToClients(msgType string, data interface{}, targetType string) {
	clientsLock.RLock()
	defer clientsLock.RUnlock()

	message := map[string]interface{}{
		"type": msgType,
		"data": data,
	}

	log.Printf("Broadcasting %s to targetType=%s, total clients=%d", msgType, targetType, len(clients))

	sentCount := 0
	for conn, info := range clients {
		log.Printf("  Client type=%s, checking against target=%s", info.Type, targetType)

		// Filtruj po typie klienta jeśli określono
		if targetType != "all" && info.Type != targetType {
			log.Printf("  ↳ Skipped (type mismatch)")
			continue
		}

		if err := conn.WriteJSON(message); err != nil {
			log.Printf("Broadcast error to %s: %v", info.Type, err)
		} else {
			sentCount++
			log.Printf("  ↳ Sent to %s", info.Type)
		}
	}

	log.Printf("Broadcast complete: sent to %d/%d clients", sentCount, len(clients))
}

// GetConnectedClients - zwraca listę podłączonych klientów
func GetConnectedClients() []ClientInfo {
	clientsLock.RLock()
	defer clientsLock.RUnlock()

	result := make([]ClientInfo, 0, len(clients))
	for _, info := range clients {
		result = append(result, info)
	}
	return result
}

// HandleBroadcast - goroutine obsługująca broadcast
func HandleBroadcast() {
	for {
		msg := <-broadcast
		BroadcastToClients(msg.Type, msg.Data, msg.TargetType)
	}
}

// SendBroadcast - wysłanie wiadomości do kanału broadcast
func SendBroadcast(msgType string, data interface{}, targetType string) {
	broadcast <- BroadcastMessage{
		Type:       msgType,
		Data:       data,
		TargetType: targetType,
	}
}
