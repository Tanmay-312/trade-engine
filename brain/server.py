
import os
import sys
import logging
import time
from concurrent import futures
import grpc
import pandas as pd
import numpy as np
import random
import xgboost as xgb
from dotenv import load_dotenv

# Add current directory to sys.path to allow imports from proto
sys.path.append(os.path.dirname(os.path.abspath(__file__)))

from proto import trading_pb2
from proto import trading_pb2_grpc
from collections import deque
import features

load_dotenv()

MODEL_PATH = os.getenv("MODEL_PATH", "models/xgboost.json")

class MLPredictor(trading_pb2_grpc.MLPredictorServicer):
    def __init__(self):
        self.model = self.load_model()
        self.price_history = deque(maxlen=100)

    def load_model(self):
        if os.path.exists(MODEL_PATH):
            logging.info(f"Loading model from {MODEL_PATH}")
            try:
                model = xgb.Booster()
                model.load_model(MODEL_PATH)
                return model
            except Exception as e:
                logging.error(f"Error loading model: {e}")
                return "DUMMY"
        else:
            logging.warning(f"Model file not found at {MODEL_PATH}. Using Dummy Model.")
            return "DUMMY"

    def GetPrediction(self, request, context):
        symbol = request.symbol
        price = request.current_price
        
        self.price_history.append(price)
        
        logging.info(f"Received prediction request for {symbol} at {price}. History length: {len(self.price_history)}")
        
        # Calculate features based on history
        prices_list = list(self.price_history)
        rsi = features.calculate_rsi(prices_list)
        upper, mid, lower = features.calculate_bollinger(prices_list)
        
        logging.info(f"Calculated Features - RSI: {rsi:.2f}, Bollinger: {upper:.2f}/{mid:.2f}/{lower:.2f}")

        # Dummy Logic
        actions = ["BUY", "SELL", "HOLD"]
        
        if self.model == "DUMMY":
            # Simple logic using features
            if rsi < 30 and price < lower:
                action = "BUY"
                confidence = 0.85
            elif rsi > 70 and price > upper:
                action = "SELL"
                confidence = 0.85
            else:
                action = "HOLD"
                confidence = 0.6
                
            # Randomize slightly for demo
            if random.random() < 0.1:
                action = random.choice(actions)
        else:
            try:
                # Prepare features for inference: [rsi, upper, mid, lower, volume_change]
                # Assuming volume_change is relative change, otherwise might need more history
                features_data = np.array([[rsi, upper, mid, lower, request.volume_change]])
                dmatrix = xgb.DMatrix(features_data)
                
                # Predict: returns array of probabilities -> convert to class/confidence
                # Assuming multiclass (0=HOLD, 1=BUY, 2=SELL) or regression
                # Just simplified logic for now assuming model output is [prob_buy, prob_sell, prob_hold]
                prediction = self.model.predict(dmatrix)
                
                # Simplify: assume prediction is a single float confidence for BUY (randomly chosen interpretation for demo)
                # In real scenario, map output to actions
                if isinstance(prediction, np.ndarray) and len(prediction.shape) > 1:
                    # Multi-class
                    action_idx = np.argmax(prediction[0])
                    confidence = float(prediction[0][action_idx])
                    action = actions[action_idx] if action_idx < len(actions) else "HOLD"
                else:
                    # Single value regression or binary classification
                    val = float(prediction[0]) if isinstance(prediction, np.ndarray) else float(prediction)
                    if val > 0.6:
                        action = "BUY"
                        confidence = val
                    elif val < 0.4:
                        action = "SELL"
                        confidence = 1.0 - val
                    else:
                        action = "HOLD"
                        confidence = 0.5

            except Exception as e:
                logging.error(f"Prediction error: {e}")
                action = "HOLD"
                confidence = 0.0

        return trading_pb2.TradeSignal(
            action=action,
            confidence_score=confidence,
            timestamp=int(time.time() * 1000)
        )

def serve():
    port = "50051"
    server = grpc.server(futures.ThreadPoolExecutor(max_workers=10))
    trading_pb2_grpc.add_MLPredictorServicer_to_server(MLPredictor(), server)
    server.add_insecure_port('[::]:' + port)
    logging.info(f"ML Brain Service started on port {port}")
    server.start()
    server.wait_for_termination()

if __name__ == '__main__':
    logging.basicConfig(level=logging.INFO)
    serve()
