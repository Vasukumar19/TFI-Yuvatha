import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useEffect, useMemo, useRef, useState } from 'react';
import { Link, useSearchParams } from 'react-router-dom';
import { PosterScreen } from '../../components/PosterScreen';
import { TicketCard } from '../../components/TicketCard';
import {
  SafetyNote,
  ScopeTabs,
  ShareAndReport,
  StatusChip,
  StudioHeader,
  VisibilityToggle,
} from '../../components/studio/StudioParts';
import { TalentPicker } from '../../components/studio/TalentPicker';
import { DIALOGUES } from '../../data/dialogues';
import type { TalentItem, TalentRole } from '../../lib/adminApi';
import { ApiError, api } from '../../lib/api';
import { useLiveDialogues } from '../../lib/liveDialogues';
import { scrollToElement } from '../../lib/scroll';
import { studioApi, type CreationView, type DreamCastView } from '../../lib/studioApi';

const SLOTS: { key: string; role: TalentRole; label: string; required: boolean; span?: boolean }[] = [
  { key: 'HERO', role: 'HERO', label: 'HERO *', required: true },
  { key: 'HEROINE', role: 'HEROINE', label: 'HEROINE *', required: true },
  { key: 'VILLAIN', role: 'VILLAIN', label: 'VILLAIN *', required: true },
  { key: 'DIRECTOR', role: 'DIRECTOR', label: 'DIRECTOR *', required: true },
  { key: 'MUSIC', role: 'MUSIC', label: 'MUSIC *', required: true, span: true },
  { key: 'COMEDIAN', role: 'COMEDIAN', label: 'COMEDIAN (OPT)', required: false },
  { key: 'SUPPORTING_1', role: 'SUPPORTING', label: 'SUPPORT 1 (OPT)', required: false },
  { key: 'SUPPORTING_2', role: 'SUPPORTING', label: 'SUPPORT 2 (OPT)', required: false },
];

const MAX_COINS = 100;

function FilmPosterCard({ dc, status, visibility }: { dc: DreamCastView; status?: string; visibility?: string }) {
  return (
    <div className="bg-poster-red text-on-poster-red border-4 border-ink-brown ink-shadow p-gutter-md flex flex-col gap-2">
      <div className="flex items-center justify-between gap-2 text-[9px] font-label font-bold uppercase">
        <span className="bg-mustard text-on-mustard border border-ink-brown px-1.5 py-[1px]">
          TFI YUVATHA ORIGINAL
        </span>
        <span className="tabular-nums">{dc.totalCoins}/{MAX_COINS} COINS</span>
      </div>
      <h3 className="font-headline text-[30px] uppercase leading-[0.95] break-words">
        {dc.filmTitle}
      </h3>
      {dc.genreTags.length > 0 && (
        <div className="flex flex-wrap gap-1">
          {dc.genreTags.map((tg) => (
            <span key={tg} className="bg-ink-brown text-light-card px-1.5 py-[1px] font-label text-[9px] font-bold uppercase">
              {tg}
            </span>
          ))}
        </div>
      )}
      <div className="grid grid-cols-2 gap-x-2 gap-y-1 border-t-2 border-dashed border-on-poster-red/60 pt-2">
        {dc.picks.map((p) => (
          <div key={p.slotKey} className="min-w-0">
            <p className="font-label text-[8px] font-bold uppercase opacity-80">{p.slotKey.replace('_', ' ')}</p>
            <p className="font-headline text-[14px] uppercase leading-tight truncate">{p.name}</p>
          </div>
        ))}
      </div>
      {(status || visibility) && (
        <div className="flex items-center justify-between gap-2 pt-1 border-t border-on-poster-red/40">
          {visibility && <span className="font-label text-[9px] font-bold uppercase">{visibility}</span>}
          {status && <StatusChip status={status} />}
        </div>
      )}
    </div>
  );
}

