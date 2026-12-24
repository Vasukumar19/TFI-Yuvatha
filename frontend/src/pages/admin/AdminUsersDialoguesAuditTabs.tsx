import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useEffect, useRef, useState } from 'react';
import { scrollToElement } from '../../lib/scroll';
import { TicketCard } from '../../components/TicketCard';
import { adminApi, type DialogueAdminItem, type UserAdminItem } from '../../lib/adminApi';
import { ApiError } from '../../lib/api';

export function UsersTab() {
  const qc = useQueryClient();
  const [search, setSearch] = useState('');
  const q = useQuery({ queryKey: ['adminUsers', search], queryFn: () => adminApi.listUsers(search) });
  const [adjUser, setAdjUser] = useState<UserAdminItem | null>(null);
  const adjRef = useRef<HTMLDivElement | null>(null);
  useEffect(() => {
    if (adjUser) scrollToElement(adjRef.current, 'start');
  }, [adjUser]);
  const [points, setPoints] = useState(10);
  const [target, setTarget] = useState<'studio' | 'battle'>('studio');
  const [reason, setReason] = useState('');
  const [msg, setMsg] = useState('');

  const statusMut = useMutation({
    mutationFn: ({ id, status }: { id: string; status: 'active' | 'suspended' }) =>
      adminApi.setUserStatus(id, status, status === 'suspended' ? 'Admin suspension' : 'Admin restore'),
    onSuccess: async () => { setMsg('User status updated.'); await qc.invalidateQueries({ queryKey: ['adminUsers'] }); },
    onError: (e) => setMsg(e instanceof ApiError ? e.message : 'Status update failed.'),
  });

  const adjMut = useMutation({
    mutationFn: () => adminApi.addLedgerAdjustment(adjUser!.id, points, target, reason),
    onSuccess: async () => {
      setMsg('New append-only ledger adjustment added.');
      setAdjUser(null);
      setReason('');
      await qc.invalidateQueries({ queryKey: ['adminUsers'] });
    },
    onError: (e) => setMsg(e instanceof ApiError ? e.message : 'Adjustment failed.'),
  });

  return (
    <div className="flex flex-col gap-gutter-sm">
      {msg && <p className="bg-mustard border-2 border-ink-brown p-2 font-label text-[10px] font-bold uppercase">{msg}</p>}
      <input value={search} onChange={(e) => setSearch(e.target.value)} placeholder="Search users by handle..." className="min-h-[40px] bg-light-card border-2 border-ink-brown px-2 text-[12px]" />

      {adjUser && (
        <div ref={adjRef} className="scroll-mt-3"><TicketCard thick className="p-gutter-sm flex flex-col gap-1.5">
          <p className="font-headline text-headline-sm uppercase">LEDGER CORRECTION: {adjUser.handle}</p>
          <p className="font-body text-[11px] text-muted-ink">Creates a NEW append-only row. Existing ledger entries are never modified.</p>
          <div className="grid grid-cols-2 gap-1.5">
            <input type="number" value={points} onChange={(e) => setPoints(Number(e.target.value))} className="min-h-[36px] bg-cream border-2 border-ink-brown px-2 text-[12px]" />
            <select value={target} onChange={(e) => setTarget(e.target.value as 'studio' | 'battle')} className="min-h-[36px] bg-cream border-2 border-ink-brown px-1 text-[11px] font-bold">
              <option value="studio">STUDIO RANK</option><option value="battle">BATTLE / WAR</option>
            </select>
          </div>
          <input value={reason} onChange={(e) => setReason(e.target.value)} placeholder="Mandatory reason..." className="min-h-[36px] bg-cream border-2 border-ink-brown px-2 text-[12px]" />
          <div className="flex gap-1.5">
            <button type="button" disabled={!reason.trim() || points === 0 || adjMut.isPending} onClick={() => adjMut.mutate()} className="flex-1 min-h-[36px] bg-deep-teal text-on-deep-teal border-2 border-ink-brown font-label text-[10px] font-bold uppercase disabled:opacity-50">APPEND ROW</button>
            <button type="button" onClick={() => setAdjUser(null)} className="px-3 min-h-[36px] bg-cream border-2 border-ink-brown font-label text-[10px] font-bold uppercase">CANCEL</button>
          </div>
        </TicketCard></div>
      )}

      {(q.data?.items ?? []).map((u) => (
        <TicketCard key={u.id} className="p-gutter-sm flex flex-col gap-1.5">
          <div className="flex items-center justify-between gap-2">
            <div className="min-w-0">
              <p className="font-headline text-[16px] uppercase truncate">{u.handle}</p>
              <p className="font-label text-[9px] font-bold uppercase text-muted-ink">
                {u.accountType} • {u.role} • {u.status} • {u.heroName}
              </p>
              <p className="font-label text-[9px] font-bold uppercase text-deep-teal tabular-nums">
                Battle: {u.battlePoints} • Studio: {u.studioPoints} • XP: {u.xp}
              </p>
            </div>
            <div className="flex flex-col gap-1 shrink-0">
              <button type="button" onClick={() => setAdjUser(u)} className="min-h-[30px] px-2 bg-mustard border border-ink-brown font-label text-[9px] font-bold uppercase">+/- PTS</button>
              <button type="button" onClick={() => statusMut.mutate({ id: u.id, status: u.status === 'active' ? 'suspended' : 'active' })} className={`min-h-[30px] px-2 border border-ink-brown font-label text-[9px] font-bold uppercase ${u.status === 'active' ? 'bg-poster-red text-on-poster-red' : 'bg-deep-teal text-on-deep-teal'}`}>{u.status === 'active' ? 'SUSPEND' : 'RESTORE'}</button>
            </div>
          </div>
        </TicketCard>
      ))}
    </div>
  );
}

