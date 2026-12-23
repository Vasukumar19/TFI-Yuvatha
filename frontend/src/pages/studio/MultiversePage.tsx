import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useEffect, useState } from 'react';
import { useSearchParams } from 'react-router-dom';
import { PosterScreen } from '../../components/PosterScreen';
import { TicketCard, TicketDivider } from '../../components/TicketCard';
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

export function MultiversePage() {
  const qc = useQueryClient();
  const liveD = useLiveDialogues();
  const [params] = useSearchParams();
  const initialId = params.get('id') ?? '';

  const [scope, setScope] = useState<StudioScope>('public');
  const [selectedId, setSelectedId] = useState(initialId);
  const [err, setErr] = useState('');

  const listQ = useQuery({
    queryKey: ['studioList', 'multiverse', scope],
    queryFn: () => studioApi.listCreations('multiverse', scope),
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

  const voteMut = useMutation({
    mutationFn: (choice: 'OPT_1' | 'OPT_2' | 'OPT_3') =>
      studioApi.castVote(active!.id, { targetType: 'creation', targetId: active!.id, choice }),
    onSuccess: async () => {
      setErr('');
      await qc.invalidateQueries({ queryKey: ['studioItem', active!.id] });
      await qc.invalidateQueries({ queryKey: ['studioList', 'multiverse'] });
    },
    onError: (e) => setErr(e instanceof ApiError ? e.message : 'Vote failed.'),
  });

  const mv = active?.multiverse ?? null;

  return (
    <PosterScreen variant="cream" showNav>
      <StudioHeader title="MULTIVERSE CASTING" badge="RECAST" variant="ink" />

      <main className="flex-1 px-gutter-md py-gutter-md flex flex-col gap-gutter-sm">
        <CreateOwnBar to="/studio/multiverse/new" />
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
            <p className="font-headline text-headline-sm uppercase">NO RECAST POLLS YET</p>
            <p className="font-body text-[12px] text-muted-ink">
              Create a 2- or 3-actor recast poll for this feed.
            </p>
          </TicketCard>
        )}

        {active && mv && (
          <>
            {/* Updated 13 to match 13a: 2-3 actor options + optional defense line */}
            <TicketCard thick className="p-gutter-md flex flex-col gap-gutter-sm">
              <div className="flex items-center justify-between gap-2 flex-wrap">
                <span className="bg-poster-red text-on-poster-red border border-ink-brown px-1.5 py-[1px] font-label text-[9px] font-bold uppercase">
                  SWAP: {mv.roleToSwap}
                </span>
                {active.blind ? (
                  <span className="font-label text-[10px] font-bold uppercase text-poster-red">
                    CREATOR HIDDEN UNTIL VOTE
                  </span>
                ) : (
                  <span className="font-label text-[10px] font-bold uppercase text-deep-teal">
                    BY {active.creatorHandle ?? 'FAN'} • {active.voteCount ?? 0} VOTES
                  </span>
                )}
              </div>
              <TicketDivider />
              <div className="flex items-start justify-between gap-2">
                <h1 className="font-headline text-display-lg uppercase leading-[0.98] break-words">
                  {mv.filmPrompt}
                </h1>
                <StatusChip status={active.status} />
              </div>

              {mv.defenseLine && (
                <div className="bg-cream border-2 border-ink-brown p-gutter-sm">
                  <p className="font-label text-[9px] font-bold uppercase text-muted-ink">DEFENSE LINE</p>
                  <p className="font-body text-body-md font-bold text-ink-brown mt-0.5 break-words">
                    &ldquo;{mv.defenseLine}&rdquo;
                  </p>
                </div>
              )}

              {/* 2 or 3 Actor Option Poll */}
              <div className="flex flex-col gap-gutter-xs pt-1">
                {mv.options.map((opt, idx) => {
                  const chosen = active.myVote === opt.key;
                  const btnCls =
                    idx === 0
                      ? 'bg-deep-teal text-on-deep-teal'
                      : idx === 1
                        ? 'bg-poster-red text-on-poster-red'
                        : 'bg-mustard text-on-mustard';
                  return (
                    <div key={opt.key} className="flex flex-col gap-1">
                      <button
                        type="button"
                        disabled={!active.canVote || voteMut.isPending}
                        onClick={() => voteMut.mutate(opt.key)}
                        className={`min-h-[46px] px-gutter-sm border-2 border-ink-brown font-label text-label-sm uppercase flex items-center justify-between gap-2 disabled:opacity-65 ${
                          chosen ? 'ring-2 ring-ink-brown bg-mustard text-on-mustard' : btnCls
                        }`}
                      >
                        <span className="truncate">{opt.label}</span>
                        <span className="tabular-nums shrink-0">
                          {active.blind ? (chosen ? 'VOTED' : 'VOTE') : `${opt.pct ?? 0}% (${opt.votes ?? 0})`}
                        </span>
                      </button>
                      {!active.blind && (
                        <div className="h-2 bg-cream border border-ink-brown overflow-hidden">
                          <div className="h-full bg-ink-brown" style={{ width: `${opt.pct ?? 0}%` }} />
                        </div>
                      )}
                    </div>
                  );
                })}
              </div>
            </TicketCard>

            {!active.blind && mv.agreed !== undefined && (
              <div className="bg-deep-teal text-on-deep-teal border-2 border-ink-brown ink-shadow-sm p-gutter-sm flex items-center justify-between gap-2">
                <p className="font-body text-body-md font-bold">
                  {mv.agreed ? liveD.getText('multiverse.agreed', DIALOGUES.multiverse.agreed) : liveD.getText('multiverse.rejected', DIALOGUES.multiverse.rejected)}
                </p>
                <span className="bg-mustard text-on-mustard border-2 border-ink-brown px-2 py-0.5 font-headline text-label-lg uppercase tabular-nums shrink-0">
                  {Math.max(...mv.options.map((o) => o.pct ?? 0))}% TOP
                </span>
              </div>
            )}

            {err && (
              <p role="alert" className="bg-poster-red text-on-poster-red border-2 border-ink-brown p-2 font-label text-[10px] font-bold uppercase">
                {err}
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