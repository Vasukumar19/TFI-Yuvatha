import { DIALOGUES } from '../../data/dialogues';
import { useLiveDialogues } from '../../lib/liveDialogues';
import type { RoundStripItem, ScorePair } from '../../lib/api';
import { AVATAR_OPTIONS, getAvatarSrc } from '../../lib/avatars';
import { PosterScreen } from '../PosterScreen';
import { TicketCard } from '../TicketCard';

export const STICKER_MAP = [
  { id: 'SHOCKED', key: 'shocked_uncle', label: 'Shocked' },
  { id: 'WHISTLE', key: 'whistling_fan', label: 'Whistle' },
  { id: 'CRYING', key: 'crying_fan', label: 'Crying' },
  { id: 'SLOW_CLAP', key: 'slow_clap_aunty', label: 'Slow Clap' },
  { id: 'POPCORN', key: 'popcorn_watcher', label: 'Popcorn' },
  { id: 'SLEEPING', key: 'sleeping_rival', label: 'Sleeping' },
] as const;

interface Props {
  meHandle: string;
  meHeroName: string;
  rivalHandle: string;
  rivalHeroName: string;
  scores: ScorePair;
  roundStrip: RoundStripItem[];
  remainingSec: number;
  incomingSticker: { senderHandle: string; stickerId: string } | null;
  onSendSticker: (stickerId: string) => void;
  stickerNotice: string;
}

