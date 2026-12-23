import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';
import { Link, useNavigate, useParams } from 'react-router-dom';
import { PosterScreen } from '../../components/PosterScreen';
import { TicketCard } from '../../components/TicketCard';
import { StudioHeader } from '../../components/studio/StudioParts';
import { api, ApiError } from '../../lib/api';
import { studioApi } from '../../lib/studioApi';

export function FriendsPage() {
  const qc = useQueryClient();
  const [handle, setHandle] = useState('');
  const [inviteUrl, setInviteUrl] = useState('');
  const [msg, setMsg] = useState('');

  const meQ = useQuery({
    queryKey: ['me'],
    queryFn: api.getMe,
    retry: (c, e) => !(e instanceof ApiError && e.status === 401) && c < 1,
  });

  const listQ = useQuery({
    queryKey: ['friends'],
    queryFn: studioApi.listFriends,
    enabled: Boolean(meQ.data),
  });

  const reqMut = useMutation({
    mutationFn: () => studioApi.sendFriendRequest(handle),
    onSuccess: async () => {
      setHandle('');
      setMsg('Friend request sent.');
      await qc.invalidateQueries({ queryKey: ['friends'] });
    },
    onError: (e) => setMsg(e instanceof ApiError ? e.message : 'Request failed.'),
  });

  const respMut = useMutation({
    mutationFn: ({ userId, action }: { userId: string; action: 'accept' | 'decline' }) =>
      studioApi.respondFriendRequest(userId, action),
    onSuccess: async () => {
      await qc.invalidateQueries({ queryKey: ['friends'] });
      await qc.invalidateQueries({ queryKey: ['studioHome'] });
    },
  });

  const invMut = useMutation({
    mutationFn: studioApi.createFriendInvite,
    onSuccess: (inv) => {
      const full = `${window.location.origin}${inv.path}`;
      setInviteUrl(full);
      navigator.clipboard?.writeText(full).then(() => setMsg('Friend invite link copied!')).catch(() => setMsg(full));
    },
    onError: (e) => setMsg(e instanceof ApiError ? e.message : 'Could not create invite.'),
  });

  const friends = listQ.data?.friends ?? [];
  const unauth = meQ.error instanceof ApiError && meQ.error.status === 401;

  return (
    <PosterScreen variant="cream" showNav>
      <StudioHeader title="FRIENDS" badge="CREW" backTo="/studio" backLabel="STUDIO" variant="teal" />

      <main className="flex-1 px-gutter-md py-gutter-md flex flex-col gap-gutter-md">
        {unauth ? (
          <TicketCard thick className="p-gutter-lg text-center flex flex-col gap-gutter-sm">
            <h1 className="font-headline text-headline-md uppercase">PICK A HERO FIRST</h1>
            <Link
              to="/heroes"
              className="min-h-[46px] bg-mustard text-on-mustard border-2 border-ink-brown font-headline text-headline-sm uppercase inline-flex items-center justify-center"
            >
              CREATE FAN PASS
            </Link>
          </TicketCard>
        ) : (
          <>
            <TicketCard thick className="p-gutter-md flex flex-col gap-gutter-xs">
              <h1 className="font-headline text-headline-sm uppercase">FRIEND INVITE LINK</h1>
              <p className="font-body text-[12px] text-muted-ink">
                Share a single-use 24h link so Friends-only Studio items open for your crew.
              </p>
              <button
                type="button"
                disabled={invMut.isPending}
                onClick={() => invMut.mutate()}
                className="min-h-[44px] bg-mustard text-on-mustard border-2 border-ink-brown font-label text-[11px] font-bold uppercase"
              >
                {invMut.isPending ? 'CREATING...' : 'CREATE & COPY INVITE LINK'}
              </button>
              {inviteUrl && (
                <p className="bg-cream border-2 border-dashed border-ink-brown p-2 font-label text-[10px] break-all">
                  {inviteUrl}
                </p>
              )}
            </TicketCard>

            <TicketCard className="p-gutter-md flex flex-col gap-gutter-xs">
              <h2 className="font-headline text-headline-sm uppercase">ADD BY NICKNAME</h2>
              <div className="flex gap-gutter-xs">
                <input
                  value={handle}
                  onChange={(e) => setHandle(e.target.value)}
                  placeholder="Friend handle"
                  className="flex-1 min-w-0 min-h-[42px] bg-cream border-2 border-ink-brown px-2 font-body text-body-md"
                />
                <button
                  type="button"
                  disabled={reqMut.isPending || !handle.trim()}
                  onClick={() => reqMut.mutate()}
                  className="min-h-[42px] px-3 bg-deep-teal text-on-deep-teal border-2 border-ink-brown font-label text-[11px] font-bold uppercase shrink-0"
                >
                  ADD
                </button>
              </div>
              {msg && <p className="font-label text-[10px] font-bold uppercase text-poster-red break-all">{msg}</p>}
            </TicketCard>

            <section className="flex flex-col gap-gutter-xs">
              <h2 className="font-headline text-headline-sm uppercase">MY CREW ({friends.filter((f) => f.status === 'accepted').length})</h2>
              {friends.length === 0 ? (
                <TicketCard className="p-gutter-md text-center font-body text-[12px] text-muted-ink">
                  No friends linked yet. Share your invite link above.
                </TicketCard>
              ) : (
                friends.map((f) => (
                  <TicketCard key={f.userId} className="p-gutter-sm flex items-center justify-between gap-2">
                    <div className="min-w-0">
                      <p className="font-headline text-label-lg uppercase truncate">{f.handle}</p>
                      <p className="font-label text-[10px] font-bold uppercase text-muted-ink">
                        {f.heroMonogram} • {f.status === 'accepted' ? 'FRIEND' : f.direction}
                      </p>
                    </div>
                    {f.direction === 'incoming' ? (
                      <div className="flex gap-1 shrink-0">
                        <button
                          type="button"
                          onClick={() => respMut.mutate({ userId: f.userId, action: 'accept' })}
                          className="min-h-[34px] px-2 bg-deep-teal text-on-deep-teal border border-ink-brown font-label text-[10px] font-bold uppercase"
                        >
                          ACCEPT
                        </button>
                        <button
                          type="button"
                          onClick={() => respMut.mutate({ userId: f.userId, action: 'decline' })}
                          className="min-h-[34px] px-2 bg-cream border border-ink-brown font-label text-[10px] font-bold uppercase"
                        >
                          NO
                        </button>
                      </div>
                    ) : null}
                  </TicketCard>
                ))
              )}
            </section>
          </>
        )}
      </main>
    </PosterScreen>
  );
}

