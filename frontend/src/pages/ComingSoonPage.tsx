import { Link } from 'react-router-dom';
import { MobileShell } from '../components/MobileShell';

export function ComingSoonPage({ title, phase }: { title: string; phase: string }) {
  return (
    <MobileShell>
      <header className="bg-poster-red text-on-poster-red border-b-2 border-ink-brown px-gutter-md py-gutter-sm">
        <span className="font-label text-label-sm uppercase tracking-wider">{title}</span>
      </header>
      <main className="flex-1 px-gutter-md py-gutter-xl flex flex-col items-center justify-center text-center gap-gutter-md">
        <div className="bg-light-card border-[3px] border-ink-brown ink-shadow p-gutter-lg w-full flex flex-col gap-gutter-sm">
          <span className="self-center bg-mustard text-on-mustard border border-ink-brown px-gutter-sm py-gutter-xs font-label text-label-sm uppercase">
            {phase}
          </span>
          <h1 className="font-headline text-headline-md uppercase">{title}</h1>
          <p className="font-body text-body-md text-muted-ink">
            Scheduled for {phase}. Complete Hero Select and Profile first.
          </p>
          <Link
            to="/heroes"
            className="min-h-[48px] w-full bg-mustard text-on-mustard border-2 border-ink-brown font-headline text-headline-sm uppercase inline-flex items-center justify-center mt-gutter-xs"
          >
            GO TO HERO SELECT
          </Link>
        </div>
      </main>
    </MobileShell>
  );
}