import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';
import { TicketCard } from '../../components/TicketCard';
import { adminApi, type FeedbackStatus } from '../../lib/adminApi';
import { ApiError } from '../../lib/api';

const STATUS_OPTS: { key: '' | FeedbackStatus; label: string }[] = [
  { key: '', label: 'ALL' },
  { key: 'new', label: 'NEW' },
  { key: 'read', label: 'READ' },
  { key: 'done', label: 'DONE' },
  { key: 'dismissed', label: 'DISMISSED' },
];

export function FeedbackTab() {
  const qc = useQueryClient();
  const [statusFilter, setStatusFilter] = useState<'' | FeedbackStatus>('');
  const [noteDrafts, setNoteDrafts] = useState<Record<string, string>>({});
  const [msg, setMsg] = useState('');

  const q = useQuery({
    queryKey: ['adminFeedback', statusFilter],
    queryFn: () => adminApi.listFeedback(statusFilter),
  });

  const updMut = useMutation({
    mutationFn: ({ id, status, adminNote }: { id: string; status: FeedbackStatus; adminNote?: string }) =>
      adminApi.updateFeedback(id, status, adminNote),
    onSuccess: async () => {
      setMsg('Feedback updated.');
      await qc.invalidateQueries({ queryKey: ['adminFeedback'] });
    },
    onError: (e) => setMsg(e instanceof ApiError ? e.message : 'Update failed.'),
  });

  return (
    <div className="flex flex-col gap-gutter-sm">
      {msg && (
        <p className="bg-mustard text-on-mustard border-2 border-ink-brown p-2 font-label text-[10px] font-bold uppercase">
          {msg}
        </p>
      )}
      <div className="flex gap-1 overflow-x-auto pb-1">
        {STATUS_OPTS.map((opt) => (
          <button
            key={opt.key || 'all'}
            type="button"
            onClick={() => setStatusFilter(opt.key)}
            className={`min-h-[34px] px-2.5 border-2 border-ink-brown font-label text-[10px] font-bold uppercase shrink-0 ${
              statusFilter === opt.key ? 'bg-ink-brown text-light-card' : 'bg-light-card text-ink-brown'
            }`}
          >
            {opt.label}
          </button>
        ))}
      </div>

      {q.isLoading && (
        <TicketCard className="p-gutter-md text-center font-label text-[10px] uppercase">LOADING...</TicketCard>
      )}
      {!q.isLoading && (q.data?.items ?? []).length === 0 && (
        <TicketCard className="p-gutter-md text-center text-[12px] text-muted-ink">
          No feedback notes yet.
        </TicketCard>
      )}
      {(q.data?.items ?? []).map((it) => {
        const draft = noteDrafts[it.id] ?? it.adminNote ?? '';
        return (
          <TicketCard key={it.id} className="p-gutter-sm flex flex-col gap-1.5">
            <div className="flex items-center justify-between gap-2 font-label text-[9px] font-bold uppercase">
              <span className="bg-mustard text-on-mustard border border-ink-brown px-1.5 py-[1px]">
                {it.category.replace('_', ' ')}
              </span>
              <span className="text-muted-ink tabular-nums">
                {it.status.toUpperCase()} • {new Date(it.createdAt).toLocaleString()}
              </span>
            </div>
            <p className="font-body text-[13px] font-bold break-words text-ink-brown">{it.message}</p>
            <p className="font-label text-[9px] font-bold uppercase text-muted-ink">
              FROM {it.userHandle} ({it.accountType}){it.pagePath ? ` • ${it.pagePath}` : ''}
            </p>
            <input
              type="text"
              maxLength={300}
              value={draft}
              onChange={(e) => setNoteDrafts((prev) => ({ ...prev, [it.id]: e.target.value }))}
              placeholder="Optional admin note..."
              className="min-h-[34px] bg-cream border-2 border-ink-brown px-2 text-[11px]"
            />
            <div className="grid grid-cols-3 gap-1">
              <button
                type="button"
                disabled={updMut.isPending}
                onClick={() => updMut.mutate({ id: it.id, status: 'read', adminNote: draft })}
                className="min-h-[32px] bg-cream border border-ink-brown font-label text-[9px] font-bold uppercase"
              >
                READ
              </button>
              <button
                type="button"
                disabled={updMut.isPending}
                onClick={() => updMut.mutate({ id: it.id, status: 'done', adminNote: draft })}
                className="min-h-[32px] bg-deep-teal text-on-deep-teal border border-ink-brown font-label text-[9px] font-bold uppercase"
              >
                DONE
              </button>
              <button
                type="button"
                disabled={updMut.isPending}
                onClick={() => updMut.mutate({ id: it.id, status: 'dismissed', adminNote: draft })}
                className="min-h-[32px] bg-poster-red text-on-poster-red border border-ink-brown font-label text-[9px] font-bold uppercase"
              >
                DISMISS
              </button>
            </div>
          </TicketCard>
        );
      })}
    </div>
  );
}
