import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useEffect, useState } from 'react';
import { useSearchParams } from 'react-router-dom';
import shockedUncle from '../../assets/shocked_uncle.jpg';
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

const PARTS = [
  { key: 'SECOND_HALF', label: 'SECOND HALF' },
  { key: 'CLIMAX', label: 'CLIMAX' },
  { key: 'VILLAIN', label: 'VILLAIN' },
  { key: 'SONGS', label: 'SONGS' },
] as const;

export function FlopDoctorPage() {
  const qc = useQueryClient();
  const liveD = useLiveDialogues();
  const [params] = useSearchParams();
  const initialId = params.get('id') ?? '';

  const [scope, setScope] = useState<StudioScope>('public');
  const [selectedId, setSelectedId] = useState(initialId);
  const [part, setPart] = useState<'SECOND_HALF' | 'CLIMAX' | 'VILLAIN' | 'SONGS'>('SECOND_HALF');
  const [fixText, setFixText] = useState('');
  const [msg, setMsg] = useState('');

  const listQ = useQuery({
    queryKey: ['studioList', 'flop_doctor', scope],
    queryFn: () => studioApi.listCreations('flop_doctor', scope),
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

  const fixMut = useMutation({
    mutationFn: () => studioApi.submitFlopFix(active!.id, part, fixText),
    onSuccess: async () => {
      setFixText('');
      setMsg(liveD.getText('flopDoctor.submitted', DIALOGUES.flopDoctor.submitted));
      await qc.invalidateQueries({ queryKey: ['studioItem', active!.id] });
    },
    onError: (e) => setMsg(e instanceof ApiError ? e.message : 'Could not submit fix.'),
  });

  const rateMut = useMutation({
    mutationFn: ({ fixId, choice }: { fixId: string; choice: 'HIT' | 'AVG' | 'FLOP' }) =>
      studioApi.castVote(active!.id, { targetType: 'flop_fix', targetId: fixId, choice }),
    onSuccess: async () => {
      setMsg('');
      await qc.invalidateQueries({ queryKey: ['studioItem', active!.id] });
    },
    onError: (e) => setMsg(e instanceof ApiError ? e.message : 'Rating failed.'),
  });

  const fd = active?.flopDoctor ?? null;

  return (
    <PosterScreen variant="cream" showNav>
      <StudioHeader title="FLOP DOCTOR" badge="CLINIC" variant="teal" />

      <main className="flex-1 px-gutter-md py-gutter-md flex flex-col gap-gutter-sm">
        <CreateOwnBar to="/studio/flop-doctor/new" />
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
            <p className="font-body text-body-md font-bold">{liveD.getText('flopDoctor.prompt', DIALOGUES.flopDoctor.prompt)}</p>
            <p className="font-body text-[12px] text-muted-ink">No script cases in this feed yet.</p>
          </TicketCard>
        )}

        {active && fd && (
          <>
            {/* Patient Card matching 14 */}
            <TicketCard thick className="p-gutter-md flex items-center gap-gutter-sm">
              <img
                src={shockedUncle}
                alt="Script clinic"
                className="w-16 h-16 object-cover border-2 border-ink-brown shrink-0"
              />
              <div className="min-w-0 flex-1">
                <div className="flex items-center justify-between gap-1 flex-wrap">
                  <span className="bg-poster-red text-on-poster-red border border-ink-brown px-1.5 py-[1px] font-label text-[9px] font-bold uppercase truncate">
                    PATIENT: {fd.filmTitle}
                  </span>
                  <StatusChip status={active.status} />
                </div>
                <h1 className="font-headline text-headline-md uppercase leading-[0.98] mt-1 break-words">
                  {liveD.getText('flopDoctor.prompt', DIALOGUES.flopDoctor.prompt)}
                </h1>
                <p className="font-body text-[12px] text-muted-ink mt-0.5 break-words">{fd.problemText}</p>
              </div>
            </TicketCard>

            {/* Choose What To Fix 2x2 Grid */}
            <div className="flex flex-col gap-1">
              <span className="font-label text-[10px] font-bold uppercase text-ink-brown">CHOOSE WHAT TO FIX</span>
              <div className="grid grid-cols-2 gap-gutter-xs">
                {PARTS.map((p) => (
                  <button
                    key={p.key}
                    type="button"
                    onClick={() => setPart(p.key)}
                    className={`min-h-[42px] border-2 border-ink-brown font-label text-[11px] font-bold uppercase ${
                      part === p.key ? 'bg-mustard text-on-mustard ink-shadow-sm' : 'bg-light-card text-ink-brown'
                    }`}
                  >
                    {p.label}
                  </button>
                ))}
              </div>
            </div>

            {/* Prescription Form */}
            <TicketCard className="p-gutter-sm flex flex-col gap-gutter-xs">
              <div className="flex items-center justify-between">
                <label htmlFor="fixText" className="font-label text-[10px] font-bold uppercase">
                  YOUR PRESCRIPTION
                </label>
                <span className="font-label text-[10px] font-bold tabular-nums text-muted-ink">
                  {fixText.length} / 120
                </span>
              </div>
              <textarea
                id="fixText"
                rows={2}
                maxLength={120}
                value={fixText}
                onChange={(e) => setFixText(e.target.value)}
                placeholder="Cut 20 mins of boardroom scenes and add a train fight..."
                className="w-full bg-cream border-2 border-ink-brown p-2 font-body text-body-md"
              />
              <button
                type="button"
                disabled={fixMut.isPending || fixText.trim().length < 3}
                onClick={() => fixMut.mutate()}
                className="min-h-[44px] w-full bg-deep-teal text-on-deep-teal border-2 border-ink-brown font-label text-[11px] font-bold uppercase disabled:opacity-50"
              >
                {fixMut.isPending ? 'SUBMITTING...' : 'SUBMIT FIX'}
              </button>
            </TicketCard>

            {msg && (
              <p role="status" className="bg-mustard text-on-mustard border-2 border-ink-brown px-2 py-1 font-label text-[10px] font-bold uppercase">
                {msg}
              </p>
            )}

            {/* Other Fan Fixes — HIT / AVG / FLOP */}
            {fd.fixes.length === 0 ? (
              <TicketCard className="p-gutter-md text-center font-body text-[12px] text-muted-ink">
                No fan fixes submitted yet. Write the first prescription above.
              </TicketCard>
            ) : (
              fd.fixes.map((fx) => (
                <TicketCard key={fx.id} className="p-gutter-sm flex flex-col gap-gutter-xs">
                  <div className="flex items-center justify-between gap-2 flex-wrap">
                    <span className="font-label text-[10px] font-bold uppercase text-muted-ink">
                      OTHER FAN FIX • {fx.part.replace('_', ' ')}
                    </span>
                    <span className="font-label text-[9px] font-bold uppercase text-poster-red">
                      {fx.blind ? 'HIDDEN UNTIL RATED' : `BY ${fx.authorHandle ?? 'FAN'}`}
                    </span>
                  </div>
                  <p className="font-body text-body-md font-bold text-ink-brown break-words">
                    &ldquo;{fx.fixText}&rdquo;
                  </p>
                  <div className="grid grid-cols-3 gap-1.5">
                    {(['HIT', 'AVG', 'FLOP'] as const).map((rKey) => {
                      const cnt = rKey === 'HIT' ? fx.hitCount : rKey === 'AVG' ? fx.avgCount : fx.flopCount;
                      return (
                        <button
                          key={rKey}
                          type="button"
                          disabled={!fx.canVote || rateMut.isPending}
                          onClick={() => rateMut.mutate({ fixId: fx.id, choice: rKey })}
                          className={`min-h-[40px] border-2 border-ink-brown font-label text-[11px] font-bold uppercase disabled:opacity-60 ${
                            fx.myVote === rKey
                              ? 'bg-mustard text-on-mustard'
                              : 'bg-cream text-ink-brown'
                          }`}
                        >
                          {rKey}{!fx.blind && cnt !== undefined ? ` (${cnt})` : ''}
                        </button>
                      );
                    })}
                  </div>
                </TicketCard>
              ))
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