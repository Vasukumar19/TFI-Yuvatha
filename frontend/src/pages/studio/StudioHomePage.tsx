import { useQuery } from '@tanstack/react-query';
import { Link } from 'react-router-dom';
import { PosterScreen } from '../../components/PosterScreen';
import { TicketCard } from '../../components/TicketCard';
import { StatusChip } from '../../components/studio/StudioParts';
import { DIALOGUES } from '../../data/dialogues';
import { useLiveDialogues } from '../../lib/liveDialogues';
import { studioApi } from '../../lib/studioApi';

const MODE_CARDS = [
  {
    key: 'dream_cast',
    badge: '100 COINS',
    badgeCls: 'bg-poster-red text-on-poster-red',
    title: 'DREAM CAST',
    desc: 'Build a blockbuster cast & print poster.',
    to: '/studio/dream-cast',
  },
  {
    key: 'fanbase_draft',
    badge: '1 VS 1',
    badgeCls: 'bg-deep-teal text-on-deep-teal',
    title: 'FANBASE DRAFT',
    desc: 'Pick in turns before rival snatches it.',
    to: '/studio/draft',
  },
  {
    key: 'dialogue_situation',
    badge: '80 CHARS',
    badgeCls: 'bg-mustard text-on-mustard',
    title: 'DIALOGUE FACTORY',
    desc: 'Write the punchline. Crowd votes.',
    to: '/studio/dialogue-factory',
  },
  {
    key: 'multiverse',
    badge: 'RECAST',
    badgeCls: 'bg-ink-brown text-light-card',
    title: 'MULTIVERSE CASTING',
    desc: 'Swap a classic hero & defend it.',
    to: '/studio/multiverse',
  },
  {
    key: 'flop_doctor',
    badge: 'FIX IT',
    badgeCls: 'bg-deep-teal text-on-deep-teal',
    title: 'FLOP DOCTOR',
    desc: 'Rescue a bombed script.',
    to: '/studio/flop-doctor',
  },
  {
    key: 'fan_court',
    badge: 'TRIAL',
    badgeCls: 'bg-poster-red text-on-poster-red',
    title: 'FAN COURT',
    desc: 'Settle mass debates.',
    to: '/studio/fan-court',
  },
] as const;

