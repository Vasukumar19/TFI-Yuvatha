import { useMutation, useQuery } from '@tanstack/react-query';
import { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { PosterScreen } from '../../components/PosterScreen';
import { TicketCard, TicketDivider } from '../../components/TicketCard';
import { SafetyNote, StudioHeader, VisibilityToggle } from '../../components/studio/StudioParts';
import { api, ApiError } from '../../lib/api';
import { studioApi } from '../../lib/studioApi';

export function CreateMultiversePage() {
  const navigate = useNavigate();
  const meQ = useQuery({
    queryKey: ['me'],
    queryFn: api.getMe,
    retry: (c, e) => !(e instanceof ApiError && e.status === 401) && c < 1,
  });
  const canPublic = Boolean(meQ.data?.canPublishPublic);

  const [filmPrompt, setFilmPrompt] = useState('');
  const [role, setRole] = useState<'HERO' | 'VILLAIN' | 'HEROINE' | 'DIRECTOR'>('HERO');
  const [opt1, setOpt1] = useState('');
  const [opt2, setOpt2] = useState('');
  const [opt3, setOpt3] = useState('');
  const [defense, setDefense] = useState('');
  const [vis, setVis] = useState<'friends' | 'everyone'>('friends');
  const [err, setErr] = useState('');

  const options = [opt1, opt2, opt3].map((x) => x.trim()).filter(Boolean);

  const mut = useMutation({
    mutationFn: () =>
      studioApi.createMultiverse({
        filmPrompt,
        roleToSwap: role,
        options,
        defenseLine: defense.trim() || undefined,
        visibility: vis,
      }),
    onSuccess: (created) => navigate(`/studio/creations/${created.id}`),
    onError: (e) => setErr(e instanceof ApiError ? e.message : 'Could not create recast poll.'),
  });

  return (
    <PosterScreen variant="cream" showNav>
      <StudioHeader title="NEW RECAST" badge="CREATE" backTo="/studio/multiverse" backLabel="BACK" variant="ink" />

      <main className="flex-1 px-gutter-md py-gutter-md flex flex-col gap-gutter-md">
        <TicketCard thick className="p-gutter-md flex flex-col gap-gutter-sm">
          <h1 className="font-headline text-headline-md uppercase leading-none">CREATE MULTIVERSE SWAP</h1>

          <div className="flex flex-col gap-1">
            <label htmlFor="mvFilm" className="font-label text-[10px] font-bold uppercase">CHOOSE ANY FILM</label>
            <input
              id="mvFilm"
              maxLength={120}
              value={filmPrompt}
              onChange={(e) => setFilmPrompt(e.target.value)}
              placeholder="Magadheera with another hero. Who fits?"
              className="w-full min-h-[42px] bg-cream border-2 border-ink-brown px-2 font-body text-body-md"
            />
          </div>

          <div className="flex flex-col gap-1">
            <label htmlFor="mvRole" className="font-label text-[10px] font-bold uppercase">ROLE TO SWAP</label>
            <select
              id="mvRole"
              value={role}
              onChange={(e) => setRole(e.target.value as 'HERO' | 'VILLAIN' | 'HEROINE' | 'DIRECTOR')}
              className="w-full min-h-[42px] bg-cream border-2 border-ink-brown px-2 font-body text-body-md"
            >
              <option value="HERO">Lead Hero</option>
              <option value="HEROINE">Heroine</option>
              <option value="VILLAIN">Villain</option>
              <option value="DIRECTOR">Director</option>
            </select>
          </div>

          <div className="flex flex-col gap-1">
            <span className="font-label text-[10px] font-bold uppercase">ACTOR OPTIONS (2 OR 3)</span>
            <div className="grid grid-cols-3 gap-1.5">
              <input
                maxLength={40}
                value={opt1}
                onChange={(e) => setOpt1(e.target.value)}
                placeholder="Option 1"
                className="min-h-[40px] min-w-0 bg-cream border-2 border-ink-brown px-1.5 font-body text-[12px]"
              />
              <input
                maxLength={40}
                value={opt2}
                onChange={(e) => setOpt2(e.target.value)}
                placeholder="Option 2"
                className="min-h-[40px] min-w-0 bg-cream border-2 border-ink-brown px-1.5 font-body text-[12px]"
              />
              <input
                maxLength={40}
                value={opt3}
                onChange={(e) => setOpt3(e.target.value)}
                placeholder="Opt 3"
                className="min-h-[40px] min-w-0 bg-cream border-2 border-ink-brown px-1.5 font-body text-[12px]"
              />
            </div>
          </div>

          <div className="flex flex-col gap-1">
            <div className="flex items-center justify-between">
              <label htmlFor="mvDef" className="font-label text-[10px] font-bold uppercase">
                DEFENSE LINE (OPTIONAL)
              </label>
              <span className="font-label text-[10px] font-bold tabular-nums text-muted-ink">
                {defense.length} / 80
              </span>
            </div>
            <input
              id="mvDef"
              maxLength={80}
              value={defense}
              onChange={(e) => setDefense(e.target.value)}
              placeholder="Why does this recast work?"
              className="w-full min-h-[40px] bg-cream border-2 border-ink-brown px-2 font-body text-body-md"
            />
          </div>

          <VisibilityToggle value={vis} onChange={setVis} canPublic={canPublic} />
          <SafetyNote />
        </TicketCard>

        <section className="flex flex-col gap-gutter-xs">
          <div className="flex items-center justify-between">
            <h2 className="font-headline text-headline-sm uppercase">POSTER PREVIEW</h2>
            <span className="bg-mustard text-on-mustard border border-ink-brown px-1.5 py-[1px] font-label text-[9px] font-bold uppercase">
              PREVIEW
            </span>
          </div>
          <TicketCard thick className="p-gutter-md flex flex-col gap-2">
            <div className="flex items-center justify-between">
              <span className="bg-poster-red text-on-poster-red px-1.5 py-[1px] font-label text-[9px] font-bold uppercase">
                SWAP: {role}
              </span>
              <span className="bg-light-card border border-ink-brown px-1.5 py-[1px] font-label text-[9px] font-bold uppercase">
                REPORT
              </span>
            </div>
            <TicketDivider />
            <p className="font-headline text-headline-lg uppercase leading-[0.98] break-words">
              {filmPrompt.trim() || 'YOUR RECAST FILM PROMPT'}
            </p>
            <div className="flex flex-wrap gap-1.5">
              {(options.length > 0 ? options : ['Option 1', 'Option 2']).map((o, i) => (
                <span
                  key={`${i}-${o}`}
                  className={`border-2 border-ink-brown px-2 py-0.5 font-label text-[10px] font-bold uppercase ${
                    i === 0 ? 'bg-mustard text-on-mustard' : 'bg-cream text-ink-brown'
                  }`}
                >
                  {o}
                </span>
              ))}
            </div>
          </TicketCard>
        </section>

        {err && (
          <p role="alert" className="bg-poster-red text-on-poster-red border-2 border-ink-brown p-2 font-label text-[10px] font-bold uppercase">
            {err}
          </p>
        )}

        <button
          type="button"
          disabled={mut.isPending || filmPrompt.trim().length < 3 || options.length < 2}
          onClick={() => mut.mutate()}
          className="min-h-[48px] w-full bg-mustard text-on-mustard border-2 border-ink-brown ink-shadow font-label text-label-sm uppercase disabled:opacity-50"
        >
          {mut.isPending ? 'PUBLISHING...' : vis === 'everyone' ? 'SUBMIT FOR REVIEW' : 'PUBLISH'}
        </button>
      </main>
    </PosterScreen>
  );
}