import { useEffect, useState, type FormEvent } from 'react';
import { Link } from 'react-router-dom';
import { DIALOGUES } from '../../data/dialogues';
import { useLiveDialogues } from '../../lib/liveDialogues';
import type { FinishedPayload, PlayerCard, RematchView } from '../../lib/api';
import { AVATAR_OPTIONS, getAvatarSrc } from '../../lib/avatars';
import { TicketCard } from '../TicketCard';
import { STICKER_MAP } from './IntervalView';

export interface ChatBubble {
  id: string;
  fromMe: boolean;
  senderHandle: string;
  text: string;
}

interface Props {
  battleId: string;
  me: PlayerCard;
  opponent: PlayerCard;
  result: FinishedPayload;
  rematch: RematchView | null;
  rematchBusy: boolean;
  onRematch: (action: 'request' | 'accept' | 'decline') => void;
  chatMessages: ChatBubble[];
  chatMuted: boolean;
  chatError: string;
  chatSentCount: number;
  chatConnected: boolean;
  incomingSticker: { senderHandle: string; stickerId: string } | null;
  stickerNotice: string;
  onToggleMute: () => void;
  onSendChat: (text: string) => void;
  onSendSticker: (stickerId: string) => void;
}

export function BattleSummaryView({
  battleId,
  me,
  opponent,
  result,
  rematch,
  rematchBusy,
  onRematch,
  chatMessages,
  chatMuted,
  chatError,
  chatSentCount,
  chatConnected,
  incomingSticker,
  stickerNotice,
  onToggleMute,
  onSendChat,
  onSendSticker,
}: Props) {
  const [draft, setDraft] = useState('');
  useEffect(() => {
    if (chatSentCount > 0) setDraft('');
  }, [chatSentCount]);
  const incomingMeta = incomingSticker
    ? STICKER_MAP.find((s) => s.id === incomingSticker.stickerId)
    : null;
  const handleChatSubmit = (e: FormEvent) => {
    e.preventDefault();
    if (!draft.trim() || chatMuted || !chatConnected) return;
    onSendChat(draft);
  };
  const liveD = useLiveDialogues();
  const stripSum = result.roundStrip.reduce((a, r) => a + r.points, 0);
  const diff = Math.abs(result.scores.me - result.scores.rival);
  const headline = result.isDraw
    ? 'DRAW MATCH'
    : result.isWinner
      ? result.reason === 'forfeit'
        ? 'FORFEIT WIN'
        : 'VICTORY'
      : result.reason === 'forfeit'
        ? 'FORFEIT LOSS'
        : 'DEFEAT';

  const dialogue = result.isDraw
    ? null
    : result.isWinner
      ? result.correctCount.me === 5 && result.scores.me >= 700
        ? { text: liveD.getText('result.perfect', DIALOGUES.result.perfect.text), movie: liveD.getMovie('result.perfect', DIALOGUES.result.perfect.movie) }
        : diff <= 50
          ? { text: liveD.getText('result.narrowWin', DIALOGUES.result.narrowWin.text) }
          : { text: liveD.getText('result.win', DIALOGUES.result.win.text), movie: liveD.getMovie('result.win', DIALOGUES.result.win.movie) }
      : diff <= 50
        ? { text: liveD.getText('result.narrowLoss', DIALOGUES.result.narrowLoss.text) }
        : { text: liveD.getText('result.loss', DIALOGUES.result.loss.text) };

  const reasonLabel =
    result.reason === 'tie_time'
      ? 'WON ON TIE-BREAK (FASTER CORRECT TIME)'
      : result.reason === 'forfeit'
        ? `FORFEITED BY ${result.forfeitedByHandle ?? opponent.handle}`
        : result.reason === 'draw'
          ? 'EQUAL SCORE & TIME'
          : '5 ROUNDS COMPLETED';

  return (
    <div className="flex-1 flex flex-col gap-gutter-md px-gutter-md py-gutter-md">
      <section
        className={`border-[3px] border-ink-brown ink-shadow p-gutter-lg text-center flex flex-col gap-gutter-xs ${
          result.isDraw
            ? 'bg-mustard text-on-mustard'
            : result.isWinner
              ? 'bg-deep-teal text-on-deep-teal'
              : 'bg-poster-red text-on-poster-red'
        }`}
      >
        <span className="font-label text-label-sm uppercase">{reasonLabel}</span>
        <h2 className="font-headline text-display-lg uppercase leading-none">{headline}</h2>
        {dialogue && (
          <p className="font-body text-body-lg font-bold mt-gutter-xs">
            {dialogue.text}
            {'movie' in dialogue && dialogue.movie ? ` (${dialogue.movie})` : ''}
          </p>
        )}
      </section>

      {(result.isBot || !result.isRanked) && (
        <p className="bg-mustard text-on-mustard border-2 border-ink-brown p-gutter-sm font-label text-label-sm uppercase text-center">
          {result.isBot
            ? 'BOT PRACTICE • 0 RANKING POINTS'
            : 'UNRANKED MATCH • GUESTS DO NOT EARN PUBLIC RANKING POINTS'}
        </p>
      )}

      <section className="bg-light-card border-2 border-ink-brown ink-shadow p-gutter-md grid grid-cols-2 gap-gutter-md text-center">
        <div className="border-r-2 border-dashed border-ink-brown pr-gutter-sm min-w-0">
          <p className="font-label text-label-sm uppercase text-poster-red truncate">{me.handle}</p>
          <p className="font-headline text-display-lg tabular-nums leading-none mt-gutter-xs">{result.scores.me}</p>
          <p className="font-body text-body-md text-muted-ink tabular-nums mt-gutter-xs">
            {result.correctCount.me}/5 • {(result.correctResponseMs.me / 1000).toFixed(1)}s
          </p>
        </div>
        <div className="min-w-0">
          <p className="font-label text-label-sm uppercase text-deep-teal truncate">
            {opponent.handle} {opponent.isBot ? '(BOT)' : ''}
          </p>
          <p className="font-headline text-display-lg tabular-nums leading-none mt-gutter-xs">{result.scores.rival}</p>
          <p className="font-body text-body-md text-muted-ink tabular-nums mt-gutter-xs">
            {result.correctCount.rival}/5 • {(result.correctResponseMs.rival / 1000).toFixed(1)}s
          </p>
        </div>
      </section>

      {result.roundStrip.length > 0 && (
        <section className="bg-light-card border-2 border-ink-brown p-gutter-md flex flex-col gap-gutter-sm">
          <div className="flex items-center justify-between">
            <span className="font-label text-label-sm uppercase text-muted-ink">ROUND TOTALS</span>
            <span className="font-label text-label-sm uppercase tabular-nums">SUM: {stripSum}</span>
          </div>
          <div className="grid grid-cols-5 gap-gutter-xs">
            {result.roundStrip.map((r) => (
              <div
                key={r.round}
                className={`border-2 border-ink-brown p-gutter-xs text-center ${
                  r.status === 'correct'
                    ? 'bg-deep-teal text-on-deep-teal'
                    : r.status === 'wrong'
                      ? 'bg-poster-red text-on-poster-red'
                      : 'bg-cream text-ink-brown'
                }`}
              >
                <p className="font-label text-[10px] font-bold uppercase">R{r.round}</p>
                <p className="font-headline text-[16px] leading-tight tabular-nums">+{r.points}</p>
              </div>
            ))}
          </div>
        </section>
      )}

      {!result.isBot && rematch && (
        <section className="bg-light-card border-2 border-ink-brown ink-shadow-sm p-gutter-md flex flex-col gap-gutter-sm">
          <p className="font-label text-label-sm uppercase text-center text-muted-ink">REMATCH</p>
          {rematch.declined ? (
            <p className="font-label text-label-sm uppercase text-poster-red text-center">REMATCH DECLINED</p>
          ) : rematch.meAccepted && !rematch.rivalAccepted ? (
            <p className="font-label text-label-sm uppercase text-deep-teal text-center">
              WAITING FOR {opponent.handle}...
            </p>
          ) : rematch.rivalAccepted && !rematch.meAccepted ? (
            <div className="grid grid-cols-2 gap-gutter-sm">
              <button
                type="button"
                disabled={rematchBusy}
                onClick={() => onRematch('accept')}
                className="min-h-[48px] bg-mustard text-on-mustard border-2 border-ink-brown ink-shadow-sm font-label text-label-sm uppercase disabled:opacity-50"
              >
                ACCEPT REMATCH
              </button>
              <button
                type="button"
                disabled={rematchBusy}
                onClick={() => onRematch('decline')}
                className="min-h-[48px] bg-cream text-ink-brown border-2 border-ink-brown font-label text-label-sm uppercase disabled:opacity-50"
              >
                DECLINE
              </button>
            </div>
          ) : (
            <button
              type="button"
              disabled={rematchBusy}
              onClick={() => onRematch('request')}
              className="min-h-[48px] w-full bg-mustard text-on-mustard border-2 border-ink-brown ink-shadow-sm font-headline text-headline-sm uppercase disabled:opacity-50"
            >
              {liveD.getText('result.rematchCta', DIALOGUES.result.rematchCta)}
            </button>
          )}
        </section>
      )}

      <div className="grid grid-cols-2 gap-gutter-sm">
        <Link
          to="/matchmaking"
          className="min-h-[48px] bg-deep-teal text-on-deep-teal border-2 border-ink-brown ink-shadow-sm font-label text-label-sm uppercase inline-flex items-center justify-center"
        >
          NEW MATCH
        </Link>
        <Link
          to="/"
          className="min-h-[48px] bg-light-card text-ink-brown border-2 border-ink-brown font-label text-label-sm uppercase inline-flex items-center justify-center"
        >
          HOME
        </Link>
      </div>

      <Link to={`/battle/${battleId}/result`} className="min-h-[48px] w-full bg-mustard text-on-mustard border-2 border-ink-brown ink-shadow-sm font-headline text-headline-sm uppercase inline-flex items-center justify-center">FULL REPORT &amp; SHARE CARD</Link>

      {!result.isBot && (
        <TicketCard className="p-gutter-sm flex flex-col gap-gutter-xs" aria-label="Post-match banter">
          <div className="flex items-center justify-between gap-gutter-xs">
            <div className="min-w-0">
              <p className="font-headline text-label-lg uppercase leading-none text-ink-brown">
                POST-MATCH BANTER
              </p>
              <p className="font-label text-[10px] font-bold uppercase text-muted-ink mt-0.5">
                Messages vanish after 10s • Not saved
              </p>
            </div>
            <button
              type="button"
              onClick={onToggleMute}
              className={`min-h-[36px] px-gutter-sm border-2 border-ink-brown font-label text-[10px] font-bold uppercase shrink-0 ${
                chatMuted ? 'bg-poster-red text-on-poster-red' : 'bg-cream text-ink-brown'
              }`}
            >
              {chatMuted ? 'UNMUTE' : 'MUTE'}
            </button>
          </div>

          {!chatMuted && incomingSticker && incomingMeta && (
            <div className="bg-mustard text-on-mustard border-2 border-ink-brown px-gutter-sm py-1 flex items-center gap-gutter-xs">
              <img
                src={getAvatarSrc(incomingMeta.key)}
                alt={incomingMeta.label}
                className="w-8 h-8 object-cover border border-ink-brown shrink-0"
              />
              <p className="font-label text-[11px] font-bold uppercase truncate">
                {incomingSticker.senderHandle}: {incomingMeta.label}
              </p>
            </div>
          )}

          <div className="bg-cream border-2 border-dashed border-ink-brown p-gutter-xs flex flex-col gap-1 min-h-[56px] max-h-[180px] overflow-y-auto">
            {chatMuted ? (
              <p className="font-label text-[11px] uppercase text-muted-ink text-center py-2">
                Banter muted.
              </p>
            ) : chatMessages.length === 0 ? (
              <p className="font-label text-[10px] uppercase text-muted-ink text-center py-2">
                No messages yet. Tap a sticker or say GG.
              </p>
            ) : (
              chatMessages.map((msg) => (
                <div
                  key={msg.id}
                  className={`px-2 py-1 border-2 border-ink-brown text-[12px] leading-snug max-w-[90%] break-words ${
                    msg.fromMe
                      ? 'self-end bg-mustard text-on-mustard'
                      : 'self-start bg-light-card text-ink-brown'
                  }`}
                >
                  <span className="font-label text-[9px] font-bold uppercase opacity-80 block">
                    {msg.senderHandle}
                  </span>
                  <span className="font-body font-semibold">{msg.text}</span>
                </div>
              ))
            )}
          </div>

          <div className="flex flex-col gap-1">
            <div className="flex items-center justify-between gap-gutter-xs">
              <span className="font-label text-[10px] font-bold uppercase text-muted-ink">
                QUICK STICKERS
              </span>
              {stickerNotice && (
                <span className="font-label text-[10px] font-bold uppercase text-deep-teal">
                  {stickerNotice}
                </span>
              )}
            </div>
            <div className="grid grid-cols-3 gap-1.5">
              {STICKER_MAP.map((s) => {
                const av = AVATAR_OPTIONS.find((a) => a.key === s.key);
                return (
                  <button
                    key={s.id}
                    type="button"
                    disabled={chatMuted || !chatConnected}
                    onClick={() => onSendSticker(s.id)}
                    className="min-h-[44px] bg-cream border-2 border-ink-brown px-1 py-1 flex items-center gap-1 text-left min-w-0 disabled:opacity-50 active:translate-x-[1px] active:translate-y-[1px]"
                  >
                    <img
                      src={av?.src ?? getAvatarSrc(s.key)}
                      alt={s.label}
                      className="w-7 h-7 object-cover border border-ink-brown shrink-0"
                    />
                    <span className="font-label text-[9px] font-bold uppercase leading-tight truncate">
                      {s.label}
                    </span>
                  </button>
                );
              })}
            </div>
          </div>

          <form onSubmit={handleChatSubmit} className="flex items-center gap-1.5">
            <input
              type="text"
              value={draft}
              onChange={(e) => setDraft(e.target.value)}
              maxLength={80}
              disabled={chatMuted || !chatConnected}
              placeholder={chatMuted ? 'Muted' : 'Say GG... (max 80 chars)'}
              aria-label="Post-match message"
              className="flex-1 min-w-0 min-h-[44px] bg-cream text-ink-brown border-2 border-ink-brown px-2.5 font-body text-body-md placeholder:text-muted-ink disabled:opacity-50"
            />
            <button
              type="submit"
              disabled={chatMuted || !chatConnected || draft.trim().length === 0}
              className="min-h-[44px] px-3 bg-deep-teal text-on-deep-teal border-2 border-ink-brown font-label text-label-sm uppercase shrink-0 disabled:opacity-50"
            >
              SEND
            </button>
          </form>

          {chatError && (
            <p role="alert" className="bg-poster-red text-on-poster-red border-2 border-ink-brown px-2 py-1 font-label text-[10px] font-bold uppercase text-center">
              {chatError}
            </p>
          )}
        </TicketCard>
      )}
    </div>
  );
}