export function DialoguesTab() {
  const qc = useQueryClient();
  const q = useQuery({ queryKey: ['adminDialogues'], queryFn: adminApi.listDialogues });
  const [editing, setEditing] = useState<DialogueAdminItem | null>(null);
  const editRef = useRef<HTMLDivElement | null>(null);
  useEffect(() => {
    if (editing) scrollToElement(editRef.current, 'start');
  }, [editing]);
  const [text, setText] = useState('');
  const [movie, setMovie] = useState('');
  const [msg, setMsg] = useState('');

  const saveMut = useMutation({
    mutationFn: () => adminApi.updateDialogue(editing!.key, text, movie.trim() || null, 'Admin live edit'),
    onSuccess: async () => {
      setMsg('Dialogue updated live (no deploy needed).');
      setEditing(null);
      await qc.invalidateQueries({ queryKey: ['adminDialogues'] });
      await qc.invalidateQueries({ queryKey: ['liveDialogues'] });
    },
    onError: (e) => setMsg(e instanceof ApiError ? e.message : 'Save failed.'),
  });

  return (
    <div className="flex flex-col gap-gutter-sm">
      {msg && <p className="bg-mustard border-2 border-ink-brown p-2 font-label text-[10px] font-bold uppercase">{msg}</p>}
      {editing && (
        <div ref={editRef} className="scroll-mt-3"><TicketCard thick className="p-gutter-sm flex flex-col gap-1.5">
          <p className="font-label text-[10px] font-bold uppercase">EDIT: {editing.key}</p>
          <input value={text} onChange={(e) => setText(e.target.value)} maxLength={160} className="min-h-[38px] bg-cream border-2 border-ink-brown px-2 text-[12px]" />
          <input value={movie} onChange={(e) => setMovie(e.target.value)} placeholder="Movie credit (optional)" className="min-h-[36px] bg-cream border-2 border-ink-brown px-2 text-[12px]" />
          <div className="flex gap-1.5">
            <button type="button" onClick={() => saveMut.mutate()} disabled={!text.trim() || saveMut.isPending} className="flex-1 min-h-[36px] bg-deep-teal text-on-deep-teal border-2 border-ink-brown font-label text-[10px] font-bold uppercase">SAVE LIVE</button>
            <button type="button" onClick={() => setEditing(null)} className="px-3 min-h-[36px] bg-cream border-2 border-ink-brown font-label text-[10px] font-bold uppercase">CANCEL</button>
          </div>
        </TicketCard></div>
      )}
      {(q.data?.items ?? []).map((d) => (
        <div key={d.key} className="bg-light-card border-2 border-ink-brown p-2 flex items-start justify-between gap-2">
          <div className="min-w-0">
            <p className="font-label text-[9px] font-bold uppercase text-poster-red">{d.key}</p>
            <p className="font-body text-[12px] font-bold break-words">{d.text}</p>
            <p className="font-label text-[9px] uppercase text-muted-ink">{d.movie || d.description}</p>
          </div>
          <button type="button" onClick={() => { setEditing(d); setText(d.text); setMovie(d.movie ?? ''); }} className="min-h-[32px] px-2 bg-mustard border border-ink-brown font-label text-[9px] font-bold uppercase shrink-0">EDIT</button>
        </div>
      ))}
    </div>
  );
}

export function AuditTab() {
  const [filter, setFilter] = useState('');
  const q = useQuery({ queryKey: ['adminAudit', filter], queryFn: () => adminApi.listAudit(filter) });

  return (
    <div className="flex flex-col gap-gutter-xs">
      <select value={filter} onChange={(e) => setFilter(e.target.value)} className="min-h-[38px] bg-light-card border-2 border-ink-brown px-2 font-label text-[10px] font-bold uppercase">
        <option value="">ALL ENTITIES</option>
        <option value="talent">TALENT</option>
        <option value="hero">HERO</option>
        <option value="question">QUESTION</option>
        <option value="studio_creation">STUDIO CREATION</option>
        <option value="comment">COMMENT</option>
        <option value="user">USER</option>
        <option value="score_ledger">LEDGER</option>
        <option value="dialogue">DIALOGUE</option>
        <option value="feedback">FEEDBACK</option>
        <option value="movie_buzz">MOVIE BUZZ</option>
      </select>
      {(q.data?.items ?? []).length === 0 ? (
        <TicketCard className="p-gutter-md text-center text-[12px] text-muted-ink">No audit entries yet.</TicketCard>
      ) : (
        (q.data?.items ?? []).map((a) => (
          <div key={a.id} className="bg-light-card border-2 border-ink-brown p-2 text-[10px] flex flex-col gap-0.5">
            <div className="flex items-center justify-between gap-2 font-label font-bold uppercase">
              <span className="text-poster-red">{a.action}</span>
              <span className="text-muted-ink tabular-nums">{new Date(a.createdAt).toLocaleString()}</span>
            </div>
            <p className="font-bold">BY {a.adminHandle} • {a.entityType}:{a.entityId.slice(0, 8)}</p>
            {a.reason && <p className="text-muted-ink">Reason: {a.reason}</p>}
            {a.oldValue !== null && a.oldValue !== undefined && (
              <p className="font-mono text-[9px] break-all text-muted-ink">OLD: {JSON.stringify(a.oldValue)}</p>
            )}
            {a.newValue !== null && a.newValue !== undefined && (
              <p className="font-mono text-[9px] break-all text-deep-teal">NEW: {JSON.stringify(a.newValue)}</p>
            )}
          </div>
        ))
      )}
    </div>
  );
}