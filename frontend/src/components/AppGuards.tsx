import { Component, useEffect, useState, type ReactNode } from 'react';
import { Link } from 'react-router-dom';

export class ErrorBoundary extends Component<{ children: ReactNode }, { hasError: boolean }> {
  state = { hasError: false };

  static getDerivedStateFromError() {
    return { hasError: true };
  }

  componentDidCatch() {
    // Intentionally omit raw error payloads / user data from client console dumps.
  }

  render() {
    if (this.state.hasError) {
      return (
        <div className="min-h-screen bg-cream text-ink-brown flex items-center justify-center p-gutter-md">
          <div className="w-full max-w-[390px] bg-light-card border-4 border-ink-brown ink-shadow p-gutter-lg text-center flex flex-col gap-gutter-sm">
            <p className="bg-poster-red text-on-poster-red border-2 border-ink-brown px-2 py-1 font-label text-[10px] font-bold uppercase inline-block self-center">
              SCREEN INTERRUPTED
            </p>
            <h1 className="font-headline text-headline-lg uppercase leading-none">
              SIGNAL INTERVAL TEESUKUNDI.
            </h1>
            <p className="font-body text-body-md text-muted-ink">
              Something went wrong on this screen. Reload or go back home to keep playing.
            </p>
            <div className="grid grid-cols-2 gap-gutter-xs pt-2">
              <button
                type="button"
                onClick={() => window.location.reload()}
                className="min-h-[44px] bg-mustard text-on-mustard border-2 border-ink-brown font-label text-[11px] font-bold uppercase"
              >
                RELOAD
              </button>
              <a
                href="/"
                className="min-h-[44px] bg-light-card text-ink-brown border-2 border-ink-brown font-label text-[11px] font-bold uppercase inline-flex items-center justify-center"
              >
                HOME
              </a>
            </div>
          </div>
        </div>
      );
    }
    return this.props.children;
  }
}

export function OfflineBanner() {
  const [online, setOnline] = useState(typeof navigator === 'undefined' ? true : navigator.onLine);

  useEffect(() => {
    const on = () => setOnline(true);
    const off = () => setOnline(false);
    window.addEventListener('online', on);
    window.addEventListener('offline', off);
    return () => {
      window.removeEventListener('online', on);
      window.removeEventListener('offline', off);
    };
  }, []);

  if (online) return null;
  return (
    <div
      role="status"
      aria-live="polite"
      className="fixed top-0 inset-x-0 z-50 bg-poster-red text-on-poster-red border-b-2 border-ink-brown px-gutter-md py-1.5 text-center font-label text-[10px] font-bold uppercase"
    >
      Signal interval teesukundi. You are offline — reconnect to sync.
    </div>
  );
}

export function LegalFooterLinks() {
  return (
    <footer className="mt-auto pt-gutter-md pb-gutter-sm border-t-2 border-dashed border-ink-brown/40 flex flex-wrap items-center justify-center gap-x-3 gap-y-1 font-label text-[10px] font-bold uppercase text-muted-ink">
      <Link to="/privacy" className="underline">Privacy</Link>
      <Link to="/terms" className="underline">Terms</Link>
      <Link to="/rules" className="underline">Rules</Link>
      <Link to="/delete-account" className="underline text-poster-red">Delete Account</Link>
    </footer>
  );
}