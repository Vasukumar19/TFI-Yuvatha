import { useMutation, useQuery } from '@tanstack/react-query';
import { useState } from 'react';
import { Link } from 'react-router-dom';
import whistlingFan from '../assets/whistling_fan.jpg';
import { ArchSlot } from '../components/ArchPodium';
import { LegalFooterLinks } from '../components/AppGuards';
import { PosterScreen } from '../components/PosterScreen';
import { SupportTicket } from '../components/SupportTicket';
import { TicketCard, TicketDivider } from '../components/TicketCard';
import { DIALOGUES } from '../data/dialogues';
import { useLiveDialogues } from '../lib/liveDialogues';
import { api, ApiError, type InviteCreated } from '../lib/api';

export function HomePage() {
  const [invite, setInvite] = useState<InviteCreated | null>(null);
  const [copied, setCopied] = useState(false);
  const [inviteErr, setInviteErr] = useState('');
  const liveD = useLiveDialogues();

  const meQuery = useQuery({
    queryKey: ['me'],
    queryFn: api.getMe,
    retry: (count, err) => !(err instanceof ApiError && err.status === 401) && count < 1,
  });

  const homeQuery = useQuery({
    queryKey: ['home', meQuery.data?.id ?? 'anon', meQuery.data?.selectedHero?.id ?? 'none'],
    queryFn: api.getHome,
    refetchInterval: 60_000,
    refetchIntervalInBackground: false,
  });

  const inviteMut = useMutation({
    mutationFn: () => api.createInvite('quiz_1v1'),
    onSuccess: (data) => {
      setInvite(data);
      setInviteErr('');
      const url = `${window.location.origin}${data.path}`;
      navigator.clipboard?.writeText(url).then(() => {
        setCopied(true);
        window.setTimeout(() => setCopied(false), 2000);
      }).catch(() => undefined);
    },
    onError: (err) => setInviteErr(err instanceof ApiError ? err.message : 'Sign in first to create an invite.'),
  });

  const onlineQ = useQuery<number>({
    queryKey: ['onlineCount'],
    queryFn: async () => (await api.pingPresence()).onlineCount,
    enabled: false,
  });
  const home = homeQuery.data;
  const onlineCount = onlineQ.data ?? home?.onlineCount ?? 0;
  const user = meQuery.data ?? null;
  const war = home?.fanbaseWar;
  const sideA = war?.heroA ?? null;
  const sideB = war?.heroB ?? null;
  const aPts = war?.heroA?.points ?? 0;
  const bPts = war?.heroB?.points ?? 0;
  const pairTotal = aPts + bPts;
  const aPct = pairTotal > 0 ? Math.round((aPts / pairTotal) * 100) : 50;
  const bPct = 100 - aPct;

  const handleCopyInvite = async () => {
    if (!invite) {
      inviteMut.mutate();
      return;
    }
    const url = `${window.location.origin}${invite.path}`;
    try {
      await navigator.clipboard.writeText(url);
      setCopied(true);
      window.setTimeout(() => setCopied(false), 2000);
    } catch {
      setInviteErr(`Copy: ${url}`);
    }
  };

  return (
    <PosterScreen variant="cream" showNav>
      <header className="bg-poster-red text-on-poster-red border-b-2 border-ink-brown px-gutter-md py-gutter-xs flex items-center justify-between gap-gutter-sm">
        <div className="flex items-center gap-gutter-xs">
          <span className="inline-block w-2.5 h-2.5 bg-mustard border border-ink-brown rounded-full shrink-0" />
          <span className="font-label text-[11px] font-bold uppercase tracking-wider">NOW SHOWING</span>
        </div>
        <span className="font-label text-[11px] font-bold uppercase tabular-nums">
          {onlineCount} FANS ONLINE
        </span>
      </header>

      <main className="flex-1 px-gutter-md pt-gutter-md pb-gutter-lg flex flex-col gap-gutter-md">
        <section className="flex flex-col gap-gutter-xs">
          <div className="inline-flex self-start bg-mustard text-on-mustard border-2 border-ink-brown px-gutter-sm py-[2px] ink-shadow-sm">
            <span className="font-headline text-label-lg uppercase tracking-wide">TFI YUVATHA</span>
          </div>
          <h1 className="font-headline text-display-lg uppercase text-ink-brown leading-[1.02]">
            TELUGU CINEMA. NO NEUTRAL FANS.
          </h1>
          <p className="font-body text-body-md text-muted-ink border-l-4 border-poster-red pl-gutter-sm">
            {liveD.getText('homeTagline', DIALOGUES.homeTagline)}
          </p>
        </section>

        {/* Side A vs Side B Split Cut-Out Banner (logged-in user's hero & rival; empty prompt otherwise) */}
        <section aria-label="Featured rivalry" className="flex flex-col gap-gutter-xs">
          <div className="relative grid grid-cols-2 gap-gutter-xs">
            {sideA ? (
              <article className="bg-poster-red text-on-poster-red border-2 border-ink-brown ink-shadow p-gutter-sm flex flex-col gap-gutter-xs min-w-0">
                <div className="flex items-center justify-between gap-1 font-label text-[10px] font-bold uppercase">
                  <span className="truncate">YOU</span>
                  <span className="tabular-nums shrink-0">#{String(sideA.displayOrder).padStart(2, '0')}</span>
                </div>
                <ArchSlot monogram={sideA.monogram} size="sm" bgClass="bg-light-card" />
                <div className="border-t-2 border-dashed border-on-poster-red/70 pt-1 min-w-0">
                  <p className="font-headline text-headline-sm uppercase leading-none truncate">
                    {sideA.name}
                  </p>
                  <p className="font-label text-[10px] font-bold uppercase opacity-90 truncate min-h-[14px]">
                    {sideA.epithet}
                  </p>
                </div>
              </article>
            ) : (
              <Link
                to="/heroes"
                className="bg-poster-red text-on-poster-red border-2 border-ink-brown ink-shadow p-gutter-sm flex flex-col gap-gutter-xs min-w-0"
              >
                <div className="flex items-center justify-between gap-1 font-label text-[10px] font-bold uppercase">
                  <span className="truncate">SIDE A</span>
                  <span className="shrink-0">--</span>
                </div>
                <ArchSlot monogram="?" size="sm" bgClass="bg-light-card" />
                <div className="border-t-2 border-dashed border-on-poster-red/70 pt-1 min-w-0">
                  <p className="font-headline text-headline-sm uppercase leading-none truncate">
                    YOUR HERO
                  </p>
                  <p className="font-label text-[10px] font-bold uppercase opacity-90 truncate">
                    PICK NOW
                  </p>
                </div>
              </Link>
            )}

            {sideB ? (
              <article className="bg-deep-teal text-on-deep-teal border-2 border-ink-brown ink-shadow p-gutter-sm flex flex-col gap-gutter-xs min-w-0">
                <div className="flex items-center justify-between gap-1 font-label text-[10px] font-bold uppercase">
                  <span className="tabular-nums shrink-0">#{String(sideB.displayOrder).padStart(2, '0')}</span>
                  <span className="truncate">
                    {war?.rivalSource === 'match_history' ? 'TOP RIVAL' : 'WEEKLY RIVAL'}
                  </span>
                </div>
                <ArchSlot monogram={sideB.monogram} size="sm" bgClass="bg-light-card" />
                <div className="border-t-2 border-dashed border-on-deep-teal/70 pt-1 min-w-0 text-right">
                  <p className="font-headline text-headline-sm uppercase leading-none truncate">
                    {sideB.name}
                  </p>
                  <p className="font-label text-[10px] font-bold uppercase opacity-90 truncate min-h-[14px]">
                    {sideB.epithet}
                  </p>
                </div>
              </article>
            ) : (
              <Link
                to={user ? '/matchmaking' : '/heroes'}
                className="bg-deep-teal text-on-deep-teal border-2 border-ink-brown ink-shadow p-gutter-sm flex flex-col gap-gutter-xs min-w-0"
              >
                <div className="flex items-center justify-between gap-1 font-label text-[10px] font-bold uppercase">
                  <span className="shrink-0">--</span>
                  <span className="truncate">{sideA ? 'RIVAL' : 'SIDE B'}</span>
                </div>
                <ArchSlot monogram="?" size="sm" bgClass="bg-light-card" />
                <div className="border-t-2 border-dashed border-on-deep-teal/70 pt-1 min-w-0 text-right">
                  <p className="font-headline text-headline-sm uppercase leading-none truncate">
                    {sideA ? 'SET RIVAL' : 'YOUR RIVAL'}
                  </p>
                  <p className="font-label text-[10px] font-bold uppercase opacity-90 truncate">
                    {sideA ? 'PLAY 1V1' : 'CHOOSE RIVALRY'}
                  </p>
                </div>
              </Link>
            )}

            <div className="pointer-events-none absolute left-1/2 top-1/2 -translate-x-1/2 -translate-y-1/2 w-10 h-10 rounded-full bg-mustard text-on-mustard border-[3px] border-ink-brown ink-shadow-sm flex items-center justify-center">
              <span className="font-headline text-label-lg uppercase">VS</span>
            </div>
          </div>

          {!homeQuery.isLoading && (!sideA || !sideB) && (
            <p className="font-label text-[10px] font-bold uppercase text-center text-muted-ink">
              {!sideA ? (
                <>
                  No rivalry set yet —{' '}
                  <Link to="/heroes" className="text-poster-red underline">
                    choose your hero &amp; rivalry
                  </Link>
                </>
              ) : (
                <>
                  No rival faced yet —{' '}
                  <Link to="/matchmaking" className="text-deep-teal underline">
                    play a 1v1 battle to lock your rival
                  </Link>
                </>
              )}
            </p>
          )}
        </section>

        <section className="flex flex-col gap-gutter-xs">
          <Link
            to={user ? '/matchmaking' : '/heroes'}
            className="min-h-[48px] w-full px-gutter-md bg-mustard text-on-mustard border-2 border-ink-brown ink-shadow font-label text-label-lg uppercase inline-flex items-center justify-between"
          >
            <span>ENTER THE ARENA</span>
            <span className="font-headline text-title-lg" aria-hidden="true">▸</span>
          </Link>
          <Link
            to="/rankings"
            className="min-h-[44px] w-full px-gutter-md bg-light-card text-ink-brown border-2 border-ink-brown ink-shadow-sm font-label text-label-sm uppercase inline-flex items-center justify-between"
          >
            <span>VIEW LEADERBOARD</span>
            <span className="font-headline text-label-lg" aria-hidden="true">≡</span>
          </Link>
        </section>

        <SupportTicket />

        {/* Weekly Fanbase War */}
        <TicketCard className="p-gutter-md flex flex-col gap-gutter-xs">
          <div className="flex items-start justify-between gap-gutter-xs">
            <div>
              <p className="font-label text-[10px] font-bold uppercase text-muted-ink">WEEKLY RIVALRY</p>
              <h2 className="font-headline text-headline-md uppercase leading-none">FANBASE WAR</h2>
            </div>
            <div className="text-right">
              <p className="font-label text-[10px] font-bold uppercase text-muted-ink">WEEK START</p>
              <p className="font-headline text-label-lg text-poster-red tabular-nums leading-tight">
                {war?.weekStart ?? '-'}
              </p>
            </div>
          </div>
          {war && !war.isEmpty && war.heroA && war.heroB && pairTotal > 0 ? (
            <>
              <div className="flex items-center justify-between font-label text-label-sm uppercase tabular-nums mt-1">
                <span className="text-poster-red">{war.heroA.monogram}: {aPts}</span>
                <span className="text-deep-teal">{war.heroB.monogram}: {bPts}</span>
              </div>
              <div className="h-4 border-2 border-ink-brown bg-deep-teal overflow-hidden">
                <div className="h-full bg-poster-red" style={{ width: `${aPct}%` }} />
              </div>
              <div className="flex items-center justify-between gap-gutter-sm pt-1">
                <div className="flex items-center gap-gutter-xs min-w-0">
                  <img src={whistlingFan} alt="" className="w-8 h-8 object-cover border border-ink-brown shrink-0" />
                  <p className="font-label text-[11px] font-bold uppercase text-muted-ink tabular-nums">
                    {aPct}% VS {bPct}%
                  </p>
                </div>
                <Link
                  to={user ? '/matchmaking' : '/heroes'}
                  className="min-h-[38px] px-gutter-sm bg-mustard text-on-mustard border-2 border-ink-brown font-label text-[11px] font-bold uppercase inline-flex items-center shrink-0"
                >
                  BACK YOUR HERO
                </Link>
              </div>
            </>
          ) : (
            <div className="flex items-center justify-between gap-gutter-sm pt-2 border-t-2 border-dashed border-ink-brown">
              <div className="flex items-center gap-gutter-xs min-w-0">
                <img src={whistlingFan} alt="" className="w-9 h-9 object-cover border border-ink-brown shrink-0" />
                <p className="font-body text-[12px] leading-tight text-muted-ink">
                  {war && !war.isEmpty
                    ? '0 ranked pts for this matchup this week. Saved fans move this bar.'
                    : '0 ranked pts this week. Saved fans move this bar.'}
                </p>
              </div>
              <Link
                to={user ? '/matchmaking' : '/heroes'}
                className="min-h-[38px] px-gutter-sm bg-mustard text-on-mustard border-2 border-ink-brown font-label text-[11px] font-bold uppercase inline-flex items-center shrink-0"
              >
                BACK HERO
              </Link>
            </div>
          )}
        </TicketCard>

        {/* Mustard First Day First Show Daily Ticket */}
        <TicketCard bgClass="bg-mustard text-on-mustard" thick className="p-gutter-md flex flex-col gap-gutter-sm">
          <div className="flex items-start justify-between gap-gutter-xs">
            <div>
              <span className="inline-block bg-ink-brown text-light-card px-gutter-xs py-[1px] font-label text-[10px] font-bold uppercase">
                DAILY TICKET
              </span>
              <h2 className="font-headline text-headline-md uppercase leading-tight mt-1">
                FIRST DAY FIRST SHOW
              </h2>
            </div>
            <div className="bg-light-card text-ink-brown border-2 border-ink-brown px-gutter-sm py-gutter-xs text-center shrink-0">
              <p className="font-headline text-headline-sm leading-none tabular-nums">
                {String(home?.daily.streak ?? 0).padStart(2, '0')}
              </p>
              <p className="font-label text-[10px] font-bold uppercase">STREAK</p>
            </div>
          </div>
          <div className="bg-light-card text-ink-brown border-2 border-ink-brown p-gutter-sm flex items-center justify-between gap-gutter-xs">
            <p className="font-body text-body-md font-bold min-w-0">
              {(home?.daily.streak ?? 0) > 0 ? liveD.getText('entryStreak', DIALOGUES.entryStreak.text) : liveD.getText('entryReturn', DIALOGUES.entryReturn.text)}
            </p>
            <div className="flex shrink-0 border border-ink-brown">
              <span className="px-gutter-xs py-[2px] text-[10px] font-label font-bold uppercase bg-ink-brown text-light-card">
                STREAK
              </span>
              <span className="px-gutter-xs py-[2px] text-[10px] font-label font-bold uppercase bg-cream text-ink-brown">
                0 PTS
              </span>
            </div>
          </div>
          <p className="font-body text-[12px] text-ink-brown">
            5 new questions every morning at 6:00 AM IST. Streak &amp; badge only.
          </p>
          <Link
            to="/daily"
            className="min-h-[44px] w-full px-gutter-md bg-light-card text-ink-brown border-2 border-ink-brown ink-shadow-sm font-label text-label-sm uppercase inline-flex items-center justify-between"
          >
            <span>{home?.daily.completed ? 'SHOW COMPLETED TODAY' : 'PLAY MORNING SHOW'}</span>
            <span aria-hidden="true">☀</span>
          </Link>
        </TicketCard>

        {/* Challenge a Friend Inline Invite Link Box */}
        <TicketCard className="p-gutter-md flex flex-col gap-gutter-xs">
          <div className="flex items-center justify-between gap-gutter-xs">
            <h2 className="font-headline text-headline-sm uppercase">CHALLENGE A FRIEND</h2>
            <span className="bg-deep-teal text-on-deep-teal px-gutter-xs py-[1px] font-label text-[10px] font-bold uppercase">
              1V1 INVITE
            </span>
          </div>
          <p className="font-body text-[12px] text-muted-ink">
            Invite a friend to a private 10-minute theatre battle.
          </p>
          <div className="flex items-stretch gap-gutter-xs mt-1">
            <div className="flex-1 min-w-0 bg-cream border-2 border-dashed border-ink-brown px-gutter-sm flex items-center">
              <span className="font-label text-[11px] font-bold truncate text-ink-brown">
                {invite ? `${window.location.host}${invite.path}` : 'No invite link yet'}
              </span>
            </div>
            {user ? (
              <button
                type="button"
                disabled={inviteMut.isPending}
                onClick={handleCopyInvite}
                className="min-h-[44px] px-gutter-sm bg-mustard text-on-mustard border-2 border-ink-brown font-label text-[11px] font-bold uppercase shrink-0 disabled:opacity-50"
              >
                {inviteMut.isPending ? '...' : copied ? 'COPIED' : invite ? 'COPY LINK' : 'CREATE LINK'}
              </button>
            ) : (
              <Link
                to="/heroes"
                className="min-h-[44px] px-gutter-sm bg-mustard text-on-mustard border-2 border-ink-brown font-label text-[11px] font-bold uppercase inline-flex items-center shrink-0"
              >
                PICK HERO
              </Link>
            )}
          </div>
          {inviteErr && (
            <p className="font-label text-[10px] font-bold uppercase text-poster-red">{inviteErr}</p>
          )}
        </TicketCard>

        {/* Box Office Pulse — Real/Empty Only */}
        <TicketCard className="p-gutter-md flex flex-col gap-gutter-xs">
          <div className="flex items-center justify-between gap-gutter-xs">
            <h2 className="font-headline text-headline-sm uppercase">BOX OFFICE PULSE</h2>
            <span className="bg-cream border border-ink-brown px-gutter-xs py-[1px] font-label text-[10px] font-bold uppercase">
              LIVE
            </span>
          </div>
          <div className="grid grid-cols-3 gap-gutter-xs text-center pt-1">
            <div className="border-r-2 border-dashed border-ink-brown pr-1">
              <p className="font-headline text-headline-md tabular-nums leading-none">{onlineCount}</p>
              <p className="font-label text-[10px] font-bold uppercase text-muted-ink mt-1">ONLINE NOW</p>
            </div>
            <div className="border-r-2 border-dashed border-ink-brown pr-1">
              <p className="font-headline text-headline-md text-poster-red tabular-nums leading-none">5</p>
              <p className="font-label text-[10px] font-bold uppercase text-muted-ink mt-1">ROUNDS / SHOW</p>
            </div>
            <div>
              <p className="font-headline text-headline-md text-deep-teal tabular-nums leading-none">
                {war && !war.isEmpty ? war.totalPoints : '--'}
              </p>
              <p className="font-label text-[10px] font-bold uppercase text-muted-ink mt-1">WEEKLY PTS</p>
            </div>
          </div>
          {(!war || war.isEmpty) && (
            <p className="font-body text-[11px] text-muted-ink text-center border-t border-dashed border-ink-brown pt-1">
              Peak accuracy and daily show totals appear once ranked games are recorded.
            </p>
          )}
        </TicketCard>

        {/* Trending Rivalries — Styled Empty State */}
        <section className="flex flex-col gap-gutter-xs">
          <div className="flex items-baseline justify-between">
            <h2 className="font-headline text-headline-md uppercase leading-none">TRENDING RIVALRIES</h2>
            <span className="font-label text-[10px] font-bold uppercase text-muted-ink">LIVE</span>
          </div>
          <TicketCard className="p-gutter-sm text-center flex flex-col gap-gutter-xs">
            <div className="flex items-center justify-center gap-gutter-xs opacity-60">
              <span className="bg-poster-red text-on-poster-red px-gutter-xs py-[2px] font-label text-[10px] font-bold uppercase">
                SIDE A
              </span>
              <span className="font-headline text-label-lg">VS</span>
              <span className="bg-deep-teal text-on-deep-teal px-gutter-xs py-[2px] font-label text-[10px] font-bold uppercase">
                SIDE B
              </span>
            </div>
            <p className="font-body text-[12px] text-muted-ink">
              No trending rivalry totals yet. Play ranked battles to light up the marquee.
            </p>
          </TicketCard>
        </section>

        {/* Arched Top 3 Cut-Outs */}
        <section className="flex flex-col gap-gutter-xs">
          <div className="flex items-baseline justify-between">
            <h2 className="font-headline text-headline-md uppercase leading-none">TOP 3 CUT-OUTS</h2>
            <Link to="/rankings" className="font-label text-[11px] font-bold uppercase text-poster-red underline">
              VIEW ALL
            </Link>
          </div>
          <div className="grid grid-cols-3 gap-gutter-xs">
            {(home?.top3Heroes ?? []).map((h, i) => (
              <article
                key={h.heroId}
                className="bg-light-card border-2 border-ink-brown ink-shadow-sm p-gutter-xs text-center flex flex-col gap-1 min-w-0"
              >
                <span
                  className={`self-center border border-ink-brown px-gutter-xs font-label text-[10px] font-bold uppercase ${
                    i === 0 ? 'bg-mustard text-on-mustard' : 'bg-cream text-ink-brown'
                  }`}
                >
                  #{h.rank}
                </span>
                <ArchSlot monogram={h.monogram} size="sm" />
                <p className="font-headline text-[14px] uppercase leading-tight truncate">{h.name}</p>
                <p className="font-label text-[10px] font-bold uppercase text-deep-teal tabular-nums">
                  {h.points} PTS
                </p>
              </article>
            ))}
          </div>
        </section>

        {/* How To Play — 3 Verbatim Prototype Steps */}
        <TicketCard className="p-gutter-md flex flex-col gap-gutter-sm">
          <h2 className="font-headline text-headline-md uppercase leading-none">HOW TO PLAY</h2>
          <div className="flex flex-col gap-gutter-sm">
            {[
              ['1', 'Pick your hero cut-out and step into the single-screen arena.'],
              ['2', 'Battle a rival fan across 5 rapid-fire Telugu cinema questions.'],
              ['3', 'Score 100 pts per right answer plus up to 25 speed bonus to lift your hero.'],
            ].map(([num, desc]) => (
              <div key={num} className="flex items-start gap-gutter-sm">
                <span className="w-7 h-7 bg-mustard text-on-mustard border-2 border-ink-brown font-headline text-label-lg inline-flex items-center justify-center shrink-0">
                  {num}
                </span>
                <p className="font-body text-body-md text-ink-brown leading-snug">{desc}</p>
              </div>
            ))}
          </div>
        </TicketCard>

        {/* Recent Battles */}
        <TicketCard className="p-gutter-md flex flex-col gap-gutter-xs">
          <div className="flex items-center justify-between">
            <h2 className="font-headline text-headline-sm uppercase">RECENT BATTLES</h2>
            <span className="font-label text-[10px] font-bold uppercase text-muted-ink">LIVE</span>
          </div>
          <TicketDivider />
          {!home || home.recentBattles.length === 0 ? (
            <p className="font-body text-body-md text-muted-ink text-center py-gutter-xs">
              {liveD.getText('profileEmptyHistory', DIALOGUES.profileEmptyHistory)}
            </p>
          ) : (
            <div className="flex flex-col divide-y divide-dashed divide-ink-brown">
              {home.recentBattles.map((b) => (
                <div key={b.battleId} className="py-gutter-xs flex items-center justify-between gap-2">
                  <div className="min-w-0">
                    <p className="font-label text-[11px] font-bold uppercase truncate">
                      {b.aHandle} ({b.aHeroMonogram})
                    </p>
                    <p className="font-body text-[11px] text-muted-ink truncate">
                      vs {b.bHandle} ({b.bHeroMonogram})
                    </p>
                  </div>
                  <span
                    className={`font-headline text-headline-sm tabular-nums shrink-0 ${
                      b.winnerSide === 'A' ? 'text-deep-teal' : b.winnerSide === 'B' ? 'text-poster-red' : 'text-ink-brown'
                    }`}
                  >
                    {b.aScore}-{b.bScore}
                  </span>
                </div>
              ))}
            </div>
          )}
        </TicketCard>

        {/* Top Fans */}
        <TicketCard className="p-gutter-md flex flex-col gap-gutter-xs">
          <div className="flex items-center justify-between">
            <h2 className="font-headline text-headline-sm uppercase">TOP FANS</h2>
            <span className="font-label text-[10px] font-bold uppercase text-muted-ink">SAVED</span>
          </div>
          <TicketDivider />
          {!home || home.topFans.length === 0 ? (
            <p className="font-body text-body-md text-muted-ink text-center py-gutter-xs">
              No saved fans ranked yet.
            </p>
          ) : (
            <div className="flex flex-col gap-gutter-xs">
              {home.topFans.map((f) => (
                <div key={`${f.rank}-${f.handle}`} className="flex items-center justify-between gap-2">
                  <span className="font-label text-[12px] font-bold uppercase truncate">
                    {f.rank}. {f.handle} • {f.heroMonogram}
                  </span>
                  <span className="font-headline text-label-lg tabular-nums shrink-0">{f.points} PTS</span>
                </div>
              ))}
            </div>
          )}
        </TicketCard>
        <LegalFooterLinks />
      </main>
    </PosterScreen>
  );
}