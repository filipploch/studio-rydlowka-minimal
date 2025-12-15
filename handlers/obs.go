package handlers

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"log"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

var (
	obsConn          *websocket.Conn
	obsConnLock      sync.RWMutex
	obsConnected     bool
	obsRequestID     uint64 = 1
	obsRequestIDLock sync.Mutex

	// Mapa oczekujących odpowiedzi (requestId -> channel)
	pendingRequests = make(map[string]chan OBSResponse)
	pendingLock     sync.RWMutex
)

type OBSRequest struct {
	Op int         `json:"op"` // OpCode: "6" dla Request
	D  interface{} `json:"d"`  // Data
}

type OBSRequestData struct {
	RequestType string                 `json:"requestType"`
	RequestID   string                 `json:"requestId"`
	RequestData map[string]interface{} `json:"requestData,omitempty"`
}

type OBSResponse struct {
	Op int             `json:"op"`
	D  json.RawMessage `json:"d"`
}

type OBSResponseData struct {
	RequestType   string                 `json:"requestType"`
	RequestID     string                 `json:"requestId"`
	RequestStatus OBSRequestStatus       `json:"requestStatus"`
	ResponseData  map[string]interface{} `json:"responseData,omitempty"`
}

type OBSRequestStatus struct {
	Result  bool   `json:"result"`
	Code    int    `json:"code"`
	Comment string `json:"comment,omitempty"`
}

type OBSEvent struct {
	EventType string                 `json:"eventType"`
	EventData map[string]interface{} `json:"eventData,omitempty"`
}

type OBSHello struct {
	ObsWebSocketVersion string `json:"obsWebSocketVersion"`
	RpcVersion          int    `json:"rpcVersion"`
	Authentication      *struct {
		Challenge string `json:"challenge"`
		Salt      string `json:"salt"`
	} `json:"authentication,omitempty"`
}

type OBSIdentify struct {
	RpcVersion         int    `json:"rpcVersion"`
	Authentication     string `json:"authentication,omitempty"`
	EventSubscriptions int    `json:"eventSubscriptions,omitempty"`
}

// ConnectToOBS - połącz się z OBS WebSocket
func ConnectToOBS(address string, password string) error {
	obsConnLock.Lock()

	if obsConn != nil {
		obsConn.Close()
		obsConn = nil
	}

	log.Printf("Attempting to connect to OBS at %s...", address)

	var err error
	obsConn, _, err = websocket.DefaultDialer.Dial(address, nil)
	if err != nil {
		obsConnLock.Unlock()
		log.Printf("Failed to connect to OBS: %v", err)
		return err
	}

	log.Println("Connected to OBS WebSocket")
	obsConnected = true

	obsConnLock.Unlock()

	// Wykonaj handshake
	if err := obsHandshake(password); err != nil {
		obsConnLock.Lock()
		if obsConn != nil {
			obsConn.Close()
			obsConn = nil
		}
		obsConnected = false
		obsConnLock.Unlock()
		log.Printf("Handshake failed: %v", err)
		return err
	}

	log.Println("OBS handshake completed successfully")

	// Uruchom listener DOPIERO PO handshake
	go obsMessageListener()

	// Broadcast do klientów
	SendBroadcast("obs:connected", map[string]bool{"connected": true}, "all")

	return nil
}

// obsHandshake - wykonaj handshake z OBS
func obsHandshake(password string) error {
	obsConnLock.RLock()
	conn := obsConn
	obsConnLock.RUnlock()

	// Czytaj Hello message (Op 0)
	var helloMsg OBSResponse
	if err := conn.ReadJSON(&helloMsg); err != nil {
		log.Printf("Failed to read Hello message: %v", err)
		return err
	}

	if helloMsg.Op != 0 {
		log.Printf("Expected Hello (Op 0), got Op %d", helloMsg.Op)
	}

	var hello OBSHello
	if err := json.Unmarshal(helloMsg.D, &hello); err != nil {
		log.Printf("Failed to unmarshal Hello: %v", err)
		return err
	}

	log.Printf("OBS WebSocket version: %s, RPC version: %d", hello.ObsWebSocketVersion, hello.RpcVersion)

	// Przygotuj Identify (Op 1)
	identify := OBSIdentify{
		RpcVersion:         hello.RpcVersion,
		EventSubscriptions: 33, // All events (bitwise: 1 + 32)
	}

	// Jeśli OBS wymaga autentykacji
	if hello.Authentication != nil && password != "" {
		auth := generateAuth(password, hello.Authentication.Salt, hello.Authentication.Challenge)
		identify.Authentication = auth
		log.Println("Using authentication")
	} else {
		log.Println("No authentication required")
	}

	identifyMsg := OBSRequest{
		Op: 1,
		D:  identify,
	}

	if err := conn.WriteJSON(identifyMsg); err != nil {
		log.Printf("Failed to send Identify: %v", err)
		return err
	}

	// Czytaj Identified (Op 2)
	var identifiedMsg OBSResponse
	if err := conn.ReadJSON(&identifiedMsg); err != nil {
		log.Printf("Failed to read Identified: %v", err)
		return err
	}

	if identifiedMsg.Op != 2 {
		log.Printf("Expected Identified (Op 2), got Op %d", identifiedMsg.Op)
		var identifiedData map[string]interface{}
		if err := json.Unmarshal(identifiedMsg.D, &identifiedData); err == nil {
			log.Printf("Identified data: %+v", identifiedData)
		}
	}

	log.Println("Handshake completed successfully")
	return nil
}

