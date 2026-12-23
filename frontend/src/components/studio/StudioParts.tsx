import { useState } from 'react';
import { Link } from 'react-router-dom';
import { COMMENT_CHIPS } from '../../data/dialogues';
import { studioApi, type StudioComment } from '../../lib/studioApi';
import { ApiError } from '../../lib/api';
import { BackIcon } from '../Icons';

export function StudioHeader({
  title,
  badge,
  backTo = '/studio',
  backLabel = 'STUDIO',
  variant = 'ink',
}: {
  title: string;
  badge: string;
  backTo?: string;
  backLabel?: string;
  variant?: 'mustard' | 'ink' | 'teal' | 'red';
}) {
  const bgCls =
    variant === 'mustard'
      ? 'bg-mustard text-on-mustard'
      : variant === 'teal'
        ? 'bg-deep-teal text-on-deep-teal'
        : variant === 'red'
          ? 'bg-poster-red text-on-poster-red'
          : 'bg-ink-brown text-light-card';
  return (
    <header className={`${bgCls} border-b-2 border-ink-brown px-gutter-sm py-gutter-xs flex items-center justify-between gap-2`}>
      <Link
        to={backTo}
        className="min-h-[38px] px-2 bg-light-card text-ink-brown border-2 border-ink-brown inline-flex items-center gap-1 font-label text-[10px] font-bold uppercase shrink-0"
      >
        <BackIcon className="w-3.5 h-3.5" />
        <span>{backLabel}</span>
      </Link>
      <span className="font-headline text-headline-sm uppercase leading-none truncate">{title}</span>
      <span className="bg-mustard text-on-mustard border border-ink-brown px-1.5 py-[2px] font-label text-[10px] font-bold uppercase shrink-0">
        {badge}
      </span>
    </header>
  );
}

export function CreateOwnBar({ to }: { to: string }) {
  return (
    <Link
      to={to}
      className="min-h-[44px] w-full px-gutter-md bg-mustard text-on-mustard border-2 border-ink-brown ink-shadow-sm font-label text-[11px] font-bold uppercase inline-flex items-center justify-between"
    >
      <span>CREATE YOUR OWN</span>
      <span className="w-5 h-5 border-2 border-ink-brown inline-flex items-center justify-center font-headline text-[16px] leading-none">
        +
      </span>
    </Link>
  );
}

export function VisibilityToggle({
  value,
  onChange,
  canPublic,
  label = 'WHO CAN VOTE?',
}: {
  value: 'friends' | 'everyone';
  onChange: (v: 'friends' | 'everyone') => void;
  canPublic: boolean;
  label?: string;
}) {
  return (
    <div className="flex flex-col gap-1">
      <span className="font-label text-[10px] font-bold uppercase text-ink-brown">{label}</span>
      <div className="grid grid-cols-2 border-2 border-ink-brown">
        <button
          type="button"
          onClick={() => onChange('friends')}
          className={`min-h-[42px] font-label text-[11px] font-bold uppercase border-r-2 border-ink-brown ${
            value === 'friends' ? 'bg-ink-brown text-light-card' : 'bg-light-card text-ink-brown'
          }`}
        >
          FRIENDS ONLY
        </button>
        <button
          type="button"
          disabled={!canPublic}
          onClick={() => onChange('everyone')}
          className={`min-h-[42px] font-label text-[11px] font-bold uppercase disabled:opacity-45 ${
            value === 'everyone' ? 'bg-ink-brown text-light-card' : 'bg-light-card text-ink-brown'
          }`}
        >
          EVERYONE
        </button>
      </div>
      {!canPublic && (
        <p className="font-body text-[11px] text-poster-red">
          Guest passes can create for Friends only. Link Google on Profile to publish to Everyone.
        </p>
      )}
    </div>
  );
}

export function SafetyNote() {
  return (
    <p className="font-body text-[11px] text-muted-ink leading-snug">
      Safety: Abusive words, personal lives, families, caste, or region topics are blocked.
    </p>
  );
}

export function ScopeTabs({
  value,
  onChange,
}: {
  value: 'public' | 'friends' | 'mine';
  onChange: (v: 'public' | 'friends' | 'mine') => void;
}) {
  const tabs: { key: 'public' | 'friends' | 'mine'; label: string }[] = [
    { key: 'public', label: 'EVERYONE' },
    { key: 'friends', label: 'FRIENDS' },
    { key: 'mine', label: 'MY CREATIONS' },
  ];
  return (
    <div className="grid grid-cols-3 border-2 border-ink-brown">
      {tabs.map((t, i) => (
        <button
          key={t.key}
          type="button"
          onClick={() => onChange(t.key)}
          className={`min-h-[38px] font-label text-[10px] font-bold uppercase ${
            i < 2 ? 'border-r-2 border-ink-brown' : ''
          } ${value === t.key ? 'bg-ink-brown text-light-card' : 'bg-light-card text-ink-brown'}`}
        >
          {t.label}
        </button>
      ))}
    </div>
  );
}

