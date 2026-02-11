
import os
import sys
import pandas as pd
import numpy as np
import psycopg2
from collections import deque
from datetime import datetime, timedelta

# Add parent directory to path to import features
sys.path.append(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
import features

# Configuration
QUESTDB_HOST = "localhost"
QUESTDB_PORT = 8812 # Postgres wire protocol
QUESTDB_USER = "admin"
QUESTDB_PASS = "quest"
QUESTDB_DB = "qdb"

def fetch_historical_data(symbol, start_date, end_date):
    """Fetch tick data from QuestDB."""
    try:
        conn = psycopg2.connect(
            host=QUESTDB_HOST,
            port=QUESTDB_PORT,
            user=QUESTDB_USER,
            password=QUESTDB_PASS,
            database=QUESTDB_DB
        )
        
        # Query ticks
        # Note: QuestDB uses 'timestamp' or 'ts' depending on your schema.
        # Backend created table with column 'ts' as designated timestamp.
        query = f"""
        SELECT ts, price FROM ticks 
        WHERE symbol = '{symbol}' 
        AND ts BETWEEN '{start_date}' AND '{end_date}'
        ORDER BY ts ASC;
        """
        
        df = pd.read_sql(query, conn)
        conn.close()
        return df
    except Exception as e:
        print(f"Error fetching data: {e}")
        return pd.DataFrame()

def simulate_strategy(symbol="NIFTY26FEB24000CE"):
    start_date = (datetime.now() - timedelta(days=30)).strftime('%Y-%m-%d')
    end_date = datetime.now().strftime('%Y-%m-%d')
    
    print(f"Fetching data for {symbol} from {start_date} to {end_date}...")
    df = fetch_historical_data(symbol, start_date, end_date)
    
    if df.empty:
        print("No data found for simulation.")
        return

    print(f"Loaded {len(df)} ticks. Simulating Strategy...")
    
    # State
    price_history = deque(maxlen=100)
    position = None # None or 'LONG'
    entry_price = 0.0
    trades = []
    equity = 100000.0 # Starting capital
    initial_equity = equity
    
    # Strategy Parameters
    TP_POINTS = 2.0
    SL_POINTS = 1.0
    
    for i, row in df.iterrows():
        price = row['price']
        ts = row['ts']
        
        price_history.append(price)
        
        # Need enough history for features
        if len(price_history) < 20:
            continue
            
        prices_list = list(price_history)
        
        # Calculate Features
        rsi = features.calculate_rsi(prices_list)
        upper, mid, lower = features.calculate_bollinger(prices_list)
        
        current_tick_signal = "HOLD"
        
        # --- Strategy Logic (Matches Brain logic roughly) ---
        if rsi < 30 and price < lower:
            current_tick_signal = "BUY"
        elif rsi > 70 and price > upper:
            current_tick_signal = "SELL" # Signal to sell if holding or potentially short (brain only does long/flat for now based on prompt)
        
        # --- Execution Logic ---
        
        # Entry Logic
        if position is None:
            if current_tick_signal == "BUY":
                # Simulate Entry at NEXT tick (here we just take current price as approximate fill, or i+1 if strict)
                # For simplicity, fill at current close
                position = 'LONG'
                entry_price = price
                # print(f"[{ts}] BUY  @ {price:.2f}")
                
        # Exit Logic (Take Profit / Stop Loss)
        elif position == 'LONG':
            # Check PnL
            diff = price - entry_price
            
            if diff >= TP_POINTS or diff <= -SL_POINTS or current_tick_signal == "SELL":
                # Exit
                pnl = diff * 50 # Nifty Lot Size 50 (Assuming 1 lot)
                equity += pnl
                trades.append({
                    'entry_time': ts, # Ideally track entry time separately
                    'exit_time': ts,
                    'entry_price': entry_price,
                    'exit_price': price,
                    'pnl': pnl,
                    'reason': 'TP' if diff >= TP_POINTS else ('SL' if diff <= -SL_POINTS else 'SIGNAL')
                })
                # print(f"[{ts}] SELL @ {price:.2f} | PnL: {pnl:.2f}")
                position = None

    # Generate Report
    trades_df = pd.DataFrame(trades)
    
    if trades_df.empty:
        print("No trades executed.")
        return

    total_pnl = trades_df['pnl'].sum()
    win_rate = len(trades_df[trades_df['pnl'] > 0]) / len(trades_df) * 100
    
    # Max Drawdown Calculation
    trades_df['cumulative_pnl'] = trades_df['pnl'].cumsum()
    trades_df['peak'] = trades_df['cumulative_pnl'].cummax()
    trades_df['drawdown'] = trades_df['cumulative_pnl'] - trades_df['peak']
    max_drawdown = trades_df['drawdown'].min()

    print("\n--- Backtest Report ---")
    print(f"Total Trades: {len(trades_df)}")
    print(f"Total P&L:    {total_pnl:.2f}")
    print(f"Win Rate:     {win_rate:.2f}%")
    print(f"Max Drawdown: {max_drawdown:.2f}")
    print(f"Final Equity: {equity:.2f}")
    
    report_file = "report.csv"
    trades_df.to_csv(report_file, index=False)
    print(f"\nDetailed trade log saved to {report_file}")

if __name__ == "__main__":
    simulate_strategy()
