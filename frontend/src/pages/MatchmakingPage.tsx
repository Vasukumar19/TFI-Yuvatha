import { useMutation, useQuery } from '@tanstack/react-query';
import { useCallback, useEffect, useRef, useState } from 'react';
import { Link, useNavigate, useSearchParams } from 'react-router-dom';
import popcornWatcher from '../assets/popcorn_watcher.jpg';
import { PosterScreen } from '../components/PosterScreen';
import { TicketCard, TicketDivider } from '../components/TicketCard';
import { DIALOGUES } from '../data/dialogues';
import { useLiveDialogues } from '../lib/liveDialogues';
import { api, ApiError, type InviteCreated } from '../lib/api';
import { useRealtime, type WsEnvelope } from '../lib/ws';

export function MatchmakingPage() {
  const navigate = useNavigate();
  const liveD = useLiveDialogues();
  const [params] = useSearchParams();
  const inviteOnlyMode = params.get('mode') === 'invite';

  const meQuery = useQuery({
    queryKey: ['me'],
    queryFn: api.getMe,
    retry: (count, err) => !(err instanceof ApiError && err.status === 401) && count < 1,
  });
  const user = meQuery.data ?? null;
  const unauthenticated = meQuery.error instanceof ApiError && meQuery.error.status === 401;

  const [queueState, setQueueState] = useState<'idle' | 'searching' | 'long_wait' | 'found'>('idle');
  const [ticketCode, setTicketCode] = useState('');
  const [elapsedSec, setElapsedSec] = useState(0);
  const [timedOut, setTimedOut] = useState(false);
  const [errorMsg, setErrorMsg] = useState('');
  const [invite, setInvite] = useState<InviteCreated | null>(null);
  const [copied, setCopied] = useState(false);
  const joinedRef = useRef(false);
  const queueStateRef = useRef<'idle' | 'searching' | 'long_wait' | 'found'>('idle');
  queueStateRef.current = queueState;

  const onFrame = useCallback(
    (env: WsEnvelope) => {
      const p = (env.payload ?? {}) as Record<string, unknown>;
      if (env.type === 'queue.status') {
        setTicketCode(String(p.ticketCode ?? ''));
        setElapsedSec(Number(p.elapsedSec ?? 0));
        setQueueState(p.state === 'long_wait' ? 'long_wait' : 'searching');
        setErrorMsg('');
      } else if (env.type === 'queue.timeout') {
        setElapsedSec(Number(p.elapsedSec ?? 30));
        setTimedOut(true);
      } else if (env.type === 'match.found' && env.roomId) {
        setQueueState('found');
        window.setTimeout(() => navigate(`/battle/${env.roomId}`), 250);
      } else if (env.type === 'error') {
        const code = String(p.code ?? '');
        if (code === 'ALREADY_QUEUED') {
          setQueueState('searching');
          return;
        }
        setErrorMsg(String(p.message ?? 'Matchmaking error.'));
      }
    },
    [navigate],
  );

  const { status, send } = useRealtime(onFrame);

  useEffect(() => {
    if (!user || status !== 'open' || inviteOnlyMode || invite || joinedRef.current) return;
    joinedRef.current = true;
    send('queue.join', '', { mode: 'quiz_1v1' });
  }, [user, status, inviteOnlyMode, invite, send]);

  useEffect(() => {
    if (queueState !== 'searching' && queueState !== 'long_wait') return;
    const id = window.setInterval(() => setElapsedSec((s) => s + 1), 1000);
    return () => window.clearInterval(id);
  }, [queueState]);

  useEffect(() => {
    return () => {
      if (joinedRef.current && queueStateRef.current !== 'found') {
        send('queue.cancel', '', {});
      }
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  const createInviteMut = useMutation({
    mutationFn: () => api.createInvite('quiz_1v1'),
    onSuccess: (data) => {
      setInvite(data);
      setQueueState('idle');
      joinedRef.current = false;
      setErrorMsg('');
      send('queue.cancel', '', {});
    },
    onError: (err) => setErrorMsg(err instanceof ApiError ? err.message : 'Could not create invite link.'),
  });

  const cancelInviteMut = useMutation({
    mutationFn: (code: string) => api.cancelInvite(code),
    onSuccess: () => {
      setInvite(null);
      setCopied(false);
    },
  });

  const botMut = useMutation({
    mutationFn: () => api.startBotBattle(),
    onSuccess: (data) => {
      joinedRef.current = false;
      navigate(`/battle/${data.battleId}`);
    },
    onError: (err) => setErrorMsg(err instanceof ApiError ? err.message : 'Could not start bot practice.'),
  });

  const handleCancelQueue = () => {
    send('queue.cancel', '', {});
    joinedRef.current = false;
    setQueueState('idle');
    setTimedOut(false);
    setElapsedSec(0);
    navigate('/');
  };

  const handleCopyInvite = async () => {
    if (!invite) return;
    const fullUrl = `${window.location.origin}${invite.path}`;
    try {
      await navigator.clipboard.writeText(fullUrl);
      setCopied(true);
      window.setTimeout(() => setCopied(false), 2000);
    } catch {
      setErrorMsg(`Copy link: ${fullUrl}`);
    }
  };

  const inviteUrl = invite ? `${window.location.origin}${invite.path}` : '';
  const secsPadded = String(elapsedSec).padStart(2, '0');

  return (
    <PosterScreen variant="mustard" showNav={false}>
      {/* Top Bar matching 03 */}
      <header className="px-gutter-md pt-gutter-md pb-gutter-sm flex items-center justify-between gap-gutter-sm">
        <button
          type="button"
          onClick={handleCancelQueue}
          className="min-h-[42px] px-gutter-md bg-light-card text-ink-brown border-2 border-ink-brown ink-shadow-sm font-label text-label-sm uppercase inline-flex items-center gap-1"
        >
          <span aria-hidden="true">✕</span>
          <span>CANCEL</span>
        </button>
        <span className="bg-ink-brown text-light-card px-gutter-sm py-gutter-xs font-label text-[11px] font-bold uppercase truncate">
          {invite ? 'PRIVATE SHOW' : queueState === 'found' ? 'RIVAL FOUND' : 'WAITING FOR THE SHOW'}
        </span>
      </header>

      <main className="flex-1 px-gutter-md py-gutter-sm flex flex-col justify-between gap-gutter-md">
        {(status === 'reconnecting' || status === 'connecting') && user && (
          <p className="bg-light-card text-ink-brown border-2 border-ink-brown p-gutter-xs font-label text-[11px] font-bold uppercase text-center">
            {liveD.getText('rankingsOffline', DIALOGUES.rankingsOffline)} • {status === 'reconnecting' ? 'RECONNECTING...' : 'CONNECTING...'}
          </p>
        )}

        {status === 'replaced' && (
          <TicketCard bgClass="bg-poster-red text-on-poster-red" className="p-gutter-md text-center flex flex-col gap-gutter-sm">
            <p className="font-headline text-headline-sm uppercase">OPENED IN ANOTHER TAB</p>
            <button
              type="button"
              onClick={() => window.location.reload()}
              className="min-h-[44px] bg-mustard text-on-mustard border-2 border-ink-brown font-label text-label-sm uppercase"
            >
              USE THIS TAB
            </button>
          </TicketCard>
        )}

        {unauthenticated && (
          <TicketCard className="p-gutter-lg text-center flex flex-col gap-gutter-md my-auto">
            <h1 className="font-headline text-headline-md uppercase">PICK A HERO FIRST</h1>
            <p className="font-body text-body-md text-muted-ink">
              Create a Guest pass with your nickname and hero cut-out before entering the arena.
            </p>
            <Link
              to="/heroes"
              className="min-h-[48px] bg-poster-red text-on-poster-red border-2 border-ink-brown ink-shadow-sm font-headline text-headline-sm uppercase inline-flex items-center justify-center"
            >
              PICK YOUR HERO
            </Link>
          </TicketCard>
        )}

        {errorMsg && (
          <p role="alert" className="bg-poster-red text-on-poster-red border-2 border-ink-brown p-gutter-sm font-label text-label-sm uppercase text-center">
            {errorMsg}
          </p>
        )}

        {user && !invite && (
          <>
            {/* Large Circular Reel Badge + Headline */}
            <section className="flex flex-col items-center text-center gap-gutter-sm pt-2">
              <div className="w-[156px] h-[156px] rounded-full bg-light-card border-[4px] border-ink-brown ink-shadow p-2.5 flex items-center justify-center">
                <div className="w-full h-full rounded-full border-2 border-dashed border-ink-brown flex flex-col items-center justify-center">
                  <span className="font-headline text-display-xl leading-none text-ink-brown tabular-nums">
                    {secsPadded}
                  </span>
                  <span className="font-label text-[11px] font-bold uppercase text-poster-red tracking-wider">
                    REEL QUEUE
                  </span>
                </div>
              </div>

              <h1 className="font-headline text-display-lg uppercase text-ink-brown leading-[0.95] mt-1">
                {queueState === 'found' ? 'RIVAL FOUND!' : 'FINDING YOUR RIVAL...'}
              </h1>
            </section>

            {/* Cartoon Dialogue Box */}
            <TicketCard className="p-gutter-sm flex items-center gap-gutter-sm">
              <img
                src={popcornWatcher}
                alt="Popcorn fan waiting"
                className="w-12 h-12 object-cover border-2 border-ink-brown shrink-0"
              />
              <p className="font-body text-body-md font-bold text-ink-brown">
                {queueState === 'found'
                  ? liveD.getText('matchmaking.found', DIALOGUES.matchmaking.found.text)
                  : queueState === 'long_wait'
                    ? liveD.getText('matchmaking.wait', DIALOGUES.matchmaking.wait.text)
                    : liveD.getText('matchmaking.searching', DIALOGUES.matchmaking.searching.text)}
              </p>
            </TicketCard>

            {/* Admit One Ticket Card */}
            <TicketCard className="p-gutter-md flex flex-col gap-gutter-sm">
              <div className="flex items-center justify-between gap-gutter-xs">
                <span className="font-label text-[11px] font-bold uppercase text-muted-ink">
                  MATINEE ADMIT ONE
                </span>
                <span className="bg-poster-red text-on-poster-red px-gutter-sm py-[2px] font-label text-[10px] font-bold uppercase truncate">
                  {user.selectedHero?.name ?? 'HERO'} SIDE
                </span>
              </div>
              <TicketDivider />
              <div className="flex items-end justify-between gap-gutter-xs">
                <div className="min-w-0">
                  <p className="font-label text-[10px] font-bold uppercase text-muted-ink">TICKET QUEUE NO.</p>
                  <p className="font-headline text-headline-md uppercase tabular-nums leading-none truncate">
                    {ticketCode || 'PENDING'}
                  </p>
                </div>
                <div className="text-right shrink-0">
                  <p className="font-label text-[10px] font-bold uppercase text-muted-ink">SHOW FORMAT</p>
                  <p className="font-headline text-headline-sm uppercase leading-none">5 ROUNDS</p>
                </div>
              </div>
            </TicketCard>

            {/* 30s Timeout: Invite Link OR Opt-in Bot Practice */}
            {timedOut && (
              <TicketCard thick className="p-gutter-md flex flex-col gap-gutter-xs">
                <p className="font-headline text-headline-sm uppercase text-center text-poster-red">
                  NO RIVAL YET (30S)
                </p>
                <p className="font-body text-[12px] text-center text-muted-ink">
                  Invite a friend (10-min code) or play an opt-in bot practice round (0 ranking points).
                </p>
                <button
                  type="button"
                  disabled={createInviteMut.isPending}
                  onClick={() => createInviteMut.mutate()}
                  className="min-h-[46px] w-full bg-poster-red text-on-poster-red border-2 border-ink-brown ink-shadow-sm font-label text-label-sm uppercase"
                >
                  {createInviteMut.isPending ? 'CREATING...' : 'CREATE INVITE LINK'}
                </button>
                <button
                  type="button"
                  disabled={botMut.isPending}
                  onClick={() => botMut.mutate()}
                  className="min-h-[46px] w-full bg-cream text-ink-brown border-2 border-ink-brown font-label text-label-sm uppercase"
                >
                  {botMut.isPending ? 'STARTING...' : 'PRACTICE VS BOT (0 PTS)'}
                </button>
              </TicketCard>
            )}

            {/* Bottom Red Action Bar */}
            <div className="flex flex-col gap-gutter-xs pb-gutter-sm">
              {queueState === 'idle' && (
                <button
                  type="button"
                  onClick={() => {
                    joinedRef.current = true;
                    setTimedOut(false);
                    setElapsedSec(0);
                    send('queue.join', '', { mode: 'quiz_1v1' });
                  }}
                  className="min-h-[50px] w-full bg-poster-red text-on-poster-red border-2 border-ink-brown ink-shadow font-headline text-headline-sm uppercase"
                >
                  FIND RIVAL →
                </button>
              )}
              {!timedOut && (
                <button
                  type="button"
                  disabled={createInviteMut.isPending}
                  onClick={() => createInviteMut.mutate()}
                  className="min-h-[48px] w-full bg-poster-red text-on-poster-red border-2 border-ink-brown ink-shadow font-headline text-headline-sm uppercase"
                >
                  {createInviteMut.isPending ? 'CREATING...' : 'CHALLENGE A FRIEND →'}
                </button>
              )}
            </div>
          </>
        )}

        {user && invite && (
          <TicketCard thick className="p-gutter-lg flex flex-col gap-gutter-md text-center my-auto">
            <span className="self-center bg-poster-red text-on-poster-red border border-ink-brown px-gutter-sm py-gutter-xs font-label text-label-sm uppercase">
              SINGLE USE • 10 MIN EXPIRY
            </span>
            <p className="font-headline text-display-lg uppercase tracking-widest tabular-nums bg-cream border-2 border-dashed border-ink-brown py-gutter-md">
              {invite.code}
            </p>
            <p className="font-body text-body-md text-muted-ink break-all">{inviteUrl}</p>
            <button
              type="button"
              onClick={handleCopyInvite}
              className="min-h-[50px] w-full bg-mustard text-on-mustard border-2 border-ink-brown ink-shadow-sm font-headline text-headline-sm uppercase"
            >
              {copied ? 'LINK COPIED' : 'COPY INVITE LINK'}
            </button>
            <p className="font-label text-label-sm uppercase text-deep-teal">WAITING FOR FRIEND TO JOIN...</p>
            <button
              type="button"
              disabled={cancelInviteMut.isPending}
              onClick={() => cancelInviteMut.mutate(invite.code)}
              className="min-h-[46px] w-full bg-cream text-ink-brown border-2 border-ink-brown font-label text-label-sm uppercase"
            >
              CANCEL INVITE
            </button>
          </TicketCard>
        )}
      </main>
    </PosterScreen>
  );
}