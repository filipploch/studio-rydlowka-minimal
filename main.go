package main

import (
	"fmt"
	"log"
	"net/http"

	// "path/filepath"
	"time"

	"recorder-server/database"
	"recorder-server/handlers"

	"github.com/gorilla/mux"
)

func main() {
	// Inicjalizacja bazy danych
	dbPath := "recorder.db"
	if err := database.InitDB(dbPath); err != nil {
		log.Fatal("Failed to initialize database:", err)
	}
	log.Println("Database initialized successfully")

	// Uruchom goroutine do obsługi broadcastu
	go handlers.HandleBroadcast()

	// Auto-connect do OBS
	go func() {
		time.Sleep(2 * time.Second) // Poczekaj na start serwera
		log.Println("Connecting to OBS...")
		if err := handlers.ConnectToOBS("ws://localhost:4445", ""); err != nil {
			log.Printf("Failed to connect to OBS: %v", err)
			log.Println("OBS will auto-reconnect when available")
		}
	}()

	// Router
	r := mux.NewRouter()

	// WebSocket endpoint
	r.HandleFunc("/ws", handlers.HandleWebSocket)

	// Serwowanie plików statycznych
	staticDir := "./web/static"
	// if _, err := os.Stat(staticDir); os.IsNotExist(err) {
	// 	os.Mkdir(staticDir, 0755)
	// }
	r.PathPrefix("/static/").Handler(http.StripPrefix("/static/", http.FileServer(http.Dir(staticDir))))

	// Główna strona
	r.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		indexPath := "./web/index.html"
		http.ServeFile(w, r, indexPath)
	})

	// Overlay - overlay.html
	r.HandleFunc("/overlay", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "./web/overlay.html")
	})

	// Health check
	r.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		clients := handlers.GetConnectedClients()
		w.Write([]byte(`{"status":"ok","clients":` + string(rune(len(clients))) + `}`))
	})

	// OBS status endpoint
	r.HandleFunc("/obs/status", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		connected := handlers.IsOBSConnected()
		status := "disconnected"
		if connected {
			status = "connected"
		}
		w.Write([]byte(`{"status":"` + status + `","connected":` + fmt.Sprintf("%v", connected) + `}`))
	})

	// Start serwera
	addr := ":8080"
	log.Printf("Server starting on %s", addr)
	log.Printf("WebSocket endpoint: ws://localhost%s/ws", addr)
	log.Fatal(http.ListenAndServe(addr, r))
}
