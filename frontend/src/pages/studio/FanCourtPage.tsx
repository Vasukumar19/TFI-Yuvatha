import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useEffect, useState } from 'react';
import { useSearchParams } from 'react-router-dom';
import slowClapAunty from '../../assets/slow_clap_aunty.jpg';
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
import { useLiveDialogues } from '../../lib/liveDialogues';
import { ApiError } from '../../lib/api';
import { studioApi, type StudioScope } from '../../lib/studioApi';

export function FanCourtPage() {
  const qc = useQueryClient();
  const liveD = useLiveDialogues();
  const [params] = useSearchParams();
  const initialId = params.get('id') ?? '';
  const initialCode = params.get('code') ?? '';

  const [scope, setScope] = useState<StudioScope>('public');
  const [selectedId, setSelectedId] = useState(initialId);
  const [tab, setTab] = useState<'opening' | 'verdict'>('opening');
  const [sideBText, setSideBText] = useState('');
  const [inviteCode, setInviteCode] = useState(initialCode);
  const [msg, setMsg] = useState('');

  const listQ = useQuery({
    queryKey: ['studioList', 'fan_court', scope],
    queryFn: () => studioApi.listCreations('fan_court', scope),
  });

  const detailQ = useQuery({
    queryKey: ['studioItem', selectedId],
    queryFn: () => studioApi.getCreation(selectedId),
    enabled: Boolean(selectedId),
  });

  const items = listQ.data?.items ?? [];
  useEffect(() => {
    if (!selectedId && items.length > 0) setSelectedId(items[0].id);
  }, [items, selectedId]);

  const active = detailQ.data ?? items.find((i) => i.id === selectedId) ?? null;
  const fc = active?.fanCourt ?? null;

  const voteMut = useMutation({
    mutationFn: (choice: 'SIDE_A' | 'SIDE_B') =>
      studioApi.castVote(active!.id, { targetType: 'creation', targetId: active!.id, choice }),
    onSuccess: async () => {
      setMsg('');
      setTab('verdict');
      await qc.invalidateQueries({ queryKey: ['studioItem', active!.id] });
      await qc.invalidateQueries({ queryKey: ['studioList', 'fan_court'] });
    },
    onError: (e) => setMsg(e instanceof ApiError ? e.message : 'Vote failed.'),
  });

  const sideBMut = useMutation({
    mutationFn: () => studioApi.submitFanCourtSideB(active!.id, sideBText, inviteCode),
    onSuccess: async () => {
      setSideBText('');
      setMsg('Side B submitted!');
      await qc.invalidateQueries({ queryKey: ['studioItem', active!.id] });
      await qc.invalidateQueries({ queryKey: ['studioList', 'fan_court'] });
    },
    onError: (e) => setMsg(e instanceof ApiError ? e.message : 'Could not submit Side B.'),
  });

  const reveal = Boolean(active && !active.blind);
  const aPct = fc?.sideAPct ?? 0;
  const bPct = fc?.sideBPct ?? 0;

  return (
    <PosterScreen variant="cream" showNav>
      <StudioHeader
        title="FAN COURT"
        badge={fc ? `CASE #${fc.caseNumber}` : 'TRIAL'}
        variant="red"
      />

      <main className="flex-1 px-gutter-md py-gutter-md flex flex-col gap-gutter-sm">
        <CreateOwnBar to="/studio/fan-court/new" />
        <ScopeTabs value={scope} onChange={(s) => { setScope(s); setSelectedId(''); }} />

        {items.length > 1 && (
          <div className="flex gap-1.5 overflow-x-auto pb-1">
            {items.map((it) => (
              <button
                key={it.id}
                type="button"
                onClick={() => setSelectedId(it.id)}
                className={`px-2 py-1 border-2 border-ink-brown font-label text-[10px] font-bold uppercase shrink-0 max-w-[160px] truncate ${
                  active?.id === it.id ? 'bg-ink-brown text-light-card' : 'bg-light-card text-ink-brown'
                }`}
              >
                {it.title}
              </button>
            ))}
          </div>
        )}

        {listQ.isLoading && (
          <TicketCard className="p-gutter-md text-center font-label text-[11px] uppercase">LOADING...</TicketCard>
        )}

        {!listQ.isLoading && !active && (
          <TicketCard className="p-gutter-lg text-center flex flex-col gap-1">
            <p className="font-body text-body-md font-bold text-poster-red">{liveD.getText('fanCourt.opening', DIALOGUES.fanCourt.opening)}</p>
            <p className="font-body text-[12px] text-muted-ink">
              No Fan Court cases in this feed yet. File a debate to open the 48-hour trial.
            </p>
          </TicketCard>
        )}

        {active && fc && (
          <>
            {/* Courtroom Debate Card matching 15 */}
            <TicketCard thick className="p-gutter-md text-center flex flex-col items-center gap-gutter-xs">
              <div className="w-full flex items-center justify-between gap-2">
                <span className="bg-ink-brown text-light-card px-2 py-[2px] font-label text-[9px] font-bold uppercase">
                  COURTROOM DEBATE
                </span>
                <StatusChip status={active.status} />
              </div>
              <h1 className="font-headline text-display-lg uppercase leading-[0.98] break-words">
                {fc.question}
              </h1>
              <img
                src={slowClapAunty}
                alt="Judge cartoon"
                className="w-16 h-16 object-cover border-2 border-ink-brown"
              />
              <p className="font-body text-body-md font-bold text-poster-red">
                {active.status === 'closed' && fc.verdict ? liveD.getText('fanCourt.verdict', DIALOGUES.fanCourt.verdict) : liveD.getText('fanCourt.opening', DIALOGUES.fanCourt.opening)}
              </p>
            </TicketCard>

            {/* OPENING / VERDICT Tabs */}
            <div className="grid grid-cols-2 border-2 border-ink-brown">
              {(['opening', 'verdict'] as const).map((t, i) => (
                <button
                  key={t}
                  type="button"
                  onClick={() => setTab(t)}
                  className={`min-h-[38px] font-label text-[10px] font-bold uppercase ${
                    i === 0 ? 'border-r-2 border-ink-brown' : ''
                  } ${tab === t ? 'bg-ink-brown text-light-card' : 'bg-light-card text-ink-brown'}`}
                >
                  {t}
                </button>
              ))}
            </div>

            {/* Side A Red Card */}
            <TicketCard bgClass="bg-poster-red text-on-poster-red" className="p-gutter-sm flex flex-col gap-1">
              <div className="flex items-center justify-between gap-2">
                <span className="bg-mustard text-on-mustard border border-ink-brown px-1.5 py-[1px] font-label text-[9px] font-bold uppercase">
                  SIDE A • {fc.sideALabel}
                </span>
                <span className="font-label text-[9px] font-bold uppercase opacity-95">
                  {reveal ? (fc.sideALawyer ?? 'LAWYER A') : 'HIDDEN UNTIL VOTE'}
                </span>
              </div>
              <p className="font-body text-body-md font-bold leading-snug break-words">
                &ldquo;{fc.sideAArgument ?? ''}&rdquo;
              </p>
            </TicketCard>

            {/* Side B Teal Card */}
            <TicketCard bgClass="bg-deep-teal text-on-deep-teal" className="p-gutter-sm flex flex-col gap-1">
              <div className="flex items-center justify-between gap-2">
                <span className="bg-mustard text-on-mustard border border-ink-brown px-1.5 py-[1px] font-label text-[9px] font-bold uppercase">
                  SIDE B • {fc.sideBLabel}
                </span>
                <span className="font-label text-[9px] font-bold uppercase opacity-95">
                  {active.status === 'awaiting_opponent'
                    ? 'WAITING FRIEND'
                    : reveal
                      ? (fc.sideBLawyer ?? 'LAWYER B')
                      : 'HIDDEN UNTIL VOTE'}
                </span>
              </div>
              {fc.sideBArgument ? (
                <p className="font-body text-body-md font-bold leading-snug break-words">
                  &ldquo;{fc.sideBArgument}&rdquo;
                </p>
              ) : (
                <p className="font-body text-[12px] opacity-90">
                  Debate opens once Side B is submitted.
                </p>
              )}
            </TicketCard>

            {/* Side B Invite Box when awaiting_opponent */}
            {active.status === 'awaiting_opponent' && (
              <TicketCard className="p-gutter-sm flex flex-col gap-gutter-xs">
                {active.isMine && fc.sideBInviteCode ? (
                  <>
                    <p className="font-label text-[10px] font-bold uppercase text-poster-red">
                      SHARE THIS SIDE B INVITE CODE
                    </p>
                    <p className="bg-cream border-2 border-dashed border-ink-brown py-2 text-center font-headline text-headline-md tracking-widest">
                      {fc.sideBInviteCode}
                    </p>
                    <button
                      type="button"
                      onClick={() => {
                        const link = `${window.location.origin}/studio/creations/${active.id}?code=${fc.sideBInviteCode}`;
                        navigator.clipboard?.writeText(link).then(() => setMsg('Invite link copied!')).catch(() => setMsg(link));
                      }}
                      className="min-h-[38px] bg-mustard text-on-mustard border-2 border-ink-brown font-label text-[10px] font-bold uppercase"
                    >
                      COPY SIDE B LINK
                    </button>
                  </>
                ) : (
                  <>
                    <p className="font-label text-[10px] font-bold uppercase text-deep-teal">
                      WRITE SIDE B ARGUMENT
                    </p>
                    <input
                      value={inviteCode}
                      onChange={(e) => setInviteCode(e.target.value)}
                      placeholder="Invite code (if given)"
                      className="min-h-[38px] bg-cream border-2 border-ink-brown px-2 font-label text-[11px] uppercase"
                    />
                    <textarea
                      rows={2}
                      maxLength={240}
                      value={sideBText}
                      onChange={(e) => setSideBText(e.target.value)}
                      placeholder="Write your opposing argument..."
                      className="bg-cream border-2 border-ink-brown p-2 font-body text-body-md"
                    />
                    <button
                      type="button"
                      disabled={sideBMut.isPending || !sideBText.trim()}
                      onClick={() => sideBMut.mutate()}
                      className="min-h-[42px] bg-deep-teal text-on-deep-teal border-2 border-ink-brown font-label text-[11px] font-bold uppercase disabled:opacity-50"
                    >
                      {sideBMut.isPending ? 'SUBMITTING...' : 'SUBMIT SIDE B'}
                    </button>
                  </>
                )}
              </TicketCard>
            )}

            {/* Tally Bar — STRICTLY HIDDEN until AFTER user votes or case closed */}
            <TicketCard className="p-gutter-sm flex flex-col gap-gutter-xs">
              {reveal ? (
                <>
                  <div className="flex items-center justify-between font-label text-[11px] font-bold uppercase tabular-nums">
                    <span className="text-poster-red">SIDE A {aPct}% ({fc.sideAVotes ?? 0})</span>
                    <span className="text-deep-teal">({fc.sideBVotes ?? 0}) {bPct}% SIDE B</span>
                  </div>
                  <div className="h-3.5 border-2 border-ink-brown bg-deep-teal overflow-hidden">
                    <div className="h-full bg-poster-red" style={{ width: `${aPct}%` }} />
                  </div>
                  {fc.verdict && (
                    <p className="text-center font-headline text-label-lg uppercase text-deep-teal">
                      VERDICT: {fc.verdict.replace('_', ' ')}
                    </p>
                  )}
                </>
              ) : (
                <p className="text-center font-label text-[10px] font-bold uppercase text-muted-ink">
                  VOTE TO REVEAL LAWYERS &amp; VERDICT TOTALS
                </p>
              )}

              {active.status !== 'awaiting_opponent' && (
                <div className="grid grid-cols-2 gap-gutter-xs pt-1">
                  <button
                    type="button"
                    disabled={!active.canVote || voteMut.isPending}
                    onClick={() => voteMut.mutate('SIDE_A')}
                    className="min-h-[42px] bg-poster-red text-on-poster-red border-2 border-ink-brown font-label text-[11px] font-bold uppercase disabled:opacity-55"
                  >
                    {active.myVote === 'SIDE_A' ? 'VOTED SIDE A' : 'VOTE SIDE A'}
                  </button>
                  <button
                    type="button"
                    disabled={!active.canVote || voteMut.isPending}
                    onClick={() => voteMut.mutate('SIDE_B')}
                    className="min-h-[42px] bg-deep-teal text-on-deep-teal border-2 border-ink-brown font-label text-[11px] font-bold uppercase disabled:opacity-55"
                  >
                    {active.myVote === 'SIDE_B' ? 'VOTED SIDE B' : 'VOTE SIDE B'}
                  </button>
                </div>
              )}
            </TicketCard>

            {msg && (
              <p role="status" className="bg-mustard text-on-mustard border-2 border-ink-brown p-2 font-label text-[10px] font-bold uppercase break-all">
                {msg}
              </p>
            )}

            <ShareAndReport
              creationId={active.id}
              canReport={!active.isMine}
              comments={active.comments ?? []}
              onCommentAdded={() => void qc.invalidateQueries({ queryKey: ['studioItem', active.id] })}
            />
          </>
        )}
      </main>
    </PosterScreen>
  );
}