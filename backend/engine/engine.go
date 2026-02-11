package engine

import (
	"encoding/json"
	"log"
	"sync"
	"time"

	"trade-backend/brain_client"
	"trade-backend/config"
	"trade-backend/database"
	"trade-backend/kite_client"
	"trade-backend/market"

	"github.com/gofiber/contrib/websocket"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

type Engine struct {
	Config      *config.Config
	Market      *market.Ingestor
	BrainClient *brain_client.BrainClient
	KiteClient  *kite_client.KiteClient
	clients     map[*websocket.Conn]bool // Connected WebSocket clients
	clientsMux  sync.Mutex
	Broadcast   chan interface{} // Channel for broadcasting messages to frontend
	IsRunning   bool             // Execution State
	RunningMux  sync.Mutex
}

type TradeEvent struct {
	Type      string      `json:"type"` // "TICK", "TRADE", "SIGNAL"
	Symbol    string      `json:"symbol"`
	Price     float64     `json:"price"`
	Action    string      `json:"action,omitempty"`
	Timestamp int64       `json:"timestamp"`
	Payload   interface{} `json:"payload,omitempty"`
}

func NewEngine(cfg *config.Config, marketIngestor *market.Ingestor, kiteClient *kite_client.KiteClient) *Engine {
	brain, err := brain_client.NewBrainClient(cfg.BrainURL)
	if err != nil {
		log.Printf("Warning: Failed to connect to Brain service at %s: %v", cfg.BrainURL, err)
	} else {
		log.Println("Connected to AI Brain successfully.")
	}

	return &Engine{
		Config:      cfg,
		Market:      marketIngestor,
		BrainClient: brain,
		KiteClient:  kiteClient,
		clients:     make(map[*websocket.Conn]bool),
		Broadcast:   make(chan interface{}),
	}
}

func (e *Engine) Start() {
	// 1. Start Websocket Broadcaster
	go e.handleBroadcasts()

	// 2. Start Processing Ticks
	go e.processTicks()

	// 3. Start Fiber Server
	app := fiber.New()

	// Enable CORS
	app.Use(cors.New(cors.Config{
		AllowOrigins: "http://localhost:3000,http://127.0.0.1:3000",
		AllowHeaders: "Origin, Content-Type, Accept",
	}))

	// API Routes for Kite Connect
	api := app.Group("/api")

	api.Post("/kite/session", func(c *fiber.Ctx) error {
		type Request struct {
			RequestToken string `json:"request_token"`
		}
		var req Request
		if err := c.BodyParser(&req); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
		}

		if err := e.KiteClient.GenerateSession(req.RequestToken); err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}

		// Auto-fetch instruments and start ticker
		tokens, err := e.KiteClient.FetchInstruments()
		if err != nil {
			log.Printf("Failed to auto-fetch instruments: %v", err)
			return c.JSON(fiber.Map{
				"message":          "Session generated, but failed to fetch instruments",
				"access_token_set": true,
				"error":            err.Error(),
			})
		}

		if err := e.KiteClient.StartTicker(tokens); err != nil {
			log.Printf("Failed to auto-start ticker: %v", err)
			return c.JSON(fiber.Map{
				"message":          "Session generated, instruments fetched, but ticker failed",
				"access_token_set": true,
				"tokens":           tokens,
				"error":            err.Error(),
			})
		}

		return c.JSON(fiber.Map{
			"message":          "Session generated, instruments fetched, and ticker started successfully",
			"access_token_set": true,
			"tokens":           tokens,
		})
	})

	api.Post("/kite/ticker", func(c *fiber.Ctx) error {
		type Request struct {
			Tokens []uint32 `json:"tokens"`
		}
		var req Request
		if err := c.BodyParser(&req); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
		}

		if err := e.KiteClient.StartTicker(req.Tokens); err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}

		return c.JSON(fiber.Map{"message": "Ticker started for tokens", "tokens": req.Tokens})
	})

	api.Post("/toggle-bot", func(c *fiber.Ctx) error {
		type Request struct {
			Action string `json:"action"` // "START" or "STOP"
		}
		var req Request
		if err := c.BodyParser(&req); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
		}

		e.RunningMux.Lock()
		defer e.RunningMux.Unlock()

		if req.Action == "START" {
			e.IsRunning = true
			log.Println("BOT STARTED via API")
		} else if req.Action == "STOP" {
			e.IsRunning = false
			log.Println("BOT STOPPED via API")
		} else {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid action. Use START or STOP"})
		}

		return c.JSON(fiber.Map{"message": "Bot status updated", "is_running": e.IsRunning})
	})

	// WebSocket Upgrade Middleware
	app.Use("/ws", func(c *fiber.Ctx) error {
		if websocket.IsWebSocketUpgrade(c) {
			c.Locals("allowed", true)
			return c.Next()
		}
		return fiber.ErrUpgradeRequired
	})

	app.Get("/ws", websocket.New(func(c *websocket.Conn) {
		e.registerClient(c)
		defer e.unregisterClient(c)

		// Keep connection alive, though we mostly push data
		for {
			_, _, err := c.ReadMessage()
			if err != nil {
				break
			}
		}
	}))

	log.Println("Starting Execution Engine Server on :8080")
	if err := app.Listen(":8080"); err != nil {
		log.Fatalf("Error starting server: %v", err)
	}
}

