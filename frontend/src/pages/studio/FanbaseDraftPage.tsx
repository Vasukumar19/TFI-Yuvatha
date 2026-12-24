import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { Link, useNavigate, useParams, useSearchParams } from 'react-router-dom';
import { PosterScreen } from '../../components/PosterScreen';
import { TicketCard } from '../../components/TicketCard';
import { ShareAndReport, StatusChip, StudioHeader } from '../../components/studio/StudioParts';
import { TalentPicker } from '../../components/studio/TalentPicker';
import { DIALOGUES } from '../../data/dialogues';
import type { TalentItem, TalentRole } from '../../lib/adminApi';
import { ApiError } from '../../lib/api';
import { useLiveDialogues } from '../../lib/liveDialogues';
import { scrollToElement } from '../../lib/scroll';
import { studioApi, type CreationView, type DraftRoomView } from '../../lib/studioApi';
import { useRealtime, type WsEnvelope } from '../../lib/ws';

const SNAKE_LABELS = [
  '1. A • HERO',
  '2. B • HERO',
  '3. B • VILLAIN',
  '4. A • VILLAIN',
  '5. A • DIRECTOR',
  '6. B • DIRECTOR',
  '7. B • MUSIC',
  '8. A • MUSIC',
];

function DraftVoteCard({
  cv,
  onVoted,
}: {
  cv: CreationView;
  onVoted: () => void;
}) {
  const [msg, setMsg] = useState('');
  const dv = cv.draft;
  if (!dv) return null;

  const voteMut = useMutation({
    mutationFn: (choice: 'FILM_A' | 'FILM_B') =>
      studioApi.castVote(cv.id, { targetType: 'creation', choice }),
    onSuccess: () => {
      setMsg('');
      onVoted();
    },
    onError: (e) => setMsg(e instanceof ApiError ? e.message : 'Vote failed.'),
  });

  return (
    <TicketCard thick className="p-gutter-sm flex flex-col gap-gutter-xs">
      <div className="flex items-center justify-between gap-2">
        <span className="font-label text-[10px] font-bold uppercase text-deep-teal">
          {cv.blind ? 'HIDDEN CREATOR' : 'REVEALED'}
        </span>
        <StatusChip status={cv.status} />
      </div>
      <div className="grid grid-cols-2 gap-gutter-xs">
        <div className="bg-poster-red text-on-poster-red border-2 border-ink-brown p-2 flex flex-col gap-1">
          <p className="font-label text-[9px] font-bold uppercase">
            {cv.blind ? 'FILM A' : `BY ${dv.filmAOwner ?? 'FAN'}`}
          </p>
          <p className="font-headline text-[16px] uppercase leading-tight break-words">{dv.filmATitle}</p>
          <div className="flex flex-col gap-0.5 text-[10px] font-body pt-1 border-t border-on-poster-red/40">
            {dv.filmAPicks.map((p) => (
              <span key={p.pickOrder} className="truncate">
                <b>{p.role[0]}:</b> {p.name}
              </span>
            ))}
          </div>
          {!cv.blind && (
            <p className="font-headline text-[15px] tabular-nums pt-1">
              {dv.filmAVotes ?? 0} ({dv.filmAPct ?? 0}%)
            </p>
          )}
          {cv.canVote && (
            <button
              type="button"
              disabled={voteMut.isPending}
              onClick={() => voteMut.mutate('FILM_A')}
              className="mt-1 min-h-[36px] bg-mustard text-on-mustard border-2 border-ink-brown font-label text-[9px] font-bold uppercase"
            >
              VOTE A
            </button>
          )}
        </div>
        <div className="bg-deep-teal text-on-deep-teal border-2 border-ink-brown p-2 flex flex-col gap-1">
          <p className="font-label text-[9px] font-bold uppercase">
            {cv.blind ? 'FILM B' : `BY ${dv.filmBOwner ?? 'FAN'}`}
          </p>
          <p className="font-headline text-[16px] uppercase leading-tight break-words">{dv.filmBTitle}</p>
          <div className="flex flex-col gap-0.5 text-[10px] font-body pt-1 border-t border-on-deep-teal/40">
            {dv.filmBPicks.map((p) => (
              <span key={p.pickOrder} className="truncate">
                <b>{p.role[0]}:</b> {p.name}
              </span>
            ))}
          </div>
          {!cv.blind && (
            <p className="font-headline text-[15px] tabular-nums pt-1">
              {dv.filmBVotes ?? 0} ({dv.filmBPct ?? 0}%)
            </p>
          )}
          {cv.canVote && (
            <button
              type="button"
              disabled={voteMut.isPending}
              onClick={() => voteMut.mutate('FILM_B')}
              className="mt-1 min-h-[36px] bg-mustard text-on-mustard border-2 border-ink-brown font-label text-[9px] font-bold uppercase"
            >
              VOTE B
            </button>
          )}
        </div>
      </div>
      {msg && <p className="font-label text-[10px] font-bold uppercase text-poster-red">{msg}</p>}
      <ShareAndReport creationId={cv.id} canReport={!cv.isMine} comments={cv.comments ?? []} onCommentAdded={onVoted} />
    </TicketCard>
  );
}

