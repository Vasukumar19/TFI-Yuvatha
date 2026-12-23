import { useMutation, useQuery } from '@tanstack/react-query';
import { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { PosterScreen } from '../../components/PosterScreen';
import { TicketCard } from '../../components/TicketCard';
import { SafetyNote, StudioHeader, VisibilityToggle } from '../../components/studio/StudioParts';
import { api, ApiError } from '../../lib/api';
import { studioApi } from '../../lib/studioApi';

export function CreateFanCourtPage() {
  const navigate = useNavigate();
  const meQ = useQuery({
    queryKey: ['me'],
    queryFn: api.getMe,
    retry: (c, e) => !(e instanceof ApiError && e.status === 401) && c < 1,
  });
  const canPublic = Boolean(meQ.data?.canPublishPublic);

  const [question, setQuestion] = useState('');
  const [sideALabel, setSideALabel] = useState('');
  const [sideBLabel, setSideBLabel] = useState('');
  const [sideAArg, setSideAArg] = useState('');
  const [sideBArg, setSideBArg] = useState('');
  const [inviteFriend, setInviteFriend] = useState(false);
  const [vis, setVis] = useState<'friends' | 'everyone'>('friends');
  const [err, setErr] = useState('');

  const mut = useMutation({
    mutationFn: () =>
      studioApi.createFanCourt({
        question,
        sideALabel,
        sideBLabel,
        sideAArgument: sideAArg,
        sideBArgument: inviteFriend ? undefined : sideBArg,
        inviteFriendForSideB: inviteFriend,
        visibility: vis,
      }),
    onSuccess: (created) => navigate(`/studio/creations/${created.id}`),
    onError: (e) => setErr(e instanceof ApiError ? e.message : 'Could not file Fan Court case.'),
  });

  const canSubmit =
    question.trim().length >= 3 &&
    sideALabel.trim().length >= 1 &&
    sideBLabel.trim().length >= 1 &&
    sideAArg.trim().length >= 1 &&
    (inviteFriend || sideBArg.trim().length >= 1);

  return (
    <PosterScreen variant="cream" showNav>
      <StudioHeader title="NEW DEBATE" badge="CREATE" backTo="/studio/fan-court" backLabel="BACK" variant="red" />

      <main className="flex-1 px-gutter-md py-gutter-md flex flex-col gap-gutter-md">
        <TicketCard thick className="p-gutter-md flex flex-col gap-gutter-sm">
          <h1 className="font-headline text-headline-md uppercase leading-none">FILE A FAN COURT CASE</h1>

          <div className="flex flex-col gap-1">
            <label htmlFor="fcQ" className="font-label text-[10px] font-bold uppercase">DEBATE QUESTION</label>
            <input
              id="fcQ"
              maxLength={120}
              value={question}
              onChange={(e) => setQuestion(e.target.value)}
              placeholder="Interval bang or climax twist, which matters more?"
              className="w-full min-h-[42px] bg-cream border-2 border-ink-brown px-2 font-body text-body-md"
            />
          </div>

          <div className="grid grid-cols-2 gap-gutter-xs">
            <div className="flex flex-col gap-1 min-w-0">
              <label htmlFor="fcLA" className="font-label text-[10px] font-bold uppercase">SIDE A</label>
              <input
                id="fcLA"
                maxLength={32}
                value={sideALabel}
                onChange={(e) => setSideALabel(e.target.value)}
                placeholder="Interval bang"
                className="w-full min-h-[40px] bg-cream border-2 border-ink-brown px-2 font-body text-body-md"
              />
            </div>
            <div className="flex flex-col gap-1 min-w-0">
              <label htmlFor="fcLB" className="font-label text-[10px] font-bold uppercase">SIDE B</label>
              <input
                id="fcLB"
                maxLength={32}
                value={sideBLabel}
                onChange={(e) => setSideBLabel(e.target.value)}
                placeholder="Climax twist"
                className="w-full min-h-[40px] bg-cream border-2 border-ink-brown px-2 font-body text-body-md"
              />
            </div>
          </div>

          <div className="flex flex-col gap-1">
            <label htmlFor="fcAA" className="font-label text-[10px] font-bold uppercase">SIDE A ARGUMENT</label>
            <textarea
              id="fcAA"
              rows={2}
              maxLength={240}
              value={sideAArg}
              onChange={(e) => setSideAArg(e.target.value)}
              placeholder="Why Side A wins the theatre..."
              className="w-full bg-cream border-2 border-ink-brown p-2 font-body text-body-md"
            />
          </div>

          <label className="flex items-center gap-2 bg-cream border-2 border-ink-brown px-2 py-2 font-label text-[10px] font-bold uppercase cursor-pointer">
            <input
              type="checkbox"
              checked={inviteFriend}
              onChange={(e) => setInviteFriend(e.target.checked)}
            />
            <span>Invite a friend to write Side B</span>
          </label>

          {!inviteFriend && (
            <div className="flex flex-col gap-1">
              <label htmlFor="fcAB" className="font-label text-[10px] font-bold uppercase">SIDE B ARGUMENT</label>
              <textarea
                id="fcAB"
                rows={2}
                maxLength={240}
                value={sideBArg}
                onChange={(e) => setSideBArg(e.target.value)}
                placeholder="Why Side B wins the theatre..."
                className="w-full bg-cream border-2 border-ink-brown p-2 font-body text-body-md"
              />
            </div>
          )}

          <VisibilityToggle
            value={vis}
            onChange={setVis}
            canPublic={canPublic}
            label="INVITE A FRIEND OR OPEN TO EVERYONE"
          />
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
            <div className="flex items-center justify-between">
              <span className="bg-ink-brown text-light-card px-1.5 py-[1px] font-label text-[9px] font-bold uppercase">
                COURTROOM DEBATE
              </span>
              <span className="bg-light-card border border-ink-brown px-1.5 py-[1px] font-label text-[9px] font-bold uppercase">
                REPORT
              </span>
            </div>
            <p className="font-headline text-headline-lg uppercase leading-[0.98] break-words">
              {question.trim() || 'YOUR DEBATE QUESTION HERE'}
            </p>
            <div className="grid grid-cols-2 gap-gutter-xs">
              <span className="bg-poster-red text-on-poster-red border-2 border-ink-brown py-1.5 text-center font-label text-[10px] font-bold uppercase truncate px-1">
                {sideALabel.trim() || 'SIDE A'}
              </span>
              <span className="bg-deep-teal text-on-deep-teal border-2 border-ink-brown py-1.5 text-center font-label text-[10px] font-bold uppercase truncate px-1">
                {sideBLabel.trim() || 'SIDE B'}
              </span>
            </div>
          </TicketCard>
        </section>

        {err && (
          <p role="alert" className="bg-poster-red text-on-poster-red border-2 border-ink-brown p-2 font-label text-[10px] font-bold uppercase">
            {err}
          </p>
        )}

        <button
          type="button"
          disabled={mut.isPending || !canSubmit}
          onClick={() => mut.mutate()}
          className="min-h-[48px] w-full bg-mustard text-on-mustard border-2 border-ink-brown ink-shadow font-label text-label-sm uppercase disabled:opacity-50"
        >
          {mut.isPending
            ? 'FILING...'
            : inviteFriend
              ? 'CREATE INVITE DEBATE'
              : vis === 'everyone'
                ? 'SUBMIT FOR REVIEW'
                : 'PUBLISH'}
        </button>
      </main>
    </PosterScreen>
  );
}