func (e *Engine) processTicks() {
	log.Println("Engine: Waiting for market ticks...")
	for tick := range e.Market.TickChannel {
		// 1. Broadcast Tick to Frontend
		e.Broadcast <- TradeEvent{
			Type:      "TICK",
			Symbol:    tick.Symbol,
			Price:     tick.LTP,
			Timestamp: time.Now().UnixMilli(),
			Payload:   tick,
		}

		// 2. Get Signal from Brain
		if e.BrainClient != nil {
			go e.evaluateTick(tick)
		}
	}
}

func (e *Engine) evaluateTick(tick market.MarketTick) {
	// Prepare input for Brain
	input := brain_client.TickData{
		Symbol:       tick.Symbol,
		CurrentPrice: tick.LTP,
		// In a real app, calculate these indicators here or in Market package before sending
		RSI:          50.0, // Placeholder
		MACD:         0.0,  // Placeholder
		VolumeChange: 0.0,  // Placeholder
	}

	signal, err := e.BrainClient.GetSignal(input)
	if err != nil {
		log.Printf("Error getting signal: %v", err)
		return
	}

	// 3. Check Signal
	if signal.Action == "BUY" && signal.ConfidenceScore > 0.8 {
		e.executeTrade(tick, "BUY", signal.ConfidenceScore)
	} else if signal.Action == "SELL" && signal.ConfidenceScore > 0.8 {
		e.executeTrade(tick, "SELL", signal.ConfidenceScore)
	} else {
		// Log signal anyway for debugging
		// log.Printf("Signal for %s: %s (%.2f)", tick.Symbol, signal.Action, signal.ConfidenceScore)
	}
}

func (e *Engine) executeTrade(tick market.MarketTick, action string, confidence float64) {
	// 0. Check if Bot is Running
	e.RunningMux.Lock()
	if !e.IsRunning {
		e.RunningMux.Unlock()
		// log.Println("Bot is STOPPED. Skipping trade execution.") // Verbose
		return
	}
	e.RunningMux.Unlock()

	// 4. Simple Risk Check (e.g., check open positions count)
	// In a real system, query DB for open positions
	var openPositions int64
	// Naive logic: Don't buy if we already have many? Or just logging it.
	// For this task: "create a simple check: do we have open positions?"
	if err := database.PG.Model(&database.Trade{}).Count(&openPositions).Error; err != nil {
		log.Printf("Error checking open positions: %v", err)
		return
	}

	if openPositions > 5 {
		log.Printf("Risk Manager: Maximum open positions reached (%d). Skipping trade.", openPositions)
		return
	}

	// 5. Execute Trade (Log & Save)
	log.Printf(">>> PLACING ORDER: %s %s @ %.2f (Confidence: %.2f)", action, tick.Symbol, tick.LTP, confidence)

	trade := database.Trade{
		Symbol: tick.Symbol,
		Action: action,
		Price:  tick.LTP,
	}

	if result := database.PG.Create(&trade); result.Error != nil {
		log.Printf("Failed to save trade: %v", result.Error)
		// Maintain flow to execute order even if DB save fails (or return? usually execution is priority)
	}

	// 6. Execute Order on Kite (The Real Deal)
	if e.KiteClient != nil {
		orderID, err := e.KiteClient.PlaceOrder(tick.Symbol, action, 50) // Qty hardcoded to 50 for now
		if err != nil {
			log.Printf("CRITICAL: Kite implementation failed for %s %s: %v", action, tick.Symbol, err)
			// We might want to mark the trade as FAILED in DB
		} else {
			log.Printf("Kite Order Placed. ID: %s", orderID)
			// Optionally update trade with order_id in DB
		}
	}

	// 7. Broadcast Trade to Frontend
	e.Broadcast <- TradeEvent{
		Type:      "TRADE",
		Symbol:    tick.Symbol,
		Price:     tick.LTP,
		Action:    action,
		Timestamp: time.Now().UnixMilli(),
		Payload:   trade,
	}
}

// Websocket Handling
func (e *Engine) registerClient(c *websocket.Conn) {
	e.clientsMux.Lock()
	e.clients[c] = true
	e.clientsMux.Unlock()
	log.Println("New Frontend Client Connected")
}

func (e *Engine) unregisterClient(c *websocket.Conn) {
	e.clientsMux.Lock()
	delete(e.clients, c)
	e.clientsMux.Unlock()
	log.Println("Frontend Client Disconnected")
}

func (e *Engine) handleBroadcasts() {
	for msg := range e.Broadcast {
		// Serialize
		jsonMsg, err := json.Marshal(msg)
		if err != nil {
			continue
		}

		e.clientsMux.Lock()
		for client := range e.clients {
			if err := client.WriteMessage(websocket.TextMessage, jsonMsg); err != nil {
				log.Printf("Websocket write error: %v", err)
				client.Close()
				delete(e.clients, client)
			}
		}
		e.clientsMux.Unlock()
	}
}

// Shutdown cleans up resources
func (e *Engine) Shutdown() {
	log.Println("Shutting down Engine...")

	// Stop Ticker
	if e.KiteClient != nil {
		e.KiteClient.StopTicker()
		log.Println("Kite Ticker Stopped")
	}

	// Close Database Connections (if they were exposed/managed here, but they are global in database package)
	// We can add a Close method to database package if needed.
}
