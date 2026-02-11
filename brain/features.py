import numpy as np
import pandas as pd

def calculate_rsi(prices_array, period=14):
    """
    Calculates the Relative Strength Index (RSI) for a given array of prices.
    
    Args:
        prices_array (list or np.array): List of prices.
        period (int): The lookback period (default 14).
        
    Returns:
        float: The latest RSI value. Returns 50.0 if insufficient data.
    """
    if len(prices_array) < period + 1:
        return 50.0
        
    series = pd.Series(prices_array)
    delta = series.diff()
    
    up = delta.clip(lower=0)
    down = -1 * delta.clip(upper=0)
    
    # Use exponential moving average (Wilder's Smoothing)
    ma_up = up.ewm(com=period - 1, adjust=True, min_periods=period).mean()
    ma_down = down.ewm(com=period - 1, adjust=True, min_periods=period).mean()
    
    rsi = ma_up / ma_down
    rsi = 100 - (100 / (1 + rsi))
    
    result = rsi.iloc[-1]
    if pd.isna(result):
        return 50.0
    return result

def calculate_bollinger(prices_array, period=20, std_dev=2):
    """
    Calculates Bollinger Bands for a given array of prices.
    
    Args:
        prices_array (list or np.array): List of prices.
        period (int): The moving average period (default 20).
        std_dev (int): The number of standard deviations (default 2).
        
    Returns:
        tuple: (upper_band, middle_band, lower_band). Returns (0.0, 0.0, 0.0) if insufficient data.
    """
    if len(prices_array) < period:
        # Not enough data
        current_price = prices_array[-1] if len(prices_array) > 0 else 0.0
        return current_price, current_price, current_price
        
    series = pd.Series(prices_array)
    middle = series.rolling(window=period).mean().iloc[-1]
    std = series.rolling(window=period).std().iloc[-1]
    
    if pd.isna(middle) or pd.isna(std):
        current_price = prices_array[-1]
        return current_price, current_price, current_price

    upper = middle + (std * std_dev)
    lower = middle - (std * std_dev)
    
    return upper, middle, lower
