import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import { PosterScreen } from '../components/PosterScreen';
import { TicketCard } from '../components/TicketCard';
import { StudioHeader } from '../components/studio/StudioParts';
import { ApiError, api } from '../lib/api';

function DraftBanner() {
  return (
    <div className="bg-mustard text-on-mustard border-2 border-ink-brown p-2 font-label text-[10px] font-bold uppercase text-center">
      DRAFT — FOR OWNER REVIEW BEFORE PUBLIC LAUNCH
    </div>
  );
}

export function PrivacyPage() {
  const supportEmail = (import.meta.env.VITE_SUPPORT_EMAIL ?? '').trim();
  return (
    <PosterScreen variant="cream" showNav>
      <StudioHeader title="PRIVACY POLICY" badge="DRAFT" backTo="/" backLabel="HOME" variant="ink" />
      <main className="flex-1 px-gutter-md py-gutter-md flex flex-col gap-gutter-sm pb-gutter-lg">
        <DraftBanner />
        <TicketCard className="p-gutter-md flex flex-col gap-3 font-body text-[13px] leading-relaxed">
          <section>
            <h2 className="font-headline text-headline-sm uppercase mb-1">1. What we collect</h2>
            <p>
              Guest play stores only your chosen nickname, avatar, selected hero, and game activity using an HttpOnly
              session cookie. If you link Google Sign-In, we store your Google account subject ID and email solely to
              sign you back in and preserve your progress.
            </p>
          </section>
          <section>
            <h2 className="font-headline text-headline-sm uppercase mb-1">2. How we use data</h2>
            <p>
              Data powers 1v1 matchmaking, battle history, rankings (saved accounts only), Fan Studio modes, moderation,
              and abuse prevention. We do not sell personal data or show third-party ads.
            </p>
          </section>
          <section>
            <h2 className="font-headline text-headline-sm uppercase mb-1">3. Cookies & logs</h2>
            <p>
              We use one essential session cookie (<code className="font-mono text-[12px] font-semibold">tfi_session</code>). Server access logs record HTTP route templates, status
              codes, latency, and request IDs — never emails, passwords, cookies, or chat messages.
            </p>
          </section>
          <section>
            <h2 className="font-headline text-headline-sm uppercase mb-1">4. Retention & deletion</h2>
            <p>
              You can delete your account anytime from <Link to="/delete-account" className="underline text-poster-red font-bold">Delete Account</Link>.
              Personal credentials, Google links, sessions, and friendships are removed immediately while anonymized
              game ledger totals remain for ranking consistency.
            </p>
          </section>
          <p className="font-label text-[10px] uppercase text-muted-ink">
            Contact:{' '}
            {supportEmail ? (
              <a href={`mailto:${supportEmail}`} className="underline text-poster-red font-bold normal-case">
                {supportEmail}
              </a>
            ) : (
              '[Set VITE_SUPPORT_EMAIL before launch]'
            )}
          </p>
        </TicketCard>
      </main>
    </PosterScreen>
  );
}

export function TermsPage() {
  return (
    <PosterScreen variant="cream" showNav>
      <StudioHeader title="TERMS OF USE" badge="DRAFT" backTo="/" backLabel="HOME" variant="ink" />
      <main className="flex-1 px-gutter-md py-gutter-md flex flex-col gap-gutter-sm pb-gutter-lg">
        <DraftBanner />
        <TicketCard className="p-gutter-md flex flex-col gap-3 font-body text-[13px] leading-relaxed">
          <section>
            <h2 className="font-headline text-headline-sm uppercase mb-1">1. Fair play</h2>
            <p>
              TFI Yuvatha is a fan-made Telugu cinema quiz and creative studio game. The server is the sole authority
              for timers, answers, scores, budgets, draft turns, voting windows, and moderation decisions.
            </p>
          </section>
          <section>
            <h2 className="font-headline text-headline-sm uppercase mb-1">2. Guest vs saved accounts</h2>
            <p>
              Guest passes may play battles, solo rounds, vote in Studio, and share Friends-only creations. Publishing
              to Everyone and counting toward public rankings requires linking a Google account and moderation review.
            </p>
          </section>
          <section>
            <h2 className="font-headline text-headline-sm uppercase mb-1">3. Abuse & suspension</h2>
            <p>
              Automated scripts, spam, harassment, ban evasion, or attempts to exploit scoring or votes may result in
              content removal or account suspension.
            </p>
          </section>
          <section>
            <h2 className="font-headline text-headline-sm uppercase mb-1">4. Film content notice</h2>
            <p>
              TFI Yuvatha is an unofficial community game not affiliated with any actor, studio, or distributor.
              Trademarks and film titles belong to their respective owners.
            </p>
          </section>
        </TicketCard>
      </main>
    </PosterScreen>
  );
}

