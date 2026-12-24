import { LegalFooterLinks } from '../components/AppGuards';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useEffect, useRef, useState } from 'react';
import { Link } from 'react-router-dom';
import { GoogleSignInButton } from '../components/GoogleSignInButton';
import { BadgeIcon } from '../components/Icons';
import { MobileShell } from '../components/MobileShell';
import { SupportTicket } from '../components/SupportTicket';
import { DIALOGUES } from '../data/dialogues';
import { useLiveDialogues } from '../lib/liveDialogues';
import { adminApi, type FeedbackCategory } from '../lib/adminApi';
import { api, ApiError, type PaginatedHistoryStub } from '../lib/api';
import { AVATAR_OPTIONS, getAvatarSrc, type AvatarKey } from '../lib/avatars';
import { scrollToElement } from '../lib/scroll';

const GOOGLE_CLIENT_ID = import.meta.env.VITE_GOOGLE_CLIENT_ID as string | undefined;

export function ProfilePage() {
  const qc = useQueryClient();
  const liveD = useLiveDialogues();
  const meQuery = useQuery({
    queryKey: ['me'],
    queryFn: api.getMe,
    retry: (count, err) => {
      if (err instanceof ApiError && err.status === 401) return false;
      return count < 1;
    },
  });

  const [editing, setEditing] = useState(false);
  const [handleDraft, setHandleDraft] = useState('');
  const [avatarDraft, setAvatarDraft] = useState<AvatarKey>('popcorn_watcher');
  const [showCreateAccount, setShowCreateAccount] = useState(false);
  const [pendingGoogleToken, setPendingGoogleToken] = useState('');
  const [createHandle, setCreateHandle] = useState('');
  const [createHeroId, setCreateHeroId] = useState('');
  const [createHeroLimit, setCreateHeroLimit] = useState(10);
  const [fbCategory, setFbCategory] = useState<FeedbackCategory>('idea');
  const [fbText, setFbText] = useState('');
  const [fbStatus, setFbStatus] = useState<{ kind: 'ok' | 'err'; msg: string } | null>(null);
  const [feedback, setFeedback] = useState<{ kind: 'ok' | 'err'; msg: string } | null>(null);
  const editPassRef = useRef<HTMLElement | null>(null);
  const createCardRef = useRef<HTMLDivElement | null>(null);

  useEffect(() => {
    if (editing) scrollToElement(editPassRef.current, 'start');
  }, [editing]);

  useEffect(() => {
    if (showCreateAccount) scrollToElement(createCardRef.current, 'start');
  }, [showCreateAccount]);

  const isUnauth = meQuery.isError && meQuery.error instanceof ApiError && meQuery.error.status === 401;

  const heroesQuery = useQuery({
    queryKey: ['heroes'],
    queryFn: api.listHeroes,
    enabled: isUnauth && showCreateAccount,
  });

  useEffect(() => {
    if (!createHeroId && heroesQuery.data?.heroes?.length) {
      setCreateHeroId(heroesQuery.data.heroes[0].id);
    }
  }, [createHeroId, heroesQuery.data]);

  const registerGoogleMutation = useMutation({
    mutationFn: (args: { idToken: string; handle: string; heroId: string }) =>
      api.registerGoogle(args.idToken, args.handle.trim(), args.heroId),
    onSuccess: async () => {
      setPendingGoogleToken('');
      setShowCreateAccount(false);
      setCreateHandle('');
      setFeedback({ kind: 'ok', msg: 'Account created and saved!' });
      await Promise.all([
        qc.invalidateQueries({ queryKey: ['me'] }),
        qc.invalidateQueries({ queryKey: ['heroes'] }),
      ]);
    },
    onError: (err) => {
      if (err instanceof ApiError && (err.status === 401 || err.code === 'GOOGLE_ALREADY_LINKED')) {
        setPendingGoogleToken('');
      }
      setFeedback({ kind: 'err', msg: err instanceof ApiError ? err.message : 'Could not create account.' });
    },
  });

  const loginGoogleMutation = useMutation({
    mutationFn: (idToken: string) => api.loginGoogle(idToken),
    onSuccess: async () => {
      setPendingGoogleToken('');
      setShowCreateAccount(false);
      setFeedback({ kind: 'ok', msg: 'Signed in with Google!' });
      await qc.invalidateQueries({ queryKey: ['me'] });
    },
    onError: (err, idToken) => {
      if (err instanceof ApiError && err.code === 'ACCOUNT_NOT_FOUND') {
        setPendingGoogleToken(idToken);
        setShowCreateAccount(true);
        setFeedback({ kind: 'ok', msg: 'Google verified! Pick your nickname and hero to create your account.' });
        return;
      }
      setFeedback({ kind: 'err', msg: err instanceof ApiError ? err.message : 'Could not sign in with Google.' });
    },
  });

  const handleCreateAccountSubmit = () => {
    setFeedback(null);
    const trimmed = createHandle.trim();
    if (trimmed.length < 3 || trimmed.length > 20) {
      setFeedback({ kind: 'err', msg: 'Nickname must be 3-20 characters (letters, numbers, underscore).' });
      return;
    }
    if (!createHeroId) {
      setFeedback({ kind: 'err', msg: 'Pick a hero cut-out first.' });
      return;
    }
    if (!pendingGoogleToken) {
      setFeedback({ kind: 'err', msg: 'Tap Continue with Google below to finish creating your account.' });
      return;
    }
    registerGoogleMutation.mutate({ idToken: pendingGoogleToken, handle: trimmed, heroId: createHeroId });
  };
  const [extraHistory, setExtraHistory] = useState<PaginatedHistoryStub[]>([]);
  const [extraCursor, setExtraCursor] = useState<string | null | undefined>(undefined);
  const historyQuery = useQuery({ queryKey: ['myBattles'], queryFn: () => api.getMyBattles('', 10), enabled: Boolean(meQuery.data) });

  const updateMutation = useMutation({
    mutationFn: () => api.updateMe({ handle: handleDraft.trim(), avatarKey: avatarDraft }),
    onSuccess: async () => {
      setFeedback({ kind: 'ok', msg: 'Profile updated.' });
      setEditing(false);
      await qc.invalidateQueries({ queryKey: ['me'] });
    },
    onError: (err) => {
      setFeedback({ kind: 'err', msg: err instanceof ApiError ? err.message : 'Update failed.' });
    },
  });

  const linkGoogleMutation = useMutation({
    mutationFn: (idToken: string) => api.linkGoogle(idToken),
    onSuccess: async () => {
      setFeedback({ kind: 'ok', msg: 'Progress saved! Your account now counts in public rankings.' });
      await qc.invalidateQueries({ queryKey: ['me'] });
    },
    onError: (err) => {
      setFeedback({ kind: 'err', msg: err instanceof ApiError ? err.message : 'Could not link Google account.' });
    },
  });

  const feedbackMutation = useMutation({
    mutationFn: () =>
      adminApi.submitFeedback({
        category: fbCategory,
        message: fbText.trim(),
        pagePath: '/profile',
      }),
    onSuccess: () => {
      setFbText('');
      setFbStatus({
        kind: 'ok',
        msg: liveD.getText('flopDoctor.submitted', DIALOGUES.flopDoctor.submitted),
      });
    },
    onError: (err) => {
      setFbStatus({
        kind: 'err',
        msg: err instanceof ApiError ? err.message : 'Could not send note.',
      });
    },
  });

  const logoutMutation = useMutation({
    mutationFn: api.logout,
    onSuccess: () => {
      qc.removeQueries({ queryKey: ['me'] });
      setFeedback(null);
    },
  });

  if (meQuery.isLoading) {
    return (
      <MobileShell>
        <header className="bg-ink-brown text-light-card border-b-2 border-ink-brown px-gutter-md py-gutter-sm flex items-center justify-between">
          <span className="font-label text-label-sm uppercase tracking-wider">SEASON FAN PASS</span>
        </header>
        <main className="p-gutter-lg text-center font-label text-label-sm uppercase">LOADING PROFILE...</main>
      </MobileShell>
    );
  }

  if (isUnauth) {
    const heroes = heroesQuery.data?.heroes ?? [];
    return (
      <MobileShell>
        <header className="bg-ink-brown text-light-card border-b-2 border-ink-brown px-gutter-md py-gutter-sm flex items-center justify-between">
          <span className="font-label text-label-sm uppercase tracking-wider">SEASON FAN PASS</span>
        </header>
        <main className="flex-1 px-gutter-md py-gutter-lg flex flex-col items-center justify-center gap-gutter-md text-center">
          <div ref={createCardRef} className="scroll-mt-3 bg-light-card border-[3px] border-ink-brown ink-shadow p-gutter-md w-full flex flex-col gap-gutter-md">
            {showCreateAccount ? (
              <>
                <div className="flex items-center justify-between gap-2">
                  <h1 className="font-headline text-headline-md uppercase">CREATE ACCOUNT</h1>
                  {pendingGoogleToken && (
                    <span className="bg-deep-teal text-on-deep-teal border border-ink-brown px-1.5 py-0.5 font-label text-[10px] font-bold uppercase shrink-0">
                      GOOGLE OK
                    </span>
                  )}
                </div>
                <p className="font-body text-[13px] text-muted-ink leading-snug text-left">
                  {pendingGoogleToken
                    ? 'Google verified. Pick a nickname and hero to create your saved account.'
                    : 'Choose your nickname and hero, then continue with Google to create a saved account.'}
                </p>
                <div className="flex flex-col gap-1 text-left">
                  <label htmlFor="createHandle" className="font-label text-[11px] font-bold uppercase">
                    NICKNAME
                  </label>
                  <input
                    id="createHandle"
                    type="text"
                    maxLength={20}
                    value={createHandle}
                    onChange={(e) => setCreateHandle(e.target.value)}
                    placeholder="e.g. MassFan_99"
                    className="w-full min-h-[44px] bg-cream text-ink-brown border-2 border-ink-brown px-gutter-sm font-body text-body-md"
                  />
                </div>
                <div className="flex flex-col gap-1.5 text-left">
                  <p className="font-label text-[11px] font-bold uppercase">PICK YOUR HERO</p>
                  {heroesQuery.isLoading && (
                    <p className="font-label text-[10px] font-bold uppercase text-muted-ink">LOADING HEROES...</p>
                  )}
                  {heroesQuery.isError && (
                    <button
                      type="button"
                      onClick={() => heroesQuery.refetch()}
                      className="min-h-[40px] bg-mustard text-on-mustard border-2 border-ink-brown font-label text-[10px] font-bold uppercase"
                    >
                      RETRY HEROES
                    </button>
                  )}
                  {heroes.length > 0 && (
                    <div className="flex flex-col gap-1.5">
                    <div className="grid grid-cols-2 gap-1.5">
                      {heroes.slice(0, createHeroLimit).map((h) => {
                        const selected = h.id === createHeroId;
                        return (
                          <button
                            key={h.id}
                            type="button"
                            onClick={() => setCreateHeroId(h.id)}
                            className={`min-h-[42px] px-2 py-1 border-2 border-ink-brown text-left flex items-center gap-1.5 min-w-0 ${
                              selected ? 'bg-mustard text-on-mustard ink-shadow-sm' : 'bg-cream text-ink-brown'
                            }`}
                          >
                            <span className="font-headline text-[12px] uppercase bg-light-card border border-ink-brown px-1 leading-tight shrink-0">
                              {h.monogram}
                            </span>
                            <span className="font-label text-[10px] font-bold uppercase truncate">{h.name}</span>
                          </button>
                        );
                      })}
                    </div>
                    {heroes.length > 10 && (
                      <button
                        type="button"
                        onClick={() =>
                          setCreateHeroLimit((n) => (n < heroes.length ? n + 10 : 10))
                        }
                        className="min-h-[38px] w-full bg-light-card text-ink-brown border-2 border-ink-brown font-label text-[10px] font-bold uppercase"
                      >
                        {createHeroLimit < heroes.length
                          ? `SEE MORE (+${Math.min(10, heroes.length - createHeroLimit)})`
                          : 'SHOW LESS'}
                      </button>
                    )}
                    </div>
                  )}
                </div>
                {feedback && (
                  <p
                    role={feedback.kind === 'err' ? 'alert' : 'status'}
                    className={`font-label text-[11px] font-bold uppercase text-left ${
                      feedback.kind === 'err' ? 'text-poster-red' : 'text-deep-teal'
                    }`}
                  >
                    {feedback.msg}
                  </p>
                )}
                {pendingGoogleToken ? (
                  <button
                    type="button"
                    disabled={registerGoogleMutation.isPending || !createHeroId}
                    onClick={handleCreateAccountSubmit}
                    className="min-h-[48px] w-full bg-deep-teal text-on-deep-teal border-2 border-ink-brown ink-shadow-sm font-headline text-headline-sm uppercase disabled:opacity-50"
                  >
                    {registerGoogleMutation.isPending ? 'CREATING...' : 'CREATE ACCOUNT'}
                  </button>
                ) : GOOGLE_CLIENT_ID ? (
                  <div className="flex flex-col gap-1.5">
                    <GoogleSignInButton
                      clientId={GOOGLE_CLIENT_ID}
                      text="continue_with"
                      onCredential={(tok) => {
                        setFeedback(null);
                        const trimmed = createHandle.trim();
                        if (trimmed.length >= 3 && trimmed.length <= 20 && createHeroId) {
                          setPendingGoogleToken(tok);
                          registerGoogleMutation.mutate({ idToken: tok, handle: trimmed, heroId: createHeroId });
                        } else {
                          setPendingGoogleToken(tok);
                          setFeedback({
                            kind: 'ok',
                            msg: 'Google verified! Enter a nickname (3-20 chars) and tap Create Account.',
                          });
                        }
                      }}
                    />
                    {registerGoogleMutation.isPending && (
                      <p className="font-label text-[10px] font-bold uppercase text-deep-teal">CREATING ACCOUNT...</p>
                    )}
                  </div>
                ) : null}
                <button
                  type="button"
                  onClick={() => {
                    setShowCreateAccount(false);
                    setPendingGoogleToken('');
                    setFeedback(null);
                  }}
                  className="min-h-[42px] w-full bg-cream text-ink-brown border-2 border-ink-brown font-label text-label-sm uppercase"
                >
                  CANCEL
                </button>
              </>
            ) : (
              <>
                <h1 className="font-headline text-headline-md uppercase">NO FAN PASS YET</h1>
                <p className="font-body text-body-md text-muted-ink">
                  Pick your nickname and hero cut-out to start playing. No login required.
                </p>
                <Link
                  to="/heroes"
                  className="min-h-[48px] w-full bg-mustard text-on-mustard border-2 border-ink-brown ink-shadow-sm font-headline text-headline-sm uppercase inline-flex items-center justify-center"
                >
                  PICK YOUR HERO
                </Link>
                {GOOGLE_CLIENT_ID && (
                  <div className="pt-gutter-sm border-t-2 border-dashed border-ink-brown flex flex-col gap-2">
                    <p className="font-label text-[10px] font-bold uppercase text-muted-ink">
                      SIGN IN OR CREATE SAVED ACCOUNT
                    </p>
                    <GoogleSignInButton
                      clientId={GOOGLE_CLIENT_ID}
                      text="continue_with"
                      onCredential={(tok) => loginGoogleMutation.mutate(tok)}
                    />
                    {loginGoogleMutation.isPending && (
                      <p className="font-label text-[10px] font-bold uppercase text-deep-teal">SIGNING IN...</p>
                    )}
                    <button
                      type="button"
                      onClick={() => {
                        setFeedback(null);
                        setShowCreateAccount(true);
                      }}
                      className="min-h-[44px] w-full bg-cream text-ink-brown border-2 border-ink-brown font-label text-label-sm uppercase"
                    >
                      CREATE ACCOUNT
                    </button>
                    {feedback && (
                      <p
                        role={feedback.kind === 'err' ? 'alert' : 'status'}
                        className={`font-label text-[11px] font-bold uppercase ${
                          feedback.kind === 'err' ? 'text-poster-red' : 'text-deep-teal'
                        }`}
                      >
                        {feedback.msg}
                      </p>
                    )}
                  </div>
                )}
              </>
            )}
          </div>
          <LegalFooterLinks />
        </main>
      </MobileShell>
    );
  }

  if (meQuery.isError || !meQuery.data) {
    return (
      <MobileShell>
        <header className="bg-ink-brown text-light-card border-b-2 border-ink-brown px-gutter-md py-gutter-sm">
          <span className="font-label text-label-sm uppercase tracking-wider">SEASON FAN PASS</span>
        </header>
        <main className="p-gutter-md flex flex-col gap-gutter-md">
          <div role="alert" className="bg-light-card border-[3px] border-ink-brown ink-shadow p-gutter-lg text-center flex flex-col gap-gutter-md">
            <p className="font-body text-body-lg font-bold">{liveD.getText('rankingsOffline', DIALOGUES.rankingsOffline)}</p>
            <button
              type="button"
              onClick={() => meQuery.refetch()}
              className="min-h-[48px] w-full bg-mustard text-on-mustard border-2 border-ink-brown font-headline text-headline-sm uppercase"
            >
              RETRY
            </button>
          </div>
          <LegalFooterLinks />
      </main>
      </MobileShell>
    );
  }

  const p = meQuery.data;
  const xpInLevel = p.xp % 100;

  return (
    <MobileShell>
      <header className="bg-ink-brown text-light-card border-b-2 border-ink-brown px-gutter-md py-gutter-sm flex items-center justify-between gap-gutter-sm">
        <span className="font-label text-label-sm uppercase tracking-wider">SEASON FAN PASS</span>
        <span
          className={`font-label text-label-sm uppercase px-gutter-sm py-gutter-xs border border-ink-brown ${
            p.accountType === 'saved' ? 'bg-deep-teal text-on-deep-teal' : 'bg-mustard text-on-mustard'
          }`}
        >
          {p.accountType === 'saved' ? 'SAVED' : 'GUEST'}
        </span>
      </header>

      <main className="flex-1 px-gutter-md pt-gutter-md pb-gutter-xl flex flex-col gap-gutter-md">
        {feedback && (
          <p
            role={feedback.kind === 'err' ? 'alert' : 'status'}
            className={`border-2 border-ink-brown p-gutter-sm font-label text-label-sm uppercase ${
              feedback.kind === 'err' ? 'bg-poster-red text-on-poster-red' : 'bg-deep-teal text-on-deep-teal'
            }`}
          >
            {feedback.msg}
          </p>
        )}

        <article className="bg-light-card border-[3px] border-ink-brown ink-shadow p-gutter-md flex flex-col gap-gutter-md">
          <div className="flex items-start gap-gutter-md pb-gutter-md border-b-2 border-dashed border-ink-brown">
            <img
              src={getAvatarSrc(p.avatarKey)}
              alt="Your cartoon avatar"
              className="w-16 h-16 object-cover border-2 border-ink-brown shrink-0"
            />
            <div className="min-w-0 flex-1">
              <span className="inline-block bg-mustard text-on-mustard border border-ink-brown px-gutter-sm py-gutter-xs font-label text-[11px] font-bold uppercase">
                LVL {p.level} • {p.selectedHero?.name ?? 'NO HERO'}
              </span>
              <h1 className="font-headline text-headline-md uppercase leading-tight mt-gutter-xs truncate">
                {p.handle}
              </h1>
              <div className="mt-gutter-xs">
                <div className="w-full h-2.5 bg-cream border border-ink-brown overflow-hidden">
                  <div className="h-full bg-deep-teal" style={{ width: `${xpInLevel}%` }} />
                </div>
                <p className="font-label text-[11px] text-muted-ink tabular-nums mt-0.5">
                  {p.xp} XP ({100 - xpInLevel} XP to LVL {p.level + 1})
                </p>
              </div>
            </div>
          </div>

          <div className="grid grid-cols-4 gap-gutter-xs text-center">
            <div className="border-r-2 border-dashed border-ink-brown pr-1">
              <p className="font-headline text-headline-sm tabular-nums">{p.stats.battles}</p>
              <p className="font-label text-[11px] font-bold uppercase text-muted-ink">BATTLES</p>
            </div>
            <div className="border-r-2 border-dashed border-ink-brown pr-1">
              <p className="font-headline text-headline-sm tabular-nums text-deep-teal">{p.stats.wins}</p>
              <p className="font-label text-[11px] font-bold uppercase text-muted-ink">WINS</p>
            </div>
            <div className="border-r-2 border-dashed border-ink-brown pr-1">
              <p className="font-headline text-headline-sm tabular-nums">{p.stats.accuracyPct}%</p>
              <p className="font-label text-[11px] font-bold uppercase text-muted-ink">ACC</p>
            </div>
            <div>
              <p className="font-headline text-headline-sm tabular-nums text-poster-red">{p.stats.points}</p>
              <p className="font-label text-[11px] font-bold uppercase text-muted-ink">PTS</p>
            </div>
          </div>

          <div className="grid grid-cols-2 gap-gutter-sm">
            <button
              type="button"
              onClick={() => {
                setHandleDraft(p.handle);
                setAvatarDraft((p.avatarKey as AvatarKey) || 'popcorn_watcher');
                setEditing((v) => !v);
              }}
              className="min-h-[48px] bg-cream text-ink-brown border-2 border-ink-brown font-label text-label-sm uppercase"
            >
              {editing ? 'CANCEL EDIT' : 'EDIT PASS'}
            </button>
            <Link
              to="/heroes"
              className="min-h-[48px] bg-mustard text-on-mustard border-2 border-ink-brown font-label text-label-sm uppercase inline-flex items-center justify-center"
            >
              {p.canChangeHero ? 'CHANGE HERO' : 'HERO LOCKED'}
            </Link>
          </div>
        </article>

        {editing && (
          <section ref={editPassRef} className="scroll-mt-3 bg-light-card border-2 border-ink-brown ink-shadow-sm p-gutter-md flex flex-col gap-gutter-sm">
            <label htmlFor="editHandle" className="font-label text-label-sm uppercase">
              NICKNAME
            </label>
            <input
              id="editHandle"
              type="text"
              maxLength={20}
              value={handleDraft}
              onChange={(e) => setHandleDraft(e.target.value)}
              className="w-full min-h-[48px] bg-cream border-2 border-ink-brown px-gutter-md font-body text-body-lg"
            />
            <p className="font-label text-label-sm uppercase mt-gutter-xs">AVATAR</p>
            <div className="grid grid-cols-3 gap-gutter-xs">
              {AVATAR_OPTIONS.map((av) => (
                <button
                  key={av.key}
                  type="button"
                  onClick={() => setAvatarDraft(av.key)}
                  className={`p-gutter-xs border-2 border-ink-brown flex flex-col items-center gap-1 ${
                    avatarDraft === av.key ? 'bg-mustard' : 'bg-cream'
                  }`}
                >
                  <img src={av.src} alt={av.label} className="w-12 h-12 object-cover border border-ink-brown" />
                  <span className="font-label text-[11px] font-bold uppercase">{av.label}</span>
                </button>
              ))}
            </div>
            <button
              type="button"
              disabled={updateMutation.isPending}
              onClick={() => updateMutation.mutate()}
              className="min-h-[48px] w-full bg-deep-teal text-on-deep-teal border-2 border-ink-brown font-headline text-headline-sm uppercase disabled:opacity-50"
            >
              {updateMutation.isPending ? 'SAVING...' : 'SAVE PROFILE'}
            </button>
          </section>
        )}

        {p.accountType === 'guest' && (
          <section className="bg-mustard text-on-mustard border-2 border-ink-brown ink-shadow-sm p-gutter-md flex flex-col gap-gutter-sm">
            <h2 className="font-headline text-headline-sm uppercase">SAVE MY PROGRESS</h2>
            <p className="font-body text-body-md text-ink-brown">
              Guest accounts cannot publish to <strong>Everyone</strong> and earn <strong>no public ranking points</strong>. Link Google to keep your history and join the Fanbase War.
            </p>
            {GOOGLE_CLIENT_ID ? (
              <div className="bg-light-card border-2 border-ink-brown p-gutter-sm flex flex-col gap-2">
                <GoogleSignInButton
                  clientId={GOOGLE_CLIENT_ID}
                  text="continue_with"
                  onCredential={(tok) => linkGoogleMutation.mutate(tok)}
                />
                {linkGoogleMutation.isPending && (
                  <p className="font-label text-[10px] font-bold uppercase text-center text-deep-teal">
                    LINKING GOOGLE ACCOUNT...
                  </p>
                )}
                {linkGoogleMutation.isError && feedback?.kind === 'err' && (
                  <p role="alert" className="font-label text-[11px] font-bold uppercase text-center text-poster-red">
                    {feedback.msg}
                  </p>
                )}
              </div>
            ) : (
              <p className="bg-light-card border-2 border-ink-brown p-gutter-sm font-body text-body-md text-muted-ink">
                Google sign-in is disabled locally until <code>GOOGLE_CLIENT_ID</code> and <code>VITE_GOOGLE_CLIENT_ID</code> are set in <code>.env</code>.
              </p>
            )}
          </section>
        )}

        <section aria-label="Hero loyalty levels" className="bg-light-card border-2 border-ink-brown ink-shadow-sm p-gutter-md flex flex-col gap-gutter-sm">
          <div className="flex items-center justify-between pb-gutter-xs border-b-2 border-dashed border-ink-brown">
            <h2 className="font-headline text-headline-sm uppercase">HERO LOYALTY</h2>
            <span className="bg-deep-teal text-on-deep-teal border border-ink-brown px-gutter-sm py-gutter-xs font-label text-[11px] font-bold uppercase">
              {p.loyaltyTier}
            </span>
          </div>
          <div className="grid grid-cols-3 gap-gutter-xs text-center">
            {[
              { tier: 'FAN', sub: '0+ PTS' },
              { tier: 'DIE-HARD', sub: '10K+ PTS' },
              { tier: 'KATTAPPA', sub: '25K+ PTS' },
            ].map(({ tier, sub }) => {
              const active = p.loyaltyTier === tier;
              return (
                <div
                  key={tier}
                  className={`p-gutter-sm border-2 border-ink-brown overflow-hidden ${
                    active ? 'bg-mustard text-on-mustard ink-shadow-sm' : 'bg-cream border-dashed text-muted-ink'
                  }`}
                >
                  <p className="font-headline text-label-lg uppercase truncate">{tier}</p>
                  <p className="font-label text-[11px] font-bold">{sub}</p>
                </div>
              );
            })}
          </div>
        </section>

        <section className="flex flex-col gap-gutter-sm">
          <h2 className="font-headline text-headline-sm uppercase">THEATRE BADGES</h2>
          <div className="grid grid-cols-3 gap-gutter-xs">
            {p.badges.map((b) => {
              const earnedCls =
                b.code === 'dialogue_king'
                  ? 'bg-poster-red text-on-poster-red ink-shadow-sm'
                  : b.code === 'first_day_first_show'
                    ? 'bg-deep-teal text-on-deep-teal ink-shadow-sm'
                    : 'bg-mustard text-on-mustard ink-shadow-sm';
              const lockedCls =
                b.code === 'dialogue_king'
                  ? 'bg-light-card border-dashed text-poster-red opacity-65'
                  : b.code === 'first_day_first_show'
                    ? 'bg-light-card border-dashed text-deep-teal opacity-65'
                    : 'bg-light-card border-dashed text-ink-brown opacity-65';
              return (
                <article
                  key={b.code}
                  className={`border-2 border-ink-brown p-gutter-sm text-center flex flex-col items-center justify-center gap-gutter-xs ${
                    b.earned ? earnedCls : lockedCls
                  }`}
                >
                  <BadgeIcon icon={b.icon} className="w-5 h-5" />
                  <h3 className="font-label text-[11px] font-bold uppercase leading-tight">{b.label}</h3>
                </article>
              );
            })}
          </div>
        </section>

        <section className="flex flex-col gap-gutter-sm">
          <h2 className="font-headline text-headline-sm uppercase">OLD TICKET STUBS</h2>
          {(() => {
            const first = historyQuery.data?.items ?? [];
            const stubs = [...first, ...extraHistory];
            const cursor = extraCursor !== undefined ? extraCursor : (historyQuery.data?.nextCursor ?? null);
            if (historyQuery.isLoading) {
              return <p className="font-label text-label-sm uppercase text-muted-ink">LOADING HISTORY...</p>;
            }
            if (stubs.length === 0) {
              return (
                <div className="bg-light-card border-2 border-ink-brown ink-shadow-sm p-gutter-lg text-center flex flex-col items-center gap-gutter-md">
                  <p className="font-body text-body-lg font-bold text-ink-brown">{liveD.getText('profileEmptyHistory', DIALOGUES.profileEmptyHistory)}</p>
                  <Link
                    to="/matchmaking"
                    className="min-h-[48px] w-full bg-mustard text-on-mustard border-2 border-ink-brown ink-shadow-sm font-headline text-headline-sm uppercase inline-flex items-center justify-center"
                  >
                    PLAY NOW
                  </Link>
                </div>
              );
            }
            return (
              <div className="flex flex-col gap-gutter-sm">
                {stubs.map((stub) => {
                  const won = stub.outcome === 'WIN' || stub.outcome === 'FORFEIT_WIN';
                  return (
                    <Link
                      key={stub.battleId}
                      to={`/battle/${stub.battleId}/result`}
                      className="bg-light-card border-2 border-ink-brown ink-shadow-sm flex items-stretch"
                    >
                      <div className="flex-1 p-gutter-md min-w-0">
                        <p className="font-label text-label-sm uppercase text-muted-ink truncate">
                          VS {stub.opponentHandle} ({stub.opponentHero})
                        </p>
                        <p className="font-headline text-headline-sm tabular-nums mt-gutter-xs">
                          {stub.myScore} - {stub.opponentScore}
                        </p>
                        <p className="font-label text-[10px] font-bold uppercase text-muted-ink">
                          {stub.isBot ? 'BOT • 0 PTS' : stub.pointsCounted ? `COUNTED • +${stub.xpAwarded} XP` : (stub.capReason ?? 'UNRANKED').toUpperCase()}
                        </p>
                      </div>
                      <div className="border-l-2 border-dashed border-ink-brown px-gutter-sm flex items-center justify-center bg-cream min-w-[84px]">
                        <span
                          className={`border-2 border-ink-brown px-gutter-xs py-gutter-xs font-headline text-[12px] uppercase ${
                            won ? 'bg-deep-teal text-on-deep-teal' : stub.outcome === 'DRAW' ? 'bg-mustard text-on-mustard' : 'bg-poster-red text-on-poster-red'
                          }`}
                        >
                          {stub.outcome.replace('_', ' ')}
                        </span>
                      </div>
                    </Link>
                  );
                })}
                {cursor && (
                  <button
                    type="button"
                    onClick={async () => {
                      const next = await api.getMyBattles(cursor, 10);
                      setExtraHistory((prev) => [...prev, ...next.items]);
                      setExtraCursor(next.nextCursor);
                    }}
                    className="min-h-[44px] w-full bg-cream border-2 border-ink-brown font-label text-label-sm uppercase"
                  >
                    LOAD MORE
                  </button>
                )}
              </div>
            );
          })()}
        </section>
        <section aria-label="Producers DM feedback" className="bg-mustard text-on-mustard border-2 border-ink-brown ink-shadow-sm p-gutter-md flex flex-col gap-gutter-xs">
          <h2 className="font-headline text-headline-sm uppercase">PRODUCERS&apos; DM (OPEN)</h2>
          <p className="font-body text-[12px] text-ink-brown leading-snug">
            Even James Cameron takes feedback at the edit table. Found a plot hole or got a killer idea? Tell us nicely — zero toxicity, full box office.
          </p>
          <div className="grid grid-cols-4 gap-1 mt-1">
            {([
              ['bug', 'BUG'],
              ['idea', 'IDEA'],
              ['question_fix', 'QUIZ'],
              ['other', 'OTHER'],
            ] as const).map(([key, label]) => (
              <button
                key={key}
                type="button"
                onClick={() => setFbCategory(key)}
                className={`min-h-[34px] border-2 border-ink-brown font-label text-[10px] font-bold uppercase ${
                  fbCategory === key ? 'bg-ink-brown text-light-card' : 'bg-light-card text-ink-brown'
                }`}
              >
                {label}
              </button>
            ))}
          </div>
          <textarea
            rows={3}
            maxLength={400}
            value={fbText}
            onChange={(e) => {
              setFbText(e.target.value);
              if (fbStatus?.kind === 'ok') setFbStatus(null);
            }}
            placeholder="e.g. 'R3 lagged on WiFi' or 'Add more songs questions'..."
            className="w-full bg-light-card text-ink-brown border-2 border-ink-brown p-2 font-body text-[13px] resize-none"
          />
          <div className="flex items-center justify-between gap-2">
            <span className="font-label text-[10px] font-bold uppercase text-ink-brown tabular-nums">
              {fbText.length}/400
            </span>
            <button
              type="button"
              disabled={fbText.trim().length < 3 || feedbackMutation.isPending}
              onClick={() => {
                setFbStatus(null);
                feedbackMutation.mutate();
              }}
              className="min-h-[40px] px-4 bg-poster-red text-on-poster-red border-2 border-ink-brown ink-shadow-sm font-headline text-label-lg uppercase disabled:opacity-45"
            >
              {feedbackMutation.isPending ? 'SENDING...' : 'SEND NOTE'}
            </button>
          </div>
          {fbStatus && (
            <p
              role={fbStatus.kind === 'err' ? 'alert' : 'status'}
              className={`border-2 border-ink-brown p-2 font-label text-[11px] font-bold uppercase ${
                fbStatus.kind === 'err' ? 'bg-poster-red text-on-poster-red' : 'bg-deep-teal text-on-deep-teal'
              }`}
            >
              {fbStatus.msg}
            </p>
          )}
        </section>

        <SupportTicket />

        {(p.role === 'admin') && (
          <Link
            to="/admin"
            className="min-h-[48px] w-full bg-ink-brown text-light-card border-2 border-ink-brown font-label text-label-sm uppercase inline-flex items-center justify-center"
          >
            ADMIN CONTROL PANEL
          </Link>
        )}
        <button
          type="button"
          disabled={logoutMutation.isPending}
          onClick={() => logoutMutation.mutate()}
          className="min-h-[48px] w-full bg-light-card text-poster-red border-2 border-ink-brown font-label text-label-sm uppercase"
        >
          LOG OUT
        </button>
        <LegalFooterLinks />
      </main>
    </MobileShell>
  );
}