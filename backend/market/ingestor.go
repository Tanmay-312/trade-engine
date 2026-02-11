package market

import (
	"log"
	"trade-backend/config"
)

type MarketTick struct {
	Symbol string
	LTP    float64
	Volume int
	OI     int
}

type Ingestor struct {
	Config      *config.Config
	TickChannel chan MarketTick
}

func NewIngestor(cfg *config.Config) *Ingestor {
	return &Ingestor{
		Config:      cfg,
		TickChannel: make(chan MarketTick, 10000), // Buffered channel
	}
}

func (i *Ingestor) Start() {
	log.Println("Market Ingestor Started. Waiting for Kite Ticker...")
}
