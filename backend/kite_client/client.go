package kite_client

import (
	"fmt"
	"log"
	"math"
	"sort"
	"time"

	"trade-backend/config"
	"trade-backend/database"
	"trade-backend/market"

	kiteconnect "github.com/zerodhatech/gokiteconnect"
	kiteticker "github.com/zerodhatech/gokiteconnect/ticker"
)

const (
	MaxOrderQty = 50
)

type KiteClient struct {
	APIKey      string
	APISecret   string
	AccessToken string
	Kite        *kiteconnect.Client
	Ticker      *kiteticker.Ticker
	Config      *config.Config
	Market      *market.Ingestor
}

var Instance *KiteClient

func NewKiteClient(cfg *config.Config, marketIngestor *market.Ingestor) *KiteClient {
	kc := kiteconnect.New(cfg.KiteAPIKey)

	client := &KiteClient{
		APIKey:    cfg.KiteAPIKey,
		APISecret: cfg.KiteAPISecret,
		Kite:      kc,
		Config:    cfg,
		Market:    marketIngestor,
	}
	Instance = client
	return client
}

// GenerateSession exchanges request token for access token
func (kc *KiteClient) GenerateSession(requestToken string) error {
	data, err := kc.Kite.GenerateSession(requestToken, kc.APISecret)
	if err != nil {
		return fmt.Errorf("failed to generate session: %v", err)
	}

	kc.AccessToken = data.AccessToken
	kc.Kite.SetAccessToken(kc.AccessToken)
	log.Printf("Kite Session Generated. Access Token: %s...", kc.AccessToken[:10])
	return nil
}

func (kc *KiteClient) StartTicker(instrumentTokens []uint32) error {
	if kc.AccessToken == "" {
		return fmt.Errorf("access token not set. generate session first")
	}

	// Initialize Ticker
	ticker := kiteticker.New(kc.APIKey, kc.AccessToken)
	kc.Ticker = ticker

	// Callbacks
	ticker.OnTick(kc.onTick)
	ticker.OnConnect(func() {
		log.Println("Kite Ticker Connected")
		if err := ticker.Subscribe(instrumentTokens); err != nil {
			log.Printf("Failed to subscribe: %v", err)
		}
		if err := ticker.SetMode(kiteticker.ModeFull, instrumentTokens); err != nil {
			log.Printf("Failed to set mode: %v", err)
		}
	})
	ticker.OnError(func(err error) {
		log.Printf("Kite Ticker Error: %v", err)
	})
	ticker.OnClose(func(code int, reason string) {
		log.Printf("Kite Ticker Closed: %d %s", code, reason)
	})
	ticker.OnReconnect(func(attempt int, delay time.Duration) {
		log.Printf("Kite Ticker Reconnecting (Attempt %d)...", attempt)
	})

	// Start (blocking? typically not if using Serve, but ticker.Serve() blocks)
	go ticker.Serve()
	return nil
}

func (kc *KiteClient) StopTicker() {
	if kc.Ticker != nil {
		kc.Ticker.Close()
	}
}

func (kc *KiteClient) onTick(tick kiteticker.Tick) {
	// Parse tick and push to market ingestor
	// tick.InstrumentToken, tick.LastPrice, tick.Volume, tick.OI

	// Determine Symbol from Instrument Token (Mapping needed in real app)
	// For now, using InstrumentToken as string or mapping if we had one.
	// Assume we just pass ID as string for now.
	symbol := fmt.Sprintf("%d", tick.InstrumentToken)

	// Create MarketTick
	marketTick := market.MarketTick{
		Symbol: symbol,
		LTP:    tick.LastPrice,
		Volume: int(tick.VolumeTraded),
		OI:     int(tick.OI),
	}

	// Push to DB
	database.InsertTick(marketTick.Symbol, marketTick.LTP, marketTick.Volume)

	// Push to Channel
	select {
	case kc.Market.TickChannel <- marketTick:
	default:
		// channel full
	}
}

