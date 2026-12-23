import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';
import { useSearchParams } from 'react-router-dom';
import { PosterScreen } from '../../components/PosterScreen';
import { TicketCard } from '../../components/TicketCard';
import {
  CreateOwnBar,
  ScopeTabs,
  ShareAndReport,
  StatusChip,
  StudioHeader,
} from '../../components/studio/StudioParts';
import { DIALOGUES } from '../../data/dialogues';
import { ApiError } from '../../lib/api';
import { useLiveDialogues } from '../../lib/liveDialogues';
import { studioApi, type CreationView } from '../../lib/studioApi';

function formatIST(iso?: string): string {
  if (!iso) return '';
  try {
    return new Date(iso).toLocaleString('en-IN', {
      timeZone: 'Asia/Kolkata',
      weekday: 'short',
      hour: '2-digit',
      minute: '2-digit',
      day: '2-digit',
      month: 'short',
    }) + ' IST';
  } catch {
    return iso;
  }
}

function ClashCard({ cv, onChanged }: { cv: CreationView; onChanged: () => void }) {
  const [msg, setMsg] = useState('');
  const rc = cv.releaseClash;
  if (!rc) return null;

  const voteMut = useMutation({
    mutationFn: (choice: 'FILM_A' | 'FILM_B') =>
      studioApi.castVote(cv.id, { targetType: 'creation', choice }),
    onSuccess: () => {
      setMsg('');
      onChanged();
    },
    onError: (e) => setMsg(e instanceof ApiError ? e.message : 'Vote failed.'),
  });

  const respondMut = useMutation({
    mutationFn: (action: 'accept' | 'decline') => studioApi.respondReleaseClash(cv.id, action),
    onSuccess: () => {
      setMsg('');
      onChanged();
    },
    onError: (e) => setMsg(e instanceof ApiError ? e.message : 'Could not update consent.'),
  });

  const windowBadge =
    rc.windowState === 'pending_consent'
      ? 'AWAITING APPROVAL'
      : rc.windowState === 'in_review'
        ? 'ADMIN REVIEW'
        : rc.windowState === 'scheduled'
          ? 'OPENS FRI 18:00 IST'
          : rc.windowState === 'open'
            ? 'VOTING OPEN'
            : rc.windowState === 'declined'
              ? 'DECLINED'
              : 'CLOSED';

  return (
    <TicketCard thick className="p-gutter-sm flex flex-col gap-gutter-xs">
      <div className="flex items-center justify-between gap-2 flex-wrap">
        <span className="bg-ink-brown text-light-card px-1.5 py-[1px] font-label text-[9px] font-bold uppercase">
          {windowBadge}
        </span>
        <div className="flex items-center gap-1">
          <span className="font-label text-[9px] font-bold uppercase text-muted-ink">{cv.visibility}</span>
          <StatusChip status={cv.status} />
        </div>
      </div>

      {(cv.opensAt || cv.closesAt) && (
        <p className="font-label text-[9px] font-bold uppercase text-muted-ink tabular-nums">
          {cv.opensAt ? `OPENS ${formatIST(cv.opensAt)}` : ''}{cv.closesAt ? ` • CLOSES ${formatIST(cv.closesAt)}` : ''}
        </p>
      )}

      {/* Opponent Consent Prompt */}
      {rc.isOpponent && rc.opponentStatus === 'pending' && (
        <div className="bg-mustard text-on-mustard border-2 border-ink-brown p-2 flex flex-col gap-2">
          <p className="font-body text-[12px] font-bold">
            Your Dream Cast &ldquo;{rc.filmBTitle}&rdquo; was challenged to a Release Clash. Approve to start?
          </p>
          <div className="grid grid-cols-2 gap-gutter-xs">
            <button
              type="button"
              disabled={respondMut.isPending}
              onClick={() => respondMut.mutate('accept')}
              className="min-h-[38px] bg-deep-teal text-on-deep-teal border-2 border-ink-brown font-label text-[10px] font-bold uppercase"
            >
              ACCEPT CLASH
            </button>
            <button
              type="button"
              disabled={respondMut.isPending}
              onClick={() => respondMut.mutate('decline')}
              className="min-h-[38px] bg-poster-red text-on-poster-red border-2 border-ink-brown font-label text-[10px] font-bold uppercase"
            >
              DECLINE
            </button>
          </div>
        </div>
      )}

      {/* Red Screen 1 vs Teal Screen 2 matching prototype 16 */}
      <div className="flex flex-col gap-gutter-xs">
        <div className="bg-poster-red text-on-poster-red border-2 border-ink-brown p-gutter-sm flex flex-col gap-1.5">
          <div className="flex items-center justify-between gap-2">
            <span className="font-label text-[9px] font-bold uppercase">
              {cv.blind ? 'SCREEN 1 • CREATOR HIDDEN' : `SCREEN 1 • BY ${rc.filmAOwner ?? 'FAN'}`}
            </span>
            <span className="bg-mustard text-on-mustard border border-ink-brown px-1 font-label text-[9px] font-bold tabular-nums">
              {rc.filmACoins} COINS
            </span>
          </div>
          <h3 className="font-headline text-[22px] uppercase leading-tight break-words">{rc.filmATitle}</h3>
          <p className="font-body text-[11px] leading-snug opacity-95">
            {rc.filmAPicks.map((p) => p.name).join(' • ')}
          </p>
          {!cv.blind && (
            <div className="flex flex-col gap-1 pt-1">
              <div className="h-3 bg-ink-brown/30 border border-ink-brown overflow-hidden">
                <div className="h-full bg-mustard" style={{ width: `${rc.filmAPct ?? 0}%` }} />
              </div>
              <p className="font-headline text-[15px] tabular-nums">
                {rc.filmAVotes ?? 0} VOTES ({rc.filmAPct ?? 0}%){rc.winnerSide === 'A' ? ' • WINNER' : ''}
              </p>
            </div>
          )}
          {cv.canVote && (
            <button
              type="button"
              disabled={voteMut.isPending}
              onClick={() => voteMut.mutate('FILM_A')}
              className="mt-1 min-h-[40px] bg-mustard text-on-mustard border-2 border-ink-brown font-label text-[10px] font-bold uppercase"
            >
              BUY TICKET (VOTE FILM 1)
            </button>
          )}
        </div>

        <div className="bg-deep-teal text-on-deep-teal border-2 border-ink-brown p-gutter-sm flex flex-col gap-1.5">
          <div className="flex items-center justify-between gap-2">
            <span className="font-label text-[9px] font-bold uppercase">
              {cv.blind ? 'SCREEN 2 • CREATOR HIDDEN' : `SCREEN 2 • BY ${rc.filmBOwner ?? 'FAN'}`}
            </span>
            <span className="bg-mustard text-on-mustard border border-ink-brown px-1 font-label text-[9px] font-bold tabular-nums">
              {rc.filmBCoins} COINS
            </span>
          </div>
          <h3 className="font-headline text-[22px] uppercase leading-tight break-words">{rc.filmBTitle}</h3>
          <p className="font-body text-[11px] leading-snug opacity-95">
            {rc.filmBPicks.map((p) => p.name).join(' • ')}
          </p>
          {!cv.blind && (
            <div className="flex flex-col gap-1 pt-1">
              <div className="h-3 bg-ink-brown/30 border border-ink-brown overflow-hidden">
                <div className="h-full bg-mustard" style={{ width: `${rc.filmBPct ?? 0}%` }} />
              </div>
              <p className="font-headline text-[15px] tabular-nums">
                {rc.filmBVotes ?? 0} VOTES ({rc.filmBPct ?? 0}%){rc.winnerSide === 'B' ? ' • WINNER' : ''}
              </p>
            </div>
          )}
          {cv.canVote && (
            <button
              type="button"
              disabled={voteMut.isPending}
              onClick={() => voteMut.mutate('FILM_B')}
              className="mt-1 min-h-[40px] bg-mustard text-on-mustard border-2 border-ink-brown font-label text-[10px] font-bold uppercase"
            >
              BUY TICKET (VOTE FILM 2)
            </button>
          )}
        </div>
      </div>

      {msg && <p className="font-label text-[10px] font-bold uppercase text-poster-red">{msg}</p>}
      <ShareAndReport creationId={cv.id} canReport={!cv.isMine && !rc.isOpponent} comments={cv.comments ?? []} onCommentAdded={onChanged} />
    </TicketCard>
  );
}

