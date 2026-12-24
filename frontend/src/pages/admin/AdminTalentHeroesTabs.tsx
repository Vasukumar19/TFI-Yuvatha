import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useRef, useState } from 'react';
import { scrollToElement } from '../../lib/scroll';
import { TicketCard } from '../../components/TicketCard';
import { adminApi, type HeroAdminItem, type ImportReport, type TalentItem, type TalentRole } from '../../lib/adminApi';
import { ApiError } from '../../lib/api';

const ALL_ROLES: TalentRole[] = ['HERO', 'HEROINE', 'VILLAIN', 'DIRECTOR', 'MUSIC', 'COMEDIAN', 'SUPPORTING'];

export function TalentTab() {
  const qc = useQueryClient();
  const q = useQuery({ queryKey: ['adminTalent'], queryFn: adminApi.listTalent });
  const [search, setSearch] = useState('');
  const [msg, setMsg] = useState('');
  const [editing, setEditing] = useState<TalentItem | null>(null);
  const [form, setForm] = useState({ name: '', role: 'HERO' as TalentRole, coinCost: 10, tier: 2, reason: '' });
  const [csv, setCsv] = useState('');
  const [overwrite, setOverwrite] = useState(false);
  const [confirmed, setConfirmed] = useState(false);
  const [report, setReport] = useState<ImportReport | null>(null);
  const formRef = useRef<HTMLDivElement | null>(null);

  const refresh = async () => {
    await qc.invalidateQueries({ queryKey: ['adminTalent'] });
    await qc.invalidateQueries({ queryKey: ['publicTalent'] });
  };

  const saveMut = useMutation({
    mutationFn: () => editing ? adminApi.updateTalent(editing.id, form) : adminApi.createTalent(form),
    onSuccess: async () => {
      setMsg(editing ? 'Talent updated (saved films unchanged).' : 'Talent added.');
      setEditing(null);
      setForm({ name: '', role: 'HERO', coinCost: 10, tier: 2, reason: '' });
      await refresh();
    },
    onError: (e) => setMsg(e instanceof ApiError ? e.message : 'Save failed.'),
  });

  const toggleMut = useMutation({
    mutationFn: ({ id, active }: { id: string; active: boolean }) => adminApi.setTalentActive(id, active, active ? 'Admin restore' : 'Admin hide'),
    onSuccess: async () => { setMsg('Visibility updated.'); await refresh(); },
    onError: (e) => setMsg(e instanceof ApiError ? e.message : 'Toggle failed.'),
  });

  const importMut = useMutation({
    mutationFn: () => adminApi.importTalentCSV(csv, overwrite, confirmed, 'Admin CSV import'),
    onSuccess: async (r) => { setReport(r); setMsg(`Import done: +${r.added} added, ${r.updated} updated, ${r.skipped} skipped.`); await refresh(); },
    onError: (e) => setMsg(e instanceof ApiError ? e.message : 'Import failed.'),
  });

  const rows = (q.data?.items ?? []).filter((t) => !search.trim() || t.name.toLowerCase().includes(search.toLowerCase()) || t.role.toLowerCase().includes(search.toLowerCase()));

  return (
    <div className="flex flex-col gap-gutter-sm">
      {msg && <p className="bg-mustard text-on-mustard border-2 border-ink-brown p-2 font-label text-[10px] font-bold uppercase">{msg}</p>}

      <div ref={formRef} className="scroll-mt-3"><TicketCard thick className="p-gutter-sm flex flex-col gap-2">
        <h2 className="font-headline text-headline-sm uppercase">{editing ? `EDIT: ${editing.name}` : 'ADD TALENT'}</h2>
        <div className="grid grid-cols-2 gap-1.5">
          <input value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} placeholder="Name" className="min-h-[38px] bg-cream border-2 border-ink-brown px-2 text-[12px]" />
          <select value={form.role} onChange={(e) => setForm({ ...form, role: e.target.value as TalentRole })} className="min-h-[38px] bg-cream border-2 border-ink-brown px-1 text-[11px] uppercase font-bold">
            {ALL_ROLES.map((r) => <option key={r} value={r}>{r}</option>)}
          </select>
          <input type="number" min={1} max={100} value={form.coinCost} onChange={(e) => setForm({ ...form, coinCost: Number(e.target.value) })} placeholder="Price" className="min-h-[38px] bg-cream border-2 border-ink-brown px-2 text-[12px]" />
          <select value={form.tier} onChange={(e) => setForm({ ...form, tier: Number(e.target.value) })} className="min-h-[38px] bg-cream border-2 border-ink-brown px-1 text-[11px] uppercase font-bold">
            <option value={1}>Tier 1</option><option value={2}>Tier 2</option><option value={3}>Tier 3</option>
          </select>
        </div>
        <input value={form.reason} onChange={(e) => setForm({ ...form, reason: e.target.value })} placeholder="Audit reason (optional)" className="min-h-[36px] bg-cream border-2 border-ink-brown px-2 text-[12px]" />
        <div className="flex gap-1.5">
          <button type="button" onClick={() => saveMut.mutate()} disabled={!form.name.trim() || saveMut.isPending} className="flex-1 min-h-[38px] bg-deep-teal text-on-deep-teal border-2 border-ink-brown font-label text-[10px] font-bold uppercase disabled:opacity-50">
            {editing ? 'SAVE EDIT' : 'ADD ROW'}
          </button>
          {editing && <button type="button" onClick={() => { setEditing(null); setForm({ name: '', role: 'HERO', coinCost: 10, tier: 2, reason: '' }); }} className="px-3 min-h-[38px] bg-cream border-2 border-ink-brown font-label text-[10px] font-bold uppercase">CANCEL</button>}
        </div>
      </TicketCard></div>

      <TicketCard className="p-gutter-sm flex flex-col gap-2">
        <h2 className="font-headline text-headline-sm uppercase">TALENT CSV IMPORT</h2>
        <textarea rows={3} value={csv} onChange={(e) => setCsv(e.target.value)} placeholder="name,role,coin_cost,tier,active" className="bg-cream border-2 border-ink-brown p-2 text-[11px] font-mono" />
        <label className="flex items-center gap-2 font-label text-[10px] font-bold uppercase">
          <input type="checkbox" checked={overwrite} onChange={(e) => { setOverwrite(e.target.checked); if (!e.target.checked) setConfirmed(false); }} />
          <span>Overwrite existing / admin-edited rows</span>
        </label>
        {overwrite && (
          <label className="flex items-center gap-2 font-label text-[10px] font-bold uppercase text-poster-red">
            <input type="checkbox" checked={confirmed} onChange={(e) => setConfirmed(e.target.checked)} />
            <span>I confirm overwriting admin edits</span>
          </label>
        )}
        <button type="button" disabled={!csv.trim() || (overwrite && !confirmed) || importMut.isPending} onClick={() => importMut.mutate()} className="min-h-[38px] bg-mustard text-on-mustard border-2 border-ink-brown font-label text-[10px] font-bold uppercase disabled:opacity-50">
          {overwrite ? 'IMPORT WITH OVERWRITE' : 'IMPORT NEW ROWS ONLY'}
        </button>
        {report && (
          <div className="bg-cream border border-ink-brown p-2 text-[11px]">
            Added: {report.added} • Updated: {report.updated} • Skipped: {report.skipped} • Errors: {report.errors.length}
            {report.errors.slice(0, 10).map((er) => <p key={`${er.line}-${er.message}`} className="text-poster-red">Line {er.line}: {er.message}</p>)}
          </div>
        )}
      </TicketCard>

      <input value={search} onChange={(e) => setSearch(e.target.value)} placeholder={`Search ${q.data?.total ?? 0} talent rows...`} className="min-h-[40px] bg-light-card border-2 border-ink-brown px-2 text-[12px]" />

      <div className="flex flex-col gap-1.5 max-h-[420px] overflow-y-auto">
        {rows.map((t) => (
          <div key={t.id} style={{ contentVisibility: 'auto', containIntrinsicSize: '54px' }} className={`border-2 border-ink-brown p-2 flex items-center justify-between gap-2 ${t.active ? 'bg-light-card' : 'bg-cream opacity-70'}`}>
            <div className="min-w-0 flex-1">
              <p className="font-headline text-[15px] uppercase truncate">{t.name} {!t.active ? '(HIDDEN)' : ''}</p>
              <p className="font-label text-[9px] font-bold uppercase text-muted-ink">{t.role} • {t.coinCost} COINS • T{t.tier}{t.editedByAdmin ? ' • EDITED' : ''}</p>
            </div>
            <div className="flex gap-1 shrink-0">
              <button type="button" onClick={() => { setEditing(t); setForm({ name: t.name, role: t.role, coinCost: t.coinCost, tier: t.tier, reason: '' }); scrollToElement(formRef.current, 'start'); }} className="min-h-[32px] px-2 bg-mustard border border-ink-brown font-label text-[9px] font-bold uppercase">EDIT</button>
              <button type="button" onClick={() => toggleMut.mutate({ id: t.id, active: !t.active })} className={`min-h-[32px] px-2 border border-ink-brown font-label text-[9px] font-bold uppercase ${t.active ? 'bg-poster-red text-on-poster-red' : 'bg-deep-teal text-on-deep-teal'}`}>{t.active ? 'HIDE' : 'RESTORE'}</button>
            </div>
          </div>
        ))}
      </div>
    </div>
  );
}

