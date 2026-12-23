import type { ReactNode } from 'react';
import { BottomNav } from './BottomNav';

interface MobileShellProps {
  children: ReactNode;
  showNav?: boolean;
  bottomPaddingClass?: string;
}

export function MobileShell({
  children,
  showNav = true,
  bottomPaddingClass = 'pb-[76px]',
}: MobileShellProps) {
  return (
    <div className="min-h-screen w-full overflow-x-hidden bg-cream">
      <div
        className={`min-h-screen w-full max-w-[390px] mx-auto bg-cream paper-grain flex flex-col border-x-0 sm:border-x-2 border-ink-brown ${
          showNav ? bottomPaddingClass : ''
        }`}
      >
        {children}
      </div>
      {showNav && <BottomNav />}
    </div>
  );
}