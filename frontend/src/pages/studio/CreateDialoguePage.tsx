import { useMutation, useQuery } from '@tanstack/react-query';
import { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { PosterScreen } from '../../components/PosterScreen';
import { TicketCard } from '../../components/TicketCard';
import { SafetyNote, StudioHeader, VisibilityToggle } from '../../components/studio/StudioParts';
import { api, ApiError } from '../../lib/api';
import { studioApi } from '../../lib/studioApi';

export function CreateDialoguePage() {
  const navigate = useNavigate();
  const meQ = useQuery({
    queryKey: ['me'],
    queryFn: api.getMe,
    retry: (c, e) => !(e instanceof ApiError && e.status === 401) && c < 1,
  });
  const canPublic = Boolean(meQ.data?.canPublishPublic);

  const [prompt, setPrompt] = useState('');
  const [vis, setVis] = useState<'friends' | 'everyone'>('friends');
  const [err, setErr] = useState('');

  const mut = useMutation({
    mutationFn: () => studioApi.createDialogueSituation(prompt, vis),
    onSuccess: (created) => navigate(`/studio/creations/${created.id}`),
    onError: (e) => setErr(e instanceof ApiError ? e.message : 'Could not create situation.'),
  });

  return (
    <PosterScreen variant="cream" showNav>
      <StudioHeader title="NEW SITUATION" badge="CREATE" backTo="/studio/dialogue-factory" backLabel="BACK" variant="mustard" />

      <main className="flex-1 px-gutter-md py-gutter-md flex flex-col gap-gutter-md">
        <TicketCard thick className="p-gutter-md flex flex-col gap-gutter-sm">
          <h1 className="font-headline text-headline-md uppercase leading-none">WRITE YOUR SITUATION</h1>
          <div className="flex flex-col gap-1">
            <div className="flex items-center justify-between">
              <label htmlFor="scenePrompt" className="font-label text-[10px] font-bold uppercase">
                SCENE PROMPT
              </label>
              <span className="font-label text-[10px] font-bold tabular-nums text-muted-ink">
                {prompt.length} / 90
              </span>
            </div>
            <textarea
              id="scenePrompt"
              rows={3}
              maxLength={90}
              value={prompt}
              onChange={(e) => setPrompt(e.target.value)}
              placeholder="Hero arrives late to an exam hall with a coffee cup."
              className="w-full bg-cream border-2 border-ink-brown p-2 font-body text-body-md"
            />
          </div>

          <VisibilityToggle value={vis} onChange={setVis} canPublic={canPublic} label="WHO CAN JOIN?" />
          <SafetyNote />
        </TicketCard>

        <section className="flex flex-col gap-gutter-xs">
          <div className="flex items-center justify-between">
            <h2 className="font-headline text-headline-sm uppercase">POSTER PREVIEW</h2>
            <span className="bg-mustard text-on-mustard border border-ink-brown px-1.5 py-[1px] font-label text-[9px] font-bold uppercase">
              PREVIEW
            </span>
          </div>
          <TicketCard bgClass="bg-poster-red text-on-poster-red" thick className="p-gutter-md flex flex-col gap-2">
            <div className="flex items-center justify-between">
              <span className="bg-mustard text-on-mustard border border-ink-brown px-1.5 py-[1px] font-label text-[9px] font-bold uppercase">
                SITUATION
              </span>
              <span className="bg-light-card text-ink-brown border border-ink-brown px-1.5 py-[1px] font-label text-[9px] font-bold uppercase">
                REPORT
              </span>
            </div>
            <p className="font-headline text-display-lg uppercase leading-[0.98] break-words">
              {prompt.trim() || 'YOUR SCENE PROMPT HERE'}
            </p>
          </TicketCard>
        </section>

        {err && (
          <p role="alert" className="bg-poster-red text-on-poster-red border-2 border-ink-brown p-2 font-label text-[10px] font-bold uppercase">
            {err}
          </p>
        )}

        <button
          type="button"
          disabled={mut.isPending || prompt.trim().length < 3}
          onClick={() => mut.mutate()}
          className="min-h-[48px] w-full bg-mustard text-on-mustard border-2 border-ink-brown ink-shadow font-label text-label-sm uppercase disabled:opacity-50"
        >
          {mut.isPending ? 'PUBLISHING...' : vis === 'everyone' ? 'SUBMIT FOR REVIEW' : 'PUBLISH'}
        </button>
      </main>
    </PosterScreen>
  );
}