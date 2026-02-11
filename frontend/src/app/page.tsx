"use client"

import { useSocket } from '@/hooks/useSocket';
import { useEffect, useState } from 'react';
import { cn } from '@/lib/utils';
import { ArrowUp, ArrowDown, Activity, AlertCircle, PlayCircle, PauseCircle } from 'lucide-react';
import { LiveChart } from '@/components/LiveChart';
import { TradeLog } from '@/components/TradeLog';
// Button removed
// Using standard button for simplicity if shadcn not fully set up

export default function Dashboard() {
  const { messages, isConnected } = useSocket();
  const [ticks, setTicks] = useState<Record<string, number>>({});
  const [trades, setTrades] = useState<any[]>([]);

  const [chartData, setChartData] = useState<Record<string, { timestamp: string, price: number }[]>>({});
  const [selectedSymbol, setSelectedSymbol] = useState<string | null>(null);
  const [isBotRunning, setIsBotRunning] = useState(false);

  useEffect(() => {
    if (messages.length > 0) {
      const lastMsg = messages[messages.length - 1];
      if (lastMsg.type === 'TICK') {
        const symbol = lastMsg.symbol;
        if (!selectedSymbol) setSelectedSymbol(symbol); // Default to first symbol

        setTicks(prev => ({ ...prev, [symbol]: lastMsg.price }));
        
        // Update Chart Data
        setChartData(prev => {
           const currentData = prev[symbol] || [];
           const newDataPoint = { 
             timestamp: new Date(lastMsg.timestamp).toLocaleTimeString(), 
             price: lastMsg.price 
           };
           const newData = [...currentData, newDataPoint].slice(-50); // Keep last 50
           return { ...prev, [symbol]: newData };
        });

      } else if (lastMsg.type === 'TRADE') {
        setTrades(prev => [...prev, {
            action: lastMsg.action,
            symbol: lastMsg.symbol,
            price: lastMsg.price,
            timestamp: lastMsg.timestamp
        }]);
      }
    }
  }, [messages, selectedSymbol]);

  const toggleBot = async () => {
      const action = isBotRunning ? "STOP" : "START";
      try {
          // Point to backend port 8080 (assuming proxy is not configured, or if Next.js rewrites are setup)
          // For now hardcoded to backend URL if running locally, or relative path if proxied
          // Assuming development environment where backend is on 8080.
          // Better: Use env var or assume proxy in next.config.js
          // Let's use relative path for now, assuming next.config.js rewrites /api -> http://localhost:8080/api
          // If not, we might fail CORS. But let's assume standard setup or direct URL.
          
          const res = await fetch(`${process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080'}/api/toggle-bot`, { 
              method: 'POST',
              headers: { 'Content-Type': 'application/json' },
              body: JSON.stringify({ action })
          });
          
          if (res.ok) {
              const data = await res.json();
              setIsBotRunning(data.is_running);
          } else {
             console.error("Failed to toggle bot");
          }
      } catch (err) {
          console.error("Failed to toggle bot", err);
      }
  };

  return (
    <div className="min-h-screen bg-gray-950 text-gray-100 p-8 font-sans">
      <header className="mb-8 flex justify-between items-center border-b border-gray-800 pb-4">
        <h1 className="text-3xl font-bold bg-gradient-to-r from-blue-400 to-emerald-400 bg-clip-text text-transparent">
          Trade Engine Dashboard
        </h1>
        <div className="flex items-center gap-2">
          <span className={cn("w-3 h-3 rounded-full animate-pulse", isConnected ? "bg-emerald-500" : "bg-red-500")}></span>
          <span className="text-sm text-gray-400">{isConnected ? "Connected" : "Disconnected"}</span>
          <button 
            onClick={toggleBot}
            className={cn(
                "ml-4 flex items-center gap-2 px-4 py-2 rounded-lg font-bold transition-all",
                isBotRunning ? "bg-red-500/20 text-red-400 hover:bg-red-500/30" : "bg-emerald-500/20 text-emerald-400 hover:bg-emerald-500/30"
            )}
          >
            {isBotRunning ? <PauseCircle className="w-5 h-5"/> : <PlayCircle className="w-5 h-5"/>}
            {isBotRunning ? "STOP BOT" : "START BOT"}
          </button>
        </div>
      </header>

      <main className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        {/* Market Data Section */}
        <section className="col-span-1 lg:col-span-2 space-y-6">
          <div className="bg-gray-900 rounded-xl p-6 border border-gray-800 shadow-lg">
            <h2 className="text-xl font-semibold mb-4 flex items-center gap-2 text-blue-400">
              <Activity className="w-5 h-5" /> Live Market Ticks
            </h2>
            <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4 mb-6">
              {Object.entries(ticks).map(([symbol, price]) => (
                <div 
                    key={symbol} 
                    onClick={() => setSelectedSymbol(symbol)}
                    className={cn(
                        "p-4 rounded-lg flex justify-between items-center border transition-all cursor-pointer",
                        selectedSymbol === symbol ? "bg-blue-900/20 border-blue-500 shadow-[0_0_15px_rgba(59,130,246,0.5)]" : "bg-gray-800/50 border-gray-700 hover:border-gray-600"
                    )}
                >
                  <div className="flex flex-col">
                    <span className="font-mono text-sm text-gray-400">{symbol}</span>
                    <span className="text-xl font-bold text-white">{price.toFixed(2)}</span>
                  </div>
                  {/* Mini sparkline or arrow could go here */}
                </div>
              ))}
            </div>
            
            <div className="h-[350px] w-full bg-gray-950/50 rounded-lg p-4 border border-gray-800">
                {selectedSymbol && chartData[selectedSymbol] ? (
                    <LiveChart data={chartData[selectedSymbol]} color="#3b82f6" />
                ) : (
                    <div className="h-full flex items-center justify-center text-gray-600">Select a symbol to view chart</div>
                )}
            </div>
          </div>

          <TradeLog logs={trades} />

          <div className="bg-gray-900 rounded-xl p-6 border border-gray-800 shadow-lg">
             <h2 className="text-xl font-semibold mb-4 text-emerald-400">System Status</h2>
             <div className="grid grid-cols-2 gap-4 text-sm">
                <div className="bg-gray-800 p-3 rounded">Backend: <span className="text-emerald-400">Active</span></div>
                <div className="bg-gray-800 p-3 rounded">Brain: <span className="text-emerald-400">Active</span></div>
                <div className="bg-gray-800 p-3 rounded">Database: <span className="text-emerald-400">Connected</span></div>
                <div className="bg-gray-800 p-3 rounded">WebSocket: <span className={isConnected ? "text-emerald-400" : "text-red-400"}>{isConnected ? "Connected" : "Disconnected"}</span></div>
             </div>
          </div>
        </section>

        {/* Trade Alerts Section */}
        <aside className="col-span-1 bg-gray-900 rounded-xl p-6 border border-gray-800 shadow-lg h-[calc(100vh-12rem)] overflow-hidden flex flex-col">
          <h2 className="text-xl font-semibold mb-4 flex items-center gap-2 text-amber-400">
            <AlertCircle className="w-5 h-5" /> Trade Alerts
          </h2>
          <div className="flex-1 overflow-y-auto space-y-3 pr-2 scrollbar-thin scrollbar-thumb-gray-700 scrollbar-track-transparent">
            {trades.map((trade, idx) => (
              <div key={idx} className={cn(
                "p-4 rounded-lg border flex flex-col gap-1 transition-all animate-in slide-in-from-right",
                trade.action === "BUY" ? "bg-emerald-950/30 border-emerald-500/30 text-emerald-200" : "bg-red-950/30 border-red-500/30 text-red-200"
              )}>
                <div className="flex justify-between items-center">
                  <span className="font-bold text-lg">{trade.action}</span>
                  <span className="text-xs opacity-70">
                    {new Date(trade.timestamp).toLocaleTimeString()}
                  </span>
                </div>
                <div className="flex justify-between items-end">
                  <span className="text-sm font-mono">{trade.symbol}</span>
                  <span className="text-xl font-semibold">
                    {trade.price.toFixed(2)}
                  </span>
                </div>
              </div>
            ))}
            {trades.length === 0 && (
              <div className="text-gray-500 italic text-center py-10">No trades executed yet...</div>
            )}
          </div>
        </aside>
      </main>
    </div>
  );
}
