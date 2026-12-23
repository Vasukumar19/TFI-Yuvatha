import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useMemo, useState } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import { PosterScreen } from '../../components/PosterScreen';
import { TicketCard } from '../../components/TicketCard';
import { SafetyNote, StudioHeader, VisibilityToggle } from '../../components/studio/StudioParts';
import { ApiError, api } from '../../lib/api';
import { studioApi } from '../../lib/studioApi';

export function CreateReleaseClashPage() {
  const nav = useNavigate();
  const qc = useQueryClient();
  const meQ = useQuery({ queryKey: ['me'], queryFn: api.getMe, retry: false });
  const canPublic = Boolean(meQ.data?.canPublishPublic);

  const candQ = useQuery({
    queryKey: ['clashCandidates'],
    queryFn: studioApi.listClashCandidates,
  });

  const myFilms = useMemo(() => (candQ.data?.items ?? []).filter((c) => c.isMine), [candQ.data?.items]);
  const rivalFilms = useMemo(() => (candQ.data?.items ?? []).filter((c) => !c.isMine), [candQ.data?.items]);

  const [filmAId, setFilmAId] = useState('');
  const [filmBId, setFilmBId] = useState('');
  const [visibility, setVisibility] = useState<'friends' | 'everyone'>('friends');
  const [errMsg, setErrMsg] = useState('');

  const selA = myFilms.find((f) => f.creationId === filmAId) ?? myFilms[0] ?? null;
  const selB = rivalFilms.find((f) => f.creationId === filmBId) ?? rivalFilms[0] ?? null;

  const createMut = useMutation({
    mutationFn: () => {
      if (!selA || !selB) throw new Error('Select two saved Dream Cast films.');
      return studioApi.createReleaseClash({
        filmAId: selA.creationId,
        filmBId: selB.creationId,
        visibility,
      });
    },
    onSuccess: (cv) => {
      qc.invalidateQueries({ queryKey: ['studioList', 'release_clash'] });
      qc.invalidateQueries({ queryKey: ['studioHome'] });
      nav(`/studio/release-clash?id=${encodeURIComponent(cv.id)}`);
    },
    onError: (e) => setErrMsg(e instanceof ApiError ? e.message : 'Could not create Release Clash.'),
  });

  return (
    <PosterScreen variant="cream" showNav>
      <StudioHeader
        title="NEW CLASH"
        badge="CREATE"
        backTo="/studio/release-clash"
        backLabel="BACK"
        variant="mustard"
      />

      <main className="flex-1 px-gutter-md py-gutter-md flex flex-col gap-gutter-sm pb-gutter-lg">
        <h1 className="font-headline text-headline-lg uppercase text-ink-brown leading-none">
          SET UP FRIDAY CLASH
        </h1>

        {candQ.isLoading && (
          <TicketCard className="p-gutter-md text-center font-label text-[11px] uppercase">LOADING FILMS...</TicketCard>
        )}

        {!candQ.isLoading && myFilms.length === 0 && (
          <TicketCard thick className="p-gutter-md flex flex-col gap-2 text-center">
            <p className="font-body text-body-md text-muted-ink">
              You need a saved Dream Cast film first before starting a Release Clash.
            </p>
            <Link
              to="/studio/dream-cast"
              className="min-h-[44px] bg-mustard text-on-mustard border-2 border-ink-brown font-label text-[11px] font-bold uppercase inline-flex items-center justify-center"
            >
              BUILD DREAM CAST
            </Link>
          </TicketCard>
        )}

        {!candQ.isLoading && myFilms.length > 0 && rivalFilms.length === 0 && (
          <TicketCard className="p-gutter-md flex flex-col gap-2 text-center">
            <p className="font-body text-body-md text-muted-ink">
              No friend or public Dream Cast films are available to challenge yet.
            </p>
            <Link
              to="/friends"
              className="min-h-[40px] bg-deep-teal text-on-deep-teal border-2 border-ink-brown font-label text-[10px] font-bold uppercase inline-flex items-center justify-center"
            >
              ADD FRIENDS
            </Link>
          </TicketCard>
        )}

        {myFilms.length > 0 && rivalFilms.length > 0 && (
          <>
            <TicketCard className="p-gutter-sm flex flex-col gap-gutter-sm">
              <label className="flex flex-col gap-1">
                <span className="font-label text-[10px] font-bold uppercase">YOUR DREAM CAST FILM</span>
                <select
                  value={selA?.creationId ?? ''}
                  onChange={(e) => setFilmAId(e.target.value)}
                  className="min-h-[42px] bg-cream border-2 border-ink-brown px-2 font-body text-body-md"
                >
                  {myFilms.map((f) => (
                    <option key={f.creationId} value={f.creationId}>
                      {f.filmTitle} ({f.totalCoins} coins)
                    </option>
                  ))}
                </select>
              </label>

              <label className="flex flex-col gap-1">
                <span className="font-label text-[10px] font-bold uppercase">RIVAL OR FRIEND&apos;S FILM</span>
                <select
                  value={selB?.creationId ?? ''}
                  onChange={(e) => setFilmBId(e.target.value)}
                  className="min-h-[42px] bg-cream border-2 border-ink-brown px-2 font-body text-body-md"
                >
                  {rivalFilms.map((f) => (
                    <option key={f.creationId} value={f.creationId}>
                      {f.filmTitle} — {f.ownerHandle} ({f.totalCoins} coins)
                    </option>
                  ))}
                </select>
              </label>

              <p className="font-body text-[11px] text-poster-red">
                The rival film owner must approve this clash before voting opens.
              </p>

              <VisibilityToggle value={visibility} onChange={setVisibility} canPublic={canPublic} />
              <p className="font-body text-[10px] text-muted-ink">
                Friends clashes start on approval and close after 48 hours. Public clashes need admin review and run Friday 18:00 to Sunday 23:59 IST.
              </p>
              <SafetyNote />
            </TicketCard>

            {/* Poster Preview matching prototype 16a */}
            {selA && selB && (
              <div className="flex flex-col gap-1">
                <span className="font-label text-[10px] font-bold uppercase">POSTER PREVIEW</span>
                <div className="grid grid-cols-2 border-2 border-ink-brown ink-shadow-sm">
                  <div className="bg-poster-red text-on-poster-red p-2 border-r-2 border-ink-brown">
                    <p className="font-label text-[8px] font-bold uppercase">SCREEN 1</p>
                    <p className="font-headline text-[16px] uppercase leading-tight break-words">{selA.filmTitle}</p>
                    <p className="font-label text-[9px] uppercase mt-1">{selA.totalCoins} COINS</p>
                  </div>
                  <div className="bg-deep-teal text-on-deep-teal p-2">
                    <p className="font-label text-[8px] font-bold uppercase">SCREEN 2</p>
                    <p className="font-headline text-[16px] uppercase leading-tight break-words">{selB.filmTitle}</p>
                    <p className="font-label text-[9px] uppercase mt-1">{selB.totalCoins} COINS</p>
                  </div>
                </div>
              </div>
            )}

            {errMsg && (
              <p role="alert" className="bg-poster-red text-on-poster-red border-2 border-ink-brown p-2 font-label text-[10px] font-bold uppercase">
                {errMsg}
              </p>
            )}

            <button
              type="button"
              disabled={!selA || !selB || createMut.isPending}
              onClick={() => createMut.mutate()}
              className="min-h-[48px] w-full bg-mustard text-on-mustard border-2 border-ink-brown ink-shadow font-headline text-headline-sm uppercase disabled:opacity-45"
            >
              {createMut.isPending ? 'SENDING CHALLENGE...' : 'PUBLISH'}
            </button>
          </>
        )}
      </main>
    </PosterScreen>
  );
}