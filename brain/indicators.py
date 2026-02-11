
import pandas as pd
import pandas_ta as ta

def process_dataframe(df):
    """
    Calculates technical indicators on the given DataFrame.
    Expected columns: 'Open', 'High', 'Low', 'Close', 'Volume' (and optionally 'OI' for Options)
    """
    
    # Ensure column names are correct (Case sensitive for pandas_ta usually, but let's standardize)
    # yfinance returns Title Case (Open, High, Low, Close, Volume) which pandas_ta likes.
    
    if len(df) < 50:
        return df # Not enough data for indicators

    # 1. RSI (14 period)
    df['RSI'] = df.ta.rsi(length=14)
    
    # 2. MACD (12, 26, 9)
    # macd method returns a DF with MACD_12_26_9, MACDh_12_26_9, MACDs_12_26_9
    macd = df.ta.macd(fast=12, slow=26, signal=9)
    if macd is not None:
        df = pd.concat([df, macd], axis=1)
        # Rename for simplicity if needed, but pandas_ta names are descriptive.
        # usually: MACD_12_26_9 (Line), MACDh_12_26_9 (Hist), MACDs_12_26_9 (Signal)
        # Check standard names:
        # Columns often are: MACD_12_26_9, MACDh_12_26_9, MACDs_12_26_9
    
    # 3. Bollinger Bands (20, 2)
    bbands = df.ta.bbands(length=20, std=2.0)
    if bbands is not None:
        df = pd.concat([df, bbands], axis=1)
        # Columns: BBL_20_2.0, BBM_20_2.0, BBU_20_2.0
        
    # 4. VWAP (Volume Weighted Average Price)
    # Requires High, Low, Close, Volume
    if 'High' in df.columns and 'Low' in df.columns and 'Close' in df.columns and 'Volume' in df.columns:
        df['VWAP'] = df.ta.vwap()
        
    # 5. OI Change (if OI column exists)
    if 'OI' in df.columns:
        df['OI_Change'] = df['OI'].diff()
    else:
        df['OI_Change'] = 0 # Default if not available
        
    # Drop NaNs created by indicators (e.g. first 33 rows for MACD+Signal)
    df.dropna(inplace=True)
    
    return df