export function IntervalView({
  meHandle,
  meHeroName,
  rivalHandle,
  rivalHeroName,
  scores,
  roundStrip,
  remainingSec,
  incomingSticker,
  onSendSticker,
  stickerNotice,
}: Props) {
  const liveD = useLiveDialogues();
  const byRound = new Map(roundStrip.map((r) => [r.round, r]));
  const incomingMeta = incomingSticker
    ? STICKER_MAP.find((s) => s.id === incomingSticker.stickerId)
    : null;

  return (
    <PosterScreen variant="mustard" showNav={false} className="px-gutter-md py-gutter-md justify-between gap-gutter-sm">
      {/* Top Bar */}
      <header className="flex items-center justify-between gap-gutter-sm">
        <span className="bg-ink-brown text-light-card px-gutter-sm py-[3px] font-label text-[11px] font-bold uppercase">
          AFTER ROUND 3
        </span>
        <span className="bg-light-card text-ink-brown border-2 border-ink-brown ink-shadow-sm px-gutter-sm py-[2px] font-headline text-label-lg tabular-nums">
          ⏱ {String(Math.max(0, remainingSec)).padStart(2, '0')}s
        </span>
      </header>

      {/* Big INTERVAL Title + White Dialogue Pill */}
      <section className="text-center flex flex-col items-center gap-gutter-xs">
        <h2 className="font-headline text-display-xl uppercase leading-[0.9] text-ink-brown">
          INTERVAL
        </h2>
        <div className="bg-light-card text-ink-brown border-2 border-ink-brown ink-shadow-sm px-gutter-md py-1">
          <p className="font-body text-body-md font-bold">{liveD.getText('quiz.interval', DIALOGUES.quiz.interval.text)}</p>
        </div>
      </section>

      {/* Red / Teal Split Score Cards */}
      <section className="grid grid-cols-2 gap-gutter-sm">
        <div className="bg-poster-red text-on-poster-red border-2 border-ink-brown ink-shadow p-gutter-sm text-center min-w-0">
          <p className="font-label text-[10px] font-bold uppercase opacity-95 truncate">
            {meHeroName || meHandle} • YOU
          </p>
          <p className="font-headline text-display-lg tabular-nums leading-none mt-1">{scores.me}</p>
        </div>
        <div className="bg-deep-teal text-on-deep-teal border-2 border-ink-brown ink-shadow p-gutter-sm text-center min-w-0">
          <p className="font-label text-[10px] font-bold uppercase opacity-95 truncate">
            {rivalHeroName || rivalHandle} • RIVAL
          </p>
          <p className="font-headline text-display-lg tabular-nums leading-none mt-1">{scores.rival}</p>
        </div>
      </section>

      {/* 5-Slot First Half Reel (R4 NEXT, R5 2X shown as not played) */}
      <TicketCard className="p-gutter-sm flex flex-col gap-gutter-xs">
        <p className="font-label text-[10px] font-bold uppercase text-muted-ink">FIRST HALF REEL</p>
        <div className="grid grid-cols-5 gap-1 text-center">
          {[1, 2, 3, 4, 5].map((rNo) => {
            const item = byRound.get(rNo);
            if (!item) {
              return (
                <div
                  key={rNo}
                  className="bg-cream border-2 border-dashed border-ink-brown py-gutter-xs px-[2px] flex flex-col items-center justify-center"
                >
                  <p className="font-headline text-label-lg leading-none text-muted-ink">R{rNo}</p>
                  <p className="font-label text-[9px] font-bold uppercase text-muted-ink mt-0.5">
                    {rNo === 5 ? '2X' : 'NEXT'}
                  </p>
                </div>
              );
            }
            const cls =
              item.status === 'correct'
                ? 'bg-deep-teal text-on-deep-teal'
                : 'bg-poster-red text-on-poster-red';
            return (
              <div
                key={rNo}
                className={`${cls} border-2 border-ink-brown py-gutter-xs px-[2px] flex flex-col items-center justify-center`}
              >
                <p className="font-headline text-label-lg leading-none">R{rNo}</p>
                <p className="font-label text-[9px] font-bold uppercase tabular-nums mt-0.5">
                  {item.status === 'correct' ? `+${item.points}` : item.status === 'wrong' ? 'MISS' : 'TIME'}
                </p>
              </div>
            );
          })}
        </div>
      </TicketCard>

      {incomingSticker && incomingMeta && (
        <div className="bg-light-card text-ink-brown border-2 border-ink-brown ink-shadow-sm p-gutter-xs flex items-center gap-gutter-sm">
          <img
            src={getAvatarSrc(incomingMeta.key)}
            alt={incomingMeta.label}
            className="w-9 h-9 object-cover border-2 border-ink-brown shrink-0"
          />
          <p className="font-label text-label-sm uppercase truncate">
            {incomingSticker.senderHandle}: {incomingMeta.label}
          </p>
        </div>
      )}

      {/* 6 Reaction Stickers */}
      <TicketCard className="p-gutter-sm flex flex-col gap-gutter-xs">
        <div className="flex items-center justify-between gap-gutter-sm">
          <p className="font-label text-[10px] font-bold uppercase text-muted-ink">SEND REACTION STICKER</p>
          {stickerNotice && (
            <span className="font-label text-[10px] font-bold uppercase text-deep-teal">{stickerNotice}</span>
          )}
        </div>
        <div className="grid grid-cols-3 gap-gutter-xs">
          {STICKER_MAP.map((s) => {
            const av = AVATAR_OPTIONS.find((a) => a.key === s.key);
            return (
              <button
                key={s.id}
                type="button"
                onClick={() => onSendSticker(s.id)}
                className="min-h-[68px] bg-cream border-2 border-ink-brown ink-shadow-sm p-1 flex flex-col items-center justify-center gap-1 active:translate-x-[1px] active:translate-y-[1px]"
              >
                <img
                  src={av?.src ?? getAvatarSrc(s.key)}
                  alt={s.label}
                  className="w-9 h-9 object-cover border border-ink-brown"
                />
                <span className="font-label text-[10px] font-bold uppercase leading-none">{s.label}</span>
              </button>
            );
          })}
        </div>
      </TicketCard>

      {/* Bottom Next Round Indicator */}
      <div className="bg-poster-red text-on-poster-red border-2 border-ink-brown ink-shadow min-h-[46px] flex items-center justify-center">
        <p className="font-headline text-label-lg uppercase tabular-nums">
          ROUND 04 STARTS IN {Math.max(0, remainingSec)}S →
        </p>
      </div>
    </PosterScreen>
  );
}