export function ReleaseClashPage() {
  const [params] = useSearchParams();
  const focusId = params.get('id') ?? '';
  const qc = useQueryClient();
  const liveD = useLiveDialogues();
  const [scope, setScope] = useState<'public' | 'friends' | 'mine'>('public');

  const listQ = useQuery({
    queryKey: ['studioList', 'release_clash', scope],
    queryFn: () => studioApi.listCreations('release_clash', scope),
    enabled: !focusId,
  });

  const focusQ = useQuery({
    queryKey: ['studioItem', focusId],
    queryFn: () => studioApi.getCreation(focusId),
    enabled: Boolean(focusId),
  });

  const items = focusId ? (focusQ.data ? [focusQ.data] : []) : (listQ.data?.items ?? []);

  return (
    <PosterScreen variant="cream" showNav>
      <StudioHeader title="RELEASE CLASH" badge="FRIDAY" variant="mustard" />

      <main className="flex-1 px-gutter-md py-gutter-sm flex flex-col gap-gutter-sm pb-gutter-lg">
        <CreateOwnBar to="/studio/release-clash/new" />

        {!focusId && <ScopeTabs value={scope} onChange={setScope} />}

        <div className="bg-light-card border-2 border-ink-brown p-2 font-body text-[12px] font-bold text-ink-brown">
          {items.length > 0
            ? liveD.getText('releaseClash.opening', DIALOGUES.releaseClash.opening)
            : liveD.getText('releaseClash.emptyHall', DIALOGUES.releaseClash.emptyHall)}
        </div>

        {(listQ.isLoading || focusQ.isLoading) && (
          <TicketCard className="p-gutter-md text-center font-label text-[11px] uppercase">LOADING...</TicketCard>
        )}

        {!listQ.isLoading && !focusQ.isLoading && items.length === 0 && (
          <TicketCard className="p-gutter-md text-center flex flex-col gap-2">
            <p className="font-body text-body-md text-muted-ink">
              No release clashes yet. Public clashes run Friday 18:00 to Sunday 23:59 IST. Friends clashes run 48 hours.
            </p>
          </TicketCard>
        )}

        {items.map((cv) => (
          <ClashCard
            key={cv.id}
            cv={cv}
            onChanged={() => {
              qc.invalidateQueries({ queryKey: ['studioList', 'release_clash', scope] });
              qc.invalidateQueries({ queryKey: ['studioHome'] });
              if (focusId) qc.invalidateQueries({ queryKey: ['studioItem', focusId] });
            }}
          />
        ))}
      </main>
    </PosterScreen>
  );
}