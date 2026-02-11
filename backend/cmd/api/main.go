package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"
	"trade-backend/config"
	"trade-backend/database"
	"trade-backend/engine"
	"trade-backend/kite_client"
	"trade-backend/market"
)

func main() {
	// 1. Load Config
	cfg := config.LoadConfig()

	// 2. Connect to Postgres (NeonDB)
	if err := database.ConnectPostgres(cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPass, cfg.DBName); err != nil {
		log.Fatalf("Could not connect to Postgres: %v", err)
	}

	// 3. Connect to QuestDB
	if err := database.ConnectQuestDB(cfg.QuestDBURL); err != nil {
		log.Fatalf("Could not connect to QuestDB: %v", err)
	}

	// 4. Initialize Market Ingestor (Channel for ticks)
	ingestor := market.NewIngestor(cfg)
	ingestor.Start()

	// 5. Initialize Kite Client (Real Market Data)
	kiteClient := kite_client.NewKiteClient(cfg, ingestor)

	// 6. Start Execution Engine (Brain + Websocket Server + API)
	execEngine := engine.NewEngine(cfg, ingestor, kiteClient)
	go execEngine.Start()

	log.Println("Backend initialized successfully. Engine started on :8080. Waiting for Kite Session...")

	// Block until signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down...")
	execEngine.Shutdown()
	log.Println("Server exited gracefully.")
}
