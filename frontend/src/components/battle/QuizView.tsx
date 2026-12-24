import { useEffect, useRef } from 'react';
import shockedUncle from '../../assets/shocked_uncle.jpg';
import { DIALOGUES } from '../../data/dialogues';
import { useLiveDialogues } from '../../lib/liveDialogues';
import type { PlayerCard, QuestionPublic, RoundRevealPayload, ScorePair } from '../../lib/api';

interface Props {
  me: PlayerCard;
  opponent: PlayerCard;
  round: number;
  totalRounds: number;
  multiplier: number;
  scores: ScorePair;
  question: QuestionPublic | null;
  myChoice: string;
  myChoiceSubmitted: boolean;
  rivalAnswered: boolean;
  reveal: RoundRevealPayload | null;
  secLeft: number;
  roundEndMs: number;
  roundDurationMs: number;
  serverNowMs: () => number;
  opponentGraceSec: number | null;
  claimBusy: boolean;
  onAnswer: (option: 'A' | 'B' | 'C' | 'D') => void;
  onClaimWin: () => void;
}

export function QuizView({
  me,
  opponent,
  round,
  totalRounds,
  multiplier,
  scores,
  question,
  myChoice,
  myChoiceSubmitted,
  rivalAnswered,
  reveal,
  secLeft,
  roundEndMs,
  roundDurationMs,
  serverNowMs,
  opponentGraceSec,
  claimBusy,
  onAnswer,
  onClaimWin,
}: Props) {
  const liveD = useLiveDialogues();
  const barRef = useRef<HTMLDivElement | null>(null);
  const minScaleRef = useRef<{ key: string; scale: number }>({ key: '', scale: 1 });
  const isRevealed = Boolean(reveal && reveal.round === round);
  const isLow = !isRevealed && secLeft <= 4;
  const isTimeUp = !isRevealed && !myChoiceSubmitted && secLeft <= 0;

  useEffect(() => {
    const el = barRef.current;
    if (!el) return;
    if (isRevealed || Number.isNaN(roundEndMs) || roundDurationMs <= 0) {
      el.style.transform = `scaleX(${isRevealed ? 0 : 1})`;
      return;
    }
    const key = `${round}:${roundEndMs}`;
    if (minScaleRef.current.key !== key) {
      minScaleRef.current = { key, scale: 1 };
    }
    let rafId: number | null = null;
    const paint = () => {
      const left = Math.max(0, Math.min(roundDurationMs, roundEndMs - serverNowMs()));
      const rawScale = left / roundDurationMs;
      const clampedScale = Math.min(minScaleRef.current.scale, rawScale);
      minScaleRef.current.scale = clampedScale;
      el.style.transform = `scaleX(${clampedScale})`;
      if (clampedScale > 0) {
        rafId = window.requestAnimationFrame(paint);
      }
    };
    paint();
    return () => {
      if (rafId !== null) window.cancelAnimationFrame(rafId);
    };
  }, [isRevealed, round, roundEndMs, roundDurationMs, serverNowMs]);

  let banterText = '';
  let banterMovie = '';
  if (isRevealed && reveal) {
    if (reveal.streak3) {
      banterText = liveD.getText('quiz.streak3', DIALOGUES.quiz.streak3.text);
      banterMovie = liveD.getMovie('quiz.streak3', DIALOGUES.quiz.streak3.movie);
    } else if (reveal.sameChoice) {
      banterText = liveD.getText('quiz.sameChoice', DIALOGUES.quiz.sameChoice.text);
      banterMovie = liveD.getMovie('quiz.sameChoice', DIALOGUES.quiz.sameChoice.movie);
    } else if (!reveal.choices.me) {
      banterText = liveD.getText('quiz.timeout', DIALOGUES.quiz.timeout.text);
    } else if (reveal.roundAward.me.isCorrect) {
      const idx = (round - 1) % DIALOGUES.quiz.correctPool.length;
      const pick = DIALOGUES.quiz.correctPool[idx];
      const fallbackMovie = 'movie' in pick && pick.movie ? pick.movie : '';
      banterText = liveD.getText(`quiz.correct.${idx}`, pick.text);
      banterMovie = liveD.getMovie(`quiz.correct.${idx}`, fallbackMovie);
    } else {
      const idx = (round - 1) % DIALOGUES.quiz.wrongPool.length;
      const pick = DIALOGUES.quiz.wrongPool[idx];
      banterText = liveD.getText(`quiz.wrong.${idx}`, pick.text);
    }
  } else if (isTimeUp) {
    banterText = liveD.getText('quiz.timeout', DIALOGUES.quiz.timeout.text);
  } else if (rivalAnswered && !myChoiceSubmitted) {
    banterText = liveD.getText('quiz.rivalAnswered', DIALOGUES.quiz.rivalAnswered.text);
  }

  return (
    <div className="flex-1 flex flex-col gap-2 px-gutter-sm py-2">
      {/* Red & Teal Split Scoreboard (Prototype 05) */}
      <section className="grid grid-cols-2 gap-1.5">
        <div className="bg-poster-red text-on-poster-red border-2 border-ink-brown px-2 py-1 flex items-center justify-between gap-1 min-w-0">
          <div className="min-w-0">
            <p className="font-label text-[10px] font-bold uppercase leading-none truncate opacity-95">
              {me.heroName || 'YOU'}
            </p>
            <p className="font-body text-[11px] font-bold leading-tight truncate">{me.handle}</p>
          </div>
          <span className="font-headline text-headline-md tabular-nums leading-none shrink-0">{scores.me}</span>
        </div>
        <div className="bg-deep-teal text-on-deep-teal border-2 border-ink-brown px-2 py-1 flex items-center justify-between gap-1 min-w-0">
          <span className="font-headline text-headline-md tabular-nums leading-none shrink-0">{scores.rival}</span>
          <div className="min-w-0 text-right">
            <p className="font-label text-[10px] font-bold uppercase leading-none truncate opacity-95">
              {opponent.isBot ? 'BOT' : opponent.heroName || 'RIVAL'}
            </p>
            <p className="font-body text-[11px] font-bold leading-tight truncate">{opponent.handle}</p>
          </div>
        </div>
      </section>

      {/* Disconnect & Claim Win Banner */}
      {opponentGraceSec !== null && (
        <section
          role="alert"
          className="bg-poster-red text-on-poster-red border-2 border-ink-brown px-2 py-1 flex items-center justify-between gap-2"
        >
          <div className="min-w-0">
            <p className="font-label text-[10px] font-bold uppercase leading-none">
              RIVAL MISSING • {opponentGraceSec > 0 ? `${opponentGraceSec}s` : 'EXPIRED'}
            </p>
          </div>
          <button
            type="button"
            disabled={claimBusy || opponentGraceSec > 0}
            onClick={onClaimWin}
            className="min-h-[34px] px-2 bg-mustard text-on-mustard border-2 border-ink-brown font-label text-[10px] font-bold uppercase shrink-0 disabled:opacity-50"
          >
            {claimBusy ? '...' : 'CLAIM WIN'}
          </button>
        </section>
      )}

      {/* Timer Bar Card */}
      <section className="bg-light-card border-2 border-ink-brown px-2 py-1.5 flex flex-col gap-1">
        <div className="flex items-center justify-between gap-2">
          <span className="font-headline text-label-lg uppercase tabular-nums leading-none">
            ROUND {String(round).padStart(2, '0')} / {String(totalRounds).padStart(2, '0')}
          </span>
          <span
            className={`border-2 border-ink-brown px-1.5 py-[1px] font-headline text-[15px] leading-none tabular-nums ${
              isLow ? 'bg-poster-red text-on-poster-red' : 'bg-mustard text-on-mustard'
            }`}
          >
            {isRevealed ? '00s' : `${String(secLeft).padStart(2, '0')}s`}
          </span>
        </div>
        <div className="h-2 bg-cream border border-ink-brown overflow-hidden">
          <div
            ref={barRef}
            className={`h-full w-full origin-left will-change-transform ${
              isRevealed ? 'bg-muted-ink' : 'bg-poster-red'
            }`}
            style={{ transform: `scaleX(${isRevealed ? 0 : 1})` }}
          />
        </div>
        <p className="font-label text-[9px] font-bold uppercase text-muted-ink leading-none">
          100 PTS PER CORRECT ANSWER, UP TO 25 EXTRA FOR SPEED{multiplier === 2 ? ' • 2X ROUND' : ''}
        </p>
      </section>

      {/* Question Card */}
      <section
        className={`bg-light-card px-2.5 py-2 flex flex-col gap-1.5 ink-shadow-sm ${
          multiplier === 2 ? 'border-[3px] border-poster-red' : 'border-2 border-ink-brown'
        }`}
      >
        <div className="flex items-center justify-between gap-1">
          <span className="bg-ink-brown text-light-card px-1.5 py-[1px] font-label text-[10px] font-bold uppercase">
            {question?.category ?? 'THE FILM'} • Q{round}
          </span>
          <div className="flex items-center gap-1">
            {question?.isTest && (
              <span className="bg-cream text-ink-brown border border-ink-brown px-1 py-[1px] font-label text-[9px] font-bold uppercase">
                TEST
              </span>
            )}
            <span
              className={`border border-ink-brown px-1.5 py-[1px] font-label text-[10px] font-bold uppercase ${
                multiplier === 2 ? 'bg-poster-red text-on-poster-red' : 'bg-mustard text-on-mustard'
              }`}
            >
              {multiplier === 2 ? 'R5 2X!' : 'R5 2X'}
            </span>
          </div>
        </div>
        <h2 className="font-headline text-[22px] sm:text-headline-sm uppercase text-ink-brown leading-[1.08] break-words">
          {question?.prompt ?? (isRevealed ? 'Round closed.' : 'Loading question...')}
        </h2>
      </section>

      {/* Prototype Position: Banter Strip ABOVE the 4 Options */}
      {banterText ? (
        <div
          role="status"
          className="bg-mustard text-on-mustard border-2 border-ink-brown ink-shadow-sm px-2 py-1 flex items-center gap-2"
        >
          <img
            src={shockedUncle}
            alt=""
            className="w-8 h-8 object-cover border border-ink-brown shrink-0"
          />
          <div className="min-w-0 flex-1">
            <p className="font-body text-[12px] font-bold leading-tight truncate">
              {banterText}
              {banterMovie ? ` — ${banterMovie}` : ''}
            </p>
            {isRevealed && reveal && (
              <p className="font-label text-[10px] font-bold uppercase tabular-nums leading-none mt-0.5">
                +{reveal.roundAward.me.total} PTS
                {reveal.roundAward.me.speedBonus > 0
                  ? ` (${reveal.roundAward.me.base}+${reveal.roundAward.me.speedBonus}${
                      reveal.roundAward.me.multiplier === 2 ? '×2' : ''
                    })`
                  : ''}
              </p>
            )}
          </div>
        </div>
      ) : myChoiceSubmitted && !isRevealed ? (
        <div className="bg-cream border-2 border-dashed border-ink-brown px-2 py-1 text-center font-label text-[10px] font-bold uppercase text-muted-ink">
          WAITING FOR RIVAL...
        </div>
      ) : null}

      {/* Answer Options (NO data-correct anywhere!) — compact to fit 360x640 without scrolling */}
      <section className="flex flex-col gap-1.5">
        {(question?.options ?? []).map((opt) => {
          const isMine = myChoice === opt.key || (isRevealed && reveal?.choices.me === opt.key);
          const isCorrectKey = isRevealed && reveal?.correctOption === opt.key;
          const isMyWrong = isRevealed && isMine && !isCorrectKey;
          const isRivalPick = isRevealed && reveal?.choices.rival === opt.key;

          let cls = 'bg-light-card text-ink-brown border-2 border-ink-brown ink-shadow-sm';
          if (isCorrectKey) {
            cls = 'bg-deep-teal text-on-deep-teal border-[3px] border-ink-brown';
          } else if (isMyWrong) {
            cls = 'bg-poster-red text-on-poster-red border-[3px] border-ink-brown';
          } else if (isMine && !isRevealed) {
            cls = 'bg-mustard text-on-mustard border-[3px] border-ink-brown';
          } else if (myChoiceSubmitted || isRevealed || isTimeUp) {
            cls = 'bg-cream text-muted-ink border-2 border-ink-brown opacity-80';
          }

          return (
            <button
              key={opt.key}
              type="button"
              disabled={myChoiceSubmitted || isRevealed || isTimeUp}
              onClick={() => onAnswer(opt.key)}
              className={`min-h-[44px] w-full text-left px-2 py-1.5 flex items-center justify-between gap-2 transition-transform duration-state-change active:translate-x-[1px] active:translate-y-[1px] ${cls}`}
            >
              <div className="flex items-center gap-2 min-w-0">
                <span className="w-7 h-7 bg-cream text-ink-brown border-2 border-ink-brown font-headline text-label-lg inline-flex items-center justify-center shrink-0">
                  {opt.key}
                </span>
                <span className="font-label text-[13px] font-bold uppercase leading-tight break-words">
                  {opt.text}
                </span>
              </div>
              <div className="flex items-center gap-1 shrink-0">
                {isMine && !isRevealed && (
                  <span className="font-label text-[9px] font-bold uppercase bg-ink-brown text-light-card px-1 py-[1px]">
                    LOCKED
                  </span>
                )}
                {isRevealed && isMine && (
                  <span className="font-label text-[9px] font-bold uppercase bg-ink-brown text-light-card px-1 py-[1px]">
                    YOU
                  </span>
                )}
                {isRevealed && isRivalPick && (
                  <span className="font-label text-[9px] font-bold uppercase bg-mustard text-on-mustard border border-ink-brown px-1 py-[1px]">
                    RIVAL
                  </span>
                )}
              </div>
            </button>
          );
        })}
      </section>
    </div>
  );
}