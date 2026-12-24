import { useCallback, useEffect, useRef, useState } from 'react';
import { Link, useNavigate, useParams } from 'react-router-dom';
import { BattleSummaryView, type ChatBubble } from '../components/battle/BattleSummaryView';
import { ClimaxView } from '../components/battle/ClimaxView';
import { FaceOffView } from '../components/battle/FaceOffView';
import { IntervalView } from '../components/battle/IntervalView';
import { QuizView } from '../components/battle/QuizView';
import { MobileShell } from '../components/MobileShell';
import { DIALOGUES } from '../data/dialogues';
import { useLiveDialogues } from '../lib/liveDialogues';
import {
  api,
  ApiError,
  type BattleSnapshot,
  type FinishedPayload,
  type QuestionPublic,
  type RematchView,
  type RoundRevealPayload,
  type RoundStripItem,
  type ScorePair,
} from '../lib/api';
import { useRealtime, type WsEnvelope } from '../lib/ws';

export function BattlePage() {
  const { battleId = '' } = useParams();
  const navigate = useNavigate();
  const liveD = useLiveDialogues();

  const [snap, setSnap] = useState<BattleSnapshot | null>(null);
  const [loadError, setLoadError] = useState('');
  const [actionError, setActionError] = useState('');
  const [displayTimers, setDisplayTimers] = useState<{
    countdownSec: number | null;
    oppGraceSec: number | null;
    phaseSec: number;
    roundSec: number;
  }>({ countdownSec: null, oppGraceSec: null, phaseSec: 0, roundSec: 10 });
  const wsArrivedRef = useRef(false);
  const clampedMinsRef = useRef<Map<string, number>>(new Map());
  const [claimBusy, setClaimBusy] = useState(false);
  const [rematchBusy, setRematchBusy] = useState(false);
  const [incomingSticker, setIncomingSticker] = useState<{ senderHandle: string; stickerId: string } | null>(null);
  const [stickerNotice, setStickerNotice] = useState('');
  const [chatMessages, setChatMessages] = useState<ChatBubble[]>([]);
  const [chatMuted, setChatMuted] = useState(false);
  const [chatError, setChatError] = useState('');
  const [chatSentCount, setChatSentCount] = useState(0);
  const chatMutedRef = useRef(false);
  const pendingChatRef = useRef<Map<string, string>>(new Map());
  const chatTimersRef = useRef<Set<number>>(new Set());
  const stickerTimerRef = useRef<number | null>(null);
  const stickerNoticeTimerRef = useRef<number | null>(null);
  const chatErrorTimerRef = useRef<number | null>(null);
  const chatSeqRef = useRef(0);

  chatMutedRef.current = chatMuted;

  const clearChatTimers = useCallback(() => {
    chatTimersRef.current.forEach((id) => window.clearTimeout(id));
    chatTimersRef.current.clear();
    if (stickerTimerRef.current !== null) {
      window.clearTimeout(stickerTimerRef.current);
      stickerTimerRef.current = null;
    }
    if (stickerNoticeTimerRef.current !== null) {
      window.clearTimeout(stickerNoticeTimerRef.current);
      stickerNoticeTimerRef.current = null;
    }
    if (chatErrorTimerRef.current !== null) {
      window.clearTimeout(chatErrorTimerRef.current);
      chatErrorTimerRef.current = null;
    }
  }, []);

  const pushChatBubble = useCallback((bubble: ChatBubble) => {
    setChatMessages((prev) => [...prev.slice(-4), bubble]);
    const tid = window.setTimeout(() => {
      chatTimersRef.current.delete(tid);
      setChatMessages((prev) => prev.filter((m) => m.id !== bubble.id));
    }, 10000);
    chatTimersRef.current.add(tid);
  }, []);

  const showChatError = useCallback((msg: string) => {
    setChatError(msg);
    if (chatErrorTimerRef.current !== null) {
      window.clearTimeout(chatErrorTimerRef.current);
    }
    chatErrorTimerRef.current = window.setTimeout(() => {
      chatErrorTimerRef.current = null;
      setChatError('');
    }, 4000);
  }, []);

  useEffect(() => clearChatTimers, [clearChatTimers]);

  // Reset state if navigating to a rematch battle ID.
  useEffect(() => {
    clearChatTimers();
    pendingChatRef.current.clear();
    setSnap(null);
    setLoadError('');
    setActionError('');
    setIncomingSticker(null);
    setStickerNotice('');
    setChatMessages([]);
    setChatError('');
    setChatSentCount(0);
    wsArrivedRef.current = false;
    clampedMinsRef.current.clear();
  }, [battleId, clearChatTimers]);

  const onFrame = useCallback(
    (env: WsEnvelope) => {
      if (env.roomId && env.roomId !== battleId) return;
      const p = (env.payload ?? {}) as Record<string, unknown>;

      switch (env.type) {
        case 'battle.snapshot':
          wsArrivedRef.current = true;
          setSnap(env.payload as unknown as BattleSnapshot);
          setLoadError('');
          break;
        case 'battle.countdown':
          wsArrivedRef.current = true;
          setSnap((prev) =>
            prev
              ? {
                  ...prev,
                  state: 'countdown',
                  phaseEndsAt: String(p.startsAt ?? prev.phaseEndsAt ?? ''),
                }
              : prev,
          );
          break;
        case 'battle.round_start':
          wsArrivedRef.current = true;
          setActionError('');
          setSnap((prev) => {
            if (!prev) return prev;
            const q: QuestionPublic = {
              id: '',
              category: String(p.category ?? 'TRIVIA'),
              prompt: String(p.prompt ?? ''),
              options: (p.options as QuestionPublic['options']) ?? [],
              isTest: Boolean(p.isTest),
            };
            return {
              ...prev,
              state: 'round_active',
              round: Number(p.round ?? prev.round),
              multiplier: Number(p.multiplier ?? 1),
              question: q,
              roundStartedAt: String(p.roundStartedAt ?? ''),
              roundExpiresAt: String(p.roundExpiresAt ?? ''),
              phaseEndsAt: null,
              myChoice: '',
              myChoiceSubmitted: false,
              rivalAnswered: false,
              lastReveal: null,
            };
          });
          break;
        case 'battle.rival_answered':
          setSnap((prev) => (prev ? { ...prev, rivalAnswered: true } : prev));
          break;
        case 'battle.round_reveal': {
          wsArrivedRef.current = true;
          const rev = env.payload as unknown as RoundRevealPayload;
          setSnap((prev) => {
            if (!prev) return prev;
            const nextStrip = [...prev.roundStrip.filter((item) => item.round !== rev.round)];
            const status = !rev.choices.me ? 'timeout' : rev.roundAward.me.isCorrect ? 'correct' : 'wrong';
            nextStrip.push({ round: rev.round, points: rev.roundAward.me.total, status });
            nextStrip.sort((a, b) => a.round - b.round);
            return {
              ...prev,
              state: 'round_reveal',
              scores: rev.scores,
              lastReveal: rev,
              roundStrip: nextStrip,
            };
          });
          break;
        }
        case 'battle.interval':
          wsArrivedRef.current = true;
          setSnap((prev) =>
            prev
              ? {
                  ...prev,
                  state: 'interval',
                  phaseEndsAt: String(p.endsAt ?? ''),
                  scores: (p.scores as ScorePair) ?? prev.scores,
                  roundStrip: (p.roundStrip as RoundStripItem[]) ?? prev.roundStrip,
                }
              : prev,
          );
          break;
        case 'battle.climax_intro':
          wsArrivedRef.current = true;
          setSnap((prev) =>
            prev
              ? {
                  ...prev,
                  state: 'climax_intro',
                  phaseEndsAt: String(p.endsAt ?? ''),
                  scores: (p.scores as ScorePair) ?? prev.scores,
                }
              : prev,
          );
          break;
        case 'battle.opponent_disconnected':
          setSnap((prev) =>
            prev ? { ...prev, opponentDisconnectGraceEnd: String(p.graceExpiresAt ?? '') } : prev,
          );
          break;
        case 'battle.opponent_reconnected':
          setSnap((prev) => (prev ? { ...prev, opponentDisconnectGraceEnd: null } : prev));
          break;
        case 'battle.sticker': {
          if (chatMutedRef.current) break;
          const s = { senderHandle: String(p.senderHandle ?? 'Rival'), stickerId: String(p.stickerId ?? '') };
          setIncomingSticker(s);
          if (stickerTimerRef.current !== null) {
            window.clearTimeout(stickerTimerRef.current);
          }
          stickerTimerRef.current = window.setTimeout(() => {
            stickerTimerRef.current = null;
            setIncomingSticker((cur) => (cur === s ? null : cur));
          }, 3000);
          break;
        }
        case 'battle.chat': {
          if (chatMutedRef.current) break;
          const text = String(p.text ?? '').trim();
          if (!text) break;
          chatSeqRef.current += 1;
          pushChatBubble({
            id: env.eventId || `rx_${Date.now()}_${chatSeqRef.current}`,
            fromMe: false,
            senderHandle: String(p.senderHandle ?? 'Rival'),
            text,
          });
          break;
        }
        case 'ack': {
          if (env.eventId && pendingChatRef.current.has(env.eventId)) {
            const text = pendingChatRef.current.get(env.eventId) ?? '';
            pendingChatRef.current.delete(env.eventId);
            setChatError('');
            if (text) {
              setChatSentCount((n) => n + 1);
              pushChatBubble({
                id: env.eventId,
                fromMe: true,
                senderHandle: 'YOU',
                text,
              });
            }
          }
          break;
        }
        case 'battle.finished': {
          wsArrivedRef.current = true;
          const fin = env.payload as unknown as FinishedPayload;
          setClaimBusy(false);
          setSnap((prev) =>
            prev
              ? {
                  ...prev,
                  state: fin.reason === 'forfeit' ? 'forfeited' : 'completed',
                  scores: fin.scores,
                  roundStrip: fin.roundStrip ?? prev.roundStrip,
                  result: fin,
                  opponentDisconnectGraceEnd: null,
                  rematch: prev.isBot
                    ? null
                    : prev.rematch ?? { meAccepted: false, rivalAccepted: false, declined: false },
                }
              : prev,
          );
          break;
        }
        case 'battle.rematch_state': {
          const rm = env.payload as unknown as RematchView;
          setRematchBusy(false);
          setSnap((prev) => (prev ? { ...prev, rematch: rm } : prev));
          if (rm.newBattleId) {
            navigate(`/battle/${rm.newBattleId}`);
          }
          break;
        }
        case 'error':
          setClaimBusy(false);
          setRematchBusy(false);
          if (env.eventId && pendingChatRef.current.has(env.eventId)) {
            pendingChatRef.current.delete(env.eventId);
            showChatError(String(p.message ?? 'Message could not be sent.'));
            break;
          }
          setActionError(String(p.message ?? 'Action failed.'));
          window.setTimeout(() => setActionError(''), 3500);
          break;
      }
    },
    [battleId, navigate, pushChatBubble, showChatError],
  );

  const { status, serverNowMs, syncServerNow, send } = useRealtime(onFrame);

  // Initial snapshot fetch for instant display / auth errors (never rolls back live WS state).
  useEffect(() => {
    if (!battleId) return;
    let active = true;
    api
      .getBattleSnapshot(battleId)
      .then((data) => {
        if (active && !wsArrivedRef.current) {
          syncServerNow(data.serverNow);
          setSnap(data);
          setLoadError('');
        }
      })
      .catch((err) => {
        if (active) {
          setLoadError(err instanceof ApiError ? err.message : 'Could not load battle.');
        }
      });
    return () => {
      active = false;
    };
  }, [battleId, syncServerNow]);

  useEffect(() => {
    if (!battleId || status !== 'open') return;
    send('battle.join', battleId, {});
  }, [battleId, status, send]);

  const handleAnswer = (option: 'A' | 'B' | 'C' | 'D') => {
    if (!snap || snap.myChoiceSubmitted || snap.state !== 'round_active') return;
    setActionError('');
    setSnap((prev) => (prev ? { ...prev, myChoice: option, myChoiceSubmitted: true } : prev));
    send('battle.answer', battleId, { round: snap.round, option });
  };

  const handleClaimWin = () => {
    if (!snap) return;
    setClaimBusy(true);
    setActionError('');
    send('battle.claim_win', battleId, {});
  };

  const handleSendSticker = (stickerId: string) => {
    send('battle.sticker', battleId, { stickerId });
    setStickerNotice('SENT!');
    if (stickerNoticeTimerRef.current !== null) {
      window.clearTimeout(stickerNoticeTimerRef.current);
    }
    stickerNoticeTimerRef.current = window.setTimeout(() => {
      stickerNoticeTimerRef.current = null;
      setStickerNotice('');
    }, 1200);
  };

  const handleSendChat = (rawText: string) => {
    const text = rawText.trim();
    if (!text) return;
    if (status !== 'open') {
      showChatError('Reconnecting... wait a moment.');
      return;
    }
    if (text.length > 80) {
      showChatError('Message must be 1-80 characters.');
      return;
    }
    setChatError('');
    const eventId = send('battle.chat', battleId, { text });
    pendingChatRef.current.set(eventId, text);
  };

  const handleRematch = (action: 'request' | 'accept' | 'decline') => {
    setRematchBusy(true);
    setActionError('');
    send('battle.rematch', battleId, { action });
  };

  const parseMs = (iso?: string | null) => (iso ? Date.parse(iso) : NaN);
  const roundStartMs = parseMs(snap?.roundStartedAt);
  const roundEndMs = parseMs(snap?.roundExpiresAt);
  const roundDurationMs =
    !Number.isNaN(roundStartMs) && !Number.isNaN(roundEndMs) && roundEndMs > roundStartMs
      ? roundEndMs - roundStartMs
      : 10000;
  const phaseEndMs = parseMs(snap?.phaseEndsAt);
  const graceEndMs = parseMs(snap?.opponentDisconnectGraceEnd);
  const snapState = snap?.state ?? '';
  const snapRound = snap?.round ?? 0;

  // Quantize state updates to integer-second changes with monotonic clamping per phase
  // so jitter/clock corrections can never make countdown numbers jump upward.
  useEffect(() => {
    const clampMono = (key: string, val: number): number => {
      const prev = clampedMinsRef.current.get(key);
      const next = prev === undefined ? val : Math.min(prev, val);
      clampedMinsRef.current.set(key, next);
      return next;
    };

    const compute = () => {
      const now = serverNowMs();
      const countdownSec =
        snapState === 'countdown' && !Number.isNaN(phaseEndMs)
          ? clampMono(
              `countdown:${phaseEndMs}`,
              Math.min(3, Math.max(0, Math.ceil((phaseEndMs - now) / 1000))),
            )
          : null;
      const oppGraceSec = !Number.isNaN(graceEndMs)
        ? clampMono(
            `grace:${graceEndMs}`,
            Math.min(15, Math.max(0, Math.ceil((graceEndMs - now) / 1000))),
          )
        : null;
      const phaseSec = !Number.isNaN(phaseEndMs)
        ? clampMono(`phase:${snapState}:${phaseEndMs}`, Math.max(0, Math.ceil((phaseEndMs - now) / 1000)))
        : 0;
      const maxRoundSec = Math.max(1, Math.ceil(roundDurationMs / 1000));
      const roundSec =
        snapState === 'round_active' && !Number.isNaN(roundEndMs)
          ? clampMono(
              `round:${snapRound}:${roundEndMs}`,
              Math.min(maxRoundSec, Math.max(0, Math.ceil((roundEndMs - now) / 1000))),
            )
          : snapState === 'round_reveal'
            ? 0
            : maxRoundSec;

      setDisplayTimers((cur) =>
        cur.countdownSec === countdownSec &&
        cur.oppGraceSec === oppGraceSec &&
        cur.phaseSec === phaseSec &&
        cur.roundSec === roundSec
          ? cur
          : { countdownSec, oppGraceSec, phaseSec, roundSec },
      );
    };

    compute();
    const needsTick =
      snapState === 'countdown' ||
      snapState === 'round_active' ||
      snapState === 'interval' ||
      snapState === 'climax_intro' ||
      !Number.isNaN(graceEndMs);
    if (!needsTick) return;
    let rafId: number | null = null;
    let hiddenTimer: number | null = null;
    const stopLoop = () => {
      if (rafId !== null) {
        window.cancelAnimationFrame(rafId);
        rafId = null;
      }
      if (hiddenTimer !== null) {
        window.clearInterval(hiddenTimer);
        hiddenTimer = null;
      }
    };
    const tickRaf = () => {
      compute();
      rafId = window.requestAnimationFrame(tickRaf);
    };
    const startLoop = () => {
      stopLoop();
      if (document.hidden) {
        hiddenTimer = window.setInterval(compute, 250);
      } else {
        rafId = window.requestAnimationFrame(tickRaf);
      }
    };
    startLoop();
    const onVis = () => {
      compute();
      startLoop();
    };
    document.addEventListener('visibilitychange', onVis);
    return () => {
      stopLoop();
      document.removeEventListener('visibilitychange', onVis);
    };
  }, [snapState, snapRound, phaseEndMs, graceEndMs, roundEndMs, roundDurationMs, serverNowMs]);

  const { countdownSec, oppGraceSec, phaseSec, roundSec } = displayTimers;

  const isFullBleed =
    Boolean(snap) &&
    status !== 'replaced' &&
    (snap!.state === 'waiting' ||
      snap!.state === 'countdown' ||
      snap!.state === 'interval' ||
      snap!.state === 'climax_intro');

  const overlays = (
    <>
      {status === 'reconnecting' && (
        <div role="status" className="bg-mustard text-on-mustard border-b-2 border-ink-brown px-gutter-md py-gutter-xs text-center font-label text-label-sm uppercase">
          {liveD.getText('rankingsOffline', DIALOGUES.rankingsOffline)} • RECONNECTING...
        </div>
      )}
      {actionError && (
        <p role="alert" className="mx-gutter-md mt-gutter-xs bg-poster-red text-on-poster-red border-2 border-ink-brown p-gutter-xs font-label text-[11px] font-bold uppercase text-center">
          {actionError}
        </p>
      )}
    </>
  );

  if (isFullBleed && snap) {
    if (snap.state === 'waiting' || snap.state === 'countdown') {
      return (
        <>
          {overlays}
          <FaceOffView
            me={snap.me}
            opponent={snap.opponent}
            isBot={snap.isBot}
            isRanked={snap.isRanked}
            state={snap.state}
            countdownSec={countdownSec}
          />
        </>
      );
    }
    if (snap.state === 'interval') {
      return (
        <>
          {overlays}
          <IntervalView
            meHandle={snap.me.handle}
            meHeroName={snap.me.heroName}
            rivalHandle={snap.opponent.isBot ? 'BOT' : snap.opponent.handle}
            rivalHeroName={snap.opponent.isBot ? 'BOT' : snap.opponent.heroName}
            scores={snap.scores}
            roundStrip={snap.roundStrip}
            remainingSec={phaseSec}
            incomingSticker={incomingSticker}
            onSendSticker={handleSendSticker}
            stickerNotice={stickerNotice}
          />
        </>
      );
    }
    return (
      <>
        {overlays}
        <ClimaxView
          meHandle={snap.me.handle}
          meHeroName={snap.me.heroName}
          rivalHandle={snap.opponent.isBot ? 'BOT' : snap.opponent.handle}
          rivalHeroName={snap.opponent.isBot ? 'BOT' : snap.opponent.heroName}
          scores={snap.scores}
          remainingSec={phaseSec}
        />
      </>
    );
  }

  return (
    <MobileShell showNav={false}>
      <header className="bg-ink-brown text-light-card border-b-2 border-ink-brown px-gutter-md py-1.5 flex items-center justify-between gap-gutter-sm">
        <span className="font-headline text-[19px] uppercase tracking-wide text-mustard leading-none">
          TFI YUVATHA
        </span>
        <span
          className={`font-label text-[10px] font-bold uppercase px-1.5 py-[2px] border border-light-card ${
            status === 'open' ? 'bg-deep-teal' : 'bg-poster-red'
          }`}
        >
          {status === 'open' ? 'LIVE' : status === 'replaced' ? 'REPLACED' : 'SYNCING'}
        </span>
      </header>

      {overlays}

      {status === 'replaced' && (
        <div role="alert" className="m-gutter-md bg-poster-red text-on-poster-red border-2 border-ink-brown ink-shadow p-gutter-md text-center flex flex-col gap-gutter-sm">
          <p className="font-headline text-headline-sm uppercase">OPENED IN ANOTHER TAB</p>
          <p className="font-body text-body-md">Only one active tab plays at a time.</p>
          <button
            type="button"
            onClick={() => window.location.reload()}
            className="min-h-[48px] bg-mustard text-on-mustard border-2 border-ink-brown font-label text-label-sm uppercase"
          >
            RECLAIM TAB
          </button>
        </div>
      )}

      {loadError && !snap && (
        <main className="flex-1 px-gutter-md py-gutter-xl flex flex-col items-center justify-center gap-gutter-md text-center">
          <p className="font-headline text-headline-md uppercase text-poster-red">CANNOT OPEN MATCH</p>
          <p className="font-body text-body-md text-muted-ink">{loadError}</p>
          <Link
            to="/heroes"
            className="min-h-[48px] px-gutter-lg bg-mustard text-on-mustard border-2 border-ink-brown ink-shadow-sm font-label text-label-sm uppercase inline-flex items-center justify-center"
          >
            BACK TO ARENA
          </Link>
        </main>
      )}

      {!loadError && !snap && status !== 'replaced' && (
        <main className="flex-1 flex items-center justify-center px-gutter-md">
          <p className="font-headline text-headline-sm uppercase animate-pulse">LOADING ARENA...</p>
        </main>
      )}

      {snap && status !== 'replaced' && (
        <main className="flex-1 flex flex-col">
          {(snap.state === 'round_active' || snap.state === 'round_reveal') && (
            <QuizView
              me={snap.me}
              opponent={snap.opponent}
              round={snap.round}
              totalRounds={snap.totalRounds}
              multiplier={snap.multiplier}
              scores={snap.scores}
              question={snap.question ?? null}
              myChoice={snap.myChoice ?? ''}
              myChoiceSubmitted={snap.myChoiceSubmitted}
              rivalAnswered={snap.rivalAnswered}
              reveal={snap.lastReveal ?? null}
              secLeft={roundSec}
              roundEndMs={roundEndMs}
              roundDurationMs={roundDurationMs}
              serverNowMs={serverNowMs}
              opponentGraceSec={oppGraceSec}
              claimBusy={claimBusy}
              onAnswer={handleAnswer}
              onClaimWin={handleClaimWin}
            />
          )}

          {(snap.state === 'completed' || snap.state === 'finished' || snap.state === 'forfeited') && snap.result && (
            <BattleSummaryView
              battleId={battleId}
              me={snap.me}
              opponent={snap.opponent}
              result={snap.result}
              rematch={snap.rematch ?? null}
              rematchBusy={rematchBusy}
              onRematch={handleRematch}
              chatMessages={chatMessages}
              chatMuted={chatMuted}
              chatError={chatError}
              chatSentCount={chatSentCount}
              chatConnected={status === 'open'}
              incomingSticker={incomingSticker}
              stickerNotice={stickerNotice}
              onToggleMute={() => {
                setChatMuted((m) => {
                  const next = !m;
                  if (next) {
                    setIncomingSticker(null);
                    setChatMessages((prev) => prev.filter((b) => b.fromMe));
                  }
                  return next;
                });
              }}
              onSendChat={handleSendChat}
              onSendSticker={handleSendSticker}
            />
          )}
        </main>
      )}
    </MobileShell>
  );
}