// PlaceOrder executes a trade on Zerodha
func (kc *KiteClient) PlaceOrder(symbol string, transactionType string, quantity int) (string, error) {
	if kc.AccessToken == "" {
		return "", fmt.Errorf("access token not set")
	}

	// 1. Safety Check
	if quantity > MaxOrderQty {
		return "", fmt.Errorf("safety check failed: quantity %d exceeds limit %d", quantity, MaxOrderQty)
	}

	// 2. Map Transaction Type
	var kTxType string
	if transactionType == "BUY" {
		kTxType = kiteconnect.TransactionTypeBuy
	} else if transactionType == "SELL" {
		kTxType = kiteconnect.TransactionTypeSell
	} else {
		return "", fmt.Errorf("invalid transaction type: %s", transactionType)
	}

	// 3. Place Order
	params := kiteconnect.OrderParams{
		Exchange:        "NFO", // Assuming Options
		Tradingsymbol:   symbol,
		TransactionType: kTxType,
		Quantity:        quantity,
		Product:         kiteconnect.ProductMIS,      // Intraday
		OrderType:       kiteconnect.OrderTypeMarket, // Market Order
		Validity:        kiteconnect.ValidityIOC,     // Immediate or Cancel (Scalping)
	}

	// Note: variety should be regular for normal orders, AM for aftermarket, etc.
	// gokiteconnect uses the variety string in PlaceOrder function call usually
	// checking library signature: PlaceOrder(variety string, params OrderParams)

	orderResponse, err := kc.Kite.PlaceOrder(kiteconnect.VarietyRegular, params)
	if err != nil {
		log.Printf("Order Execution Failed: %v", err)
		return "", err
	}

	log.Printf("Order Placed Successfully! Order ID: %s", orderResponse.OrderID)
	return orderResponse.OrderID, nil
}

// FetchInstruments finds the current week's ATM Nifty Options
func (kc *KiteClient) FetchInstruments() ([]uint32, error) {
	if kc.AccessToken == "" {
		return nil, fmt.Errorf("access token not set")
	}

	log.Println("Fetching NFO instruments...")
	instruments, err := kc.Kite.GetInstruments()
	if err != nil {
		return nil, fmt.Errorf("failed to fetch instruments: %v", err)
	}

	// 1. Filter for NIFTY Futures/Options
	var niftyOptions []kiteconnect.Instrument
	for _, inst := range instruments {
		if inst.Exchange == "NFO" && inst.Name == "NIFTY" && inst.Segment == "NFO-OPT" {
			niftyOptions = append(niftyOptions, inst)
		}
	}

	if len(niftyOptions) == 0 {
		return nil, fmt.Errorf("no nifty options found")
	}

	// 2. Find Nearest Expiry
	// Sort by expiry date
	sort.Slice(niftyOptions, func(i, j int) bool {
		return niftyOptions[i].Expiry.Time.Before(niftyOptions[j].Expiry.Time)
	})

	// Get the nearest expiry that is today or in the future
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)

	var targetExpiry time.Time
	found := false
	for _, inst := range niftyOptions {
		if !inst.Expiry.Time.Before(today) {
			targetExpiry = inst.Expiry.Time
			found = true
			break
		}
	}

	if !found {
		return nil, fmt.Errorf("no future expiry found")
	}

	log.Printf("Target Expiry: %s", targetExpiry.Format("2006-01-02"))

	// 3. Get NIFTY 50 Spot Price
	quote, err := kc.Kite.GetLTP("NSE:NIFTY 50")
	if err != nil {
		return nil, fmt.Errorf("failed to get NIFTY 50 spot price: %v", err)
	}
	spotPrice := quote["NSE:NIFTY 50"].LastPrice
	log.Printf("NIFTY 50 Spot: %.2f", spotPrice)

	// 4. Find ATM Strike
	// Round to nearest 50
	atmStrike := math.Round(spotPrice/50) * 50
	log.Printf("ATM Strike: %.2f", atmStrike)

	// 5. Select Tokens (ATM CE & PE) for the target expiry
	var selectedTokens []uint32

	for _, inst := range niftyOptions {
		if inst.Expiry.Time.Equal(targetExpiry) && inst.StrikePrice == atmStrike {
			log.Printf("Found Instrument: %s (Token: %d) Type: %s", inst.Tradingsymbol, inst.InstrumentToken, inst.InstrumentType)
			selectedTokens = append(selectedTokens, uint32(inst.InstrumentToken))
		}
	}

	return selectedTokens, nil
}
