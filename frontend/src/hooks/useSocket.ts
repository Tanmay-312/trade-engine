import { useEffect, useRef, useState, useCallback } from 'react';

export type Message = {
    type: string;
    symbol: string;
    price: number;
    action?: string;
    timestamp: number;
    payload?: any;
};

export const useSocket = () => {
  const [messages, setMessages] = useState<Message[]>([]);
  const [isConnected, setIsConnected] = useState(false);
  const socketRef = useRef<WebSocket | null>(null);
  const reconnectTimeoutRef = useRef<NodeJS.Timeout | null>(null);
  const isUnmountingRef = useRef(false);

  const connect = useCallback(() => {
    if (socketRef.current?.readyState === WebSocket.OPEN || isUnmountingRef.current) return;

    const url = process.env.NEXT_PUBLIC_WS_URL || 'ws://localhost:8080/ws';
    console.log(`Connecting to WebSocket: ${url}`);
    
    socketRef.current = new WebSocket(url);

    socketRef.current.onopen = () => {
      console.log('Connected to WebSocket');
      setIsConnected(true);
      if (reconnectTimeoutRef.current) {
        clearTimeout(reconnectTimeoutRef.current);
        reconnectTimeoutRef.current = null;
      }
    };

    socketRef.current.onmessage = (event) => {
      try {
        const data = JSON.parse(event.data);
        setMessages((prev) => {
            const newMessages = [...prev, data];
            if (newMessages.length > 100) {
                return newMessages.slice(newMessages.length - 100);
            }
            return newMessages;
        });
      } catch (err) {
        console.error('Error parsing WebSocket message:', err);
      }
    };

    socketRef.current.onclose = () => {
      console.log('Disconnected from WebSocket');
      setIsConnected(false);
      socketRef.current = null;

      if (!isUnmountingRef.current) {
        console.log('Attempting to reconnect in 3 seconds...');
        reconnectTimeoutRef.current = setTimeout(() => {
            connect();
        }, 3000);
      }
    };

    socketRef.current.onerror = (error) => {
        console.error("WebSocket Error:", error);
        // onError usually precedes onClose, so reconnection logic is handled in onClose
    }

  }, []);

  useEffect(() => {
    isUnmountingRef.current = false;
    connect();

    return () => {
      isUnmountingRef.current = true;
      if (reconnectTimeoutRef.current) clearTimeout(reconnectTimeoutRef.current);
      socketRef.current?.close();
    };
  }, [connect]);

  return { messages, isConnected };
};
