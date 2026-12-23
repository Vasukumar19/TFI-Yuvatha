export function HomeIcon({ className = 'w-5 h-5' }: { className?: string }) {
  return (
    <svg viewBox="0 0 24 24" fill="currentColor" className={className} aria-hidden="true">
      <path d="M12 3L3 10.5h2.5V20h5v-5.5h3V20h5v-9.5H21L12 3z" />
    </svg>
  );
}

export function BattleIcon({ className = 'w-5 h-5' }: { className?: string }) {
  return (
    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.2" strokeLinecap="square" className={className} aria-hidden="true">
      <path d="M4 20l7-7m0 0L4 6h4l7 7m-4 0l7-7M16 14l4 4m-1-1l-2 2M4 17l3 3" />
    </svg>
  );
}

export function StudioIcon({ className = 'w-5 h-5' }: { className?: string }) {
  return (
    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.2" className={className} aria-hidden="true">
      <rect x="3" y="5" width="18" height="14" />
      <path d="M7 5v14M17 5v14M3 9.5h4M17 9.5h4M3 14.5h4M17 14.5h4" />
    </svg>
  );
}

export function RankingsIcon({ className = 'w-5 h-5' }: { className?: string }) {
  return (
    <svg viewBox="0 0 24 24" fill="currentColor" className={className} aria-hidden="true">
      <path d="M3 13h5v8H3v-8zm6.5-8h5v16h-5V5zM16 10h5v11h-5V10z" />
    </svg>
  );
}

export function TicketIcon({ className = 'w-5 h-5' }: { className?: string }) {
  return (
    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.2" className={className} aria-hidden="true">
      <path d="M3 7h18v3a2 2 0 100 4v3H3v-3a2 2 0 100-4V7z" />
      <path d="M9 7v10" strokeDasharray="2 2" />
    </svg>
  );
}

export function BackIcon({ className = 'w-5 h-5' }: { className?: string }) {
  return (
    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.4" strokeLinecap="square" className={className} aria-hidden="true">
      <path d="M19 12H5m6-6l-6 6 6 6" />
    </svg>
  );
}

export function BadgeIcon({ icon, className = 'w-5 h-5' }: { icon: string; className?: string }) {
  if (icon === 'bolt') {
    return (
      <svg viewBox="0 0 24 24" fill="currentColor" className={className} aria-hidden="true">
        <path d="M13 2L4 14h6l-1 8 9-12h-6l1-8z" />
      </svg>
    );
  }
  if (icon === 'record_voice_over') {
    return (
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.2" className={className} aria-hidden="true">
        <circle cx="9" cy="8" r="3.5" />
        <path d="M3 19c0-3 2.7-5.5 6-5.5s6 2.5 6 5.5M16.5 6.5a4 4 0 010 5M19 4a7.5 7.5 0 010 10" />
      </svg>
    );
  }
  return <TicketIcon className={className} />;
}