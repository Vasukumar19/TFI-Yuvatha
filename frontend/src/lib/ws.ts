import { useCallback, useEffect, useRef, useState } from 'react';

export interface WsEnvelope<T = Record<string, unknown>> {
  type: string;
  eventId?: string;
  roomId?: string;
  payload?: T;
  ts?: string;
}

export type WsStatus = 'connecting' | 'open' | 'reconnecting' | 'replaced' | 'closed';

function makeEventId(): string {
  if (typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function') {
    return crypto.randomUUID();
  }
  return `evt_${Date.now()}_${Math.random().toString(16).slice(2, 10)}`;
}

function getWsUrl(): string {
  const proto = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
  return `${proto}//${window.location.host}/ws`;
}

export function useRealtime(onFrame: (env: WsEnvelope) => void) {
  const [status, setStatus] = useState<WsStatus>('connecting');
  const offsetRef = useRef<number>(0);
  const wsRef = useRef<WebSocket | null>(null);
  const onFrameRef = useRef(onFrame);
  const outboxRef = useRef<string[]>([]);
  const retryRef = useRef(0);

  onFrameRef.current = onFrame;

  const send = useCallback((type: string, roomId = '', payload: unknown = {}): string => {
    const eventId = makeEventId();
    const raw = JSON.stringify({ type, eventId, roomId, payload });
    const ws = wsRef.current;
    if (ws && ws.readyState === WebSocket.OPEN) {
      ws.send(raw);
    } else if (outboxRef.current.length < 20) {
      outboxRef.current.push(raw);
    }
    return eventId;
  }, []);

  const serverNowMs = useCallback(() => Date.now() + offsetRef.current, []);

  useEffect(() => {
    // Per-effect flag prevents stale React StrictMode sockets from overwriting state.
    let disposed = false;
    let replaced = false;
    let connectTimer: number | null = null;
    let reconnectTimer: number | null = null;
    let pingTimer: number | null = null;

    const clearTimers = () => {
      if (connectTimer !== null) {
        window.clearTimeout(connectTimer);
        connectTimer = null;
      }
      if (reconnectTimer !== null) {
        window.clearTimeout(reconnectTimer);
        reconnectTimer = null;
      }
      if (pingTimer !== null) {
        window.clearInterval(pingTimer);
        pingTimer = null;
      }
    };

    const connect = (isRetry: boolean) => {
      if (disposed || replaced) return;
      setStatus(isRetry ? 'reconnecting' : 'connecting');
      const ws = new WebSocket(getWsUrl());
      wsRef.current = ws;

      ws.onopen = () => {
        if (disposed || replaced || wsRef.current !== ws) {
          ws.close(1000, 'stale socket');
          return;
        }
        retryRef.current = 0;
        setStatus('open');
        ws.send(JSON.stringify({ type: 'ping', eventId: makeEventId(), payload: {} }));
        while (outboxRef.current.length > 0) {
          const item = outboxRef.current.shift();
          if (item) ws.send(item);
        }
        pingTimer = window.setInterval(() => {
          if (!disposed && ws.readyState === WebSocket.OPEN) {
            ws.send(JSON.stringify({ type: 'ping', eventId: makeEventId(), payload: {} }));
          }
        }, 10000);
      };

      ws.onmessage = (ev) => {
        if (disposed || replaced || wsRef.current !== ws) return;
        let env: WsEnvelope | null = null;
        try {
          env = JSON.parse(String(ev.data)) as WsEnvelope;
        } catch {
          return;
        }
        if (!env || !env.type) return;

        const payload = env.payload as Record<string, unknown> | undefined;
        if (payload && typeof payload.serverNow === 'string') {
          const parsed = Date.parse(payload.serverNow);
          if (!Number.isNaN(parsed)) {
            offsetRef.current = parsed - Date.now();
          }
        }
        if (env.type === 'error' && payload?.code === 'SESSION_REPLACED') {
          replaced = true;
          clearTimers();
          setStatus('replaced');
          onFrameRef.current(env);
          return;
        }
        onFrameRef.current(env);
      };

      ws.onclose = (ev) => {
        if (wsRef.current === ws) {
          wsRef.current = null;
        }
        if (pingTimer !== null) {
          window.clearInterval(pingTimer);
          pingTimer = null;
        }
        if (disposed || replaced) return;
        if (ev.code === 4001) {
          replaced = true;
          clearTimers();
          setStatus('replaced');
          return;
        }
        setStatus('reconnecting');
        const delay = Math.min(500 * 2 ** retryRef.current, 4000);
        retryRef.current += 1;
        reconnectTimer = window.setTimeout(() => connect(true), delay);
      };

      ws.onerror = () => {
        // onclose handles reconnection
      };
    };

    // Defer initial open by one macrotask so React StrictMode's throwaway mount
    // cancels before creating a phantom WebSocket that triggers SESSION_REPLACED.
    connectTimer = window.setTimeout(() => connect(false), 0);

    return () => {
      disposed = true;
      clearTimers();
      const ws = wsRef.current;
      wsRef.current = null;
      if (ws) {
        ws.onopen = null;
        ws.onmessage = null;
        ws.onclose = null;
        ws.onerror = null;
        if (ws.readyState === WebSocket.OPEN || ws.readyState === WebSocket.CONNECTING) {
          ws.close(1000, 'leaving page');
        }
      }
    };
  }, []);

  return { status, serverNowMs, send };
}