import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useCallback, useEffect, useState } from 'react';
import { Link, useNavigate, useParams } from 'react-router-dom';
import shockedUncle from '../assets/shocked_uncle.jpg';
import { BackIcon } from '../components/Icons';
import { MobileShell } from '../components/MobileShell';
import { api, ApiError } from '../lib/api';
import { getAvatarSrc } from '../lib/avatars';
import { useRealtime, type WsEnvelope } from '../lib/ws';

export function InviteJoinPage() {
  const { code = '' } = useParams();
  const navigate = useNavigate();
  const qc = useQueryClient();

  const [nickname, setNickname] = useState('');
  const [heroId, setHeroId] = useState('');
  const [formError, setFormError] = useState('');
  const [copied, setCopied] = useState(false);

  const inviteQuery = useQuery({
    queryKey: ['invite', code],
    queryFn: () => api.getInvite(code),
    retry: false,
  });

  const meQuery = useQuery({
    queryKey: ['me'],
    queryFn: api.getMe,
    retry: (count, err) => !(err instanceof ApiError && err.status === 401) && count < 1,
  });

  const heroesQuery = useQuery({
    queryKey: ['heroes'],
    queryFn: api.listHeroes,
  });

  const heroes = heroesQuery.data?.heroes ?? [];
  useEffect(() => {
    if (!heroId && heroes.length > 0) {
      setHeroId(heroes[0].id);
    }
  }, [heroId, heroes]);

  const user = meQuery.data ?? null;
  const invite = inviteQuery.data ?? null;
  const isHost = Boolean(user && invite && user.handle === invite.host.handle);

  const onHostFrame = useCallback(
    (env: WsEnvelope) => {
      if (env.type === 'match.found' && env.roomId) {
        navigate(`/battle/${env.roomId}`);
      }
    },
    [navigate],
  );
  useRealtime(onHostFrame);

  const joinMut = useMutation({
    mutationFn: async () => {
      if (!user) {
        const trimmed = nickname.trim();
        if (trimmed.length < 3 || trimmed.length > 20) {
          throw new Error('Nickname must be 3-20 characters (letters, numbers, underscore).');
        }
        if (!heroId) {
          throw new Error('Pick a hero cut-out first.');
        }
        await api.createGuest(trimmed, heroId);
        await qc.invalidateQueries({ queryKey: ['me'] });
      }
      return api.acceptInvite(code);
    },
    onSuccess: (data) => {
      setFormError('');
      navigate(`/battle/${data.battleId}`);
    },
    onError: (err) => {
      setFormError(err instanceof Error ? err.message : 'Could not join this match.');
      void inviteQuery.refetch();
    },
  });

  const handleCopy = async () => {
    try {
      await navigator.clipboard.writeText(window.location.href);
      setCopied(true);
      window.setTimeout(() => setCopied(false), 2000);
    } catch {
      setFormError(`Copy link: ${window.location.href}`);
    }
  };

  return (
    <MobileShell>
      <header className="bg-poster-red text-on-poster-red border-b-2 border-ink-brown px-gutter-md py-gutter-sm flex items-center justify-between gap-gutter-sm">
        <Link
          to="/"
          className="min-h-[48px] min-w-[48px] bg-light-card text-ink-brown border-2 border-ink-brown inline-flex items-center justify-center shrink-0"
          aria-label="Back to Home"
        >
          <BackIcon className="w-5 h-5" />
        </Link>
        <span className="font-label text-label-sm uppercase">PRIVATE SHOW • {code.toUpperCase()}</span>
      </header>

      <main className="flex-1 px-gutter-md py-gutter-lg flex flex-col gap-gutter-md">
        {inviteQuery.isLoading && (
          <div className="bg-light-card border-2 border-ink-brown p-gutter-lg text-center font-label text-label-sm uppercase">
            LOADING TICKET...
          </div>
        )}

        {inviteQuery.isError && (
          <section className="bg-light-card border-2 border-ink-brown ink-shadow p-gutter-lg text-center flex flex-col gap-gutter-md">
            <img src={shockedUncle} alt="Shocked fan" className="w-16 h-16 mx-auto border-2 border-ink-brown object-cover" />
            <h1 className="font-headline text-headline-md uppercase text-poster-red">INVALID INVITE</h1>
            <p className="font-body text-body-md text-muted-ink">
              {inviteQuery.error instanceof ApiError ? inviteQuery.error.message : 'This invite link was not found.'}
            </p>
            <Link
              to="/"
              className="min-h-[48px] bg-mustard text-on-mustard border-2 border-ink-brown font-headline text-headline-sm uppercase inline-flex items-center justify-center"
            >
              GO HOME
            </Link>
          </section>
        )}

        {invite && (
          <>
            <section className="bg-light-card border-[3px] border-ink-brown ink-shadow p-gutter-md flex items-center gap-gutter-md">
              <img
                src={getAvatarSrc(invite.host.avatarKey)}
                alt={invite.host.handle}
                className="w-16 h-16 object-cover border-2 border-ink-brown shrink-0"
              />
              <div className="min-w-0">
                <p className="font-label text-label-sm uppercase text-poster-red">CHALLENGED BY</p>
                <h1 className="font-headline text-headline-sm uppercase truncate">{invite.host.handle}</h1>
                <p className="font-body text-body-md text-deep-teal truncate">
                  {invite.host.heroName} ({invite.host.monogram})
                </p>
              </div>
            </section>

            {invite.status !== 'pending' && (
              <section className="bg-mustard text-on-mustard border-2 border-ink-brown ink-shadow p-gutter-lg text-center flex flex-col gap-gutter-sm">
                <h2 className="font-headline text-headline-md uppercase">
                  {invite.status === 'expired'
                    ? 'INVITE EXPIRED'
                    : invite.status === 'accepted'
                      ? 'INVITE ALREADY USED'
                      : 'INVITE CANCELLED'}
                </h2>
                <Link
                  to="/matchmaking"
                  className="min-h-[48px] bg-light-card text-ink-brown border-2 border-ink-brown font-label text-label-sm uppercase inline-flex items-center justify-center"
                >
                  FIND A MATCH
                </Link>
              </section>
            )}

            {invite.status === 'pending' && isHost && (
              <section className="bg-light-card border-2 border-ink-brown p-gutter-md text-center flex flex-col gap-gutter-sm">
                <p className="font-label text-label-sm uppercase text-deep-teal">YOUR PRIVATE INVITE</p>
                <p className="font-body text-body-md text-muted-ink">
                  Share this link with a friend. Battle starts automatically once they join.
                </p>
                <button
                  type="button"
                  onClick={handleCopy}
                  className="min-h-[48px] bg-mustard text-on-mustard border-2 border-ink-brown ink-shadow-sm font-label text-label-sm uppercase"
                >
                  {copied ? 'LINK COPIED' : 'COPY LINK'}
                </button>
              </section>
            )}

            {invite.status === 'pending' && !isHost && (
              <section className="bg-light-card border-2 border-ink-brown ink-shadow p-gutter-md flex flex-col gap-gutter-md">
                {!user && (
                  <>
                    <div className="flex flex-col gap-gutter-xs">
                      <label htmlFor="inviteNick" className="font-label text-label-sm uppercase">
                        YOUR NICKNAME (GUEST PASS)
                      </label>
                      <input
                        id="inviteNick"
                        type="text"
                        maxLength={20}
                        value={nickname}
                        onChange={(e) => setNickname(e.target.value)}
                        placeholder="e.g. FrontBenchFan"
                        className="w-full min-h-[48px] bg-cream text-ink-brown border-2 border-ink-brown px-gutter-md font-body text-body-lg"
                      />
                    </div>

                    <div className="flex flex-col gap-gutter-xs">
                      <span className="font-label text-label-sm uppercase">PICK YOUR HERO</span>
                      <div className="grid grid-cols-2 gap-gutter-xs max-h-[240px] overflow-y-auto pr-1">
                        {heroes.map((h) => {
                          const active = h.id === heroId;
                          return (
                            <button
                              key={h.id}
                              type="button"
                              onClick={() => setHeroId(h.id)}
                              className={`min-h-[48px] px-gutter-sm py-gutter-xs border-2 border-ink-brown text-left ${
                                active ? 'bg-mustard text-on-mustard font-bold' : 'bg-cream text-ink-brown'
                              }`}
                            >
                              <p className="font-headline text-[15px] leading-none uppercase">{h.monogram}</p>
                              <p className="font-body text-[12px] truncate">{h.name}</p>
                            </button>
                          );
                        })}
                      </div>
                    </div>
                  </>
                )}

                {user && (
                  <p className="font-body text-body-md text-muted-ink text-center">
                    Joining as <strong className="text-ink-brown">{user.handle}</strong> ({user.selectedHero?.monogram ?? '-'})
                  </p>
                )}

                {formError && (
                  <p role="alert" className="bg-poster-red text-on-poster-red border-2 border-ink-brown p-gutter-sm font-label text-label-sm uppercase">
                    {formError}
                  </p>
                )}

                <button
                  type="button"
                  disabled={joinMut.isPending}
                  onClick={() => joinMut.mutate()}
                  className="min-h-[52px] w-full bg-mustard text-on-mustard border-2 border-ink-brown ink-shadow font-headline text-headline-sm uppercase disabled:opacity-50"
                >
                  {joinMut.isPending ? 'JOINING...' : 'JOIN SHOW'}
                </button>
              </section>
            )}
          </>
        )}
      </main>
    </MobileShell>
  );
}