export function FriendJoinPage() {
  const { code = '' } = useParams();
  const navigate = useNavigate();
  const qc = useQueryClient();
  const [msg, setMsg] = useState('');

  const invQ = useQuery({
    queryKey: ['friendInvite', code],
    queryFn: () => studioApi.getFriendInvite(code),
    retry: false,
  });

  const acceptMut = useMutation({
    mutationFn: () => studioApi.acceptFriendInvite(code),
    onSuccess: async () => {
      await qc.invalidateQueries({ queryKey: ['friends'] });
      await qc.invalidateQueries({ queryKey: ['studioHome'] });
      navigate('/friends');
    },
    onError: (e) => setMsg(e instanceof ApiError ? e.message : 'Sign in first to accept invite.'),
  });

  return (
    <PosterScreen variant="cream" showNav>
      <StudioHeader title="FRIEND INVITE" badge={code.toUpperCase()} backTo="/friends" backLabel="BACK" variant="teal" />
      <main className="flex-1 px-gutter-md py-gutter-lg">
        {invQ.isLoading && <TicketCard className="p-gutter-lg text-center font-label text-label-sm uppercase">LOADING...</TicketCard>}
        {invQ.isError && (
          <TicketCard thick className="p-gutter-lg text-center">
            <p className="font-headline text-headline-sm uppercase text-poster-red">INVALID INVITE</p>
          </TicketCard>
        )}
        {invQ.data && (
          <TicketCard thick className="p-gutter-lg text-center flex flex-col gap-gutter-sm">
            <p className="font-label text-[10px] font-bold uppercase text-deep-teal">FRIEND REQUEST FROM</p>
            <h1 className="font-headline text-display-lg uppercase">{invQ.data.hostHandle}</h1>
            <p className="font-label text-label-sm uppercase text-muted-ink">{invQ.data.hostHero}</p>
            {invQ.data.status !== 'pending' ? (
              <p className="font-label text-label-sm uppercase text-poster-red">{invQ.data.status}</p>
            ) : (
              <button
                type="button"
                disabled={acceptMut.isPending}
                onClick={() => acceptMut.mutate()}
                className="min-h-[48px] bg-mustard text-on-mustard border-2 border-ink-brown font-headline text-headline-sm uppercase"
              >
                {acceptMut.isPending ? 'ACCEPTING...' : 'ACCEPT FRIEND INVITE'}
              </button>
            )}
            {msg && <p className="font-label text-[10px] font-bold uppercase text-poster-red">{msg}</p>}
          </TicketCard>
        )}
      </main>
    </PosterScreen>
  );
}