import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';
import { Link } from 'react-router-dom';
import { BackIcon } from '../components/Icons';
import { MobileShell } from '../components/MobileShell';
import { api, ApiError, type DailySessionResponse } from '../lib/api';

export function DailyRoundPage() {
  const qc = useQueryClient();
  const [session, setSession] = useState<DailySessionResponse | null>(null);
  const [lastReveal, setLastReveal] = useState<DailySessionResponse['answers'][number] | null>(null);
  const [errMsg, setErrMsg] = useState('');

  const meQuery = useQuery({
    queryKey: ['me'],
    queryFn: api.getMe,
    retry: (c, err) => !(err instanceof ApiError && err.status === 401) && c < 1,
  });

  const statusQuery = useQuery({
    queryKey: ['dailyStatus'],
    queryFn: api.getDailyStatus,
    enabled: Boolean(meQuery.data),
  });

  const startMut = useMutation({
    mutationFn: api.startDaily,
    onSuccess: (data) => {
      setErrMsg('');
      setLastReveal(null);
      setSession(data);
    },
    onError: (err) => setErrMsg(err instanceof ApiError ? err.message : 'Could not start daily show.'),
  });

  const ansMut = useMutation({
    mutationFn: (opt: 'A' | 'B' | 'C' | 'D') =>
      api.answerDaily(session!.attemptId, session!.currentIndex, opt),
    onSuccess: async (data) => {
      setErrMsg('');
      setSession(data);
      const latest = data.answers[data.answers.length - 1] ?? null;
      setLastReveal(latest);
      if (data.status === 'completed') {
        await Promise.all([
          qc.invalidateQueries({ queryKey: ['dailyStatus'] }),
          qc.invalidateQueries({ queryKey: ['me'] }),
          qc.invalidateQueries({ queryKey: ['home'] }),
        ]);
      }
    },
    onError: (err) => setErrMsg(err instanceof ApiError ? err.message : 'Answer rejected.'),
  });

  const unauth = meQuery.error instanceof ApiError && meQuery.error.status === 401;
  const ds = statusQuery.data;

  return (
    <MobileShell>
      <header className="bg-ink-brown text-light-card border-b-2 border-ink-brown px-gutter-md py-gutter-sm flex items-center justify-between gap-gutter-sm">
        <Link
          to="/"
          className="min-h-[44px] min-w-[44px] bg-light-card text-ink-brown border-2 border-ink-brown inline-flex items-center justify-center shrink-0"
          aria-label="Back to Home"
        >
          <BackIcon className="w-5 h-5" />
        </Link>
        <span className="font-headline text-headline-sm uppercase text-mustard truncate">FIRST DAY FIRST SHOW</span>
      </header>

      <main className="flex-1 px-gutter-md py-gutter-lg flex flex-col gap-gutter-md">
        <div className="bg-mustard text-on-mustard border-2 border-ink-brown p-gutter-sm text-center font-label text-label-sm uppercase">
          0 POINTS • 0 XP • STREAK &amp; BADGE ONLY (RESETS 06:00 IST)
        </div>

        {unauth && (
          <section className="bg-light-card border-2 border-ink-brown ink-shadow p-gutter-lg text-center flex flex-col gap-gutter-md">
            <h1 className="font-headline text-headline-md uppercase">PICK A HERO FIRST</h1>
            <Link
              to="/heroes"
              className="min-h-[48px] bg-mustard text-on-mustard border-2 border-ink-brown font-headline text-headline-sm uppercase inline-flex items-center justify-center"
            >
              PICK YOUR HERO
            </Link>
          </section>
        )}

        {errMsg && (
          <p role="alert" className="bg-poster-red text-on-poster-red border-2 border-ink-brown p-gutter-sm font-label text-label-sm uppercase">
            {errMsg}
          </p>
        )}

        {!unauth && !session && ds && (
          <section className="bg-light-card border-[3px] border-ink-brown ink-shadow p-gutter-lg flex flex-col gap-gutter-md text-center">
            <p className="font-label text-label-sm uppercase text-deep-teal">DATE: {ds.istDate}</p>
            <p className="font-headline text-display-lg uppercase leading-none tabular-nums">
              {ds.streak} DAY{ds.streak === 1 ? '' : 'S'}
            </p>
            <p className="font-body text-body-md text-muted-ink">
              Complete 7 days in a row to unlock the First Day First Show badge.
            </p>
            <div className="h-3 bg-cream border-2 border-ink-brown overflow-hidden">
              <div className="h-full bg-deep-teal" style={{ width: `${Math.min(100, (ds.streak / 7) * 100)}%` }} />
            </div>
            {ds.completed ? (
              <div className="bg-deep-teal text-on-deep-teal border-2 border-ink-brown p-gutter-md">
                <p className="font-headline text-headline-sm uppercase">TODAY&apos;S SHOW DONE</p>
                <p className="font-body text-body-md tabular-nums mt-1">{ds.correctCount}/5 correct</p>
              </div>
            ) : (
              <button
                type="button"
                disabled={startMut.isPending}
                onClick={() => startMut.mutate()}
                className="min-h-[52px] w-full bg-mustard text-on-mustard border-2 border-ink-brown ink-shadow-sm font-headline text-headline-sm uppercase disabled:opacity-50"
              >
                {startMut.isPending ? 'LOADING...' : ds.status === 'active' ? 'RESUME SHOW' : 'START 5 QUESTIONS'}
              </button>
            )}
          </section>
        )}

        {session && session.status === 'active' && session.question && (
          <section className="flex flex-col gap-gutter-md">
            {lastReveal && (
              <div
                className={`border-2 border-ink-brown p-gutter-sm text-center font-label text-label-sm uppercase ${
                  lastReveal.isCorrect ? 'bg-deep-teal text-on-deep-teal' : 'bg-poster-red text-on-poster-red'
                }`}
              >
                Q{lastReveal.index + 1}: {lastReveal.isCorrect ? 'CORRECT' : `WRONG (ANS: ${lastReveal.correctOption})`} • {lastReveal.film}
              </div>
            )}
            <div className="bg-light-card border-2 border-ink-brown ink-shadow p-gutter-md flex flex-col gap-gutter-sm">
              <div className="flex items-center justify-between">
                <span className="bg-ink-brown text-light-card px-gutter-xs py-[2px] font-label text-[11px] font-bold uppercase">
                  Q{session.currentIndex + 1}/{session.total} • {session.question.category}
                </span>
                {session.question.isTest && (
                  <span className="bg-mustard text-on-mustard border border-ink-brown px-gutter-xs py-[2px] font-label text-[10px] font-bold uppercase">
                    TEST
                  </span>
                )}
              </div>
              <h2 className="font-title text-title-lg text-ink-brown">{session.question.prompt}</h2>
            </div>

            <div className="flex flex-col gap-gutter-sm">
              {session.question.options.map((opt) => (
                <button
                  key={opt.key}
                  type="button"
                  disabled={ansMut.isPending}
                  onClick={() => ansMut.mutate(opt.key)}
                  className="min-h-[52px] w-full bg-light-card text-ink-brown border-2 border-ink-brown ink-shadow-sm px-gutter-md py-gutter-sm flex items-center gap-gutter-sm text-left disabled:opacity-50"
                >
                  <span className="w-7 h-7 bg-ink-brown text-light-card font-label text-label-lg inline-flex items-center justify-center shrink-0">
                    {opt.key}
                  </span>
                  <span className="font-body text-body-lg font-bold break-words">{opt.text}</span>
                </button>
              ))}
            </div>
          </section>
        )}

        {session && session.status === 'completed' && (
          <section className="bg-light-card border-[3px] border-ink-brown ink-shadow p-gutter-lg text-center flex flex-col gap-gutter-md">
            <h2 className="font-headline text-display-lg uppercase text-deep-teal leading-none">
              {session.correctCount}/{session.total}
            </h2>
            <p className="font-label text-label-sm uppercase">
              STREAK: {session.streak} DAY{session.streak === 1 ? '' : 'S'}
              {session.badgeUnlocked ? ' • BADGE UNLOCKED!' : ''}
            </p>
            <p className="font-body text-body-md text-muted-ink">
              Zero ranking points and zero XP added. Come back after 06:00 IST tomorrow.
            </p>
            <Link
              to="/"
              className="min-h-[48px] bg-mustard text-on-mustard border-2 border-ink-brown font-headline text-headline-sm uppercase inline-flex items-center justify-center"
            >
              HOME
            </Link>
          </section>
        )}
      </main>
    </MobileShell>
  );
}