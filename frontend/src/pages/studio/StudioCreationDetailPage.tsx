import { useQuery } from '@tanstack/react-query';
import { Link, Navigate, useParams, useSearchParams } from 'react-router-dom';
import { PosterScreen } from '../../components/PosterScreen';
import { TicketCard } from '../../components/TicketCard';
import { StudioHeader } from '../../components/studio/StudioParts';
import { ApiError } from '../../lib/api';
import { studioApi } from '../../lib/studioApi';

export function StudioCreationDetailPage() {
  const { id = '' } = useParams();
  const [params] = useSearchParams();
  const code = params.get('code') ?? '';

  const q = useQuery({
    queryKey: ['studioItem', id],
    queryFn: () => studioApi.getCreation(id),
    retry: false,
  });

  if (q.data) {
    const qs = `?id=${encodeURIComponent(id)}${code ? `&code=${encodeURIComponent(code)}` : ''}`;
    switch (q.data.type) {
      case 'fan_court':
        return <Navigate replace to={`/studio/fan-court${qs}`} />;
      case 'multiverse':
        return <Navigate replace to={`/studio/multiverse${qs}`} />;
      case 'dialogue_situation':
        return <Navigate replace to={`/studio/dialogue-factory${qs}`} />;
      case 'flop_doctor':
        return <Navigate replace to={`/studio/flop-doctor${qs}`} />;
      case 'dream_cast':
        return <Navigate replace to={`/studio/dream-cast${qs}`} />;
      case 'fanbase_draft':
        return <Navigate replace to={`/studio/draft?creation=${encodeURIComponent(id)}`} />;
      case 'release_clash':
        return <Navigate replace to={`/studio/release-clash${qs}`} />;
    }
  }

  const err = q.error instanceof ApiError ? q.error : null;

  return (
    <PosterScreen variant="cream" showNav>
      <StudioHeader title="FAN STUDIO" badge="ITEM" variant="ink" />
      <main className="flex-1 px-gutter-md py-gutter-lg">
        {q.isLoading && (
          <TicketCard className="p-gutter-lg text-center font-label text-label-sm uppercase">
            LOADING...
          </TicketCard>
        )}
        {err && (
          <TicketCard thick className="p-gutter-lg text-center flex flex-col gap-gutter-sm">
            <h1 className="font-headline text-headline-md uppercase text-poster-red">
              {err.status === 403 ? 'FRIENDS ONLY' : 'UNAVAILABLE'}
            </h1>
            <p className="font-body text-body-md text-muted-ink">{err.message}</p>
            <Link
              to="/studio"
              className="min-h-[44px] bg-mustard text-on-mustard border-2 border-ink-brown font-label text-label-sm uppercase inline-flex items-center justify-center"
            >
              BACK TO STUDIO
            </Link>
          </TicketCard>
        )}
      </main>
    </PosterScreen>
  );
}