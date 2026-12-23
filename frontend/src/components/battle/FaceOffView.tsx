import whistlingFan from '../../assets/whistling_fan.jpg';
import { DIALOGUES } from '../../data/dialogues';
import { useLiveDialogues } from '../../lib/liveDialogues';
import type { PlayerCard } from '../../lib/api';
import { ArchSlot } from '../ArchPodium';
import { PosterScreen } from '../PosterScreen';

interface Props {
  me: PlayerCard;
  opponent: PlayerCard;
  isBot: boolean;
  isRanked: boolean;
  state: string;
  countdownSec: number | null;
}

export function FaceOffView({ me, opponent, isBot, isRanked, state, countdownSec }: Props) {
  const liveD = useLiveDialogues();
  const showCount = state === 'countdown' && countdownSec !== null;
  return (
    <PosterScreen variant="split-diagonal" showNav={false} className="justify-between">
      {/* Top Side A (Red) */}
      <section className="px-gutter-md pt-gutter-lg pb-gutter-sm flex flex-col gap-gutter-sm text-on-poster-red">
        <div className="flex items-center justify-between gap-gutter-sm">
          <span className="bg-mustard text-on-mustard border-2 border-ink-brown px-gutter-sm py-[2px] font-label text-[11px] font-bold uppercase tabular-nums">
            YOU • LVL {me.level}
          </span>
          <span className="bg-light-card text-ink-brown border-2 border-ink-brown px-gutter-sm py-[2px] font-label text-[11px] font-bold uppercase truncate">
            {me.handle}
          </span>
        </div>

        <div className="flex items-center gap-gutter-md mt-2">
          <ArchSlot
            monogram={me.monogram || '-'}
            size="lg"
            bgClass="bg-light-card"
            className="w-24 shrink-0 ink-shadow-sm"
          />
          <div className="min-w-0">
            <p className="font-label text-[11px] font-bold uppercase opacity-90 truncate">
              {me.epithet || (isRanked ? 'RANKED 1V1' : 'UNRANKED 1V1')}
            </p>
            <h1 className="font-headline text-display-lg uppercase leading-none truncate">
              {me.heroName}
            </h1>
          </div>
        </div>
      </section>

      {/* Center Circular VS Medallion */}
      <div className="flex justify-center -my-4 z-10 pointer-events-none">
        <div className="w-[78px] h-[78px] rounded-full bg-mustard text-on-mustard border-[4px] border-ink-brown ink-shadow flex items-center justify-center">
          <span className="font-headline text-headline-lg uppercase leading-none">VS</span>
        </div>
      </div>

      {/* Bottom Side B (Teal) */}
      <section className="px-gutter-md pt-gutter-sm pb-gutter-md flex flex-col gap-gutter-sm text-on-deep-teal">
        <div className="flex items-center justify-end gap-gutter-md">
          <div className="min-w-0 text-right">
            <p className="font-label text-[11px] font-bold uppercase opacity-90 truncate">
              {opponent.epithet || (isBot ? 'BOT PRACTICE' : 'RIVAL')}
            </p>
            <h2 className="font-headline text-display-lg uppercase leading-none truncate">
              {opponent.heroName}
            </h2>
          </div>
          <ArchSlot
            monogram={opponent.monogram || '-'}
            size="lg"
            bgClass="bg-light-card"
            className="w-24 shrink-0 ink-shadow-sm"
          />
        </div>

        <div className="flex items-center justify-between gap-gutter-sm mt-1">
          <span className="bg-light-card text-ink-brown border-2 border-ink-brown px-gutter-sm py-[2px] font-label text-[11px] font-bold uppercase truncate">
            {opponent.handle}
          </span>
          <span className="bg-mustard text-on-mustard border-2 border-ink-brown px-gutter-sm py-[2px] font-label text-[11px] font-bold uppercase tabular-nums">
            {opponent.isBot ? 'BOT • 0 PTS' : `RIVAL • LVL ${opponent.level}`}
          </span>
        </div>
      </section>

      {/* Bottom Cream Strip with 3 Prototype Boxes */}
      <section className="bg-cream text-ink-brown border-t-[3px] border-ink-brown px-gutter-md py-gutter-sm flex flex-col gap-gutter-xs">
        {/* Box 1: Dialogue */}
        <div className="bg-light-card border-2 border-ink-brown ink-shadow-sm p-gutter-xs flex items-center gap-gutter-sm">
          <img
            src={whistlingFan}
            alt="Whistling fan"
            className="w-11 h-11 object-cover border-2 border-ink-brown shrink-0"
          />
          <div className="min-w-0">
            <p className="font-body text-body-md font-bold text-ink-brown leading-tight">
              {liveD.getText('faceOffIntro', DIALOGUES.faceOffIntro.text)}
            </p>
            <p className="font-label text-[10px] font-bold uppercase text-muted-ink">
              {liveD.getMovie('faceOffIntro', DIALOGUES.faceOffIntro.movie)}
            </p>
          </div>
        </div>

        {/* Box 2: Headline + square countdown */}
        <div className="flex items-center justify-between gap-gutter-sm py-1">
          <p className="font-headline text-headline-sm uppercase leading-none">
            5 ROUNDS. ONE WINNER.
          </p>
          <span className="w-11 h-11 bg-mustard text-on-mustard border-2 border-ink-brown ink-shadow-sm font-headline text-headline-md inline-flex items-center justify-center tabular-nums shrink-0">
            {showCount ? (countdownSec <= 0 ? '!' : countdownSec) : '3'}
          </span>
        </div>

        {/* Box 3: Status Pills */}
        <div className="grid grid-cols-2 gap-gutter-xs">
          <div className="min-h-[42px] bg-light-card border-2 border-ink-brown font-label text-label-sm uppercase inline-flex items-center justify-center tabular-nums">
            {showCount ? (countdownSec <= 0 ? 'GO!' : `3 - 2 - 1 • ${countdownSec}`) : '3 - 2 - 1'}
          </div>
          <div className="min-h-[42px] bg-mustard text-on-mustard border-2 border-ink-brown ink-shadow-sm font-headline text-label-lg uppercase inline-flex items-center justify-center">
            {showCount ? 'STARTING SHOW' : 'WAITING RIVAL'}
          </div>
        </div>
      </section>
    </PosterScreen>
  );
}