export function FanbaseDraftPage() {
  const { id: paramRoomId, code: paramCode } = useParams();
  const [searchParams] = useSearchParams();
  const creationParam = searchParams.get('creation') ?? '';
  const nav = useNavigate();
  const qc = useQueryClient();
  const liveD = useLiveDialogues();

  const [tab, setTab] = useState<'room' | 'vote' | 'mine'>(creationParam ? 'vote' : 'room');
  const [roomSnap, setRoomSnap] = useState<DraftRoomView | null>(null);
  const [filmATitle, setFilmATitle] = useState('');
  const [joinCode, setJoinCode] = useState(paramCode ?? '');
  const [filmBTitle, setFilmBTitle] = useState('');
  const [errMsg, setErrMsg] = useState('');
  const draftPickerRef = useRef<HTMLDivElement | null>(null);
  const [nowMs, setNowMs] = useState(Date.now());

  const activeRoomId = paramRoomId ?? roomSnap?.id ?? '';

  const onFrame = useCallback((env: WsEnvelope) => {
    if (env.type === 'draft.snapshot' || env.type === 'draft.ready') {
      const p = env.payload as unknown as DraftRoomView;
      if (p && p.id) {
        setRoomSnap(p);
        if (p.state === 'ready' && p.creationId) {
          qc.invalidateQueries({ queryKey: ['studioList', 'fanbase_draft'] });
        }
      }
    } else if (env.type === 'error' && env.roomId) {
      const ep = env.payload as { message?: string };
      if (ep?.message) setErrMsg(ep.message);
    }
  }, [qc]);

  const { status: wsStatus, serverNowMs, send } = useRealtime(onFrame);

  useEffect(() => {
    if (activeRoomId && wsStatus === 'open') {
      send('draft.join', activeRoomId, {});
    }
  }, [activeRoomId, wsStatus, send]);

  // Initial / reconnect REST fetch to guarantee recovery even if WS drops.
  useEffect(() => {
    if (tab === 'room' && roomSnap?.state === 'picking' && roomSnap.isMyTurn) {
      scrollToElement(draftPickerRef.current, 'start');
    }
  }, [tab, roomSnap?.state, roomSnap?.turnIndex, roomSnap?.isMyTurn]);

  const roomQ = useQuery({
    queryKey: ['draftRoom', activeRoomId],
    queryFn: () => studioApi.getDraftRoom(activeRoomId),
    enabled: Boolean(activeRoomId),
    refetchInterval: roomSnap?.state === 'picking' || roomSnap?.state === 'waiting' ? 3000 : false,
  });

  useEffect(() => {
    if (roomQ.data) setRoomSnap(roomQ.data);
  }, [roomQ.data]);

  useEffect(() => {
    const t = window.setInterval(() => setNowMs(serverNowMs()), 250);
    return () => window.clearInterval(t);
  }, [serverNowMs]);

  const myDraftsQ = useQuery({
    queryKey: ['myDrafts'],
    queryFn: studioApi.listMyDrafts,
    enabled: tab === 'mine',
  });

  const voteListQ = useQuery({
    queryKey: ['studioList', 'fanbase_draft', 'friends'],
    queryFn: () => studioApi.listCreations('fanbase_draft', 'friends'),
    enabled: tab === 'vote' && !creationParam,
  });

  const voteOneQ = useQuery({
    queryKey: ['studioItem', creationParam],
    queryFn: () => studioApi.getCreation(creationParam),
    enabled: Boolean(creationParam),
  });

  const createMut = useMutation({
    mutationFn: () => studioApi.createDraftRoom(filmATitle.trim()),
    onSuccess: (rv) => {
      setErrMsg('');
      setRoomSnap(rv);
      nav(`/studio/draft/${rv.id}`, { replace: true });
    },
    onError: (e) => setErrMsg(e instanceof ApiError ? e.message : 'Could not create draft room.'),
  });

  const joinMut = useMutation({
    mutationFn: () => studioApi.joinDraftByCode(joinCode.trim().toUpperCase(), filmBTitle.trim()),
    onSuccess: (rv) => {
      setErrMsg('');
      setRoomSnap(rv);
      nav(`/studio/draft/${rv.id}`, { replace: true });
    },
    onError: (e) => setErrMsg(e instanceof ApiError ? e.message : 'Could not join draft room.'),
  });

  const pickMut = useMutation({
    mutationFn: (item: TalentItem) => {
      if (!roomSnap) throw new Error('No room');
      return studioApi.pickDraft(roomSnap.id, roomSnap.turnIndex, item.id);
    },
    onSuccess: (rv) => {
      setErrMsg('');
      setRoomSnap(rv);
    },
    onError: (e) => setErrMsg(e instanceof ApiError ? e.message : 'Pick rejected.'),
  });

  const remainingSec = useMemo(() => {
    if (!roomSnap?.turnExpiresAt || roomSnap.state !== 'picking') return 0;
    const ms = Date.parse(roomSnap.turnExpiresAt) - nowMs;
    return Math.max(0, Math.ceil(ms / 1000));
  }, [roomSnap?.turnExpiresAt, roomSnap?.state, nowMs]);

  const takenIds = useMemo(() => (roomSnap?.picks ?? []).map((p) => p.talentId), [roomSnap?.picks]);
  const takenNames = useMemo(() => (roomSnap?.picks ?? []).map((p) => p.name), [roomSnap?.picks]);

  const dialogueLine = roomSnap?.state === 'ready'
    ? liveD.getText('draft.bothReady', DIALOGUES.draft.bothReady)
    : roomSnap?.isMyTurn
      ? liveD.getText('draft.yourTurn', DIALOGUES.draft.yourTurn)
      : roomSnap && roomSnap.picks.length > 0
        ? liveD.getText('draft.taken', DIALOGUES.draft.taken)
        : liveD.getText('draft.yourTurn', DIALOGUES.draft.yourTurn);

  const roundNo = roomSnap ? Math.min(4, Math.floor(roomSnap.turnIndex / 2) + 1) : 1;
  const inviteLink = roomSnap?.inviteCode ? `${window.location.origin}/studio/draft/join/${roomSnap.inviteCode}` : '';

  const voteItems = creationParam ? (voteOneQ.data ? [voteOneQ.data] : []) : (voteListQ.data?.items ?? []);

  return (
    <PosterScreen variant="cream" showNav>
      <StudioHeader
        title="FANBASE DRAFT"
        badge={roomSnap?.state === 'picking' ? `${remainingSec}s` : '1v1'}
        variant="teal"
      />

      <main className="flex-1 px-gutter-md py-gutter-sm flex flex-col gap-gutter-sm pb-gutter-lg">
        {/* Tabs */}
        <div className="grid grid-cols-3 border-2 border-ink-brown">
          {([
            ['room', 'DRAFT ROOM'],
            ['vote', 'FRIENDS VOTE'],
            ['mine', 'MY DRAFTS'],
          ] as const).map(([k, lbl], i) => (
            <button
              key={k}
              type="button"
              onClick={() => setTab(k)}
              className={`min-h-[38px] font-label text-[10px] font-bold uppercase ${i < 2 ? 'border-r-2 border-ink-brown' : ''} ${
                tab === k ? 'bg-ink-brown text-light-card' : 'bg-light-card text-ink-brown'
              }`}
            >
              {lbl}
            </button>
          ))}
        </div>

        {/* Mustard Dialogue Bar matching prototype 11 */}
        <div className="bg-mustard text-on-mustard border-2 border-ink-brown p-2 flex items-center justify-between gap-2">
          <span className="font-body text-[12px] font-bold">{dialogueLine}</span>
          {activeRoomId && (
            <span className="bg-ink-brown text-light-card px-1.5 py-[1px] font-label text-[9px] uppercase shrink-0">
              {wsStatus === 'open' ? 'LIVE' : 'SYNC'}
            </span>
          )}
        </div>

        {errMsg && (
          <p role="alert" className="bg-poster-red text-on-poster-red border-2 border-ink-brown p-2 font-label text-[10px] font-bold uppercase">
            {errMsg}
          </p>
        )}

        {tab === 'room' && !roomSnap && (
          <div className="flex flex-col gap-gutter-sm">
            <TicketCard className="p-gutter-sm flex flex-col gap-2">
              <h2 className="font-headline text-headline-sm uppercase text-deep-teal">START 1V1 SNAKE DRAFT</h2>
              <p className="font-body text-[11px] text-muted-ink">
                A-B-B-A order across Hero, Villain, Director, Music. 20s per pick. Auto-pick on timeout.
              </p>
              <input
                type="text"
                maxLength={48}
                value={filmATitle}
                onChange={(e) => setFilmATitle(e.target.value)}
                placeholder="Your draft film title..."
                className="min-h-[42px] bg-cream border-2 border-ink-brown px-2 font-body text-body-md"
              />
              <button
                type="button"
                disabled={filmATitle.trim().length < 2 || createMut.isPending}
                onClick={() => createMut.mutate()}
                className="min-h-[44px] bg-mustard text-on-mustard border-2 border-ink-brown ink-shadow-sm font-label text-[11px] font-bold uppercase disabled:opacity-45"
              >
                {createMut.isPending ? 'CREATING...' : 'CREATE INVITE ROOM'}
              </button>
            </TicketCard>

            <TicketCard className="p-gutter-sm flex flex-col gap-2">
              <h2 className="font-headline text-headline-sm uppercase text-poster-red">JOIN WITH INVITE CODE</h2>
              <input
                type="text"
                maxLength={8}
                value={joinCode}
                onChange={(e) => setJoinCode(e.target.value.toUpperCase())}
                placeholder="8-CHAR CODE"
                className="min-h-[42px] bg-cream border-2 border-ink-brown px-2 font-headline text-[18px] tracking-widest uppercase"
              />
              <input
                type="text"
                maxLength={48}
                value={filmBTitle}
                onChange={(e) => setFilmBTitle(e.target.value)}
                placeholder="Your draft film title..."
                className="min-h-[42px] bg-cream border-2 border-ink-brown px-2 font-body text-body-md"
              />
              <button
                type="button"
                disabled={joinCode.trim().length !== 8 || filmBTitle.trim().length < 2 || joinMut.isPending}
                onClick={() => joinMut.mutate()}
                className="min-h-[44px] bg-deep-teal text-on-deep-teal border-2 border-ink-brown ink-shadow-sm font-label text-[11px] font-bold uppercase disabled:opacity-45"
              >
                {joinMut.isPending ? 'JOINING...' : 'JOIN DRAFT'}
              </button>
            </TicketCard>
          </div>
        )}

        {tab === 'room' && roomSnap && (
          <div className="flex flex-col gap-gutter-sm">
            {roomSnap.state === 'waiting' && (
              <TicketCard bgClass="bg-mustard text-on-mustard" thick className="p-gutter-md flex flex-col gap-2 text-center">
                <p className="font-label text-[10px] font-bold uppercase">WAITING FOR FRIEND • 10 MIN EXPIRY</p>
                {roomSnap.inviteCode && (
                  <>
                    <p className="font-headline text-[32px] tracking-widest uppercase">{roomSnap.inviteCode}</p>
                    <p className="font-body text-[11px] break-all bg-light-card text-ink-brown border-2 border-ink-brown p-1.5">
                      {inviteLink}
                    </p>
                    <button
                      type="button"
                      onClick={() => navigator.clipboard?.writeText(inviteLink)}
                      className="min-h-[40px] bg-ink-brown text-light-card font-label text-[10px] font-bold uppercase"
                    >
                      COPY INVITE LINK
                    </button>
                  </>
                )}
              </TicketCard>
            )}

            {/* Snake order strip */}
            {roomSnap.state !== 'waiting' && (
              <>
                <div className="grid grid-cols-4 gap-1">
                  {SNAKE_LABELS.map((lbl, idx) => {
                    const p = roomSnap.picks.find((x) => x.pickOrder === idx);
                    const cur = roomSnap.state === 'picking' && roomSnap.turnIndex === idx;
                    return (
                      <div
                        key={lbl}
                        className={`border-2 border-ink-brown p-1 text-center ${
                          p
                            ? p.side === 'A'
                              ? 'bg-poster-red text-on-poster-red'
                              : 'bg-deep-teal text-on-deep-teal'
                            : cur
                              ? 'bg-mustard text-on-mustard'
                              : 'bg-light-card text-ink-brown'
                        }`}
                      >
                        <p className="font-label text-[8px] font-bold uppercase leading-tight">{lbl}</p>
                        <p className="font-headline text-[11px] uppercase truncate">
                          {p ? `${p.name}${p.autoPicked ? '*' : ''}` : cur ? 'LIVE' : '—'}
                        </p>
                      </div>
                    );
                  })}
                </div>

                {roomSnap.state === 'picking' && (
                  <div ref={draftPickerRef} className="scroll-mt-3">
                  <TicketCard className="p-gutter-sm flex flex-col gap-2">
                    <div className="flex items-center justify-between gap-2">
                      <span className="font-headline text-headline-sm uppercase">
                        ROUND {roundNo} / 4 • {roomSnap.activeRole}
                      </span>
                      <span className={`px-2 py-0.5 border-2 border-ink-brown font-headline text-[16px] tabular-nums ${roomSnap.isMyTurn ? 'bg-mustard text-on-mustard' : 'bg-cream text-ink-brown'}`}>
                        {remainingSec}s
                      </span>
                    </div>
                    <p className="font-label text-[10px] font-bold uppercase text-muted-ink">
                      {roomSnap.isMyTurn ? 'YOUR PICK — SELECT BELOW' : `WAITING FOR SIDE ${roomSnap.activeSide}...`}
                    </p>
                    <TalentPicker
                      fixedRole={roomSnap.activeRole as TalentRole}
                      excludedIds={takenIds}
                      excludedNames={takenNames}
                      allowOverBudget
                      onSelect={roomSnap.isMyTurn && !pickMut.isPending ? (item) => pickMut.mutate(item) : undefined}
                    />
                  </TicketCard>
                  </div>
                )}

                {roomSnap.state === 'ready' && roomSnap.creationId && (
                  <TicketCard bgClass="bg-deep-teal text-on-deep-teal" thick className="p-gutter-md flex flex-col gap-2 text-center">
                    <p className="font-headline text-headline-md uppercase">BOTH FILMS READY</p>
                    <Link
                      to={`/studio/draft?creation=${encodeURIComponent(roomSnap.creationId)}`}
                      onClick={() => setTab('vote')}
                      className="min-h-[44px] bg-mustard text-on-mustard border-2 border-ink-brown font-label text-[11px] font-bold uppercase inline-flex items-center justify-center"
                    >
                      OPEN FRIENDS VOTE
                    </Link>
                  </TicketCard>
                )}
              </>
            )}

            <button
              type="button"
              onClick={() => {
                setRoomSnap(null);
                nav('/studio/draft');
              }}
              className="min-h-[38px] bg-light-card text-ink-brown border-2 border-ink-brown font-label text-[10px] font-bold uppercase"
            >
              NEW / OTHER ROOM
            </button>
          </div>
        )}

        {tab === 'vote' && (
          <div className="flex flex-col gap-gutter-sm">
            {(voteListQ.isLoading || voteOneQ.isLoading) && (
              <TicketCard className="p-gutter-md text-center font-label text-[11px] uppercase">LOADING...</TicketCard>
            )}
            {!voteListQ.isLoading && !voteOneQ.isLoading && voteItems.length === 0 && (
              <TicketCard className="p-gutter-md text-center font-body text-body-md text-muted-ink">
                No completed friend drafts ready for voting yet.
              </TicketCard>
            )}
            {voteItems.map((cv) => (
              <DraftVoteCard
                key={cv.id}
                cv={cv}
                onVoted={() => {
                  qc.invalidateQueries({ queryKey: ['studioList', 'fanbase_draft', 'friends'] });
                  if (creationParam) qc.invalidateQueries({ queryKey: ['studioItem', creationParam] });
                }}
              />
            ))}
          </div>
        )}

        {tab === 'mine' && (
          <div className="flex flex-col gap-gutter-xs">
            {myDraftsQ.isLoading && (
              <TicketCard className="p-gutter-md text-center font-label text-[11px] uppercase">LOADING...</TicketCard>
            )}
            {!myDraftsQ.isLoading && (myDraftsQ.data?.items ?? []).length === 0 && (
              <TicketCard className="p-gutter-md text-center font-body text-body-md text-muted-ink">
                No drafts yet. Create an invite room to start!
              </TicketCard>
            )}
            {(myDraftsQ.data?.items ?? []).map((dr) => (
              <Link
                key={dr.id}
                to={`/studio/draft/${dr.id}`}
                onClick={() => {
                  setRoomSnap(dr);
                  setTab('room');
                }}
                className="bg-light-card border-2 border-ink-brown p-2.5 flex items-center justify-between gap-2"
              >
                <div className="min-w-0">
                  <p className="font-headline text-[16px] uppercase truncate">
                    {dr.filmATitle} vs {dr.filmBTitle || 'WAITING...'}
                  </p>
                  <p className="font-label text-[9px] font-bold uppercase text-muted-ink">
                    {dr.picks.length}/8 PICKS
                  </p>
                </div>
                <StatusChip status={dr.state} />
              </Link>
            ))}
          </div>
        )}
      </main>
    </PosterScreen>
  );
}