import type { ReactNode } from 'react';
import { BottomNav } from './BottomNav';

export type PosterVariant = 'cream' | 'mustard' | 'poster-red' | 'split-diagonal';

interface PosterScreenProps {
  variant?: PosterVariant;
  showNav?: boolean;
  bottomPaddingClass?: string;
  className?: string;
  children: ReactNode;
}

const OUTER_BG: Record<PosterVariant, string> = {
  cream: 'bg-cream',
  mustard: 'bg-mustard',
  'poster-red': 'bg-poster-red',
  'split-diagonal': 'bg-ink-brown',
};

const INNER_BG: Record<PosterVariant, string> = {
  cream: 'bg-cream paper-grain text-ink-brown',
  mustard: 'bg-mustard text-on-mustard',
  'poster-red': 'bg-poster-red text-on-poster-red',
  'split-diagonal': 'text-light-card relative',
};

export function PosterScreen({
  variant = 'cream',
  showNav = false,
  bottomPaddingClass = 'pb-[76px]',
  className = '',
  children,
}: PosterScreenProps) {
  return (
    <div className={`min-h-screen w-full overflow-x-hidden ${OUTER_BG[variant]}`}>
      <div
        className={`min-h-screen w-full max-w-[390px] mx-auto flex flex-col border-x-0 sm:border-x-2 border-ink-brown ${INNER_BG[variant]} ${
          showNav ? bottomPaddingClass : ''
        } ${className}`}
        style={
          variant === 'split-diagonal'
            ? {
                background:
                  'linear-gradient(156deg, #B3261E 0%, #B3261E 48.2%, #2A1410 48.2%, #2A1410 49.4%, #0E5E5C 49.4%, #0E5E5C 100%)',
              }
            : undefined
        }
      >
        {children}
      </div>
      {showNav && <BottomNav />}
    </div>
  );
}