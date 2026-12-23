import whistlingFan from '../../assets/whistling_fan.jpg';
import { DIALOGUES } from '../../data/dialogues';
import { useLiveDialogues } from '../../lib/liveDialogues';
import type { ScorePair } from '../../lib/api';
import { PosterScreen } from '../PosterScreen';
import { TicketCard } from '../TicketCard';

interface Props {
  meHandle: string;
  meHeroName: string;
  rivalHandle: string;
  rivalHeroName: string;
  scores: ScorePair;
  remainingSec: number;
}

export function ClimaxView({
  meHandle,
  meHeroName,
  rivalHandle,
  rivalHeroName,
  scores,
  remainingSec,
}: Props) {
  const liveD = useLiveDialogues();
  return (
    <PosterScreen variant="poster-red" showNav={false} className="px-gutter-md py-gutter-lg justify-between">
      {/* Top Bar */}
      <header className="flex items-center justify-between gap-gutter-sm">
        <span className="bg-ink-brown text-light-card px-gutter-sm py-[3px] font-label text-[11px] font-bold uppercase">
          BEFORE ROUND 5
        </span>
        <span className="bg-mustard text-on-mustard border-2 border-ink-brown ink-shadow-sm px-gutter-sm py-[3px] font-headline text-label-lg uppercase">
          DOUBLE POINTS
        </span>
      </header>

      {/* Center Climax Hero */}
      <section className="flex flex-col items-center gap-gutter-md">
        <div className="text-center">
          <span className="inline-block bg-mustard text-on-mustard border-2 border-ink-brown ink-shadow-sm px-gutter-md py-1 font-headline text-headline-sm uppercase">
            2X FINAL ROUND
          </span>
          <h2 className="font-headline text-display-xl uppercase leading-none text-on-poster-red mt-gutter-xs">
            CLIMAX
          </h2>
        </div>

        {/* White / Teal Split Score Boxes */}
        <div className="w-full grid grid-cols-2 gap-gutter-sm">
          <div className="bg-light-card text-ink-brown border-2 border-ink-brown ink-shadow p-gutter-md min-w-0">
            <p className="font-label text-[10px] font-bold uppercase text-poster-red truncate">
              {meHeroName || meHandle} • YOU
            </p>
            <p className="font-headline text-display-lg tabular-nums leading-none mt-1">{scores.me}</p>
          </div>
          <div className="bg-deep-teal text-on-deep-teal border-2 border-ink-brown ink-shadow p-gutter-md text-right min-w-0">
            <p className="font-label text-[10px] font-bold uppercase opacity-90 truncate">
              {rivalHeroName || rivalHandle} • RIVAL
            </p>
            <p className="font-headline text-display-lg tabular-nums leading-none mt-1">{scores.rival}</p>
          </div>
        </div>

        {/* White Dialogue Card */}
        <TicketCard className="w-full p-gutter-sm flex items-center gap-gutter-sm">
          <img
            src={whistlingFan}
            alt="Whistling fan"
            className="w-12 h-12 object-cover border-2 border-ink-brown shrink-0"
          />
          <div className="min-w-0">
            <p className="font-body text-body-lg font-bold text-ink-brown leading-snug">
              {liveD.getText('quiz.climax', DIALOGUES.quiz.climax.text)}
            </p>
            <p className="font-label text-[11px] font-bold uppercase text-muted-ink">
              {liveD.getMovie('quiz.climax', DIALOGUES.quiz.climax.movie)}
            </p>
          </div>
        </TicketCard>
      </section>

      {/* Bottom Mustard Countdown Bar */}
      <div className="bg-mustard text-on-mustard border-2 border-ink-brown ink-shadow min-h-[50px] flex items-center justify-center">
        <p className="font-headline text-headline-sm uppercase tabular-nums">
          ROUND 5 (2X) IN {Math.max(0, remainingSec)}S →
        </p>
      </div>
    </PosterScreen>
  );
}