import { useQuery } from '@tanstack/react-query';
import { useState } from 'react';
import whistlingFan from '../assets/whistling_fan.jpg';
import { ArchPodium } from '../components/ArchPodium';
import { PosterScreen } from '../components/PosterScreen';
import { DIALOGUES } from '../data/dialogues';
import { useLiveDialogues } from '../lib/liveDialogues';
import { api, type RankingsTab } from '../lib/api';
import { getAvatarSrc } from '../lib/avatars';

const HERO_TABS: { key: RankingsTab; label: string }[] = [
  { key: 'knowledge', label: 'Fan Knowledge' },
  { key: 'power', label: 'Fan Power' },
  { key: 'weekly', label: 'Weekly' },
  { key: 'monthly', label: 'Monthly' },
];

export function RankingsPage() {
  const [tab, setTab] = useState<RankingsTab>('knowledge');
  const PAGE_SIZE = 10;
  const [visibleTotal, setVisibleTotal] = useState(PAGE_SIZE);
  const liveD = useLiveDialogues();

  const q = useQuery({
    queryKey: ['rankings', tab],
    queryFn: () => api.getRankings(tab),
  });

  const data = q.data;
  const isHeroTab = tab === 'knowledge' || tab === 'power' || tab === 'weekly' || tab === 'monthly';
  const heroes = data?.heroes ?? [];
  const topHero = heroes.length > 0 ? heroes[0] : null;
  const restHeroes = heroes.slice(3);
  const showChant =
    isHeroTab &&
    !data?.isEmpty &&
    topHero &&
    (tab === 'knowledge' ? topHero.qualified : topHero.points > 0);

  return (
    <PosterScreen variant="cream" showNav>
      <header className="bg-poster-red text-on-poster-red border-b-2 border-ink-brown px-gutter-md py-gutter-sm flex items-center justify-between gap-gutter-sm">
        <span className="font-label text-label-sm uppercase tracking-wider">BOX OFFICE REPORT</span>
        <span className="bg-ink-brown text-light-card px-gutter-xs py-[2px] font-label text-[10px] font-bold uppercase">
          {tab === 'weekly' ? 'MON 00:00 IST' : tab === 'monthly' ? 'MONTHLY IST' : 'SAVED FANS'}
        </span>
      </header>

      <main className="flex-1 px-gutter-md py-gutter-md flex flex-col gap-gutter-md">
        <section className="flex flex-col gap-gutter-xs">
          <h1 className="font-headline text-display-lg uppercase text-ink-brown leading-none">
            WHO RULES TFI?
          </h1>
          <p className="font-body text-body-md text-muted-ink">
            {tab === 'knowledge'
              ? 'Knowledge rank depends on accuracy, not fan count. 200 saved answers required.'
              : 'Totals derive strictly from saved accounts in the score ledger.'}
          </p>
        </section>

        <nav aria-label="Ranking tabs" className="grid grid-cols-2 border-2 border-ink-brown ink-shadow-sm">
          {HERO_TABS.map((t, i) => (
            <button
              key={t.key}
              type="button"
              onClick={() => setTab(t.key)}
              className={`min-h-[44px] px-gutter-xs font-label text-label-sm uppercase border-ink-brown ${
                i % 2 === 0 ? 'border-r-2' : ''
              } ${i < 2 ? 'border-b-2' : ''} ${
                tab === t.key ? 'bg-mustard text-on-mustard' : 'bg-light-card text-ink-brown'
              }`}
            >
              {t.label}
            </button>
          ))}
        </nav>

        <div className="grid grid-cols-2 gap-gutter-xs">
          <button
            type="button"
            onClick={() => setTab('players')}
            className={`min-h-[40px] border-2 border-ink-brown font-label text-[11px] font-bold uppercase ${
              tab === 'players' ? 'bg-deep-teal text-on-deep-teal ink-shadow-sm' : 'bg-cream text-ink-brown'
            }`}
          >
            TOP PLAYERS
          </button>
          <button
            type="button"
            onClick={() => setTab('studio')}
            className={`min-h-[40px] border-2 border-ink-brown font-label text-[11px] font-bold uppercase ${
              tab === 'studio' ? 'bg-deep-teal text-on-deep-teal ink-shadow-sm' : 'bg-cream text-ink-brown'
            }`}
          >
            STUDIO RANK
          </button>
        </div>

        {q.isLoading && (
          <div className="bg-light-card border-2 border-ink-brown p-gutter-lg text-center font-label text-label-sm uppercase">
            LOADING RANKINGS...
          </div>
        )}

        {q.isError && (
          <div role="alert" className="bg-light-card border-2 border-ink-brown ink-shadow p-gutter-lg text-center flex flex-col gap-gutter-sm">
            <p className="font-body text-body-lg font-bold">{liveD.getText('rankingsOffline', DIALOGUES.rankingsOffline)}</p>
            <button
              type="button"
              onClick={() => q.refetch()}
              className="min-h-[48px] bg-mustard text-on-mustard border-2 border-ink-brown font-headline text-headline-sm uppercase"
            >
              RETRY
            </button>
          </div>
        )}

        {!q.isLoading && !q.isError && data && isHeroTab && (
          <>
            <ArchPodium heroes={heroes} metric={tab === 'knowledge' ? 'knowledge' : 'points'} />

            {showChant ? (
              <section className="bg-light-card border-2 border-ink-brown ink-shadow-sm p-gutter-sm flex items-center gap-gutter-sm">
                <img src={whistlingFan} alt="" className="w-12 h-12 object-cover border-2 border-ink-brown shrink-0" />
                <div>
                  <p className="font-body text-body-lg font-bold text-ink-brown">{liveD.getText('rankOneChant', DIALOGUES.rankOneChant.text)}</p>
                  <p className="font-label text-[11px] uppercase text-muted-ink">{liveD.getMovie('rankOneChant', DIALOGUES.rankOneChant.movie)}</p>
                </div>
              </section>
            ) : (
              <p className="bg-cream border-2 border-dashed border-ink-brown p-gutter-sm text-center font-body text-[12px] text-muted-ink">
                {tab === 'knowledge'
                  ? 'No saved-fan answers recorded yet. Each hero needs 200 answers to show accuracy.'
                  : `No ranked battle points recorded yet for this period. Showing real zeros for all ${heroes.length} heroes.`}
              </p>
            )}

            <section aria-label={`Heroes ranked 4 to ${heroes.length}`} className="flex flex-col gap-gutter-xs">
              {restHeroes.slice(0, Math.max(0, visibleTotal - 3)).map((h) => {
                const isKnowledge = tab === 'knowledge';
                const pct = Math.min(100, Math.round((h.answeredCount / h.requiredAnswers) * 100));
                return (
                  <article
                    key={h.heroId}
                    className="bg-light-card border-2 border-ink-brown ink-shadow-sm p-gutter-sm flex items-center gap-gutter-sm"
                  >
                    <span className="font-headline text-headline-sm tabular-nums w-8 shrink-0 text-ink-brown">
                      {String(h.rank).padStart(2, '0')}
                    </span>
                    <div className="min-w-0 flex-1">
                      <p className="font-headline text-[19px] uppercase leading-tight truncate">{h.name}</p>
                      {isKnowledge ? (
                        <>
                          <div className="h-1.5 bg-cream border border-ink-brown mt-1 overflow-hidden">
                            <div className="h-full bg-deep-teal" style={{ width: `${pct}%` }} />
                          </div>
                          <p className="font-label text-[10px] font-bold uppercase text-muted-ink tabular-nums mt-0.5">
                            {h.qualified ? `${h.answeredCount} answers` : `${h.answeredCount}/${h.requiredAnswers} answers`}
                          </p>
                        </>
                      ) : h.epithet ? (
                        <p className="font-label text-[10px] font-bold uppercase text-muted-ink truncate">
                          {h.epithet}
                        </p>
                      ) : null}
                    </div>
                    <div className="text-right shrink-0">
                      <p className="font-headline text-headline-sm tabular-nums leading-none">
                        {isKnowledge
                          ? h.qualified && h.accuracyPct !== null
                            ? `${h.accuracyPct}%`
                            : '--'
                          : h.points}
                      </p>
                      <p className="font-label text-[10px] font-bold uppercase text-muted-ink">
                        {isKnowledge ? 'ACC' : 'PTS'}
                      </p>
                    </div>
                  </article>
                );
              })}
            </section>
            {heroes.length > PAGE_SIZE && (
              <button
                type="button"
                onClick={() => {
                  const rem = heroes.length - visibleTotal;
                  if (rem > 0) {
                    setVisibleTotal((v) => v + PAGE_SIZE);
                  } else {
                    setVisibleTotal(PAGE_SIZE);
                    window.scrollTo({ top: 0, behavior: 'smooth' });
                  }
                }}
                className="min-h-[46px] w-full bg-light-card text-ink-brown border-2 border-ink-brown ink-shadow-sm font-headline text-headline-sm uppercase active:translate-x-[1px] active:translate-y-[1px]"
              >
                {heroes.length > visibleTotal
                  ? `SEE MORE (+${Math.min(PAGE_SIZE, heroes.length - visibleTotal)})`
                  : 'SHOW LESS'}
              </button>
            )}
          </>
        )}

        {!q.isLoading && !q.isError && data && tab === 'players' && (
          <section aria-label="Top players" className="flex flex-col gap-gutter-sm">
            {(data.players ?? []).length === 0 ? (
              <div className="bg-light-card border-2 border-ink-brown p-gutter-lg text-center">
                <p className="font-body text-body-md text-muted-ink">
                  No saved players have earned ranked points yet.
                </p>
              </div>
            ) : (
              (data.players ?? []).map((p) => (
                <article
                  key={`${p.rank}-${p.handle}`}
                  className="bg-light-card border-2 border-ink-brown ink-shadow-sm p-gutter-sm flex items-center gap-gutter-sm"
                >
                  <span className="font-headline text-headline-sm tabular-nums w-8 shrink-0">
                    {String(p.rank).padStart(2, '0')}
                  </span>
                  <img
                    src={getAvatarSrc(p.avatarKey)}
                    alt={p.handle}
                    className="w-10 h-10 object-cover border-2 border-ink-brown shrink-0"
                  />
                  <div className="min-w-0 flex-1">
                    <p className="font-headline text-label-lg uppercase truncate">{p.handle}</p>
                    <p className="font-label text-[11px] uppercase text-muted-ink truncate">
                      {p.heroMonogram} • LVL {p.level}
                    </p>
                  </div>
                  <div className="text-right shrink-0">
                    <p className="font-headline text-headline-sm tabular-nums leading-none">{p.points}</p>
                    <p className="font-label text-[10px] font-bold uppercase">PTS</p>
                  </div>
                </article>
              ))
            )}
          </section>
        )}

        {!q.isLoading && !q.isError && data && tab === 'studio' && (
          <section aria-label="Studio rankings" className="flex flex-col gap-gutter-sm">
            {(data.players ?? []).length === 0 ? (
              <div className="bg-light-card border-2 border-ink-brown p-gutter-lg text-center flex flex-col gap-gutter-xs">
                <p className="font-headline text-headline-sm uppercase">STUDIO RANKINGS</p>
                <p className="font-body text-body-md text-muted-ink">
                  Separate from Fanbase War. No saved creators have earned Studio points yet.
                </p>
              </div>
            ) : (
              (data.players ?? []).map((p) => (
                <article
                  key={`${p.rank}-${p.handle}`}
                  className="bg-light-card border-2 border-ink-brown ink-shadow-sm p-gutter-sm flex items-center gap-gutter-sm"
                >
                  <span className="font-headline text-headline-sm tabular-nums w-8 shrink-0">
                    {String(p.rank).padStart(2, '0')}
                  </span>
                  <img
                    src={getAvatarSrc(p.avatarKey)}
                    alt={p.handle}
                    className="w-10 h-10 object-cover border-2 border-ink-brown shrink-0"
                  />
                  <div className="min-w-0 flex-1">
                    <p className="font-headline text-label-lg uppercase truncate">{p.handle}</p>
                    <p className="font-label text-[11px] uppercase text-muted-ink truncate">
                      {p.heroMonogram} • STUDIO
                    </p>
                  </div>
                  <div className="text-right shrink-0">
                    <p className="font-headline text-headline-sm tabular-nums leading-none">{p.points}</p>
                    <p className="font-label text-[10px] font-bold uppercase">PTS</p>
                  </div>
                </article>
              ))
            )}
          </section>
        )}
      </main>
    </PosterScreen>
  );
}