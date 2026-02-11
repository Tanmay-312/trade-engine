"use client"

import { cn } from "@/lib/utils";
import { ScrollArea } from "@radix-ui/react-scroll-area";
import { ArrowDown, ArrowUp, PauseCircle, PlayCircle, Bot, Terminal } from "lucide-react";
import { useEffect, useRef } from "react";

interface TradeLogProps {
  logs: { action: string; symbol: string; price: number; timestamp: number }[];
}

export function TradeLog({ logs }: TradeLogProps) {
  const endRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    endRef.current?.scrollIntoView({ behavior: "smooth" });
  }, [logs]);

  return (
    <div className="bg-gray-900 rounded-xl border border-gray-800 shadow-lg h-[400px] flex flex-col font-mono text-sm">
      <div className="p-4 border-b border-gray-800 bg-gray-900/50 backdrop-blur top-0 sticky z-10 flex items-center justify-between">
        <h2 className="flex items-center gap-2 font-semibold text-gray-200">
          <Terminal className="w-4 h-4 text-purple-400" />
          Execution Log
        </h2>
        <span className="text-xs text-gray-500">{logs.length} entries</span>
      </div>
      
      <div className="flex-1 overflow-y-auto p-4 space-y-2 scrollbar-thin scrollbar-thumb-gray-800 scrollbar-track-transparent">
        {logs.length === 0 ? (
          <div className="text-center text-gray-600 italic py-10 opacity-50">
            Waiting for AI decisions...
          </div>
        ) : (
          logs.map((log, i) => (
            <div 
              key={i} 
              className={cn(
                "p-3 rounded border-l-4 transition-all animate-in fade-in slide-in-from-bottom-2",
                log.action === "BUY" 
                  ? "bg-emerald-950/20 border-emerald-500 text-emerald-200" 
                  : "bg-red-950/20 border-red-500 text-red-200"
              )}
            >
              <div className="flex justify-between items-start">
                <span className="font-bold flex items-center gap-1">
                  {log.action === "BUY" ? <ArrowUp className="w-3 h-3" /> : <ArrowDown className="w-3 h-3" />}
                  {log.action}
                </span>
                <span className="text-xs opacity-60">
                  {new Date(log.timestamp).toLocaleTimeString()}
                </span>
              </div>
              <div className="mt-1 opacity-90">
                🤖 AI Executed on <span className="font-semibold">{log.symbol}</span> @ {log.price.toFixed(2)}
              </div>
            </div>
          ))
        )}
        <div ref={endRef} />
      </div>
    </div>
  );
}
