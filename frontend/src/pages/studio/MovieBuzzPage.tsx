import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';
import { Link } from 'react-router-dom';
import { PosterScreen } from '../../components/PosterScreen';
import { TicketCard } from '../../components/TicketCard';
import { StudioHeader } from '../../components/studio/StudioParts';
import { adminApi, type MovieBuzzItem, type MovieBuzzVote } from '../../lib/adminApi';
import { ApiError, api } from '../../lib/api';

export function MovieBuzzPage() {
  const qc = useQueryClient();
  const [tab, setTab] = useState<'ranked' | 'newest' | 'promote'>('ranked');
  const [title, setTitle] = useState('');
  const [releaseLabel, setReleaseLabel] = useState('');
  const [leadTag, setLeadTag] = useState('');
  const [pitch, setPitch] = useState('');
  const [notice, setNotice] = useState<{ kind: 'ok' | 'err'; msg: string } | null>(null);
  const [voteErr, setVoteErr] = useState('');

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

  const voteMut = useMutation({
    mutationFn: ({ id, vote }: { id: string; vote: MovieBuzzVote }) => adminApi.voteMovieBuzz(id, vote),
    onSuccess: (updated) => {
      setVoteErr('');
      qc.setQueryData<{ items: MovieBuzzItem[] }>(['movieBuzz', sortMode], (cur) => {
        if (!cur) return cur;
        const next = cur.items.map((it) => (it.id === updated.id ? { ...it, ...updated, submittedBy: it.submittedBy } : it));
        if (sortMode === 'ranked') {
          next.sort((a, b) => b.netScore - a.netScore || b.interestedCount - a.interestedCount);
        }
        return { items: next };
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
      });
      qc.invalidateQueries({ queryKey: ['movieBuzz'] });
    },
    onError: (e) => {
      setNotice({ kind: 'err', msg: e instanceof ApiError ? e.message : 'Could not submit movie.' });
    },
  });

  const items = buzzQ.data?.items ?? [];

  const handleVote = (item: MovieBuzzItem, choice: 'interested' | 'not_interested') => {
    if (!user) {
      setVoteErr('Pick a hero or sign in first to vote.');
      return;
    }
    const nextVote: MovieBuzzVote = item.myVote === choice ? 'none' : choice;
    voteMut.mutate({ id: item.id, vote: nextVote });
  };

  return (
    <PosterScreen variant="cream" showNav>
      <StudioHeader title="MOVIE BUZZ" badge="HYPE" backTo="/studio" backLabel="STUDIO" variant="red" />

      <main className="flex-1 px-gutter-md py-gutter-sm flex flex-col gap-gutter-sm pb-gutter-lg">
        <div className="bg-mustard text-on-mustard border-2 border-ink-brown p-2 font-body text-[12px] font-bold">
          Vote Interested or Not Interested on upcoming movies. Top hype ranks #01. Zero comments, pure buzz.
        </div>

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

            {items.map((it, idx) => {
              const total = it.interestedCount + it.notInterestedCount;
              const pct = total > 0 ? Math.round((it.interestedCount / total) * 100) : 0;
              return (
                <TicketCard key={it.id} thick={idx === 0 && tab === 'ranked'} className="p-gutter-sm flex flex-col gap-2">
                  <div className="flex items-start justify-between gap-2">
                    <div className="flex items-start gap-2 min-w-0">
                      <span
                        className={`px-2 py-1 border-2 border-ink-brown font-headline text-headline-sm leading-none tabular-nums shrink-0 ${
                          idx === 0 && tab === 'ranked' ? 'bg-mustard text-on-mustard' : 'bg-cream text-ink-brown'
                        }`}
                      >
                        #{String(idx + 1).padStart(2, '0')}
                      </span>
                      <div className="min-w-0">
                        <h2 className="font-headline text-[20px] uppercase leading-tight break-words">{it.title}</h2>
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
                  <p className="font-label text-[9px] uppercase text-muted-ink">PROMOTED BY {it.submittedBy}</p>
                </TicketCard>
              );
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
                  <p role={notice.kind === 'err' ? 'alert' : 'status'} className={`border-2 border-ink-brown p-2 font-label text-[11px] font-bold uppercase ${notice.kind === 'err' ? 'bg-poster-red text-on-poster-red' : 'bg-deep-teal text-on-deep-teal'}`}>
                    {notice.msg}
                  </p>
                )}
              </>
            )}
          </TicketCard>
        )}
      </main>
    </PosterScreen>
  );
}