export function HeroesTab() {
  const qc = useQueryClient();
  const q = useQuery({ queryKey: ['adminHeroes'], queryFn: adminApi.listHeroes });
  const [msg, setMsg] = useState('');
  const [editing, setEditing] = useState<HeroAdminItem | null>(null);
  const [form, setForm] = useState({ slug: '', name: '', monogram: '', epithet: '', displayOrder: 11, accentColor: '#B3261E', active: true, reason: '' });
  const formRef = useRef<HTMLDivElement | null>(null);

  const saveMut = useMutation({
    mutationFn: () => editing ? adminApi.updateHero(editing.id, form) : adminApi.createHero(form),
    onSuccess: async () => {
      setMsg(editing ? 'Hero updated.' : 'Hero added.');
      setEditing(null);
      setForm({ slug: '', name: '', monogram: '', epithet: '', displayOrder: (q.data?.items.length ?? 10) + 1, accentColor: '#B3261E', active: true, reason: '' });
      await qc.invalidateQueries({ queryKey: ['adminHeroes'] });
      await qc.invalidateQueries({ queryKey: ['heroes'] });
    },
    onError: (e) => setMsg(e instanceof ApiError ? e.message : 'Save failed.'),
  });

  return (
    <div className="flex flex-col gap-gutter-sm">
      {msg && <p className="bg-mustard text-on-mustard border-2 border-ink-brown p-2 font-label text-[10px] font-bold uppercase">{msg}</p>}
      <div ref={formRef} className="scroll-mt-3"><TicketCard thick className="p-gutter-sm flex flex-col gap-2">
        <h2 className="font-headline text-headline-sm uppercase">{editing ? `EDIT HERO: ${editing.name}` : 'ADD HERO'}</h2>
        <div className="grid grid-cols-2 gap-1.5">
          <input value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} placeholder="Name" className="min-h-[38px] bg-cream border-2 border-ink-brown px-2 text-[12px]" />
          <input value={form.monogram} onChange={(e) => setForm({ ...form, monogram: e.target.value })} placeholder="Monogram" className="min-h-[38px] bg-cream border-2 border-ink-brown px-2 text-[12px]" />
          <input value={form.epithet} onChange={(e) => setForm({ ...form, epithet: e.target.value })} placeholder="Epithet" className="min-h-[38px] bg-cream border-2 border-ink-brown px-2 text-[12px]" />
          <input type="number" min={1} value={form.displayOrder} onChange={(e) => setForm({ ...form, displayOrder: Number(e.target.value) })} placeholder="Order" className="min-h-[38px] bg-cream border-2 border-ink-brown px-2 text-[12px]" />
          <label className="flex items-center gap-2 bg-cream border-2 border-ink-brown px-2 text-[11px] font-bold uppercase">
            <span>Color</span>
            <input type="color" value={form.accentColor} onChange={(e) => setForm({ ...form, accentColor: e.target.value })} />
          </label>
          {!editing && <input value={form.slug} onChange={(e) => setForm({ ...form, slug: e.target.value })} placeholder="slug (optional)" className="min-h-[38px] bg-cream border-2 border-ink-brown px-2 text-[12px]" />}
        </div>
        <div className="flex gap-1.5">
          <button type="button" onClick={() => saveMut.mutate()} disabled={!form.name.trim() || saveMut.isPending} className="flex-1 min-h-[38px] bg-deep-teal text-on-deep-teal border-2 border-ink-brown font-label text-[10px] font-bold uppercase disabled:opacity-50">{editing ? 'SAVE HERO' : 'ADD HERO'}</button>
          {editing && <button type="button" onClick={() => setEditing(null)} className="px-3 min-h-[38px] bg-cream border-2 border-ink-brown font-label text-[10px] font-bold uppercase">CANCEL</button>}
        </div>
      </TicketCard></div>
      {(q.data?.items ?? []).map((h) => (
        <div key={h.id} className="bg-light-card border-2 border-ink-brown p-2 flex items-center justify-between gap-2">
          <div className="flex items-center gap-2 min-w-0">
            <span className="w-6 h-6 border-2 border-ink-brown shrink-0" style={{ background: h.accentColor }} />
            <div className="min-w-0">
              <p className="font-headline text-[15px] uppercase truncate">#{h.displayOrder} {h.name} ({h.monogram})</p>
              <p className="font-label text-[9px] font-bold uppercase text-muted-ink truncate">{h.epithet}</p>
            </div>
          </div>
          <button type="button" onClick={() => { setEditing(h); setForm({ slug: h.slug, name: h.name, monogram: h.monogram, epithet: h.epithet, displayOrder: h.displayOrder, accentColor: h.accentColor || '#B3261E', active: h.active, reason: '' }); scrollToElement(formRef.current, 'start'); }} className="min-h-[32px] px-2 bg-mustard border border-ink-brown font-label text-[9px] font-bold uppercase shrink-0">EDIT</button>
        </div>
      ))}
    </div>
  );
}