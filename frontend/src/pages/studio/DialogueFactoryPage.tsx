import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useEffect, useState } from 'react';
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
import { useLiveDialogues } from '../../lib/liveDialogues';
import { ApiError } from '../../lib/api';
import { studioApi, type StudioScope } from '../../lib/studioApi';

export function DialogueFactoryPage() {
  const qc = useQueryClient();
  const liveD = useLiveDialogues();
  const [params] = useSearchParams();
  const initialId = params.get('id') ?? '';

  const [scope, setScope] = useState<StudioScope>('public');
  const [selectedId, setSelectedId] = useState(initialId);
  const [stateTab, setStateTab] = useState<'empty' | 'submitted' | 'winner'>('empty');
  const [punch, setPunch] = useState('');
  const [msg, setMsg] = useState('');

  const listQ = useQuery({
    queryKey: ['studioList', 'dialogue_situation', scope],
    queryFn: () => studioApi.listCreations('dialogue_situation', scope),
  });

  const detailQ = useQuery({
    queryKey: ['studioItem', selectedId],
    queryFn: () => studioApi.getCreation(selectedId),
    enabled: Boolean(selectedId),
  });

  const items = listQ.data?.items ?? [];
  useEffect(() => {
    if (!selectedId && items.length > 0) {
      setSelectedId(items[0].id);
    }
  }, [items, selectedId]);

  const active = detailQ.data ?? items.find((i) => i.id === selectedId) ?? null;

  useEffect(() => {
    if (active?.dialogue?.myEntry) {
      setStateTab('submitted');
    }
  }, [active?.dialogue?.myEntry]);

  const submitMut = useMutation({
    mutationFn: () => studioApi.submitDialogueEntry(active!.id, punch),
    onSuccess: async () => {
      setPunch('');
      setStateTab('submitted');
      setMsg(liveD.getText('dialogueFactory.submitted', DIALOGUES.dialogueFactory.submitted));
      await qc.invalidateQueries({ queryKey: ['studioItem', active!.id] });
      await qc.invalidateQueries({ queryKey: ['studioList', 'dialogue_situation'] });
    },
    onError: (e) => setMsg(e instanceof ApiError ? e.message : 'Could not submit punchline.'),
  });

  const voteMut = useMutation({
    mutationFn: ({ pairId, choice }: { pairId: string; choice: 'A' | 'B' }) =>
      studioApi.castVote(active!.id, { targetType: 'dialogue_pair', targetId: pairId, choice }),
    onSuccess: async () => {
      setMsg('');
      await qc.invalidateQueries({ queryKey: ['studioItem', active!.id] });
      await qc.invalidateQueries({ queryKey: ['studioList', 'dialogue_situation'] });
    },
    onError: (e) => setMsg(e instanceof ApiError ? e.message : 'Vote failed.'),
  });

  const pair = active?.dialogue?.pair ?? null;

  return (
    <PosterScreen variant="cream" showNav>
      <StudioHeader title="DIALOGUE FACTORY" badge="80 CHARS" variant="mustard" />

      <main className="flex-1 px-gutter-md py-gutter-md flex flex-col gap-gutter-sm">
        <CreateOwnBar to="/studio/dialogue-factory/new" />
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
          <TicketCard className="p-gutter-lg text-center flex flex-col gap-gutter-xs">
            <p className="font-body text-body-md font-bold">{liveD.getText('dialogueFactory.empty', DIALOGUES.dialogueFactory.empty)}</p>
            <p className="font-body text-[12px] text-muted-ink">
              No situations in this feed yet. Create one to start the punchline battle.
            </p>
          </TicketCard>
        )}

        {active && active.dialogue && (
          <>
            {/* Red Situation Card matching 12 */}
            <TicketCard bgClass="bg-poster-red text-on-poster-red" thick className="p-gutter-md flex flex-col gap-gutter-xs">
              <div className="flex items-center justify-between gap-2">
                <span className="bg-mustard text-on-mustard border border-ink-brown px-1.5 py-[1px] font-label text-[10px] font-bold uppercase">
                  SITUATION
                </span>
                <StatusChip status={active.status} />
              </div>
              <h1 className="font-headline text-display-lg uppercase leading-[0.98] break-words">
                {active.dialogue.promptText}
              </h1>
            </TicketCard>

            {/* EMPTY / SUBMITTED / WINNER Tabs matching 12 */}
            <div className="grid grid-cols-3 border-2 border-ink-brown">
              {(['empty', 'submitted', 'winner'] as const).map((t, i) => (
                <button
                  key={t}
                  type="button"
                  onClick={() => setStateTab(t)}
                  className={`min-h-[38px] font-label text-[10px] font-bold uppercase ${
                    i < 2 ? 'border-r-2 border-ink-brown' : ''
                  } ${stateTab === t ? 'bg-ink-brown text-light-card' : 'bg-light-card text-ink-brown'}`}
                >
                  {t}
                </button>
              ))}
            </div>

            <div className="bg-light-card border-2 border-ink-brown px-gutter-sm py-2 font-body text-body-md font-bold">
              {stateTab === 'winner'
                ? pair && !pair.blind && pair.aVotes !== undefined && pair.bVotes !== undefined
                  ? `A: ${pair.aVotes} • B: ${pair.bVotes}`
                  : 'Vote a blind pair to reveal counts.'
                : active.dialogue.myEntry
                  ? liveD.getText('dialogueFactory.submitted', DIALOGUES.dialogueFactory.submitted)
                  : liveD.getText('dialogueFactory.empty', DIALOGUES.dialogueFactory.empty)}
            </div>

            {/* Your Punchline Form */}
            {!active.dialogue.myEntry ? (
              <TicketCard className="p-gutter-sm flex flex-col gap-gutter-xs">
                <div className="flex items-center justify-between">
                  <label htmlFor="punchInput" className="font-label text-[10px] font-bold uppercase">
                    YOUR PUNCH LINE
                  </label>
                  <span className="font-label text-[10px] font-bold tabular-nums text-muted-ink">
                    {punch.length} / 80
                  </span>
                </div>
                <textarea
                  id="punchInput"
                  rows={2}
                  maxLength={80}
                  value={punch}
                  onChange={(e) => setPunch(e.target.value)}
                  placeholder="Write your mass dialogue..."
                  className="w-full bg-cream border-2 border-ink-brown p-2 font-body text-body-md"
                />
                <button
                  type="button"
                  disabled={submitMut.isPending || !punch.trim()}
                  onClick={() => submitMut.mutate()}
                  className="min-h-[44px] w-full bg-mustard text-on-mustard border-2 border-ink-brown font-label text-[11px] font-bold uppercase disabled:opacity-50"
                >
                  {submitMut.isPending ? 'SUBMITTING...' : 'DROP PUNCHLINE'}
                </button>
              </TicketCard>
            ) : (
              <TicketCard className="p-gutter-sm flex flex-col gap-1">
                <div className="flex items-center justify-between">
                  <span className="font-label text-[10px] font-bold uppercase text-deep-teal">YOUR PUNCHLINE</span>
                  <StatusChip status={active.dialogue.myEntry.status} />
                </div>
                <p className="font-headline text-headline-sm uppercase leading-tight break-words">
                  &ldquo;{active.dialogue.myEntry.punchText}&rdquo;
                </p>
              </TicketCard>
            )}

            {msg && (
              <p role="alert" className="bg-poster-red text-on-poster-red border-2 border-ink-brown px-2 py-1 font-label text-[10px] font-bold uppercase">
                {msg}
              </p>
            )}

            {/* VOTE THE PUNCH — Blind 2-Entry Pair matching 12 */}
            <section className="flex flex-col gap-gutter-xs pt-1">
              <div className="flex items-baseline justify-between">
                <h2 className="font-headline text-headline-md uppercase leading-none">VOTE THE PUNCH</h2>
                <span className="font-label text-[10px] font-bold uppercase text-muted-ink">
                  {pair && !pair.blind ? 'REVEALED' : 'NAME HIDDEN'}
                </span>
              </div>

              {!pair ? (
                <TicketCard className="p-gutter-md text-center font-body text-[12px] text-muted-ink">
                  {active.dialogue.entryCount < 2
                    ? 'Needs 2 published punchlines to open a blind A/B vote.'
                    : 'No pair ready yet.'}
                </TicketCard>
              ) : (
                <>
                  <TicketCard className="p-gutter-sm flex flex-col gap-gutter-xs">
                    <p className="font-label text-[9px] font-bold uppercase text-muted-ink">
                      {pair.blind ? 'CREATOR HIDDEN UNTIL VOTE' : `BY ${pair.entryA.authorHandle ?? 'FAN'} • ${pair.aVotes ?? 0} VOTES`}
                    </p>
                    <p className="font-headline text-headline-sm uppercase leading-tight break-words">
                      &ldquo;{pair.entryA.punchText}&rdquo;
                    </p>
                    <button
                      type="button"
                      disabled={!pair.canVote || voteMut.isPending}
                      onClick={() => voteMut.mutate({ pairId: pair.pairId, choice: 'A' })}
                      className="min-h-[42px] bg-deep-teal text-on-deep-teal border-2 border-ink-brown font-label text-[11px] font-bold uppercase disabled:opacity-50"
                    >
                      {pair.myVote === 'A' ? 'VOTED ENTRY A' : 'VOTE ENTRY A'}
                    </button>
                  </TicketCard>

                  <TicketCard className="p-gutter-sm flex flex-col gap-gutter-xs">
                    <p className="font-label text-[9px] font-bold uppercase text-muted-ink">
                      {pair.blind ? 'CREATOR HIDDEN UNTIL VOTE' : `BY ${pair.entryB.authorHandle ?? 'FAN'} • ${pair.bVotes ?? 0} VOTES`}
                    </p>
                    <p className="font-headline text-headline-sm uppercase leading-tight break-words">
                      &ldquo;{pair.entryB.punchText}&rdquo;
                    </p>
                    <button
                      type="button"
                      disabled={!pair.canVote || voteMut.isPending}
                      onClick={() => voteMut.mutate({ pairId: pair.pairId, choice: 'B' })}
                      className="min-h-[42px] bg-poster-red text-on-poster-red border-2 border-ink-brown font-label text-[11px] font-bold uppercase disabled:opacity-50"
                    >
                      {pair.myVote === 'B' ? 'VOTED ENTRY B' : 'VOTE ENTRY B'}
                    </button>
                  </TicketCard>
                </>
              )}
            </section>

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