import { useMutation, useQuery } from '@tanstack/react-query';
import { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { PosterScreen } from '../../components/PosterScreen';
import { TicketCard } from '../../components/TicketCard';
import { SafetyNote, StudioHeader, VisibilityToggle } from '../../components/studio/StudioParts';
import { api, ApiError } from '../../lib/api';
import { studioApi } from '../../lib/studioApi';

export function CreateFlopDoctorPage() {
  const navigate = useNavigate();
  const meQ = useQuery({
    queryKey: ['me'],
    queryFn: api.getMe,
    retry: (c, e) => !(e instanceof ApiError && e.status === 401) && c < 1,
  });
  const canPublic = Boolean(meQ.data?.canPublishPublic);

  const [film, setFilm] = useState('');
  const [problem, setProblem] = useState('');
  const [vis, setVis] = useState<'friends' | 'everyone'>('friends');
  const [err, setErr] = useState('');

  const mut = useMutation({
    mutationFn: () => studioApi.createFlopDoctor(film, problem, vis),
    onSuccess: (created) => navigate(`/studio/creations/${created.id}`),
    onError: (e) => setErr(e instanceof ApiError ? e.message : 'Could not open script case.'),
  });

  return (
    <PosterScreen variant="cream" showNav>
      <StudioHeader title="NEW CASE" badge="CREATE" backTo="/studio/flop-doctor" backLabel="BACK" variant="teal" />

      <main className="flex-1 px-gutter-md py-gutter-md flex flex-col gap-gutter-md">
        <TicketCard thick className="p-gutter-md flex flex-col gap-gutter-sm">
          <h1 className="font-headline text-headline-md uppercase leading-none">OPEN A SCRIPT CASE</h1>

          <div className="flex flex-col gap-1">
            <label htmlFor="fdFilm" className="font-label text-[10px] font-bold uppercase">CHOOSE ANY FILM</label>
            <input
              id="fdFilm"
              maxLength={80}
              value={film}
              onChange={(e) => setFilm(e.target.value)}
              placeholder="Spyder (2017)"
              className="w-full min-h-[42px] bg-cream border-2 border-ink-brown px-2 font-body text-body-md"
            />
          </div>

          <div className="flex flex-col gap-1">
            <div className="flex items-center justify-between">
              <label htmlFor="fdProb" className="font-label text-[10px] font-bold uppercase">
                DESCRIBE THE PROBLEM
              </label>
              <span className="font-label text-[10px] font-bold tabular-nums text-muted-ink">
                {problem.length} / 120
              </span>
            </div>
            <textarea
              id="fdProb"
              rows={3}
              maxLength={120}
              value={problem}
              onChange={(e) => setProblem(e.target.value)}
              placeholder="Great first half, weak second half. Fix it."
              className="w-full bg-cream border-2 border-ink-brown p-2 font-body text-body-md"
            />
          </div>

          <VisibilityToggle value={vis} onChange={setVis} canPublic={canPublic} label="WHO CAN POST FIXES?" />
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
            <div className="flex items-center justify-between gap-2">
              <span className="bg-poster-red text-on-poster-red border border-ink-brown px-1.5 py-[1px] font-label text-[9px] font-bold uppercase truncate">
                PATIENT: {film.trim() || 'FILM TITLE'}
              </span>
              <span className="bg-light-card border border-ink-brown px-1.5 py-[1px] font-label text-[9px] font-bold uppercase shrink-0">
                REPORT
              </span>
            </div>
            <p className="font-headline text-headline-lg uppercase leading-[0.98] break-words">
              {problem.trim() || 'DESCRIBE THE SCRIPT PROBLEM HERE.'}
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
          disabled={mut.isPending || !film.trim() || problem.trim().length < 3}
          onClick={() => mut.mutate()}
          className="min-h-[48px] w-full bg-mustard text-on-mustard border-2 border-ink-brown ink-shadow font-label text-label-sm uppercase disabled:opacity-50"
        >
          {mut.isPending ? 'PUBLISHING...' : vis === 'everyone' ? 'SUBMIT FOR REVIEW' : 'PUBLISH'}
        </button>
      </main>
    </PosterScreen>
  );
}