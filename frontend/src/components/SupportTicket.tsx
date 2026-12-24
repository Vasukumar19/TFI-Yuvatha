import { TicketCard } from './TicketCard';

const DEFAULT_COFFEE_URL = 'https://buymeacoffee.com/kitkat19';

export function getSafeCoffeeUrl(): string | null {
  const raw = (import.meta.env.VITE_BUY_ME_A_COFFEE_URL ?? DEFAULT_COFFEE_URL).trim();
  if (!raw || raw.toLowerCase() === 'off') return null;
  try {
    const parsed = new URL(raw);
    if (parsed.protocol !== 'https:') return null;
    return parsed.toString();
  } catch {
    return null;
  }
}

export function SupportBadgeLink() {
  const href = getSafeCoffeeUrl();
  if (!href) return null;

  return (
    <a
      href={href}
      target="_blank"
      rel="noopener noreferrer"
      aria-label="Buy me a coffee"
      className="inline-flex items-center gap-1 bg-light-card text-ink-brown border-2 border-ink-brown px-2 py-[2px] ink-shadow-sm font-label text-[10px] font-bold uppercase shrink-0 active:translate-x-[1px] active:translate-y-[1px]"
    >
      <span aria-hidden="true">☕</span>
      <span>COFFEE</span>
    </a>
  );
}

export function SupportTicket() {
  const href = getSafeCoffeeUrl();
  if (!href) return null;

  return (
    <TicketCard bgClass="bg-cream text-ink-brown" className="p-gutter-md flex flex-col gap-gutter-xs">
      <div className="flex items-center justify-between gap-2">
        <h2 className="font-headline text-headline-sm uppercase leading-none">
          BUY THE PRODUCERS A COFFEE
        </h2>
        <span className="bg-ink-brown text-mustard px-gutter-xs py-[2px] font-label text-[9px] font-bold uppercase shrink-0">
          NO ADS
        </span>
      </div>
      <p className="font-body text-[12px] text-muted-ink leading-snug">
        Free to play, zero ads. If TFI Yuvatha made you smile, drop a coffee to help keep the servers running!
      </p>
      <a
        href={href}
        target="_blank"
        rel="noopener noreferrer"
        className="mt-1 min-h-[44px] w-full bg-mustard text-on-mustard border-2 border-ink-brown ink-shadow-sm font-headline text-label-lg uppercase inline-flex items-center justify-center gap-2 active:translate-x-[1px] active:translate-y-[1px]"
      >
        <span aria-hidden="true">☕</span>
        <span>BUY ME A COFFEE</span>
      </a>
    </TicketCard>
  );
}
