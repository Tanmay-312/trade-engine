package brain_client

import (
	"context"
	"fmt"
	"log"
	"time"

	pb "trade-backend/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type BrainClient struct {
	client pb.MLPredictorClient
	conn   *grpc.ClientConn
}

func NewBrainClient(url string) (*BrainClient, error) {
	conn, err := grpc.Dial(url, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("did not connect to brain: %v", err)
	}

	client := pb.NewMLPredictorClient(conn)
	return &BrainClient{
		client: client,
		conn:   conn,
	}, nil
}

func (b *BrainClient) Close() {
	if b.conn != nil {
		b.conn.Close()
	}
}

// TickData is a simplified struct for input, matching internal representations
type TickData struct {
	Symbol       string
	CurrentPrice float64
	RSI          float64
	MACD         float64
	VolumeChange float64
}

func (b *BrainClient) GetSignal(data TickData) (*pb.TradeSignal, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()

	req := &pb.MarketState{
		Symbol:       data.Symbol,
		CurrentPrice: data.CurrentPrice,
		Rsi:          data.RSI,
		Macd:         data.MACD,
		VolumeChange: data.VolumeChange,
	}

	resp, err := b.client.GetPrediction(ctx, req)
	if err != nil {
		log.Printf("Error getting prediction for %s: %v", data.Symbol, err)
		return nil, err
	}

	return resp, nil
}