export function DreamCastPage() {
  const [params, setParams] = useSearchParams();
  const focusId = params.get('id') ?? '';
  const qc = useQueryClient();
  const liveD = useLiveDialogues();

  const meQ = useQuery({ queryKey: ['me'], queryFn: api.getMe, retry: false });
  const canPublic = Boolean(meQ.data?.canPublishPublic);

  const [tab, setTab] = useState<'build' | 'browse'>(focusId ? 'browse' : 'build');
  const [scope, setScope] = useState<'public' | 'friends' | 'mine'>('mine');
  const [filmTitle, setFilmTitle] = useState('');
  const [tagInput, setTagInput] = useState('');
  const [genreTags, setGenreTags] = useState<string[]>([]);
  const [picks, setPicks] = useState<Record<string, TalentItem>>({});
  const [activeSlot, setActiveSlot] = useState<string | null>(null);
  const [visibility, setVisibility] = useState<'friends' | 'everyone'>('friends');
  const [errMsg, setErrMsg] = useState('');
  const [created, setCreated] = useState<CreationView | null>(null);
  const slotsRef = useRef<HTMLDivElement | null>(null);
  const pickerRef = useRef<HTMLDivElement | null>(null);
  const errRef = useRef<HTMLParagraphElement | null>(null);

  useEffect(() => {
    if (activeSlot) {
      scrollToElement(pickerRef.current, 'start');
    }
  }, [activeSlot]);

  useEffect(() => {
    if (errMsg) {
      scrollToElement(errRef.current, 'center');
    }
  }, [errMsg]);

  const listQ = useQuery({
    queryKey: ['studioList', 'dream_cast', scope],
    queryFn: () => studioApi.listCreations('dream_cast', scope),
    enabled: tab === 'browse' && !focusId,
  });

  const focusQ = useQuery({
    queryKey: ['studioItem', focusId],
    queryFn: () => studioApi.getCreation(focusId),
    enabled: Boolean(focusId),
  });

  const totalCoins = useMemo(
    () => Object.values(picks).reduce((acc, it) => acc + it.coinCost, 0),
    [picks],
  );
  const remaining = MAX_COINS - totalCoins;
  const overBudget = totalCoins > MAX_COINS;
  const missingReq = SLOTS.filter((s) => s.required && !picks[s.key]);
  const allReqPicked = missingReq.length === 0;

  const activeSlotDef = SLOTS.find((s) => s.key === activeSlot) ?? null;

  const excludedIds = useMemo(
    () =>
      Object.entries(picks)
        .filter(([slot]) => slot !== activeSlot)
        .map(([, item]) => item.id),
    [picks, activeSlot],
  );
  const excludedNames = useMemo(
    () =>
      Object.entries(picks)
        .filter(([slot]) => slot !== activeSlot)
        .map(([, item]) => item.name),
    [picks, activeSlot],
  );

  const addTag = () => {
    const clean = tagInput.trim();
    if (!clean) return;
    if (genreTags.length >= 3) {
      setErrMsg('Maximum 3 genre tags allowed.');
      return;
    }
    if (clean.length > 20) {
      setErrMsg('Each genre tag max 20 characters.');
      return;
    }
    if (genreTags.some((t) => t.toLowerCase() === clean.toLowerCase())) {
      setTagInput('');
      return;
    }
    setErrMsg('');
    setGenreTags((prev) => [...prev, clean]);
    setTagInput('');
  };

  const publishMut = useMutation({
    mutationFn: () =>
      studioApi.createDreamCast({
        filmTitle: filmTitle.trim(),
        genreTags,
        visibility,
        picks: Object.entries(picks).map(([slotKey, item]) => ({ slotKey, talentId: item.id })),
      }),
    onSuccess: (cv) => {
      setCreated(cv);
      setErrMsg('');
      qc.invalidateQueries({ queryKey: ['studioHome'] });
      qc.invalidateQueries({ queryKey: ['studioList', 'dream_cast'] });
    },
    onError: (e) => {
      setErrMsg(e instanceof ApiError ? e.message : 'Could not publish Dream Cast.');
    },
  });

  const handleSelectTalent = (item: TalentItem) => {
    if (!activeSlot) return;
    setErrMsg('');
    setPicks((prev) => ({ ...prev, [activeSlot]: item }));
    setActiveSlot(null);
    scrollToElement(slotsRef.current, 'start');
  };

  const previewDC: DreamCastView = {
    filmTitle: filmTitle.trim() || 'YOUR FILM TITLE',
    totalCoins,
    maxCoins: MAX_COINS,
    genreTags,
    picks: SLOTS.filter((s) => picks[s.key]).map((s) => ({
      slotKey: s.key,
      role: picks[s.key].role,
      talentId: picks[s.key].id,
      name: picks[s.key].name,
      coinCost: picks[s.key].coinCost,
      tier: picks[s.key].tier,
    })),
  };

  const itemsToShow = focusId ? (focusQ.data ? [focusQ.data] : []) : (listQ.data?.items ?? []);

  return (
    <PosterScreen variant="cream" showNav>
      <StudioHeader
        title="DREAM CAST"
        badge={tab === 'build' && !created ? `${totalCoins}/${MAX_COINS}` : 'FILMS'}
        variant="red"
      />

      <main className="flex-1 px-gutter-md py-gutter-sm flex flex-col gap-gutter-sm pb-gutter-lg">
        {/* 100-Coin Budget Meter (shown only while building a cast) */}
        {tab === 'build' && !created && (
          <div className="bg-ink-brown text-light-card border-2 border-ink-brown p-2 flex flex-col gap-1">
            <div className="flex items-center justify-between font-label text-[10px] font-bold uppercase tabular-nums">
              <span>{totalCoins} / {MAX_COINS} COINS USED</span>
              <span className={overBudget ? 'text-mustard' : ''}>
                {overBudget ? `${Math.abs(remaining)} OVER` : `${remaining} COINS LEFT`}
              </span>
            </div>
            <div className="h-3 bg-cream border border-ink-brown overflow-hidden">
              <div
                className={`h-full transition-all ${overBudget ? 'bg-poster-red' : 'bg-mustard'}`}
                style={{ width: `${Math.min(100, (totalCoins / MAX_COINS) * 100)}%` }}
              />
            </div>
          </div>
        )}

        {/* Mode Switch */}
        <div className="grid grid-cols-2 border-2 border-ink-brown">
          <button
            type="button"
            onClick={() => {
              setTab('build');
              setCreated(null);
              if (focusId) setParams({});
            }}
            className={`min-h-[38px] font-label text-[10px] font-bold uppercase border-r-2 border-ink-brown ${
              tab === 'build' ? 'bg-ink-brown text-light-card' : 'bg-light-card text-ink-brown'
            }`}
          >
            BUILD CAST
          </button>
          <button
            type="button"
            onClick={() => {
              setTab('browse');
              if (focusId) setParams({});
            }}
            className={`min-h-[38px] font-label text-[10px] font-bold uppercase ${
              tab === 'browse' ? 'bg-ink-brown text-light-card' : 'bg-light-card text-ink-brown'
            }`}
          >
            SAVED FILMS
          </button>
        </div>

        {/* Dialogue Banner matching prototype 10 */}
        <div
          className={`border-2 border-ink-brown p-2 font-body text-[12px] font-bold ${
            overBudget
              ? 'bg-poster-red text-on-poster-red'
              : created || allReqPicked
                ? 'bg-mustard text-on-mustard'
                : 'bg-light-card text-ink-brown'
          }`}
        >
          {overBudget
            ? liveD.getText('dreamCast.overBudget', DIALOGUES.dreamCast.overBudget.text)
            : created
              ? `${liveD.getText('dreamCast.share', DIALOGUES.dreamCast.share.text)} — ${liveD.getMovie('dreamCast.share', DIALOGUES.dreamCast.share.movie) ?? ''}`
              : allReqPicked
                ? liveD.getText('dreamCast.done', DIALOGUES.dreamCast.done.text)
                : 'Pick Hero, Heroine, Villain, Director, Music (<= 100 coins).'}
        </div>

        {tab === 'build' && !created && (
          <>
            {/* Film Title & Up to 3 Genre Tags */}
            <TicketCard className="p-gutter-sm flex flex-col gap-2">
              <label className="flex flex-col gap-1">
                <span className="font-label text-[10px] font-bold uppercase">FILM TITLE</span>
                <input
                  type="text"
                  maxLength={60}
                  value={filmTitle}
                  onChange={(e) => setFilmTitle(e.target.value)}
                  placeholder="Enter your blockbuster title..."
                  className="min-h-[42px] bg-cream border-2 border-ink-brown px-2 font-body text-body-md"
                />
              </label>

              <div className="flex flex-col gap-1">
                <span className="font-label text-[10px] font-bold uppercase">GENRE TAGS ({genreTags.length}/3)</span>
                <div className="flex gap-1.5">
                  <input
                    type="text"
                    maxLength={20}
                    value={tagInput}
                    onChange={(e) => setTagInput(e.target.value)}
                    onKeyDown={(e) => {
                      if (e.key === 'Enter') {
                        e.preventDefault();
                        addTag();
                      }
                    }}
                    placeholder="Mass, Heist, Drama..."
                    className="flex-1 min-w-0 min-h-[38px] bg-cream border-2 border-ink-brown px-2 font-body text-[12px]"
                  />
                  <button
                    type="button"
                    onClick={addTag}
                    disabled={genreTags.length >= 3}
                    className="min-h-[38px] px-3 bg-mustard text-on-mustard border-2 border-ink-brown font-label text-[10px] font-bold uppercase disabled:opacity-45 shrink-0"
                  >
                    ADD
                  </button>
                </div>
                {genreTags.length > 0 && (
                  <div className="flex flex-wrap gap-1">
                    {genreTags.map((tg) => (
                      <button
                        key={tg}
                        type="button"
                        onClick={() => setGenreTags((prev) => prev.filter((t) => t !== tg))}
                        className="bg-ink-brown text-light-card px-2 py-0.5 font-label text-[9px] font-bold uppercase"
                      >
                        {tg} ×
                      </button>
                    ))}
                  </div>
                )}
              </div>
            </TicketCard>

            {/* 2x2 + full-width cast cards matching prototype 10 */}
            <div ref={slotsRef} className="grid grid-cols-2 gap-gutter-xs scroll-mt-3">
              {SLOTS.map((s) => {
                const picked = picks[s.key];
                const isActive = activeSlot === s.key;
                return (
                  <div
                    key={s.key}
                    className={`${s.span ? 'col-span-2' : ''} ${
                      isActive ? 'bg-cream border-[3px] border-poster-red ink-shadow' : 'bg-light-card border-2 border-ink-brown ink-shadow-sm'
                    } p-2 flex flex-col justify-between gap-1.5`}
                  >
                    <div className="flex items-center justify-between gap-1">
                      <span className="font-label text-[9px] font-bold uppercase text-poster-red">
                        {s.label}
                      </span>
                      {picked && (
                        <button
                          type="button"
                          onClick={() =>
                            setPicks((prev) => {
                              const nxt = { ...prev };
                              delete nxt[s.key];
                              return nxt;
                            })
                          }
                          className="font-label text-[9px] font-bold uppercase text-muted-ink underline"
                        >
                          CLEAR
                        </button>
                      )}
                    </div>
                    <button
                      type="button"
                      onClick={() => setActiveSlot(s.key)}
                      className="text-left flex items-center justify-between gap-2 min-h-[38px]"
                    >
                      <span className="font-headline text-[16px] uppercase leading-tight truncate">
                        {picked ? picked.name : `PICK ${s.role}`}
                      </span>
                      <span className="bg-mustard text-on-mustard border border-ink-brown px-1.5 py-[1px] font-headline text-[13px] tabular-nums shrink-0">
                        {picked ? picked.coinCost : '+'}
                      </span>
                    </button>
                  </div>
                );
              })}
            </div>

            {/* Active Slot TalentPicker Panel */}
            {activeSlotDef && (
              <div ref={pickerRef} className="scroll-mt-3 bg-cream border-4 border-ink-brown ink-shadow p-gutter-sm flex flex-col gap-2">
                <div className="flex items-center justify-between gap-2">
                  <span className="font-headline text-headline-sm uppercase">
                    PICK {activeSlotDef.label.replace(' *', '')}
                  </span>
                  <button
                    type="button"
                    onClick={() => {
                      setActiveSlot(null);
                      scrollToElement(slotsRef.current, 'start');
                    }}
                    className="bg-ink-brown text-light-card px-2 py-1 font-label text-[10px] font-bold uppercase"
                  >
                    CLOSE
                  </button>
                </div>
                <TalentPicker
                  fixedRole={activeSlotDef.role}
                  budgetCoins={Math.max(0, remaining + (picks[activeSlotDef.key]?.coinCost ?? 0))}
                  selectedIds={picks[activeSlotDef.key] ? [picks[activeSlotDef.key].id] : []}
                  excludedIds={excludedIds}
                  excludedNames={excludedNames}
                  allowOverBudget
                  onSelect={handleSelectTalent}
                />
              </div>
            )}

            {/* Live Poster Preview */}
            <FilmPosterCard dc={previewDC} />

            <VisibilityToggle
              value={visibility}
              onChange={setVisibility}
              canPublic={canPublic}
              label="WHO CAN SEE & CHALLENGE?"
            />
            <SafetyNote />

            {errMsg && (
              <p ref={errRef} role="alert" className="scroll-mt-3 bg-poster-red text-on-poster-red border-2 border-ink-brown p-2 font-label text-[10px] font-bold uppercase">
                {errMsg}
              </p>
            )}

            <button
              type="button"
              disabled={!allReqPicked || overBudget || filmTitle.trim().length < 3 || publishMut.isPending}
              onClick={() => publishMut.mutate()}
              className="min-h-[48px] w-full bg-mustard text-on-mustard border-2 border-ink-brown ink-shadow font-headline text-headline-sm uppercase disabled:opacity-45"
            >
              {publishMut.isPending ? 'SAVING POSTER...' : 'PUBLISH DREAM CAST'}
            </button>
          </>
        )}

        {tab === 'build' && created && created.dreamCast && (
          <div className="flex flex-col gap-gutter-sm">
            <FilmPosterCard dc={created.dreamCast} status={created.status} visibility={created.visibility} />
            <div className="grid grid-cols-2 gap-gutter-xs">
              <Link
                to="/studio/release-clash/new"
                className="min-h-[44px] bg-poster-red text-on-poster-red border-2 border-ink-brown font-label text-[10px] font-bold uppercase inline-flex items-center justify-center text-center px-2"
              >
                START RELEASE CLASH
              </Link>
              <button
                type="button"
                onClick={() => {
                  setCreated(null);
                  setFilmTitle('');
                  setGenreTags([]);
                  setPicks({});
                }}
                className="min-h-[44px] bg-light-card text-ink-brown border-2 border-ink-brown font-label text-[10px] font-bold uppercase"
              >
                BUILD ANOTHER
              </button>
            </div>
            <ShareAndReport
              creationId={created.id}
              comments={created.comments ?? []}
              onCommentAdded={() => qc.invalidateQueries({ queryKey: ['studioHome'] })}
            />
          </div>
        )}

        {tab === 'browse' && (
          <div className="flex flex-col gap-gutter-sm">
            {!focusId && <ScopeTabs value={scope} onChange={setScope} />}
            {(listQ.isLoading || focusQ.isLoading) && (
              <TicketCard className="p-gutter-md text-center font-label text-[11px] uppercase">LOADING...</TicketCard>
            )}
            {!listQ.isLoading && !focusQ.isLoading && itemsToShow.length === 0 && (
              <TicketCard className="p-gutter-md text-center flex flex-col gap-2">
                <p className="font-body text-body-md text-muted-ink">No Dream Cast films yet.</p>
                <button
                  type="button"
                  onClick={() => setTab('build')}
                  className="min-h-[42px] bg-mustard text-on-mustard border-2 border-ink-brown font-label text-[11px] font-bold uppercase"
                >
                  BUILD FIRST FILM
                </button>
              </TicketCard>
            )}
            {itemsToShow.map((cv) =>
              cv.dreamCast ? (
                <TicketCard key={cv.id} className="p-gutter-sm flex flex-col gap-2">
                  <FilmPosterCard dc={cv.dreamCast} status={cv.status} visibility={cv.visibility} />
                  {cv.creatorHandle && (
                    <p className="font-label text-[10px] font-bold uppercase text-muted-ink">
                      DIRECTOR: {cv.creatorHandle}
                    </p>
                  )}
                  <ShareAndReport
                    creationId={cv.id}
                    canReport={!cv.isMine}
                    comments={cv.comments ?? []}
                    onCommentAdded={() => {
                      qc.invalidateQueries({ queryKey: ['studioList', 'dream_cast', scope] });
                      if (focusId) qc.invalidateQueries({ queryKey: ['studioItem', focusId] });
                    }}
                  />
                </TicketCard>
              ) : null,
            )}
          </div>
        )}
      </main>
    </PosterScreen>
  );
}