import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';
import { PosterScreen } from '../../components/PosterScreen';
import { TicketCard } from '../../components/TicketCard';
import { StatusChip, StudioHeader } from '../../components/studio/StudioParts';
import { ApiError } from '../../lib/api';
import { studioApi } from '../../lib/studioApi';

export function AdminModerationPage() {
  const qc = useQueryClient();
  const [msg, setMsg] = useState('');

  const q = useQuery({
    queryKey: ['modQueue'],
    queryFn: studioApi.getModerationQueue,
    retry: false,
  });

  const decMut = useMutation({
    mutationFn: ({ targetType, targetId, decision }: { targetType: string; targetId: string; decision: 'approve' | 'restore' | 'reject' | 'hide' }) =>
      studioApi.decideModeration(targetType, targetId, decision),
    onSuccess: async (res) => {
      setMsg(`Updated status: ${res.status}`);
      await qc.invalidateQueries({ queryKey: ['modQueue'] });
      await qc.invalidateQueries({ queryKey: ['studioHome'] });
    },
    onError: (e) => setMsg(e instanceof ApiError ? e.message : 'Action failed.'),
  });

  const items = q.data?.items ?? [];
  const err = q.error instanceof ApiError ? q.error : null;

  return (
    <PosterScreen variant="cream" showNav>
      <StudioHeader title="ADMIN REVIEW" badge="MOD" variant="ink" />

      <main className="flex-1 px-gutter-md py-gutter-md flex flex-col gap-gutter-sm">
        {msg && (
          <p className="bg-mustard text-on-mustard border-2 border-ink-brown p-2 font-label text-[10px] font-bold uppercase">
            {msg}
          </p>
        )}

        {q.isLoading && (
          <TicketCard className="p-gutter-md text-center font-label text-[11px] uppercase">LOADING QUEUE...</TicketCard>
        )}

        {err && (
          <TicketCard thick className="p-gutter-lg text-center flex flex-col gap-2">
            <h1 className="font-headline text-headline-md uppercase text-poster-red">ADMIN ACCESS ONLY</h1>
            <p className="font-body text-body-md text-muted-ink">
              Admin role is granted strictly in PostgreSQL. ({err.message})
            </p>
          </TicketCard>
        )}

        {!q.isLoading && !err && items.length === 0 && (
          <TicketCard className="p-gutter-lg text-center font-body text-body-md text-muted-ink">
            Moderation queue is clear.
          </TicketCard>
        )}

        {items.map((it) => (
          <TicketCard key={`${it.targetType}-${it.targetId}`} thick className="p-gutter-sm flex flex-col gap-2">
            <div className="flex items-center justify-between gap-2 flex-wrap">
              <span className="bg-mustard text-on-mustard border border-ink-brown px-1.5 py-[1px] font-label text-[9px] font-bold uppercase">
                {it.targetType.replace('_', ' ')} • {it.mode.replace('_', ' ')}
              </span>
              <StatusChip status={it.status} />
            </div>
            <p className="font-headline text-headline-sm uppercase leading-tight break-words">{it.content}</p>
            <p className="font-label text-[10px] font-bold uppercase text-muted-ink">
              BY {it.creatorHandle} ({it.accountType}) • {it.savedReports} SAVED REPORTS
              {it.reasons.length > 0 ? ` • ${it.reasons.join(', ')}` : ''}
            </p>
            <div className="grid grid-cols-3 gap-1.5">
              <button
                type="button"
                disabled={decMut.isPending}
                onClick={() =>
                  decMut.mutate({
                    targetType: it.targetType,
                    targetId: it.targetId,
                    decision: it.status === 'hidden_by_reports' ? 'restore' : 'approve',
                  })
                }
                className="min-h-[38px] bg-deep-teal text-on-deep-teal border-2 border-ink-brown font-label text-[10px] font-bold uppercase"
              >
                {it.status === 'hidden_by_reports' ? 'RESTORE' : 'APPROVE'}
              </button>
              <button
                type="button"
                disabled={decMut.isPending}
                onClick={() => decMut.mutate({ targetType: it.targetType, targetId: it.targetId, decision: 'hide' })}
                className="min-h-[38px] bg-cream border-2 border-ink-brown font-label text-[10px] font-bold uppercase"
              >
                HIDE
              </button>
              <button
                type="button"
                disabled={decMut.isPending}
                onClick={() => decMut.mutate({ targetType: it.targetType, targetId: it.targetId, decision: 'reject' })}
                className="min-h-[38px] bg-poster-red text-on-poster-red border-2 border-ink-brown font-label text-[10px] font-bold uppercase"
              >
                REJECT
              </button>
            </div>
          </TicketCard>
        ))}
      </main>
    </PosterScreen>
  );
}