import type { ReactNode } from 'react';

interface TicketCardProps {
  children: ReactNode;
  bgClass?: string;
  thick?: boolean;
  className?: string;
}

export function TicketCard({
  children,
  bgClass = 'bg-light-card text-ink-brown',
  thick = false,
  className = '',
}: TicketCardProps) {
  return (
    <div
      className={`${bgClass} ${thick ? 'border-[3px]' : 'border-2'} border-ink-brown ink-shadow ${className}`}
    >
      {children}
    </div>
  );
}

export function TicketDivider({ className = '' }: { className?: string }) {
  return <div className={`border-t-2 border-dashed border-ink-brown ${className}`} />;
}