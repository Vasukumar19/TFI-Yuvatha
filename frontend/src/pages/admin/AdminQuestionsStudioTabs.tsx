import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useEffect, useRef, useState } from 'react';
import { scrollToElement } from '../../lib/scroll';
import { TicketCard } from '../../components/TicketCard';
import { StatusChip } from '../../components/studio/StudioParts';
import { adminApi, type ImportReport, type QuestionAdminItem, type StudioCreationAdmin } from '../../lib/adminApi';
import { ApiError } from '../../lib/api';
import { studioApi } from '../../lib/studioApi';

export function QuestionsTab() {
  const qc = useQueryClient();
  const [search, setSearch] = useState('');
  const [statusFilter, setStatusFilter] = useState('');
  const catsQ = useQuery({ queryKey: ['questionCategories'], queryFn: adminApi.listQuestionCategories });
  const q = useQuery({ queryKey: ['adminQuestions', search, statusFilter], queryFn: () => adminApi.listQuestions(search, '', statusFilter) });
  const [editing, setEditing] = useState<QuestionAdminItem | null>(null);
  const [form, setForm] = useState({
    prompt: '', optionA: '', optionB: '', optionC: '', optionD: '',
    correctOption: 'A' as 'A' | 'B' | 'C' | 'D', film: '',
    category: 'DIALOGUES',
    difficulty: 1 as 1 | 2 | 3, sourceLink: '', isTest: false, reason: '',
  });
  const [csv, setCsv] = useState('');
  const [overwrite, setOverwrite] = useState(false);
  const [confirmed, setConfirmed] = useState(false);
  const [report, setReport] = useState<ImportReport | null>(null);
  const [msg, setMsg] = useState('');
  const formRef = useRef<HTMLDivElement | null>(null);

  const saveMut = useMutation({
    mutationFn: () => editing ? adminApi.updateQuestion(editing.id, form) : adminApi.createQuestion(form),
    onSuccess: async () => {
      setMsg(editing ? 'Question updated.' : 'Question added.');
      setEditing(null);
      setForm({ prompt: '', optionA: '', optionB: '', optionC: '', optionD: '', correctOption: 'A', film: '', category: 'DIALOGUES', difficulty: 1, sourceLink: '', isTest: false, reason: '' });
      await qc.invalidateQueries({ queryKey: ['adminQuestions'] });
    },
    onError: (e) => setMsg(e instanceof ApiError ? e.message : 'Save failed.'),
  });

  const statusMut = useMutation({
    mutationFn: ({ id, status }: { id: string; status: 'unapproved' | 'active' | 'disabled' }) => adminApi.setQuestionStatus(id, status, `Admin set ${status}`),
    onSuccess: async () => { await qc.invalidateQueries({ queryKey: ['adminQuestions'] }); },
  });

  const importMut = useMutation({
    mutationFn: () => adminApi.importQuestionsCSV(csv, overwrite, confirmed, 'Admin question CSV import'),
    onSuccess: async (r) => { setReport(r); setMsg(`Imported: +${r.added}, updated ${r.updated}, skipped ${r.skipped}.`); await qc.invalidateQueries({ queryKey: ['adminQuestions'] }); },
    onError: (e) => setMsg(e instanceof ApiError ? e.message : 'Import failed.'),
  });

  return (
    <div className="flex flex-col gap-gutter-sm">
      {msg && <p className="bg-mustard text-on-mustard border-2 border-ink-brown p-2 font-label text-[10px] font-bold uppercase">{msg}</p>}
      <div ref={formRef} className="scroll-mt-3"><TicketCard thick className="p-gutter-sm flex flex-col gap-1.5">
        <h2 className="font-headline text-headline-sm uppercase">{editing ? 'EDIT QUESTION' : 'ADD QUESTION'}</h2>
        <textarea rows={2} value={form.prompt} onChange={(e) => setForm({ ...form, prompt: e.target.value })} placeholder="Prompt" className="bg-cream border-2 border-ink-brown p-2 text-[12px]" />
        <div className="grid grid-cols-2 gap-1.5">
          <input value={form.optionA} onChange={(e) => setForm({ ...form, optionA: e.target.value })} placeholder="Option A" className="min-h-[36px] bg-cream border-2 border-ink-brown px-2 text-[12px]" />
          <input value={form.optionB} onChange={(e) => setForm({ ...form, optionB: e.target.value })} placeholder="Option B" className="min-h-[36px] bg-cream border-2 border-ink-brown px-2 text-[12px]" />
          <input value={form.optionC} onChange={(e) => setForm({ ...form, optionC: e.target.value })} placeholder="Option C" className="min-h-[36px] bg-cream border-2 border-ink-brown px-2 text-[12px]" />
          <input value={form.optionD} onChange={(e) => setForm({ ...form, optionD: e.target.value })} placeholder="Option D" className="min-h-[36px] bg-cream border-2 border-ink-brown px-2 text-[12px]" />
          <select value={form.correctOption} onChange={(e) => setForm({ ...form, correctOption: e.target.value as 'A' | 'B' | 'C' | 'D' })} className="min-h-[36px] bg-cream border-2 border-ink-brown px-1 text-[11px] font-bold">
            <option value="A">Ans: A</option><option value="B">Ans: B</option><option value="C">Ans: C</option><option value="D">Ans: D</option>
          </select>
          <input list="question-category-list" value={form.category} onChange={(e) => setForm({ ...form, category: e.target.value.toUpperCase() })} placeholder="CATEGORY" className="min-h-[36px] bg-cream border-2 border-ink-brown px-2 text-[11px] font-bold uppercase" />
          <datalist id="question-category-list">
            {(catsQ.data?.items ?? []).map((c) => <option key={c.code} value={c.code}>{c.label}</option>)}
          </datalist>
          <input value={form.film} onChange={(e) => setForm({ ...form, film: e.target.value })} placeholder="Film" className="min-h-[36px] bg-cream border-2 border-ink-brown px-2 text-[12px]" />
          <input value={form.sourceLink} onChange={(e) => setForm({ ...form, sourceLink: e.target.value })} placeholder="Source link" className="min-h-[36px] bg-cream border-2 border-ink-brown px-2 text-[12px]" />
        </div>
        <div className="flex gap-1.5">
          <button type="button" onClick={() => saveMut.mutate()} disabled={saveMut.isPending} className="flex-1 min-h-[38px] bg-deep-teal text-on-deep-teal border-2 border-ink-brown font-label text-[10px] font-bold uppercase">{editing ? 'SAVE' : 'ADD'}</button>
          {editing && <button type="button" onClick={() => setEditing(null)} className="px-3 min-h-[38px] bg-cream border-2 border-ink-brown font-label text-[10px] font-bold uppercase">CANCEL</button>}
        </div>
      </TicketCard></div>

      <TicketCard className="p-gutter-sm flex flex-col gap-1.5">
        <h2 className="font-headline text-headline-sm uppercase">QUESTIONS CSV IMPORT</h2>
        <textarea rows={3} value={csv} onChange={(e) => setCsv(e.target.value)} placeholder="prompt,option_a,option_b,option_c,option_d,correct_option,film,category,difficulty,source_link,is_test" className="bg-cream border-2 border-ink-brown p-2 text-[11px] font-mono" />
        <label className="flex items-center gap-2 font-label text-[10px] font-bold uppercase">
          <input type="checkbox" checked={overwrite} onChange={(e) => { setOverwrite(e.target.checked); if (!e.target.checked) setConfirmed(false); }} />
          <span>Overwrite existing rows</span>
        </label>
        {overwrite && (
          <label className="flex items-center gap-2 font-label text-[10px] font-bold uppercase text-poster-red">
            <input type="checkbox" checked={confirmed} onChange={(e) => setConfirmed(e.target.checked)} />
            <span>I confirm overwriting existing questions</span>
          </label>
        )}
        <button type="button" disabled={!csv.trim() || (overwrite && !confirmed) || importMut.isPending} onClick={() => importMut.mutate()} className="min-h-[38px] bg-mustard border-2 border-ink-brown font-label text-[10px] font-bold uppercase disabled:opacity-50">IMPORT QUESTIONS</button>
        {report && (
          <div className="bg-cream border border-ink-brown p-2 text-[11px]">
            Added: {report.added} • Updated: {report.updated} • Skipped: {report.skipped} • Errors: {report.errors.length}
            {report.errors.slice(0, 10).map((er) => <p key={`${er.line}-${er.message}`} className="text-poster-red">Line {er.line}: {er.message}</p>)}
          </div>
        )}
      </TicketCard>

      <div className="grid grid-cols-[1fr_auto] gap-1.5"><input value={search} onChange={(e) => setSearch(e.target.value)} placeholder="Search questions..." className="min-h-[40px] bg-light-card border-2 border-ink-brown px-2 text-[12px]" /><select value={statusFilter} onChange={(e) => setStatusFilter(e.target.value)} className="min-h-[40px] bg-light-card border-2 border-ink-brown px-2 text-[11px] font-bold uppercase"><option value="">ALL</option><option value="unapproved">UNAPPROVED</option><option value="active">ACTIVE</option><option value="disabled">DISABLED</option></select></div>
      <div className="flex flex-col gap-1.5 max-h-[360px] overflow-y-auto">
        {(q.data?.items ?? []).map((it) => (
          <div key={it.id} className={`border-2 border-ink-brown p-2 flex flex-col gap-1 ${it.status === 'active' ? 'bg-light-card' : 'bg-cream opacity-65'}`}>
            <p className="font-body text-[12px] font-bold leading-tight">{it.prompt}</p>
            <div className="flex items-center justify-between gap-2">
              <span className="font-label text-[9px] font-bold uppercase text-muted-ink">{it.category} • {it.difficultyLabel ?? ('L' + it.difficulty)} • {it.status.toUpperCase()} • {it.film} • ANS {it.correctOption}{it.isTest ? ' • TEST' : ''}</span>
              <div className="flex gap-1 shrink-0">
                <button type="button" onClick={() => { setEditing(it); setForm({ prompt: it.prompt, optionA: it.optionA, optionB: it.optionB, optionC: it.optionC, optionD: it.optionD, correctOption: it.correctOption, film: it.film, category: it.category, difficulty: it.difficulty, sourceLink: it.sourceLink, isTest: it.isTest, reason: '' }); scrollToElement(formRef.current, 'start'); }} className="px-2 py-0.5 bg-mustard border border-ink-brown font-label text-[9px] font-bold uppercase">EDIT</button>
                <button type="button" onClick={() => statusMut.mutate({ id: it.id, status: it.status === 'active' ? 'disabled' : 'active' })} className={`px-2 py-0.5 border border-ink-brown font-label text-[9px] font-bold uppercase ${it.status === 'active' ? 'bg-poster-red text-on-poster-red' : 'bg-deep-teal text-on-deep-teal'}`}>{it.status === 'active' ? 'DISABLE' : it.status === 'unapproved' ? 'APPROVE' : 'ENABLE'}</button>
              </div>
            </div>
          </div>
        ))}
      </div>
    </div>
  );
}

