import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useEffect, useRef, useState } from 'react';
import { Link, useParams } from 'react-router-dom';
import { PosterScreen } from '../../components/PosterScreen';
import { TicketCard } from '../../components/TicketCard';
import { StudioHeader } from '../../components/studio/StudioParts';
import { adminApi, type MovieBuzzItem, type MovieBuzzVote } from '../../lib/adminApi';
import { ApiError, api } from '../../lib/api';

function buildShareUrl(id: string): string {
  return `${window.location.origin}/studio/buzz/${id}`;
}

function buildShareText(it: MovieBuzzItem): string {
  return `${it.title} (${it.releaseLabel}) — ${it.interestedCount} Interested on TFI Yuvatha! Vote now:`;
}

export function MovieBuzzPage() {
  const { movieId = '' } = useParams();
  const qc = useQueryClient();
  const [tab, setTab] = useState<'ranked' | 'newest' | 'promote'>('ranked');
  const [title, setTitle] = useState('');
  const [releaseLabel, setReleaseLabel] = useState('');
  const [leadTag, setLeadTag] = useState('');
  const [pitch, setPitch] = useState('');
  const [notice, setNotice] = useState<{ kind: 'ok' | 'err'; msg: string; movie?: MovieBuzzItem } | null>(null);
  const [voteErr, setVoteErr] = useState('');
  const [copiedId, setCopiedId] = useState('');
  const [manualCopy, setManualCopy] = useState<{ id: string; url: string } | null>(null);
  const copyTimerRef = useRef<number | null>(null);

  useEffect(() => {
    return () => {
      if (copyTimerRef.current !== null) {
        window.clearTimeout(copyTimerRef.current);
      }
    };
  }, []);

  useEffect(() => {
    if (movieId) {
      setTab('ranked');
    }
  }, [movieId]);

  const meQ = useQuery({
    queryKey: ['me'],
    queryFn: api.getMe,
    retry: (c, e) => !(e instanceof ApiError && e.status === 401) && c < 1,
  });
  const user = meQ.data ?? null;
  const isSaved = user?.accountType === 'saved';

  const sortMode = tab === 'newest' ? 'newest' : 'ranked';
  const buzzQ = useQuery({
    queryKey: ['movieBuzz', sortMode],
    queryFn: () => adminApi.listMovieBuzz(sortMode),
    enabled: tab !== 'promote',
  });

  const singleQ = useQuery({
    queryKey: ['movieBuzzItem', movieId],
    queryFn: () => adminApi.getMovieBuzz(movieId),
    enabled: Boolean(movieId),
    retry: false,
  });

  const voteMut = useMutation({
    mutationFn: ({ id, vote }: { id: string; vote: MovieBuzzVote }) => adminApi.voteMovieBuzz(id, vote),
    onSuccess: (updated) => {
      setVoteErr('');
      qc.setQueryData<MovieBuzzItem>(['movieBuzzItem', updated.id], (cur) =>
        cur ? { ...cur, ...updated, submittedBy: cur.submittedBy } : cur,
      );
      qc.setQueryData<{ items: MovieBuzzItem[] }>(['movieBuzz', 'ranked'], (cur) => {
        if (!cur) return cur;
        const next = cur.items.map((it) =>
          it.id === updated.id ? { ...it, ...updated, submittedBy: it.submittedBy } : it,
        );
        next.sort((a, b) => b.netScore - a.netScore || b.interestedCount - a.interestedCount);
        return { items: next };
      });
      qc.setQueryData<{ items: MovieBuzzItem[] }>(['movieBuzz', 'newest'], (cur) => {
        if (!cur) return cur;
        return {
          items: cur.items.map((it) =>
            it.id === updated.id ? { ...it, ...updated, submittedBy: it.submittedBy } : it,
          ),
        };
      });
    },
    onError: (e) => {
      setVoteErr(e instanceof ApiError ? e.message : 'Sign in or pick a hero first to vote.');
    },
  });

  const submitMut = useMutation({
    mutationFn: () =>
      adminApi.submitMovieBuzz({
        title: title.trim(),
        releaseLabel: releaseLabel.trim(),
        leadTag: leadTag.trim(),
        pitch: pitch.trim(),
      }),
    onSuccess: (created) => {
      setTitle('');
      setReleaseLabel('');
      setLeadTag('');
      setPitch('');
      setNotice({
        kind: 'ok',
        msg:
          created.status === 'approved'
            ? 'Movie published live to Movie Buzz!'
            : 'Submitted! Waiting for admin approval before going live.',
        movie: created.status === 'approved' ? created : undefined,
      });
      qc.invalidateQueries({ queryKey: ['movieBuzz'] });
    },
    onError: (e) => {
      setNotice({ kind: 'err', msg: e instanceof ApiError ? e.message : 'Could not submit movie.' });
    },
  });

  const items = buzzQ.data?.items ?? [];
  const listItems = movieId ? items.filter((it) => it.id !== movieId) : items;
  const featuredRank =
    movieId && sortMode === 'ranked' ? items.findIndex((it) => it.id === movieId) : -1;

  const markCopied = (id: string) => {
    setCopiedId(id);
    setManualCopy(null);
    if (copyTimerRef.current !== null) {
      window.clearTimeout(copyTimerRef.current);
    }
    copyTimerRef.current = window.setTimeout(() => {
      copyTimerRef.current = null;
      setCopiedId('');
    }, 2000);
  };

  const handleCopyLink = async (item: MovieBuzzItem) => {
    const url = buildShareUrl(item.id);
    try {
      await navigator.clipboard.writeText(url);
      markCopied(item.id);
    } catch {
      setManualCopy({ id: item.id, url });
    }
  };

  const handleShare = async (item: MovieBuzzItem) => {
    const url = buildShareUrl(item.id);
    if (typeof navigator.share === 'function') {
      try {
        await navigator.share({
          title: `${item.title} — Movie Buzz`,
          text: buildShareText(item),
          url,
        });
        return;
      } catch (err) {
        if (err instanceof DOMException && err.name === 'AbortError') {
          return;
        }
      }
    }
    await handleCopyLink(item);
  };

  const handleVote = (item: MovieBuzzItem, choice: 'interested' | 'not_interested') => {
    if (!user) {
      setVoteErr('Pick a hero or sign in first to vote.');
      return;
    }
    const nextVote: MovieBuzzVote = item.myVote === choice ? 'none' : choice;
    voteMut.mutate({ id: item.id, vote: nextVote });
  };

  const renderCard = (it: MovieBuzzItem, badgeLabel: string, thick: boolean, showLinkBox = false) => {
    const total = it.interestedCount + it.notInterestedCount;
    const pct = total > 0 ? Math.round((it.interestedCount / total) * 100) : 0;
    const isCopied = copiedId === it.id;
    const shareUrl = buildShareUrl(it.id);

    return (
      <TicketCard key={it.id} thick={thick} className="p-gutter-sm flex flex-col gap-2">
        <div className="flex items-start justify-between gap-2">
          <div className="flex items-start gap-2 min-w-0">
            <span
              className={`px-2 py-1 border-2 border-ink-brown font-headline text-headline-sm leading-none tabular-nums shrink-0 ${
                thick ? 'bg-mustard text-on-mustard' : 'bg-cream text-ink-brown'
              }`}
            >
              {badgeLabel}
            </span>
            <div className="min-w-0">
              <Link
                to={`/studio/buzz/${it.id}`}
                className="font-headline text-[20px] uppercase leading-tight break-words hover:underline block"
              >
                {it.title}
              </Link>
              <p className="font-label text-[10px] font-bold uppercase text-poster-red">
                {it.releaseLabel}
                {it.leadTag ? ` • ${it.leadTag}` : ''}
              </p>
            </div>
          </div>
          <span className="bg-ink-brown text-light-card px-2 py-0.5 font-label text-[10px] font-bold uppercase tabular-nums shrink-0">
            {it.netScore >= 0 ? `+${it.netScore}` : it.netScore}
          </span>
        </div>

        {it.pitch && <p className="font-body text-[12px] text-ink-brown leading-snug break-words">{it.pitch}</p>}

        {total > 0 && (
          <div className="flex flex-col gap-0.5">
            <div className="h-2 bg-poster-red/30 border border-ink-brown overflow-hidden">
              <div className="h-full bg-deep-teal" style={{ width: `${pct}%` }} />
            </div>
            <p className="font-label text-[9px] font-bold uppercase text-muted-ink tabular-nums">
              {pct}% INTERESTED • {total} VOTE{total === 1 ? '' : 'S'}
            </p>
          </div>
        )}

        <div className="grid grid-cols-2 gap-1.5">
          <button
            type="button"
            disabled={voteMut.isPending}
            onClick={() => handleVote(it, 'interested')}
            className={`min-h-[42px] border-2 border-ink-brown font-label text-[10px] font-bold uppercase tabular-nums ${
              it.myVote === 'interested' ? 'bg-deep-teal text-on-deep-teal ink-shadow-sm' : 'bg-light-card text-ink-brown'
            }`}
          >
            INTERESTED ({it.interestedCount})
          </button>
          <button
            type="button"
            disabled={voteMut.isPending}
            onClick={() => handleVote(it, 'not_interested')}
            className={`min-h-[42px] border-2 border-ink-brown font-label text-[10px] font-bold uppercase tabular-nums ${
              it.myVote === 'not_interested' ? 'bg-poster-red text-on-poster-red ink-shadow-sm' : 'bg-light-card text-ink-brown'
            }`}
          >
            NOT INTERESTED ({it.notInterestedCount})
          </button>
        </div>

        {showLinkBox && (
          <div className="flex items-center gap-1.5 bg-cream border-2 border-dashed border-ink-brown p-1.5">
            <input
              type="text"
              readOnly
              value={shareUrl}
              onFocus={(e) => e.currentTarget.select()}
              aria-label="Share link"
              className="flex-1 min-w-0 bg-transparent font-body text-[11px] text-ink-brown outline-none"
            />
            <button
              type="button"
              onClick={() => handleCopyLink(it)}
              className="min-h-[32px] px-2.5 bg-ink-brown text-light-card font-label text-[10px] font-bold uppercase shrink-0"
            >
              {isCopied ? 'COPIED!' : 'COPY'}
            </button>
          </div>
        )}

        <div className="flex items-center justify-between gap-2 pt-0.5">
          <p className="font-label text-[9px] uppercase text-muted-ink truncate min-w-0">
            PROMOTED BY {it.submittedBy}
          </p>
          <button
            type="button"
            onClick={() => handleShare(it)}
            className="min-h-[32px] px-2.5 bg-mustard text-on-mustard border-2 border-ink-brown font-label text-[10px] font-bold uppercase shrink-0 active:translate-x-[1px] active:translate-y-[1px]"
          >
            {isCopied ? 'COPIED!' : 'SHARE'}
          </button>
        </div>

        {!showLinkBox && manualCopy?.id === it.id && (
          <input
            type="text"
            readOnly
            autoFocus
            value={manualCopy.url}
            onFocus={(e) => e.currentTarget.select()}
            aria-label="Copy share link"
            className="min-h-[34px] w-full bg-cream border-2 border-ink-brown px-2 font-body text-[11px]"
          />
        )}
      </TicketCard>
    );
  };

  return (
    <PosterScreen variant="cream" showNav>
      <StudioHeader title="MOVIE BUZZ" badge="HYPE" backTo="/studio" backLabel="STUDIO" variant="red" />

      <main className="flex-1 px-gutter-md py-gutter-sm flex flex-col gap-gutter-sm pb-gutter-lg">
        <div className="bg-mustard text-on-mustard border-2 border-ink-brown p-2 font-body text-[12px] font-bold">
          Vote Interested or Not Interested on upcoming movies. Share a movie link to boost its buzz. Zero comments, pure hype.
        </div>

        {movieId && (
          <section className="flex flex-col gap-2">
            <div className="flex items-center justify-between gap-2">
              <span className="bg-ink-brown text-mustard px-2 py-0.5 font-label text-[10px] font-bold uppercase">
                SHARED MOVIE PICK
              </span>
              <Link
                to="/studio/buzz"
                className="font-label text-[10px] font-bold uppercase underline text-ink-brown"
              >
                ALL MOVIES
              </Link>
            </div>
            {singleQ.isLoading && (
              <TicketCard className="p-gutter-md text-center font-label text-[11px] uppercase">
                LOADING MOVIE...
              </TicketCard>
            )}
            {singleQ.isError && (
              <TicketCard className="p-gutter-md text-center flex flex-col gap-2">
                <p className="font-headline text-headline-sm uppercase text-poster-red">MOVIE NOT FOUND</p>
                <p className="font-body text-[12px] text-muted-ink">
                  This movie link may have been hidden or removed.
                </p>
                <Link
                  to="/studio/buzz"
                  className="min-h-[42px] bg-mustard text-on-mustard border-2 border-ink-brown font-label text-[11px] font-bold uppercase inline-flex items-center justify-center"
                >
                  VIEW ALL MOVIES
                </Link>
              </TicketCard>
            )}
            {singleQ.data &&
              renderCard(
                singleQ.data,
                featuredRank >= 0 ? `#${String(featuredRank + 1).padStart(2, '0')}` : 'BUZZ',
                true,
                true,
              )}
          </section>
        )}

        <div className="grid grid-cols-3 border-2 border-ink-brown">
          {([
            ['ranked', 'TOP RANKED'],
            ['newest', 'NEWEST'],
            ['promote', 'PROMOTE'],
          ] as const).map(([key, label], i) => (
            <button
              key={key}
              type="button"
              onClick={() => {
                setTab(key);
                setVoteErr('');
              }}
              className={`min-h-[38px] font-label text-[10px] font-bold uppercase ${i < 2 ? 'border-r-2 border-ink-brown' : ''} ${
                tab === key ? 'bg-ink-brown text-light-card' : 'bg-light-card text-ink-brown'
              }`}
            >
              {label}
            </button>
          ))}
        </div>

        {voteErr && (
          <p role="alert" className="bg-poster-red text-on-poster-red border-2 border-ink-brown p-2 font-label text-[10px] font-bold uppercase">
            {voteErr}{' '}
            {!user && (
              <Link to="/heroes" className="underline text-mustard ml-1">
                PICK HERO
              </Link>
            )}
          </p>
        )}

        {tab !== 'promote' && (
          <div className="flex flex-col gap-gutter-sm">
            {buzzQ.isLoading && (
              <TicketCard className="p-gutter-md text-center font-label text-[11px] uppercase">LOADING BUZZ...</TicketCard>
            )}
            {buzzQ.isError && (
              <TicketCard className="p-gutter-md text-center flex flex-col gap-2">
                <p className="font-body text-[12px] text-poster-red">Could not load movie buzz.</p>
                <button
                  type="button"
                  onClick={() => buzzQ.refetch()}
                  className="min-h-[40px] bg-mustard border-2 border-ink-brown font-label text-[10px] font-bold uppercase"
                >
                  RETRY
                </button>
              </TicketCard>
            )}
            {!buzzQ.isLoading && !buzzQ.isError && items.length === 0 && (
              <TicketCard className="p-gutter-md text-center flex flex-col gap-2">
                <p className="font-headline text-headline-sm uppercase">NO MOVIES LISTED YET</p>
                <p className="font-body text-[12px] text-muted-ink">
                  Be the first to promote an upcoming Telugu film.
                </p>
                <button
                  type="button"
                  onClick={() => setTab('promote')}
                  className="min-h-[42px] bg-mustard text-on-mustard border-2 border-ink-brown font-label text-[11px] font-bold uppercase"
                >
                  PROMOTE A MOVIE
                </button>
              </TicketCard>
            )}

            {listItems.map((it) => {
              const rankIdx = items.findIndex((x) => x.id === it.id);
              const badge = `#${String((rankIdx >= 0 ? rankIdx : 0) + 1).padStart(2, '0')}`;
              return renderCard(it, badge, rankIdx === 0 && tab === 'ranked');
            })}
          </div>
        )}

        {tab === 'promote' && (
          <TicketCard thick className="p-gutter-md flex flex-col gap-2">
            <h2 className="font-headline text-headline-sm uppercase">PROMOTE AN UPCOMING MOVIE</h2>
            {!isSaved ? (
              <div className="flex flex-col gap-2">
                <p className="font-body text-[12px] text-muted-ink">
                  Submitting a movie requires a Google-saved account to prevent spam and duplicates.
                </p>
                <Link
                  to="/profile"
                  className="min-h-[44px] w-full bg-mustard text-on-mustard border-2 border-ink-brown ink-shadow-sm font-headline text-label-lg uppercase inline-flex items-center justify-center"
                >
                  {user ? 'LINK GOOGLE IN PROFILE' : 'SIGN IN / CREATE ACCOUNT'}
                </Link>
              </div>
            ) : (
              <>
                <p className="font-body text-[11px] text-muted-ink">
                  No links or posters needed. Submissions appear after admin approval. Zero Fanbase War points.
                </p>
                <label className="flex flex-col gap-1">
                  <span className="font-label text-[10px] font-bold uppercase">MOVIE TITLE *</span>
                  <input type="text" maxLength={60} value={title} onChange={(e) => setTitle(e.target.value)} placeholder="e.g. Upcoming Mass Title" className="min-h-[42px] bg-cream border-2 border-ink-brown px-2 font-body text-body-md" />
                </label>
                <label className="flex flex-col gap-1">
                  <span className="font-label text-[10px] font-bold uppercase">RELEASE WINDOW *</span>
                  <input type="text" maxLength={30} value={releaseLabel} onChange={(e) => setReleaseLabel(e.target.value)} placeholder="e.g. Sankranthi 2027 or TBA" className="min-h-[42px] bg-cream border-2 border-ink-brown px-2 font-body text-body-md" />
                </label>
                <label className="flex flex-col gap-1">
                  <span className="font-label text-[10px] font-bold uppercase">HERO / DIRECTOR (OPTIONAL)</span>
                  <input type="text" maxLength={50} value={leadTag} onChange={(e) => setLeadTag(e.target.value)} placeholder="e.g. Lead Actor · Director" className="min-h-[40px] bg-cream border-2 border-ink-brown px-2 font-body text-[13px]" />
                </label>
                <label className="flex flex-col gap-1">
                  <span className="font-label text-[10px] font-bold uppercase">SHORT PITCH ({pitch.length}/140)</span>
                  <textarea rows={3} maxLength={140} value={pitch} onChange={(e) => setPitch(e.target.value)} placeholder="One line on why fans should watch it..." className="bg-cream border-2 border-ink-brown p-2 font-body text-[13px] resize-none" />
                </label>
                <button
                  type="button"
                  disabled={title.trim().length < 2 || releaseLabel.trim().length < 1 || submitMut.isPending}
                  onClick={() => {
                    setNotice(null);
                    submitMut.mutate();
                  }}
                  className="min-h-[46px] w-full bg-poster-red text-on-poster-red border-2 border-ink-brown ink-shadow-sm font-headline text-label-lg uppercase disabled:opacity-45"
                >
                  {submitMut.isPending ? 'SUBMITTING...' : user.role === 'admin' ? 'PUBLISH LIVE' : 'SUBMIT FOR REVIEW'}
                </button>
                {notice && (
                  <div
                    role={notice.kind === 'err' ? 'alert' : 'status'}
                    className={`border-2 border-ink-brown p-2 flex flex-col gap-2 ${notice.kind === 'err' ? 'bg-poster-red text-on-poster-red' : 'bg-deep-teal text-on-deep-teal'}`}
                  >
                    <p className="font-label text-[11px] font-bold uppercase">{notice.msg}</p>
                    {notice.movie && (
                      <div className="grid grid-cols-2 gap-1.5">
                        <Link
                          to={`/studio/buzz/${notice.movie.id}`}
                          className="min-h-[36px] bg-light-card text-ink-brown border-2 border-ink-brown font-label text-[10px] font-bold uppercase inline-flex items-center justify-center"
                        >
                          VIEW LIVE
                        </Link>
                        <button
                          type="button"
                          onClick={() => handleShare(notice.movie!)}
                          className="min-h-[36px] bg-mustard text-on-mustard border-2 border-ink-brown font-label text-[10px] font-bold uppercase"
                        >
                          {copiedId === notice.movie.id ? 'COPIED!' : 'SHARE LINK'}
                        </button>
                      </div>
                    )}
                  </div>
                )}
              </>
            )}
          </TicketCard>
        )}
      </main>
    </PosterScreen>
  );
}