export function CommunityRulesPage() {
  return (
    <PosterScreen variant="cream" showNav>
      <StudioHeader title="COMMUNITY RULES" badge="DRAFT" backTo="/" backLabel="HOME" variant="red" />
      <main className="flex-1 px-gutter-md py-gutter-md flex flex-col gap-gutter-sm pb-gutter-lg">
        <DraftBanner />
        <TicketCard thick className="p-gutter-md flex flex-col gap-3 font-body text-[13px] leading-relaxed">
          <p className="font-headline text-headline-sm uppercase text-poster-red">
            BANTER OK. ABUSE NO.
          </p>
          <ul className="list-disc pl-5 flex flex-col gap-1.5">
            <li>Roast box office numbers, scripts, and twist endings — never real people.</li>
            <li>Zero tolerance for abusive language, slurs, or harassment in nicknames or Studio fields.</li>
            <li>No comments about actors&apos; personal lives or families.</li>
            <li>No caste, religion, or regional hate or fan-war slurs.</li>
            <li>Comments use the 5 fixed one-tap chips to keep banter fun and safe.</li>
            <li>Three reports from different saved accounts automatically hide an item pending admin review.</li>
          </ul>
          <p className="font-label text-[10px] uppercase text-muted-ink">
            Public Studio posts require admin approval before appearing to Everyone.
          </p>
        </TicketCard>
      </main>
    </PosterScreen>
  );
}

export function DeleteAccountPage() {
  const nav = useNavigate();
  const qc = useQueryClient();
  const meQ = useQuery({ queryKey: ['me'], queryFn: api.getMe, retry: false });
  const [confirmHandle, setConfirmHandle] = useState('');
  const [msg, setMsg] = useState('');

  const delMut = useMutation({
    mutationFn: async () => {
      const res = await fetch('/api/v1/me', {
        method: 'DELETE',
        credentials: 'include',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ confirmHandle: confirmHandle.trim() }),
      });
      const body = await res.json().catch(() => null);
      if (!res.ok) {
        const err = body?.error ?? {};
        throw new ApiError(res.status, err.code ?? `HTTP_${res.status}`, err.message ?? 'Could not delete account.', {});
      }
      return body;
    },
    onSuccess: async () => {
      await qc.clear();
      nav('/', { replace: true });
    },
    onError: (e) => setMsg(e instanceof ApiError ? e.message : 'Account deletion failed.'),
  });

  const handle = meQ.data?.handle ?? '';

  return (
    <PosterScreen variant="cream" showNav>
      <StudioHeader title="DELETE ACCOUNT" badge="DRAFT" backTo="/profile" backLabel="PROFILE" variant="red" />
      <main className="flex-1 px-gutter-md py-gutter-md flex flex-col gap-gutter-sm pb-gutter-lg">
        <DraftBanner />
        {meQ.isLoading && (
          <TicketCard className="p-gutter-md text-center font-label text-[11px] uppercase">LOADING...</TicketCard>
        )}
        {!meQ.isLoading && !meQ.data && (
          <TicketCard className="p-gutter-md flex flex-col gap-2 text-center">
            <p className="font-body text-body-md text-muted-ink">
              Sign in or open your active pass to delete your account.
            </p>
            <Link
              to="/heroes"
              className="min-h-[42px] bg-mustard text-on-mustard border-2 border-ink-brown font-label text-[11px] font-bold uppercase inline-flex items-center justify-center"
            >
              BACK HOME
            </Link>
          </TicketCard>
        )}
        {meQ.data && (
          <TicketCard thick className="p-gutter-md flex flex-col gap-gutter-sm">
            <h1 className="font-headline text-headline-md uppercase text-poster-red">
              PERMANENT ACCOUNT DELETION
            </h1>
            <p className="font-body text-[13px] leading-relaxed">
              This removes your Google link, active sessions, friendships, invites, notifications, and daily attempts,
              and anonymizes your nickname to a deleted placeholder. Append-only battle and score records remain
              anonymized for ranking integrity. This cannot be undone.
            </p>
            <label className="flex flex-col gap-1">
              <span className="font-label text-[10px] font-bold uppercase">
                TYPE YOUR NICKNAME ({handle}) TO CONFIRM
              </span>
              <input
                type="text"
                value={confirmHandle}
                onChange={(e) => setConfirmHandle(e.target.value)}
                placeholder={handle}
                className="min-h-[42px] bg-cream border-2 border-ink-brown px-2 font-body text-body-md"
              />
            </label>
            {msg && (
              <p role="alert" className="bg-poster-red text-on-poster-red border-2 border-ink-brown p-2 font-label text-[10px] font-bold uppercase">
                {msg}
              </p>
            )}
            <button
              type="button"
              disabled={confirmHandle.trim().toLowerCase() !== handle.toLowerCase() || delMut.isPending}
              onClick={() => delMut.mutate()}
              className="min-h-[46px] bg-poster-red text-on-poster-red border-2 border-ink-brown ink-shadow-sm font-headline text-headline-sm uppercase disabled:opacity-45"
            >
              {delMut.isPending ? 'DELETING...' : 'DELETE MY ACCOUNT'}
            </button>
          </TicketCard>
        )}
      </main>
    </PosterScreen>
  );
}