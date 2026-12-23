import { useQuery } from '@tanstack/react-query';
import { useState } from 'react';
import { Link, useParams } from 'react-router-dom';
import cryingFan from '../assets/crying_fan.jpg';
import whistlingFan from '../assets/whistling_fan.jpg';
import { BackIcon } from '../components/Icons';
import { PosterScreen } from '../components/PosterScreen';
import { TicketCard } from '../components/TicketCard';
import { DIALOGUES } from '../data/dialogues';
import { useLiveDialogues } from '../lib/liveDialogues';
import { api, ApiError } from '../lib/api';

const CAP_LABELS: Record<string, string> = {
  guest: 'GUEST • 0 RANKING PTS',
  bot: 'BOT PRACTICE • 0 PTS',
  unranked: 'UNRANKED • 0 PTS',
  daily_cap: 'DAILY 10-BATTLE CAP',
  opponent_cap: '3-MATCH RIVAL CAP',
};

const CAT_ORDER = ['SONGS', 'DIALOGUES', 'DIRECTORS', 'BOX_OFFICE'] as const;

export function ResultPage() {
  const { battleId = '' } = useParams();
  const [copied, setCopied] = useState(false);
  const liveD = useLiveDialogues();

  const q = useQuery({
    queryKey: ['battleResult', battleId],
    queryFn: () => api.getBattleResult(battleId),
    retry: (c, err) => !(err instanceof ApiError && (err.status === 401 || err.status === 403 || err.status === 404)) && c < 1,
  });

  const handleShare = async (url: string) => {
    const abs = `${window.location.origin}${url}`;
    try {
      if (navigator.share) {
        await navigator.share({ title: 'TFI Yuvatha', text: liveD.getText('result.storyChallenge', DIALOGUES.result.storyChallenge), url: abs });
        return;
      }
      await navigator.clipboard.writeText(abs);
      setCopied(true);
      window.setTimeout(() => setCopied(false), 2000);
    } catch {
      setCopied(false);
    }
  };

  const res = q.data;
  const err = q.error instanceof ApiError ? q.error : null;

  const isWin = res?.outcome === 'WIN' || res?.outcome === 'FORFEIT_WIN';
  const isDraw = res?.outcome === 'DRAW';
  const scoreDiff = res ? Math.abs(res.me.score - res.rival.score) : 0;
  // Breaking News appears for BIG WINS ONLY (>= 100 pt margin or perfect 5/5).
  const isBigWin = Boolean(res && isWin && (res.me.score - res.rival.score >= 100 || res.me.correctCount === 5));

  const dialogue = !res
    ? null
    : isDraw
      ? null
      : isWin
        ? res.me.correctCount === 5 && res.me.score >= 700
          ? { text: liveD.getText('result.perfect', DIALOGUES.result.perfect.text), movie: liveD.getMovie('result.perfect', DIALOGUES.result.perfect.movie) }
          : scoreDiff <= 50
            ? { text: liveD.getText('result.narrowWin', DIALOGUES.result.narrowWin.text) }
            : { text: liveD.getText('result.win', DIALOGUES.result.win.text), movie: liveD.getMovie('result.win', DIALOGUES.result.win.movie) }
        : scoreDiff <= 50
          ? { text: liveD.getText('result.narrowLoss', DIALOGUES.result.narrowLoss.text) }
          : { text: liveD.getText('result.loss', DIALOGUES.result.loss.text) };

  // Build Cinema Report Card using ONLY categories that had questions in this battle.
  const categoryStats = res
    ? CAT_ORDER.map((cat) => {
        const items = res.answerReview.filter((r) => r.category === cat);
        if (items.length === 0) return null;
        const correct = items.filter((r) => r.isCorrect).length;
        const pts = items.reduce((a, r) => a + r.pointsAwarded, 0);
        return { cat, total: items.length, correct, pts };
      }).filter((x): x is NonNullable<typeof x> => x !== null)
    : [];

  return (
    <PosterScreen variant="cream" showNav>
      <header className="bg-light-card border-b-2 border-ink-brown px-gutter-md py-gutter-xs flex items-center justify-between gap-gutter-sm">
        <div className="flex items-center gap-gutter-xs">
          <Link
            to="/profile"
            className="min-h-[38px] min-w-[38px] bg-cream border-2 border-ink-brown inline-flex items-center justify-center shrink-0"
            aria-label="Back to Profile"
          >
            <BackIcon className="w-4 h-4" />
          </Link>
          <span className="bg-ink-brown text-light-card px-gutter-xs py-[2px] font-label text-[10px] font-bold uppercase">
            CLIMAX REPORT
          </span>
        </div>
        <span className="font-label text-[10px] font-bold uppercase text-muted-ink">
          {res ? res.finishReason.replace('_', ' ') : 'RESULT'}
        </span>
      </header>

      <main className="flex-1 px-gutter-md py-gutter-md flex flex-col gap-gutter-md">
        {q.isLoading && (
          <div className="bg-light-card border-2 border-ink-brown p-gutter-lg text-center font-label text-label-sm uppercase">
            LOADING REPORT...
          </div>
        )}

        {err && (
          <TicketCard thick className="p-gutter-lg text-center flex flex-col gap-gutter-md">
            <h1 className="font-headline text-headline-md uppercase text-poster-red">
              {err.status === 403 ? 'PRIVATE REVIEW' : err.status === 401 ? 'SIGN IN REQUIRED' : 'RESULT UNAVAILABLE'}
            </h1>
            <p className="font-body text-body-md text-muted-ink">
              {err.status === 403
                ? 'Only the two players in this battle may open the answer review.'
                : err.message}
            </p>
            <Link
              to="/"
              className="min-h-[46px] bg-mustard text-on-mustard border-2 border-ink-brown font-headline text-headline-sm uppercase inline-flex items-center justify-center"
            >
              HOME
            </Link>
          </TicketCard>
        )}

        {res && (
          <>
            {/* Mustard / Red / Teal Outcome Banner matching 06 */}
            <TicketCard
              thick
              bgClass={
                isDraw
                  ? 'bg-cream text-ink-brown'
                  : isWin
                    ? 'bg-mustard text-on-mustard'
                    : 'bg-poster-red text-on-poster-red'
              }
              className="p-gutter-md flex flex-col gap-gutter-sm text-center"
            >
              <h1 className="font-headline text-display-lg uppercase leading-none">
                {isDraw ? 'DRAW!' : isWin ? 'VICTORY!' : 'DEFEAT'}
              </h1>

              {dialogue && (
                <div className="bg-light-card text-ink-brown border-2 border-ink-brown p-gutter-xs flex items-center gap-gutter-sm text-left">
                  <img
                    src={isWin ? whistlingFan : cryingFan}
                    alt=""
                    className="w-11 h-11 object-cover border border-ink-brown shrink-0"
                  />
                  <div className="min-w-0">
                    <p className="font-body text-body-md font-bold leading-tight">{dialogue.text}</p>
                    {'movie' in dialogue && typeof dialogue.movie === 'string' && dialogue.movie && (
                      <p className="font-label text-[10px] font-bold uppercase text-muted-ink">{dialogue.movie}</p>
                    )}
                  </div>
                </div>
              )}

              <div className="grid grid-cols-[1fr_auto_1fr] items-center gap-2 pt-1">
                <div className="min-w-0">
                  <p className="font-label text-[10px] font-bold uppercase truncate opacity-90">
                    {res.me.heroName}
                  </p>
                  <p className="font-headline text-display-lg tabular-nums leading-none">{res.me.score}</p>
                </div>
                <span className="font-headline text-headline-sm uppercase">VS</span>
                <div className="min-w-0">
                  <p className="font-label text-[10px] font-bold uppercase truncate opacity-90">
                    {res.rival.isBot ? 'BOT' : res.rival.heroName}
                  </p>
                  <p className="font-headline text-display-lg tabular-nums leading-none">{res.rival.score}</p>
                </div>
              </div>
            </TicketCard>

            {/* BREAKING NEWS Banner + Ticker — BIG WINS ONLY */}
            {isBigWin && (
              <section className="bg-poster-red text-on-poster-red border-[3px] border-ink-brown ink-shadow flex flex-col">
                <div className="px-gutter-sm py-gutter-xs flex items-center justify-between gap-2 border-b-2 border-ink-brown">
                  <span className="bg-mustard text-on-mustard border border-ink-brown px-1.5 py-[1px] font-headline text-[15px] uppercase leading-none">
                    BREAKING NEWS
                  </span>
                  <span className="bg-ink-brown text-light-card px-1.5 py-[2px] font-label text-[9px] font-bold uppercase">
                    TFI YUVATHA RESULT
                  </span>
                </div>
                <p className="px-gutter-sm py-gutter-xs font-headline text-headline-sm uppercase leading-tight">
                  {liveD.getText('result.breakingTemplate', DIALOGUES.result.breakingTemplate).replace('[username]', res.me.handle)}
                </p>
                <div className="bg-ink-brown text-mustard px-gutter-sm py-1 font-label text-[10px] font-bold uppercase">
                  TICKER: {liveD.getText('result.breakingTicker', DIALOGUES.result.breakingTicker)}
                </div>
              </section>
            )}

            {/* 2x2 Cinema Report Card — ONLY Categories That Had Questions */}
            {categoryStats.length > 0 && (
              <TicketCard thick className="p-gutter-md flex flex-col gap-gutter-sm">
                <div className="flex items-center justify-between gap-2">
                  <h2 className="font-headline text-headline-sm uppercase leading-none">
                    CINEMA REPORT CARD
                  </h2>
                  <span className="bg-deep-teal text-on-deep-teal px-1.5 py-[2px] font-label text-[9px] font-bold uppercase">
                    SHAREABLE
                  </span>
                </div>

                <div className="grid grid-cols-2 gap-gutter-xs">
                  {categoryStats.map((c) => (
                    <div key={c.cat} className="bg-cream border-2 border-ink-brown p-gutter-xs">
                      <p className="font-label text-[10px] font-bold uppercase text-muted-ink">
                        {c.cat.replace('_', ' ')}
                      </p>
                      <p className="font-headline text-headline-sm text-deep-teal tabular-nums leading-tight">
                        {c.correct} / {c.total}
                      </p>
                      <p className="font-label text-[10px] font-bold uppercase tabular-nums text-ink-brown">
                        {c.pts} PTS
                      </p>
                    </div>
                  ))}
                </div>

                <div className="border-t-2 border-dashed border-ink-brown pt-gutter-xs">
                  <p className="font-label text-[10px] font-bold uppercase text-muted-ink">REMARK</p>
                  <p className="font-body text-body-md font-bold text-ink-brown">{liveD.getText('result.reportRemark', DIALOGUES.result.reportRemark)}</p>
                </div>

                <div className="bg-poster-red text-on-poster-red border-2 border-ink-brown p-gutter-sm flex items-center justify-between gap-2">
                  <span className="font-label text-[10px] font-bold uppercase">
                    {res.pointsCounted ? 'POINTS ADDED TO HERO' : CAP_LABELS[res.capReason ?? 'unranked'] ?? 'NOT RANKED'}
                  </span>
                  <div className="text-right shrink-0">
                    <p className="font-headline text-headline-sm tabular-nums leading-none">
                      {res.pointsCounted ? `+${res.pointsAwarded} PTS` : '0 PTS'}
                    </p>
                    <p className="font-label text-[10px] font-bold uppercase">{res.me.heroName}</p>
                  </div>
                </div>

                <p className="font-label text-[10px] font-bold uppercase text-center text-muted-ink tabular-nums">
                  ROUND SUM: {res.roundSum} • XP: +{res.xpAwarded}
                  {res.badgesEarned.length > 0 ? ` • BADGE: ${res.badgesEarned.map((b) => b.replace(/_/g, ' ')).join(', ')}` : ''}
                </p>
              </TicketCard>
            )}

            {/* Action Buttons matching 06 */}
            <section className="flex flex-col gap-gutter-xs">
              <button
                type="button"
                onClick={() => handleShare(res.shareImageUrl)}
                className="min-h-[46px] w-full bg-mustard text-on-mustard border-2 border-ink-brown ink-shadow-sm font-label text-label-sm uppercase"
              >
                {copied ? 'SHARE LINK COPIED' : 'SHARE RESULT'}
              </button>
              <div className="grid grid-cols-2 gap-gutter-xs">
                <Link
                  to={`/battle/${res.battleId}`}
                  className="min-h-[44px] bg-poster-red text-on-poster-red border-2 border-ink-brown font-label text-[11px] font-bold uppercase inline-flex items-center justify-center text-center px-1"
                >
                  {liveD.getText('result.rematchCta', DIALOGUES.result.rematchCta)}
                </Link>
                <Link
                  to="/matchmaking"
                  className="min-h-[44px] bg-light-card text-ink-brown border-2 border-ink-brown font-label text-[11px] font-bold uppercase inline-flex items-center justify-center"
                >
                  PLAY AGAIN
                </Link>
              </div>
              <Link
                to="/rankings"
                className="min-h-[42px] w-full bg-cream text-ink-brown border-2 border-ink-brown font-label text-[11px] font-bold uppercase inline-flex items-center justify-center"
              >
                LEADERBOARD
              </Link>
            </section>

            {/* Dotted Question Review matching 06 */}
            <TicketCard className="p-gutter-md flex flex-col gap-gutter-xs">
              <h2 className="font-headline text-headline-sm uppercase leading-none">QUESTION REVIEW</h2>
              <div className="flex flex-col divide-y divide-dashed divide-ink-brown mt-1">
                {res.answerReview.map((item) => (
                  <div key={item.round} className="py-gutter-xs flex items-start justify-between gap-2">
                    <div className="min-w-0 flex-1">
                      <p className="font-label text-[11px] font-bold uppercase leading-tight break-words">
                        Q{item.round}{item.multiplier === 2 ? ' (2X)' : ''} • {item.prompt}
                      </p>
                      <p className="font-body text-[11px] text-muted-ink mt-0.5">
                        Ans: {item.correctOption} • You: {item.myChoice || 'NONE'} • Rival: {item.rivalChoice || 'NONE'}
                      </p>
                    </div>
                    <span
                      className={`px-1.5 py-0.5 border border-ink-brown font-label text-[10px] font-bold uppercase tabular-nums shrink-0 ${
                        item.isCorrect ? 'bg-deep-teal text-on-deep-teal' : 'bg-poster-red text-on-poster-red'
                      }`}
                    >
                      {item.isCorrect ? `+${item.pointsAwarded}` : 'MISS'}
                    </span>
                  </div>
                ))}
              </div>
            </TicketCard>

            {/* Bold Red 9:16 Story Card Preview (Server-Rendered PNG w/ Anton & Hind Guntur) */}
            <section className="flex flex-col gap-gutter-xs">
              <div className="flex items-baseline justify-between">
                <h2 className="font-headline text-headline-sm uppercase">9:16 STORY CARD</h2>
                <span className="font-label text-[10px] font-bold uppercase text-muted-ink">READY TO POST</span>
              </div>
              <div className="border-[3px] border-ink-brown ink-shadow bg-poster-red p-2 flex flex-col items-center gap-2">
                <img
                  src={res.shareImageUrl}
                  alt="9:16 Story Card share image"
                  className="w-full max-w-[260px] border-2 border-ink-brown"
                />
                <a
                  href={res.shareImageUrl}
                  download={`tfi-yuvatha-${res.battleId.slice(0, 8)}.png`}
                  className="min-h-[42px] w-full bg-mustard text-on-mustard border-2 border-ink-brown font-label text-label-sm uppercase inline-flex items-center justify-center"
                >
                  DOWNLOAD 9:16 PNG
                </a>
              </div>
            </section>
          </>
        )}
      </main>
    </PosterScreen>
  );
}