export function StudioHomePage() {
  const q = useQuery({
    queryKey: ['studioHome'],
    queryFn: studioApi.getHome,
  });

  const liveD = useLiveDialogues();
  const data = q.data;
  const mine = data?.myCreations ?? [];

  return (
    <PosterScreen variant="cream" showNav>
      {/* Red Header matching prototype 09 */}
      <header className="bg-poster-red text-on-poster-red border-b-2 border-ink-brown px-gutter-sm py-gutter-xs flex items-center justify-between gap-2">
        <div className="flex items-center gap-2 min-w-0">
          <span className="bg-mustard text-on-mustard border border-ink-brown px-1.5 py-[1px] font-label text-[10px] font-bold uppercase shrink-0">
            FAN STUDIO
          </span>
          <span className="font-headline text-label-lg uppercase tracking-wide truncate">TFI YUVATHA</span>
        </div>
        <span className="font-label text-[10px] font-bold uppercase tabular-nums shrink-0">
          {data?.totalCreations ?? 0} CREATIONS
        </span>
      </header>

      <main className="flex-1 px-gutter-md pt-gutter-md pb-gutter-lg flex flex-col gap-gutter-md">
        <section className="flex flex-col gap-0.5">
          <h1 className="font-headline text-display-xl uppercase text-ink-brown leading-[0.94]">
            DIRECTOR&apos;S<br />WALL
          </h1>
          <p className="font-body text-body-md font-bold text-poster-red">{liveD.getText('studioTagline', DIALOGUES.studioTagline)}</p>
        </section>

        <Link to="/studio/buzz" className="block">
          <TicketCard bgClass="bg-deep-teal text-on-deep-teal" thick className="p-gutter-md flex items-center justify-between gap-2">
            <div className="min-w-0">
              <span className="inline-block bg-mustard text-on-mustard border border-ink-brown px-1.5 py-[1px] font-label text-[9px] font-bold uppercase">NEW • RANKED</span>
              <h2 className="font-headline text-headline-lg uppercase leading-none mt-1">MOVIE BUZZ</h2>
              <p className="font-body text-[12px] leading-tight mt-1 opacity-95">Promote upcoming films &amp; vote Interested or Not Interested.</p>
            </div>
            <span className="w-10 h-10 bg-mustard text-on-mustard border-2 border-ink-brown font-headline text-headline-sm inline-flex items-center justify-center shrink-0">→</span>
          </TicketCard>
        </Link>

        {/* Mustard Release Clash Event Ticket */}
        <Link to="/studio/release-clash" className="block">
          <TicketCard bgClass="bg-mustard text-on-mustard" thick className="p-gutter-md flex flex-col gap-gutter-xs">
            <div className="flex items-center justify-between gap-2">
              <span className="bg-poster-red text-on-poster-red border border-ink-brown px-1.5 py-[1px] font-label text-[10px] font-bold uppercase">
                FRIDAY EVENT
              </span>
              <span className="bg-ink-brown text-light-card px-1.5 py-[1px] font-label text-[10px] font-bold uppercase">
                {data?.activeClashWindow ? 'LIVE NOW' : 'FRI 18:00 IST'}
              </span>
            </div>
            <div className="flex items-center justify-between gap-2 pt-0.5">
              <div className="min-w-0">
                <h2 className="font-headline text-headline-lg uppercase leading-none">RELEASE CLASH</h2>
                <p className="font-body text-[12px] leading-tight mt-1">
                  {data?.activeClashWindow
                    ? 'Voting window open until Sunday 23:59 IST.'
                    : 'Public window: Friday 18:00 to Sunday 23:59 IST. Friends: 48 hours.'}
                </p>
              </div>
              <span className="w-10 h-10 bg-ink-brown text-light-card font-headline text-headline-sm inline-flex items-center justify-center shrink-0">
                →
              </span>
            </div>
          </TicketCard>
        </Link>

        {/* Quick Friends / Studio Points / Admin Review Bar */}
        <div className="grid grid-cols-2 gap-gutter-xs">
          <Link
            to="/friends"
            className="min-h-[42px] bg-light-card text-ink-brown border-2 border-ink-brown ink-shadow-sm px-2 font-label text-[10px] font-bold uppercase inline-flex items-center justify-between"
          >
            <span>FRIENDS</span>
            <span className="bg-deep-teal text-on-deep-teal px-1.5 py-[1px] tabular-nums">
              {data?.friendsCount ?? 0}
            </span>
          </Link>
          {data?.isAdmin ? (
            <Link
              to="/admin"
              className="min-h-[42px] bg-poster-red text-on-poster-red border-2 border-ink-brown ink-shadow-sm px-2 font-label text-[10px] font-bold uppercase inline-flex items-center justify-between"
            >
              <span>ADMIN</span>
              <span className="bg-mustard text-on-mustard px-1.5 py-[1px] tabular-nums">
                {data.pendingReviewCount ?? 0}
              </span>
            </Link>
          ) : (
            <Link
              to="/rankings"
              className="min-h-[42px] bg-light-card text-ink-brown border-2 border-ink-brown ink-shadow-sm px-2 font-label text-[10px] font-bold uppercase inline-flex items-center justify-between"
            >
              <span>STUDIO PTS</span>
              <span className="bg-mustard text-on-mustard px-1.5 py-[1px] tabular-nums">
                {data?.studioPoints ?? 0}
              </span>
            </Link>
          )}
        </div>

        {/* 2x3 Mode Grid matching 09 */}
        <section className="flex flex-col gap-gutter-xs">
          <div className="flex items-baseline justify-between">
            <div className="flex items-center gap-2"><h2 className="font-headline text-headline-md uppercase leading-none">PICK YOUR UNIT</h2><Link to="/studio/talent" className="bg-mustard border border-ink-brown px-1.5 py-[1px] font-label text-[9px] font-bold uppercase">200+ TALENT</Link></div>
            <span className="font-label text-[10px] font-bold uppercase text-muted-ink">ALL 7 LIVE</span>
          </div>
          <div className="grid grid-cols-2 gap-gutter-xs">
            {MODE_CARDS.map((m) => {
              const inner = (
                <>
                  <div className="flex items-center justify-between gap-1">
                    <span className={`${m.badgeCls} border border-ink-brown px-1.5 py-[1px] font-label text-[9px] font-bold uppercase`}>
                      {m.badge}
                    </span>
                  </div>
                  <h3 className="font-headline text-[19px] uppercase leading-[1.02] mt-1">{m.title}</h3>
                  <p className="font-body text-[11px] text-muted-ink leading-snug">{m.desc}</p>
                </>
              );
              return (
                <Link
                  key={m.key}
                  to={m.to}
                  className="bg-light-card text-ink-brown border-2 border-ink-brown ink-shadow-sm p-gutter-sm flex flex-col gap-1 min-h-[124px]"
                >
                  {inner}
                </Link>
              );
            })}
          </div>
        </section>

        {/* My Creations Section matching 09 */}
        <section className="flex flex-col gap-gutter-xs">
          <div className="flex items-baseline justify-between gap-2">
            <h2 className="font-headline text-headline-md uppercase leading-none">MY CREATIONS</h2>
            <span className="font-label text-[10px] font-bold uppercase text-muted-ink">BANTER OK. ABUSE NO.</span>
          </div>

          {q.isLoading && (
            <TicketCard className="p-gutter-md text-center font-label text-[11px] uppercase">
              LOADING CREATIONS...
            </TicketCard>
          )}

          {!q.isLoading && mine.length === 0 && (
            <TicketCard className="p-gutter-md text-center flex flex-col gap-gutter-xs">
              <p className="font-body text-body-md text-muted-ink">
                No creations yet. Build a Dream Cast, Draft, Release Clash, Fan Court, Dialogue, Flop Doctor, or Multiverse.
              </p>
              <Link
                to="/studio/fan-court/new"
                className="min-h-[42px] bg-mustard text-on-mustard border-2 border-ink-brown font-label text-[11px] font-bold uppercase inline-flex items-center justify-center"
              >
                CREATE FIRST ITEM
              </Link>
            </TicketCard>
          )}

          {mine.map((item) => (
            <TicketCard key={item.id} className="p-gutter-sm flex flex-col gap-1.5">
              <div className="flex items-center justify-between gap-2 flex-wrap">
                <span className="bg-mustard text-on-mustard border border-ink-brown px-1.5 py-[1px] font-label text-[9px] font-bold uppercase">
                  {item.type.replace(/_/g, ' ')}
                </span>
                <div className="flex items-center gap-1">
                  <span className="font-label text-[9px] font-bold uppercase text-muted-ink">
                    {item.visibility}
                  </span>
                  <StatusChip status={item.status} />
                </div>
              </div>
              <Link
                to={`/studio/creations/${item.id}`}
                className="font-headline text-headline-sm uppercase leading-tight break-words"
              >
                {item.title}
              </Link>
              <div className="flex items-center justify-between gap-2 pt-1 border-t border-dashed border-ink-brown">
                <span className="font-label text-[10px] font-bold uppercase text-muted-ink tabular-nums">
                  {item.voteCount ?? 0} votes • {item.commentCount} chips
                </span>
                <Link
                  to={`/studio/creations/${item.id}`}
                  className="bg-mustard text-on-mustard border border-ink-brown px-2 py-0.5 font-label text-[10px] font-bold uppercase"
                >
                  OPEN
                </Link>
              </div>
            </TicketCard>
          ))}
        </section>
      </main>
    </PosterScreen>
  );
}