"use client"

import { useEffect, useState } from 'react';
import { AreaChart, Area, XAxis, YAxis, CartesianGrid, Tooltip, ResponsiveContainer } from 'recharts';

interface LiveChartProps {
  data: { timestamp: string; price: number }[];
  color?: string;
}

export function LiveChart({ data, color = "#10b981" }: LiveChartProps) {
  // Use a local state for rendering to ensure hydration matches
  const [mounted, setMounted] = useState(false);

  useEffect(() => {
    setMounted(true);
  }, []);

  if (!mounted) return <div className="h-[300px] w-full bg-gray-900/50 animate-pulse rounded-lg flex items-center justify-center text-gray-500">Loading Chart...</div>;

  return (
    <div className="h-[300px] w-full">
      <ResponsiveContainer width="100%" height="100%">
        <AreaChart
          data={data}
          margin={{
            top: 10,
            right: 30,
            left: 0,
            bottom: 0,
          }}
        >
          <defs>
            <linearGradient id="colorPrice" x1="0" y1="0" x2="0" y2="1">
              <stop offset="5%" stopColor={color} stopOpacity={0.3}/>
              <stop offset="95%" stopColor={color} stopOpacity={0}/>
            </linearGradient>
          </defs>
          <CartesianGrid strokeDasharray="3 3" stroke="#374151" vertical={false} />
          <XAxis 
            dataKey="timestamp" 
            stroke="#9ca3af" 
            tick={{fontSize: 12}} 
            tickMargin={10} 
            minTickGap={30}
          />
          <YAxis 
            domain={['auto', 'auto']} 
            stroke="#9ca3af" 
            tick={{fontSize: 12}}
            width={60}
          />
          <Tooltip 
            contentStyle={{ backgroundColor: '#111827', borderColor: '#374151', color: '#f3f4f6' }}
            itemStyle={{ color: color }}
            labelStyle={{ color: '#9ca3af' }}
          />
          <Area 
            type="monotone" 
            dataKey="price" 
            stroke={color} 
            fillOpacity={1} 
            fill="url(#colorPrice)" 
            isAnimationActive={false} // Disable animation for smoother real-time updates
          />
        </AreaChart>
      </ResponsiveContainer>
    </div>
  );
}
