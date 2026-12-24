import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';
import { TicketCard } from '../../components/TicketCard';
import { adminApi, type MovieBuzzStatus } from '../../lib/adminApi';
import { ApiError } from '../../lib/api';

export function BuzzTab() {
  const qc = useQueryClient();
  const q = useQuery({ queryKey: ['adminBuzz'], queryFn: adminApi.adminListMovieBuzz });
  const [msg, setMsg] = useState('');
  const [title, setTitle] = useState('');
  const [releaseLabel, setReleaseLabel] = useState('');
  const [leadTag, setLeadTag] = useState('');
  const [pitch, setPitch] = useState('');

  const addMut = useMutation({
    mutationFn: () => adminApi.submitMovieBuzz({ title: title.trim(), releaseLabel: releaseLabel.trim(), leadTag: leadTag.trim(), pitch: pitch.trim() }),
    onSuccess: async () => {
      setTitle(''); setReleaseLabel(''); setLeadTag(''); setPitch('');
      setMsg('Movie added and published.');
      await qc.invalidateQueries({ queryKey: ['adminBuzz'] });
      await qc.invalidateQueries({ queryKey: ['movieBuzz'] });
    },
    onError: (e) => setMsg(e instanceof ApiError ? e.message : 'Add failed.'),
  });

  const stMut = useMutation({
    mutationFn: ({ id, status }: { id: string; status: MovieBuzzStatus }) => adminApi.adminUpdateMovieBuzzStatus(id, status, `Admin set ${status}`),
    onSuccess: async () => {
      setMsg('Movie status updated.');
      await qc.invalidateQueries({ queryKey: ['adminBuzz'] });
      await qc.invalidateQueries({ queryKey: ['movieBuzz'] });
    },
    onError: (e) => setMsg(e instanceof ApiError ? e.message : 'Update failed.'),
  });

  return (
    <div className="flex flex-col gap-gutter-sm">
      {msg && <p className="bg-mustard text-on-mustard border-2 border-ink-brown p-2 font-label text-[10px] font-bold uppercase">{msg}</p>}
      <TicketCard thick className="p-gutter-sm flex flex-col gap-1.5">
        <h2 className="font-headline text-headline-sm uppercase">ADD OFFICIAL MOVIE BUZZ</h2>
        <div className="grid grid-cols-2 gap-1.5">
          <input value={title} onChange={(e) => setTitle(e.target.value)} maxLength={60} placeholder="Movie title" className="min-h-[38px] bg-cream border-2 border-ink-brown px-2 text-[12px]" />
          <input value={releaseLabel} onChange={(e) => setReleaseLabel(e.target.value)} maxLength={30} placeholder="Release window" className="min-h-[38px] bg-cream border-2 border-ink-brown px-2 text-[12px]" />
        </div>
        <input value={leadTag} onChange={(e) => setLeadTag(e.target.value)} maxLength={50} placeholder="Hero / Director (optional)" className="min-h-[36px] bg-cream border-2 border-ink-brown px-2 text-[12px]" />
        <input value={pitch} onChange={(e) => setPitch(e.target.value)} maxLength={140} placeholder="Short pitch (optional)" className="min-h-[36px] bg-cream border-2 border-ink-brown px-2 text-[12px]" />
        <button type="button" disabled={title.trim().length < 2 || releaseLabel.trim().length < 1 || addMut.isPending} onClick={() => addMut.mutate()} className="min-h-[38px] bg-deep-teal text-on-deep-teal border-2 border-ink-brown font-label text-[10px] font-bold uppercase disabled:opacity-45">PUBLISH LIVE</button>
      </TicketCard>
      {(q.data?.items ?? []).length === 0 ? (
        <TicketCard className="p-gutter-md text-center text-[12px] text-muted-ink">No movies submitted yet.</TicketCard>
      ) : (
        (q.data?.items ?? []).map((it) => (
          <TicketCard key={it.id} className="p-gutter-sm flex flex-col gap-1.5">
            <div className="flex items-center justify-between gap-2 font-label text-[9px] font-bold uppercase">
              <span className="bg-mustard border border-ink-brown px-1.5 py-[1px]">{it.status}</span>
              <span className="tabular-nums text-muted-ink">+{it.interestedCount} / -{it.notInterestedCount} (net {it.netScore})</span>
            </div>
            <p className="font-headline text-[16px] uppercase leading-tight">{it.title}</p>
            <p className="font-label text-[9px] font-bold uppercase text-muted-ink">{it.releaseLabel}{it.leadTag ? ` • ${it.leadTag}` : ''} • BY {it.submittedBy}</p>
            {it.pitch && <p className="font-body text-[11px] text-ink-brown">{it.pitch}</p>}
            <div className="grid grid-cols-3 gap-1">
              <button type="button" onClick={() => stMut.mutate({ id: it.id, status: 'approved' })} className="min-h-[32px] bg-deep-teal text-on-deep-teal border border-ink-brown font-label text-[9px] font-bold uppercase">APPROVE</button>
              <button type="button" onClick={() => stMut.mutate({ id: it.id, status: 'hidden' })} className="min-h-[32px] bg-cream border border-ink-brown font-label text-[9px] font-bold uppercase">HIDE</button>
              <button type="button" onClick={() => stMut.mutate({ id: it.id, status: 'rejected' })} className="min-h-[32px] bg-poster-red text-on-poster-red border border-ink-brown font-label text-[9px] font-bold uppercase">REJECT</button>
            </div>
          </TicketCard>
        ))
      )}
    </div>
  );
}