export function ShareAndReport({
  creationId,
  targetType = 'creation',
  targetId,
  canReport = true,
  comments = [],
  onCommentAdded,
  showComments = true,
}: {
  creationId: string;
  targetType?: 'creation' | 'dialogue_entry' | 'flop_fix';
  targetId?: string;
  canReport?: boolean;
  comments?: StudioComment[];
  onCommentAdded?: () => void;
  showComments?: boolean;
}) {
  const [copied, setCopied] = useState(false);
  const [showReport, setShowReport] = useState(false);
  const [reason, setReason] = useState('abuse');
  const [msg, setMsg] = useState('');
  const [busy, setBusy] = useState(false);

  const shareUrl = `${window.location.origin}/studio/creations/${creationId}`;

  const handleShare = async () => {
    try {
      if (navigator.share) {
        await navigator.share({ title: 'TFI Yuvatha Studio', url: shareUrl });
        return;
      }
      await navigator.clipboard.writeText(shareUrl);
      setCopied(true);
      window.setTimeout(() => setCopied(false), 1800);
    } catch {
      setMsg(shareUrl);
    }
  };

  const handleReport = async () => {
    setBusy(true);
    setMsg('');
    try {
      const r = await studioApi.submitReport({ targetType, targetId: targetId ?? creationId, reason });
      setShowReport(false);
      setMsg(r.autoHidden ? 'Report saved. Item hidden for admin review.' : 'Report submitted for review.');
    } catch (e) {
      setMsg(e instanceof ApiError ? e.message : 'Sign in first to report.');
    } finally {
      setBusy(false);
    }
  };

  const handleChip = async (chipKey: string) => {
    setMsg('');
    try {
      await studioApi.addComment(creationId, chipKey);
      onCommentAdded?.();
    } catch (e) {
      setMsg(e instanceof ApiError ? e.message : 'Sign in first to react.');
    }
  };

  return (
    <div className="flex flex-col gap-gutter-xs">
      <div className="grid grid-cols-[1fr_auto] gap-gutter-xs">
        <button
          type="button"
          onClick={handleShare}
          className="min-h-[40px] bg-mustard text-on-mustard border-2 border-ink-brown font-label text-[11px] font-bold uppercase"
        >
          {copied ? 'LINK COPIED' : 'SHARE'}
        </button>
        {canReport && (
          <button
            type="button"
            onClick={() => setShowReport((v) => !v)}
            className="min-h-[40px] px-3 bg-light-card text-ink-brown border-2 border-ink-brown font-label text-[11px] font-bold uppercase"
          >
            REPORT
          </button>
        )}
      </div>

      {showReport && (
        <div className="bg-cream border-2 border-ink-brown p-gutter-xs flex flex-col gap-gutter-xs">
          <select
            value={reason}
            onChange={(e) => setReason(e.target.value)}
            className="min-h-[38px] bg-light-card border-2 border-ink-brown px-2 font-label text-[11px] uppercase"
          >
            <option value="abuse">Abuse</option>
            <option value="personal_life">Personal life</option>
            <option value="family">Family</option>
            <option value="caste_region">Caste / Region</option>
            <option value="spam">Spam</option>
            <option value="other">Other</option>
          </select>
          <button
            type="button"
            disabled={busy}
            onClick={handleReport}
            className="min-h-[38px] bg-poster-red text-on-poster-red border-2 border-ink-brown font-label text-[11px] font-bold uppercase disabled:opacity-50"
          >
            {busy ? 'SENDING...' : 'CONFIRM REPORT'}
          </button>
        </div>
      )}

      {msg && <p className="font-label text-[10px] font-bold uppercase text-poster-red break-all">{msg}</p>}

      {showComments && (
        <>
          <p className="font-label text-[10px] font-bold uppercase text-center text-muted-ink border-b-2 border-dashed border-ink-brown pb-1 mt-1">
            BANTER OK. ABUSE NO.
          </p>
          <div className="flex flex-wrap gap-1.5 pt-1">
            {COMMENT_CHIPS.map((ch) => {
              const cnt = comments.filter((c) => c.chipKey === ch.key).length;
              return (
                <button
                  key={ch.key}
                  type="button"
                  onClick={() => handleChip(ch.key)}
                  className="bg-light-card text-ink-brown border-2 border-ink-brown px-2 py-1 font-body text-[11px] font-bold leading-tight"
                >
                  {ch.text}{cnt > 0 ? ` (${cnt})` : ''}
                </button>
              );
            })}
          </div>
        </>
      )}
    </div>
  );
}

export function StatusChip({ status }: { status: string }) {
  const cls =
    status === 'published'
      ? 'bg-deep-teal text-on-deep-teal'
      : status === 'in_review' || status === 'awaiting_opponent'
        ? 'bg-mustard text-on-mustard'
        : status === 'hidden_by_reports' || status === 'rejected'
          ? 'bg-poster-red text-on-poster-red'
          : 'bg-cream text-ink-brown';
  return (
    <span className={`${cls} border border-ink-brown px-1.5 py-[1px] font-label text-[9px] font-bold uppercase`}>
      {status.replace(/_/g, ' ')}
    </span>
  );
}