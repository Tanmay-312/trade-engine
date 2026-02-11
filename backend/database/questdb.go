package database

import (
	"database/sql"
	"fmt"
	"log"
	"strings"
	"time"

	_ "github.com/lib/pq"
)

var QuestDB *sql.DB
var tickChan = make(chan Tick, 10000)

type Tick struct {
	Symbol string
	Price  float64
	Volume int
}

const (
	BatchSize     = 1000
	FlushInterval = 1 * time.Second
)

func ConnectQuestDB(dsn string) error {
	var err error
	QuestDB, err = sql.Open("postgres", dsn)
	if err != nil {
		return fmt.Errorf("failed to open questdb connection: %w", err)
	}

	if err := QuestDB.Ping(); err != nil {
		return fmt.Errorf("failed to ping questdb: %w", err)
	}

	// Create table if not exists
	// QuestDB SQL dialect for table creation
	query := `
	CREATE TABLE IF NOT EXISTS ticks (
		symbol SYMBOL,
		price DOUBLE,
		volume LONG,
		ts TIMESTAMP
	) timestamp(ts) PARTITION BY DAY WAL;`

	_, err = QuestDB.Exec(query)
	if err != nil {
		return fmt.Errorf("failed to create ticks table: %w", err)
	}

	log.Println("Connected to QuestDB and ensured table exists")

	// Start the batch processor
	go processTickBatch()

	return nil
}

func InsertTick(symbol string, price float64, volume int) {
	select {
	case tickChan <- Tick{Symbol: symbol, Price: price, Volume: volume}:
	default:
		log.Println("Tick channel full, dropping tick")
	}
}

func processTickBatch() {
	var batch []Tick
	ticker := time.NewTicker(FlushInterval)
	defer ticker.Stop()

	for {
		select {
		case tick := <-tickChan:
			batch = append(batch, tick)
			if len(batch) >= BatchSize {
				flushBatch(batch)
				batch = nil // Reset
			}
		case <-ticker.C:
			if len(batch) > 0 {
				flushBatch(batch)
				batch = nil // Reset
			}
		}
	}
}

func flushBatch(batch []Tick) {
	if len(batch) == 0 {
		return
	}

	// Construct multi-row INSERT statement manually for raw SQL performance
	// INSERT INTO ticks (symbol, price, volume, ts) VALUES ('BTCUSD', 50000.0, 100, now()), ...

	var valueStrings []string
	var valueArgs []interface{}

	// Pre-allocate slice
	valueStrings = make([]string, 0, len(batch))
	valueArgs = make([]interface{}, 0, len(batch)*4)

	i := 0
	for _, tick := range batch {
		valueStrings = append(valueStrings, fmt.Sprintf("($%d, $%d, $%d, system_now())", i*3+1, i*3+2, i*3+3)) // system_now() or standard now()
		// Wait, QuestDB might prefer literal timestamps or usage of `systimestamp()`
		// Using standard placeholders for params
		valueArgs = append(valueArgs, tick.Symbol, tick.Price, tick.Volume)
		i++
	}

	stmt := fmt.Sprintf("INSERT INTO ticks (symbol, price, volume, ts) VALUES %s;",
		strings.Join(valueStrings, ","))

	// Execute with args
	_, err := QuestDB.Exec(stmt, valueArgs...)
	if err != nil {
		log.Printf("Failed to insert batch of %d ticks: %v\n", len(batch), err)
	} else {
		// usage of log might be too verbose for high frequency, maybe log every N or on error
		// io.WriteString(os.Stdout, ".")
	}
}