export function StudioTab() {
  const qc = useQueryClient();
  const modQ = useQuery({ queryKey: ['modQueue'], queryFn: studioApi.getModerationQueue });
  const listQ = useQuery({ queryKey: ['adminStudio'], queryFn: adminApi.listStudio });
  const [editing, setEditing] = useState<StudioCreationAdmin | null>(null);
  const [titleDraft, setTitleDraft] = useState('');
  const [msg, setMsg] = useState('');
  const editRef = useRef<HTMLDivElement | null>(null);
  useEffect(() => {
    if (editing) scrollToElement(editRef.current, 'start');
  }, [editing]);

  const decMut = useMutation({
    mutationFn: ({ targetType, targetId, decision }: { targetType: string; targetId: string; decision: 'approve' | 'restore' | 'reject' | 'hide' }) =>
      studioApi.decideModeration(targetType, targetId, decision),
    onSuccess: async () => { setMsg('Report decision logged.'); await qc.invalidateQueries({ queryKey: ['modQueue'] }); await qc.invalidateQueries({ queryKey: ['adminStudio'] }); },
  });

  const editMut = useMutation({
    mutationFn: () => adminApi.updateStudio(editing!.id, { title: titleDraft, promptText: titleDraft, reason: 'Admin edit' }),
    onSuccess: async () => { setEditing(null); setMsg('Creation updated.'); await qc.invalidateQueries({ queryKey: ['adminStudio'] }); },
  });

  const stMut = useMutation({
    mutationFn: ({ id, status }: { id: string; status: string }) => adminApi.setStudioStatus(id, status, `Admin set ${status}`),
    onSuccess: async () => { await qc.invalidateQueries({ queryKey: ['adminStudio'] }); },
  });

  const cmMut = useMutation({
    mutationFn: ({ id, hidden }: { id: string; hidden: boolean }) => adminApi.setCommentHidden(id, hidden, 'Admin toggle'),
    onSuccess: async () => { await qc.invalidateQueries({ queryKey: ['adminStudio'] }); },
  });

  return (
    <div className="flex flex-col gap-gutter-sm">
      {msg && <p className="bg-mustard border-2 border-ink-brown p-2 font-label text-[10px] font-bold uppercase">{msg}</p>}
      <h2 className="font-headline text-headline-sm uppercase">PENDING REVIEWS &amp; REPORTS ({modQ.data?.items.length ?? 0})</h2>
      {(modQ.data?.items ?? []).length === 0 ? (
        <TicketCard className="p-gutter-sm text-center text-[12px] text-muted-ink">Queue is clear.</TicketCard>
      ) : (
        (modQ.data?.items ?? []).map((it) => (
          <TicketCard key={`${it.targetType}-${it.targetId}`} className="p-gutter-sm flex flex-col gap-1.5">
            <div className="flex items-center justify-between gap-2"><span className="font-label text-[9px] font-bold uppercase">{it.mode}</span><StatusChip status={it.status} /></div>
            <p className="font-headline text-[15px] uppercase">{it.content}</p>
            <p className="font-label text-[9px] font-bold uppercase text-muted-ink">BY {it.creatorHandle} • {it.savedReports} saved reports</p>
            <div className="grid grid-cols-3 gap-1">
              <button type="button" onClick={() => decMut.mutate({ targetType: it.targetType, targetId: it.targetId, decision: it.status === 'hidden_by_reports' ? 'restore' : 'approve' })} className="min-h-[34px] bg-deep-teal text-on-deep-teal border border-ink-brown font-label text-[9px] font-bold uppercase">{it.status === 'hidden_by_reports' ? 'RESTORE' : 'APPROVE'}</button>
              <button type="button" onClick={() => decMut.mutate({ targetType: it.targetType, targetId: it.targetId, decision: 'hide' })} className="min-h-[34px] bg-cream border border-ink-brown font-label text-[9px] font-bold uppercase">HIDE</button>
              <button type="button" onClick={() => decMut.mutate({ targetType: it.targetType, targetId: it.targetId, decision: 'reject' })} className="min-h-[34px] bg-poster-red text-on-poster-red border border-ink-brown font-label text-[9px] font-bold uppercase">REJECT</button>
            </div>
          </TicketCard>
        ))
      )}

      <h2 className="font-headline text-headline-sm uppercase pt-1">ALL CREATIONS &amp; COMMENTS</h2>
      {editing && (
        <div ref={editRef} className="scroll-mt-3"><TicketCard thick className="p-gutter-sm flex flex-col gap-1.5">
          <p className="font-label text-[10px] font-bold uppercase">Edit topic/prompt</p>
          <input value={titleDraft} onChange={(e) => setTitleDraft(e.target.value)} className="min-h-[38px] bg-cream border-2 border-ink-brown px-2 text-[12px]" />
          <div className="flex gap-1.5">
            <button type="button" onClick={() => editMut.mutate()} className="flex-1 min-h-[36px] bg-deep-teal text-on-deep-teal border-2 border-ink-brown font-label text-[10px] font-bold uppercase">SAVE</button>
            <button type="button" onClick={() => setEditing(null)} className="px-3 min-h-[36px] bg-cream border-2 border-ink-brown font-label text-[10px] font-bold uppercase">CANCEL</button>
          </div>
        </TicketCard></div>
      )}
      {(listQ.data?.items ?? []).map((c) => (
        <TicketCard key={c.id} className="p-gutter-sm flex flex-col gap-1.5">
          <div className="flex items-center justify-between gap-2"><span className="font-label text-[9px] font-bold uppercase">{c.type} • {c.creatorHandle}</span><StatusChip status={c.status} /></div>
          <p className="font-headline text-[15px] uppercase break-words">{c.title}</p>
          <div className="flex gap-1">
            <button type="button" onClick={() => { setEditing(c); setTitleDraft(c.title); }} className="min-h-[32px] px-2 bg-mustard border border-ink-brown font-label text-[9px] font-bold uppercase">EDIT TOPIC</button>
            <button type="button" onClick={() => stMut.mutate({ id: c.id, status: c.status === 'published' ? 'hidden_by_reports' : 'published' })} className="min-h-[32px] px-2 bg-poster-red text-on-poster-red border border-ink-brown font-label text-[9px] font-bold uppercase">{c.status === 'published' ? 'HIDE' : 'RESTORE'}</button>
          </div>
          {c.comments.length > 0 && (
            <div className="border-t border-dashed border-ink-brown pt-1 flex flex-col gap-1">
              {c.comments.map((cm) => (
                <div key={cm.id} className="flex items-center justify-between text-[10px]">
                  <span className={cm.hidden ? 'line-through text-muted-ink' : ''}>{cm.handle}: {cm.chipKey}</span>
                  <button type="button" onClick={() => cmMut.mutate({ id: cm.id, hidden: !cm.hidden })} className="px-1.5 border border-ink-brown bg-cream uppercase font-bold">{cm.hidden ? 'SHOW' : 'HIDE'}</button>
                </div>
              ))}
            </div>
          )}
        </TicketCard>
      ))}
    </div>
  );
}