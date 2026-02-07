package main

import (
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/medcury/smart-card-reader-go/pkg/reader"
	"github.com/medcury/smart-card-reader-go/pkg/websocket"
)

const (
	defaultPort = ":8182"
)

func main() {
	log.Println("Starting Smart Card Reader...")

	// Create WebSocket hub
	hub := websocket.NewHub()
	go hub.Run()

	// Setup HTTP routes
	http.HandleFunc("/ws", hub.HandleWebSocket)
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	// Start smart card monitoring in background
	go monitorSmartCard(hub)

	// Handle graceful shutdown
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		<-sigChan
		log.Println("Shutting down...")
		os.Exit(0)
	}()

	// Start HTTP server
	log.Printf("WebSocket server started on %s", defaultPort)
	log.Printf("Connect via: ws://localhost%s/ws", defaultPort)

	if err := http.ListenAndServe(defaultPort, nil); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func monitorSmartCard(hub *websocket.Hub) {
	var cardReader *reader.Reader
	var cardPresent bool
	var lastReaderCount int

	log.Println("Monitoring loop started, searching for smart card readers...")

	for {
		// Initialize reader if not already done
		if cardReader == nil {
			var err error
			cardReader, err = reader.NewReader()
			if err != nil {
				log.Printf("!!! Failed to establish PC/SC context: %v", err)
				time.Sleep(5 * time.Second)
				continue
			}
		}

		// Check for available readers
		readers, err := cardReader.ListReaders()
		if err != nil {
			log.Printf("!!! Error listing readers: %v", err)
			time.Sleep(2 * time.Second)
			continue
		}

		if len(readers) != lastReaderCount {
			lastReaderCount = len(readers)
			if len(readers) > 0 {
				log.Printf(">>> Found %d reader(s): %v", len(readers), readers)
			} else {
				log.Println("--- No smart card readers found. Please plug in a reader.")
			}
		}

		if len(readers) == 0 {
			time.Sleep(2 * time.Second)
			continue
		}

		// Check if card is present
		isPresent := cardReader.IsCardPresent(readers[0])

		// Card inserted event
		if isPresent && !cardPresent {
			log.Println(">>> Card insertion detected (checking for stability...)")

			// Some readers on macOS need more time for CryptoTokenKit to release the card
			time.Sleep(1500 * time.Millisecond)

			// Try to connect (with retries)
			var err error
			for i := 0; i < 5; i++ {
				log.Printf("Connecting to reader (attempt %d/5): %s", i+1, readers[0])
				err = cardReader.Connect(readers[0])
				if err == nil {
					break
				}
				log.Printf("Connect attempt %d failed: %v", i+1, err)
				time.Sleep(1000 * time.Millisecond)

				// Re-verify if it's still there
				if !cardReader.IsCardPresent(readers[0]) {
					log.Println("Card was removed during connection attempts")
					break
				}
			}

			if err != nil {
				log.Printf("!!! Could not connect after retries. Last error: %v", err)
				log.Println("Tip: Try re-inserting the card or check if another app is using the reader.")
				hub.BroadcastError("Connection failed: " + err.Error())
				// We don't set cardPresent = true yet, but we'll wait longer before retrying insertion detection
				time.Sleep(2 * time.Second)
				continue
			}

			// Successfully connected
			cardPresent = true
			hub.BroadcastCardInserted()

			// Read card data
			log.Println("Reading card data...")
			cardData, err := cardReader.ReadCard()
			if err != nil {
				log.Printf("!!! Failed to read card info: %v", err)
				hub.BroadcastError("Read error: " + err.Error())
				cardReader.Disconnect()
				continue
			}

			// Broadcast card data (even if some fields are empty)
			log.Printf(">>> Card data read successfully")
			if cardData.CitizenID != "" {
				log.Printf("    CitizenID: %s", cardData.CitizenID)
			}
			if cardData.FullNameTH != "" {
				log.Printf("    Name: %s", cardData.FullNameTH)
			}

			// Always broadcast - let client handle partial data
			hub.BroadcastCardData(cardData)

			cardReader.Disconnect()
			log.Println("Read cycle complete. Card still in reader.")
		}

		// Card removed event
		if !isPresent && cardPresent {
			cardPresent = false

			log.Println("Card removed")
			hub.BroadcastCardRemoved()
		}

		time.Sleep(500 * time.Millisecond)
	}
}