// generateAuth - generuj hash autentykacji dla OBS
func generateAuth(password, salt, challenge string) string {
	// secret = SHA256(password + salt)
	secret := sha256.Sum256([]byte(password + salt))
	secretBase64 := base64.StdEncoding.EncodeToString(secret[:])

	// auth = SHA256(secret + challenge)
	auth := sha256.Sum256([]byte(secretBase64 + challenge))
	authBase64 := base64.StdEncoding.EncodeToString(auth[:])

	return authBase64
}

// obsMessageListener - nasłuchuj wiadomości z OBS
func obsMessageListener() {
	defer func() {
		obsConnLock.Lock()
		obsConnected = false
		if obsConn != nil {
			obsConn.Close()
			obsConn = nil
		}
		obsConnLock.Unlock()

		log.Println("OBS connection closed")
		SendBroadcast("obs:disconnected", map[string]bool{"connected": false}, "all")

		// Auto-reconnect po 5 sekundach
		go func() {
			time.Sleep(5 * time.Second)
			log.Println("Attempting to reconnect to OBS...")
			if err := ConnectToOBS("ws://localhost:4445", ""); err != nil {
				log.Printf("Reconnect failed: %v", err)
			}
		}()
	}()

	for {
		obsConnLock.RLock()
		conn := obsConn
		connected := obsConnected
		obsConnLock.RUnlock()

		if conn == nil || !connected {
			break
		}

		var msg OBSResponse
		err := conn.ReadJSON(&msg)
		if err != nil {
			log.Printf("OBS read error: %v", err)
			break
		}

		handleOBSMessage(msg)
	}
}

// handleOBSMessage - obsługa wiadomości z OBS
func handleOBSMessage(msg OBSResponse) {
	switch msg.Op {
	case 5: // Event
		handleOBSEvent(msg.D)
	case 7: // RequestResponse
		handleOBSResponse(msg.D)
	case 9: // RequestBatchResponse
		log.Println("Received RequestBatchResponse (not implemented)")
	default:
		log.Printf("Unknown OBS OpCode: %d", msg.Op)
	}
}

// handleOBSEvent - obsługa eventów z OBS
func handleOBSEvent(data json.RawMessage) {
	var event OBSEvent
	if err := json.Unmarshal(data, &event); err != nil {
		log.Printf("Failed to parse OBS event: %v", err)
		return
	}

	log.Printf("OBS Event: %s", event.EventType)

	// Broadcast eventu do wszystkich klientów
	SendBroadcast("obs:event", map[string]interface{}{
		"eventType": event.EventType,
		"eventData": event.EventData,
	}, "all")
}

// handleOBSResponse - obsługa odpowiedzi na request
func handleOBSResponse(data json.RawMessage) {
	var response OBSResponseData
	if err := json.Unmarshal(data, &response); err != nil {
		log.Printf("Failed to parse OBS response: %v", err)
		return
	}

	log.Printf("OBS Response: %s (ID: %s, Result: %v)", response.RequestType, response.RequestID, response.RequestStatus.Result)

	// Znajdź oczekujący request
	pendingLock.RLock()
	ch, exists := pendingRequests[response.RequestID]
	pendingLock.RUnlock()

	if exists {
		// Wyślij odpowiedź do oczekującego handlera
		ch <- OBSResponse{Op: 7, D: data}

		// Usuń z mapy
		pendingLock.Lock()
		delete(pendingRequests, response.RequestID)
		pendingLock.Unlock()
	}
}

// SendOBSRequest - wyślij request do OBS i poczekaj na odpowiedź
func SendOBSRequest(requestType string, requestData map[string]interface{}) (*OBSResponseData, error) {
	obsConnLock.RLock()
	if !obsConnected || obsConn == nil {
		obsConnLock.RUnlock()
		return nil, &OBSError{Message: "Not connected to OBS"}
	}
	obsConnLock.RUnlock()

	// Wygeneruj unikalne ID
	obsRequestIDLock.Lock()
	requestID := string(rune(obsRequestID))
	obsRequestID++
	obsRequestIDLock.Unlock()

	// Utwórz kanał na odpowiedź
	responseChan := make(chan OBSResponse, 1)
	pendingLock.Lock()
	pendingRequests[requestID] = responseChan
	pendingLock.Unlock()

	// Wyślij request
	req := OBSRequest{
		Op: 6, // Request
		D: OBSRequestData{
			RequestType: requestType,
			RequestID:   requestID,
			RequestData: requestData,
		},
	}

	obsConnLock.RLock()
	err := obsConn.WriteJSON(req)
	obsConnLock.RUnlock()

	if err != nil {
		pendingLock.Lock()
		delete(pendingRequests, requestID)
		pendingLock.Unlock()
		return nil, err
	}

	// Czekaj na odpowiedź (timeout 10s)
	select {
	case response := <-responseChan:
		var responseData OBSResponseData
		if err := json.Unmarshal(response.D, &responseData); err != nil {
			return nil, err
		}
		return &responseData, nil
	case <-time.After(10 * time.Second):
		pendingLock.Lock()
		delete(pendingRequests, requestID)
		pendingLock.Unlock()
		return nil, &OBSError{Message: "Request timeout"}
	}
}

type OBSError struct {
	Message string
}

func (e *OBSError) Error() string {
	return e.Message
}

// IsOBSConnected - sprawdź czy połączony z OBS
func IsOBSConnected() bool {
	obsConnLock.RLock()
	defer obsConnLock.RUnlock()
	return obsConnected
}

// DisconnectOBS - rozłącz z OBS
func DisconnectOBS() {
	obsConnLock.Lock()
	defer obsConnLock.Unlock()

	if obsConn != nil {
		obsConn.Close()
		obsConn = nil
	}
	obsConnected = false
}
