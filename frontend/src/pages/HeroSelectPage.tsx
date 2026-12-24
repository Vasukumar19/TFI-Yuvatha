import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import shockedUncle from '../assets/shocked_uncle.jpg';
import { BackIcon } from '../components/Icons';
import { MobileShell } from '../components/MobileShell';
import { DIALOGUES } from '../data/dialogues';
import { useLiveDialogues } from '../lib/liveDialogues';
import { api, ApiError, type Hero } from '../lib/api';

function formatFanCount(n: number): string {
  if (n >= 1000) return `${(n / 1000).toFixed(1)}K Fans`;
  return `${n} Fans`;
}

function formatCooldownDate(iso: string | null): string {
  if (!iso) return '';
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return '';
  return d.toLocaleDateString(undefined, { month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit' });
}

export function HeroSelectPage() {
  const qc = useQueryClient();
  const liveD = useLiveDialogues();

  const heroesQuery = useQuery({
    queryKey: ['heroes'],
    queryFn: api.listHeroes,
    staleTime: 5 * 60_000,
  });

  const meQuery = useQuery({
    queryKey: ['me'],
    queryFn: api.getMe,
    retry: (count, err) => {
      if (err instanceof ApiError && err.status === 401) return false;
      return count < 1;
    },
  });

  const user = meQuery.data ?? null;
  const isGuestOnboarding =
    !meQuery.isLoading && (meQuery.isError ? meQuery.error instanceof ApiError && meQuery.error.status === 401 : !user);

  const [selectedId, setSelectedId] = useState<string>('');
  const [nickname, setNickname] = useState<string>('');
  const [formError, setFormError] = useState<string>('');
  const [formSuccess, setFormSuccess] = useState<string>('');
  const PAGE_SIZE = 10;
  const [visibleLimit, setVisibleLimit] = useState(PAGE_SIZE);

  const heroes: Hero[] = heroesQuery.data?.heroes ?? [];
  const selectedIndex = heroes.findIndex((h) => h.id === selectedId);
  const minLimitForSelected = selectedIndex >= 0 ? Math.ceil((selectedIndex + 1) / PAGE_SIZE) * PAGE_SIZE : PAGE_SIZE;
  const effectiveLimit = Math.max(visibleLimit, minLimitForSelected);
  const visibleHeroes = heroes.slice(0, effectiveLimit);
  const remainingCount = Math.max(0, heroes.length - visibleHeroes.length);
  const nextBatchCount = Math.min(PAGE_SIZE, remainingCount);

  useEffect(() => {
    if (selectedId) return;
    if (user?.selectedHero?.id) {
      setSelectedId(user.selectedHero.id);
    } else if (heroes.length > 0) {
      setSelectedId(heroes[0].id);
    }
  }, [heroes, selectedId, user]);

  const selectedHero = heroes.find((h) => h.id === selectedId) ?? null;

  const createGuestMutation = useMutation({
    mutationFn: () => api.createGuest(nickname.trim(), selectedId),
    onSuccess: async () => {
      setFormError('');
      setFormSuccess('Hero selected.');
      await Promise.all([
        qc.invalidateQueries({ queryKey: ['me'] }),
        qc.invalidateQueries({ queryKey: ['heroes'] }),
        qc.invalidateQueries({ queryKey: ['home'] }),
      ]);
    },
    onError: (err) => {
      setFormSuccess('');
      setFormError(err instanceof ApiError ? err.message : 'Could not create your fan pass.');
    },
  });

  const changeHeroMutation = useMutation({
    mutationFn: () => api.changeHero(selectedId),
    onSuccess: async () => {
      setFormError('');
      setFormSuccess('Hero updated.');
      await Promise.all([
        qc.invalidateQueries({ queryKey: ['me'] }),
        qc.invalidateQueries({ queryKey: ['heroes'] }),
        qc.invalidateQueries({ queryKey: ['home'] }),
      ]);
    },
    onError: (err) => {
      setFormSuccess('');
      setFormError(err instanceof ApiError ? err.message : 'Could not update hero.');
    },
  });

  const isBalakrishna = selectedHero?.slug === 'balakrishna';
  const oathText = isBalakrishna
    ? liveD.getText('oathBalakrishna', DIALOGUES.oathBalakrishna.text)
    : liveD.getText('oathTemplate', DIALOGUES.oathTemplate.text).replace('[username]', user?.handle ?? (nickname.trim() || '[username]'));

  const cooldownBlocked = Boolean(user && !user.canChangeHero && user.selectedHero?.id !== selectedId);
  const busy = createGuestMutation.isPending || changeHeroMutation.isPending;

  const handleSubmit = () => {
    setFormError('');
    setFormSuccess('');
    if (!selectedId) {
      setFormError('Pick a hero cut-out first.');
      return;
    }
    if (isGuestOnboarding) {
      if (nickname.trim().length < 3 || nickname.trim().length > 20) {
        setFormError('Nickname must be 3-20 characters (letters, numbers, underscore).');
        return;
      }
      createGuestMutation.mutate();
      return;
    }
    changeHeroMutation.mutate();
  };

  return (
    <MobileShell bottomPaddingClass="pb-[156px]">
      <header className="bg-light-card border-b-2 border-ink-brown px-gutter-md py-gutter-sm flex items-center justify-between gap-gutter-sm">
        <Link
          to="/"
          className="min-h-[48px] min-w-[48px] bg-cream border-2 border-ink-brown ink-shadow-sm inline-flex items-center justify-center shrink-0"
          aria-label="Back to Home"
        >
          <BackIcon className="w-5 h-5" />
        </Link>
        <span className="font-label text-label-sm uppercase bg-poster-red text-on-poster-red border border-ink-brown px-gutter-sm py-gutter-xs truncate">
          PICK YOUR CUT-OUT
        </span>
      </header>

      <main className="flex-1 px-gutter-md pt-gutter-lg pb-gutter-lg flex flex-col gap-gutter-md">
        <section className="flex flex-col gap-gutter-xs">
          <h1 className="font-headline text-headline-lg sm:text-display-lg uppercase text-ink-brown leading-tight">
            WHOM DO YOU REPRESENT?
          </h1>
          <p className="font-body text-body-lg text-muted-ink border-l-4 border-poster-red pl-gutter-md">
            {liveD.getText('heroSelectPrompt', DIALOGUES.heroSelectPrompt)}
          </p>
        </section>

        <section aria-label="Hero oath" className="bg-light-card border-2 border-ink-brown ink-shadow-sm p-gutter-md flex items-center gap-gutter-md">
          <img
            src={shockedUncle}
            alt="Shocked uncle cartoon fan"
            className="w-14 h-14 object-cover border-2 border-ink-brown shrink-0"
          />
          <div className="min-w-0">
            <p className="font-body text-body-lg font-bold text-ink-brown break-words">{oathText}</p>
            {!isBalakrishna && (
              <p className="font-label text-label-sm uppercase text-muted-ink">{liveD.getMovie('oathTemplate', DIALOGUES.oathTemplate.movie)}</p>
            )}
          </div>
        </section>

        {isGuestOnboarding && (
          <section className="bg-mustard text-on-mustard border-2 border-ink-brown ink-shadow-sm p-gutter-md flex flex-col gap-gutter-xs">
            <label htmlFor="nicknameInput" className="font-label text-label-sm uppercase">
              YOUR NICKNAME (NO LOGIN NEEDED)
            </label>
            <input
              id="nicknameInput"
              type="text"
              maxLength={20}
              value={nickname}
              onChange={(e) => setNickname(e.target.value)}
              placeholder="e.g. KukatpallyKing"
              className="w-full min-h-[48px] bg-light-card text-ink-brown border-2 border-ink-brown px-gutter-md font-body text-body-lg"
            />
            <p className="font-body text-body-md text-ink-brown">
              Starts as a Guest pass. Save with Google later to count in public rankings.
            </p>
          </section>
        )}

        {user && !user.canChangeHero && user.heroChangeAvailableAt && (
          <p className="bg-light-card border-2 border-ink-brown px-gutter-md py-gutter-sm font-body text-body-md text-muted-ink">
            Hero lock active. Next change available after{' '}
            <strong className="text-ink-brown">{formatCooldownDate(user.heroChangeAvailableAt)}</strong>.
          </p>
        )}

        {heroesQuery.isLoading && (
          <div className="bg-light-card border-2 border-ink-brown p-gutter-lg text-center font-label text-label-sm uppercase">
            LOADING HEROES...
          </div>
        )}
        {heroesQuery.isError && (
          <div role="alert" className="bg-light-card border-2 border-ink-brown ink-shadow-sm p-gutter-lg flex flex-col gap-gutter-sm text-center">
            <p className="font-body text-body-lg font-bold">{liveD.getText('rankingsOffline', DIALOGUES.rankingsOffline)}</p>
            <button
              type="button"
              onClick={() => heroesQuery.refetch()}
              className="min-h-[48px] w-full bg-mustard text-on-mustard border-2 border-ink-brown font-headline text-headline-sm uppercase"
            >
              RETRY
            </button>
          </div>
        )}

        {!heroesQuery.isLoading && !heroesQuery.isError && (
          <>
          <section aria-label="Hero cut-outs" className="grid grid-cols-2 gap-gutter-sm">
            {visibleHeroes.map((hero) => {
              const isSelected = hero.id === selectedId;
              const orderLabel = `#${String(hero.displayOrder).padStart(2, '0')}`;
              const epithetColor = hero.displayOrder % 2 === 1 ? 'text-poster-red' : 'text-deep-teal';
              return (
                <button
                  key={hero.id}
                  type="button"
                  onClick={() => {
                    setSelectedId(hero.id);
                    setFormError('');
                    setFormSuccess('');
                  }}
                  className={`min-w-0 text-left p-gutter-sm flex flex-col justify-between transition-transform duration-state-change active:translate-x-[2px] active:translate-y-[2px] ${
                    isSelected
                      ? 'bg-mustard text-on-mustard border-[3px] border-ink-brown ink-shadow'
                      : 'bg-light-card text-ink-brown border-2 border-ink-brown ink-shadow-sm'
                  }`}
                >
                  <div className="flex items-center justify-between gap-gutter-xs mb-gutter-xs">
                    <span
                      className={`font-label text-label-sm uppercase px-gutter-xs py-gutter-xs tabular-nums ${
                        isSelected ? 'bg-ink-brown text-light-card' : 'bg-cream border border-ink-brown'
                      }`}
                    >
                      {orderLabel}
                    </span>
                    {isSelected && (
                      <span className="font-label text-[11px] font-bold uppercase bg-poster-red text-on-poster-red border border-ink-brown px-gutter-xs py-gutter-xs">
                        SELECTED
                      </span>
                    )}
                  </div>
                  <div
                    className={`border-2 border-ink-brown rounded-t-full pt-gutter-md pb-gutter-sm px-gutter-xs text-center mb-gutter-xs ${
                      isSelected ? 'bg-light-card' : 'bg-cream'
                    }`}
                  >
                    <span className="font-headline text-headline-md uppercase text-ink-brown">{hero.monogram}</span>
                  </div>
                  <div className="min-w-0">
                    <h2 className="font-headline text-headline-sm uppercase leading-tight truncate">{hero.name}</h2>
                    {hero.epithet && (
                      <p className={`font-label text-[11px] font-bold uppercase truncate ${isSelected ? 'text-ink-brown' : epithetColor}`}>
                        {hero.epithet}
                      </p>
                    )}
                    <p className="font-body text-body-md tabular-nums mt-gutter-xs pt-gutter-xs border-t border-dashed border-ink-brown">
                      {formatFanCount(hero.fanCount)}
                    </p>
                  </div>
                </button>
              );
            })}
          </section>
          {heroes.length > PAGE_SIZE && (
            <button
              type="button"
              onClick={() => {
                if (remainingCount > 0) {
                  setVisibleLimit(effectiveLimit + PAGE_SIZE);
                } else {
                  setVisibleLimit(PAGE_SIZE);
                  window.scrollTo({ top: 0, behavior: 'smooth' });
                }
              }}
              className="min-h-[48px] w-full bg-light-card text-ink-brown border-2 border-ink-brown ink-shadow-sm font-headline text-headline-sm uppercase active:translate-x-[1px] active:translate-y-[1px]"
            >
              {remainingCount > 0
                ? `SEE MORE (+${nextBatchCount})`
                : 'SHOW LESS'}
            </button>
          )}
          </>
        )}
      </main>

      <div className="fixed bottom-14 left-1/2 -translate-x-1/2 w-full max-w-[390px] bg-cream border-t-2 sm:border-x-2 border-ink-brown px-gutter-md py-gutter-sm z-20 flex flex-col gap-1.5">
        {formError && (
          <p role="alert" className="font-label text-[10px] font-bold uppercase text-poster-red leading-tight">
            {formError}
          </p>
        )}
        {formSuccess && (
          <div role="status" className="flex items-center justify-between gap-2 bg-deep-teal text-on-deep-teal border-2 border-ink-brown px-2 py-1">
            <span className="font-label text-[10px] font-bold uppercase truncate">{formSuccess}</span>
            <div className="flex items-center gap-2 shrink-0">
              <Link to="/" className="font-label text-[10px] font-bold uppercase underline">HOME</Link>
              <Link to="/matchmaking" className="font-label text-[10px] font-bold uppercase underline text-mustard">PLAY 1V1</Link>
            </div>
          </div>
        )}
        <div className="flex items-center justify-between gap-gutter-sm">
        <div className="min-w-0 flex-1">
          <p className="font-headline text-label-lg uppercase leading-tight text-ink-brown truncate">
            {selectedHero ? `YOU REPRESENT ${selectedHero.name}` : 'PICK A HERO'}
          </p>
        </div>
        <button
          type="button"
          disabled={busy || !selectedId || cooldownBlocked}
          onClick={handleSubmit}
          className="min-h-[48px] px-gutter-md bg-mustard text-on-mustard border-2 border-ink-brown ink-shadow-sm font-label text-label-sm uppercase shrink-0 disabled:opacity-50"
        >
          {busy
            ? 'SAVING...'
            : isGuestOnboarding
              ? 'ENTER AS FAN'
              : user?.selectedHero?.id === selectedId
                ? 'MY HERO'
                : 'SWITCH HERO'}
        </button>
        </div>
      </div>
    </MobileShell>
  );
}