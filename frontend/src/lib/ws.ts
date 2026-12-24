import { useCallback, useEffect, useRef, useState } from 'react';

export interface WsEnvelope<T = Record<string, unknown>> {
  type: string;
  eventId?: string;
  roomId?: string;
  payload?: T;
  ts?: string;
}

export type WsStatus = 'connecting' | 'open' | 'reconnecting' | 'replaced' | 'closed';

interface ClockAnchor {
  serverMs: number;
  perfMs: number;
  bestRtt: number;
  hasPongSync: boolean;
  hasSeed: boolean;
}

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

function readAnchor(anchor: ClockAnchor): number {
  return anchor.serverMs + (performance.now() - anchor.perfMs);
}

export function useRealtime(onFrame: (env: WsEnvelope) => void) {
  const [status, setStatus] = useState<WsStatus>('connecting');
  const clockRef = useRef<ClockAnchor>({
    serverMs: Date.now(),
    perfMs: performance.now(),
    bestRtt: Number.POSITIVE_INFINITY,
    hasPongSync: false,
    hasSeed: false,
  });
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

  const serverNowMs = useCallback(() => readAnchor(clockRef.current), []);

  // Only seeds clock if no pong RTT sample exists yet (never overwrites a better sync).
  const syncServerNow = useCallback((iso?: string | null) => {
    if (!iso || clockRef.current.hasPongSync) return;
    const parsed = Date.parse(iso);
    if (Number.isNaN(parsed)) return;
    clockRef.current = {
      serverMs: parsed,
      perfMs: performance.now(),
      bestRtt: Number.POSITIVE_INFINITY,
      hasPongSync: false,
      hasSeed: true,
    };
  }, []);

  useEffect(() => {
    // Per-effect flag prevents stale React StrictMode sockets from overwriting state.
    let disposed = false;
    let replaced = false;
    let connectTimer: number | null = null;
    let reconnectTimer: number | null = null;
    let warmupPingTimer: number | null = null;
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
      if (warmupPingTimer !== null) {
        window.clearTimeout(warmupPingTimer);
        warmupPingTimer = null;
      }
      if (pingTimer !== null) {
        window.clearInterval(pingTimer);
        pingTimer = null;
      }
    };

    const sendPing = (ws: WebSocket) => {
      if (!disposed && ws.readyState === WebSocket.OPEN) {
        ws.send(
          JSON.stringify({
            type: 'ping',
            eventId: makeEventId(),
            payload: { clientSentAt: performance.now() },
          }),
        );
      }
    };

    const applyClockSample = (envType: string, payload?: Record<string, unknown>) => {
      if (!payload || typeof payload.serverNow !== 'string') return;
      const parsed = Date.parse(payload.serverNow);
      if (Number.isNaN(parsed)) return;
      const recvPerf = performance.now();
      const anchor = clockRef.current;

      if (envType === 'pong' && typeof payload.clientSentAt === 'number' && Number.isFinite(payload.clientSentAt)) {
        const rtt = recvPerf - payload.clientSentAt;
        if (rtt < 0 || rtt > 5000) return;
        const estimatedServerMs = parsed + rtt / 2;
        if (!anchor.hasPongSync) {
          clockRef.current = {
            serverMs: estimatedServerMs,
            perfMs: recvPerf,
            bestRtt: rtt,
            hasPongSync: true,
            hasSeed: true,
          };
          return;
        }
        const currentEstimate = anchor.serverMs + (recvPerf - anchor.perfMs);
        const delta = estimatedServerMs - currentEstimate;
        // Ignore small noisy high-RTT samples; blend gently so timers never jitter.
        if (Math.abs(delta) < 120 && rtt > anchor.bestRtt * 1.25) return;
        const isLargeDrift = Math.abs(delta) > 1500;
        const isBetterRtt = rtt <= anchor.bestRtt * 1.05;
        const weight = isLargeDrift ? 1 : isBetterRtt ? 0.5 : 0.15;
        clockRef.current = {
          serverMs: currentEstimate + delta * weight,
          perfMs: recvPerf,
          bestRtt: Math.min(anchor.bestRtt, rtt),
          hasPongSync: true,
          hasSeed: true,
        };
        return;
      }

      // Non-pong frames suffer one-way arrival jitter: only seed before first pong sync.
      if (!anchor.hasPongSync && !anchor.hasSeed) {
        clockRef.current = {
          serverMs: parsed,
          perfMs: recvPerf,
          bestRtt: Number.POSITIVE_INFINITY,
          hasPongSync: false,
          hasSeed: true,
        };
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
        sendPing(ws);
        // Follow-up low-RTT warmup ping so clock settles before Round 1 begins.
        warmupPingTimer = window.setTimeout(() => sendPing(ws), 1500);
        while (outboxRef.current.length > 0) {
          const item = outboxRef.current.shift();
          if (item) ws.send(item);
        }
        pingTimer = window.setInterval(() => sendPing(ws), 10000);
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
        applyClockSample(env.type, payload);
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
        if (warmupPingTimer !== null) {
          window.clearTimeout(warmupPingTimer);
          warmupPingTimer = null;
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

  return { status, serverNowMs, syncServerNow, send };
}
