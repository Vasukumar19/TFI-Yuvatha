import type { HeroRankItem } from '../lib/api';

interface ArchSlotProps {
  monogram: string;
  bgClass?: string;
  size?: 'sm' | 'md' | 'lg';
  className?: string;
}

export function ArchSlot({
  monogram,
  bgClass = 'bg-cream',
  size = 'md',
  className = '',
}: ArchSlotProps) {
  const sizeCls =
    size === 'sm'
      ? 'h-12 pt-2 text-headline-sm'
      : size === 'lg'
        ? 'h-20 pt-3 text-display-lg'
        : 'h-16 pt-2 text-headline-md';
  return (
    <div
      className={`border-2 border-ink-brown rounded-t-full flex items-center justify-center overflow-hidden ${bgClass} ${sizeCls} ${className}`}
    >
      <span className="font-headline uppercase leading-none text-ink-brown truncate px-1">
        {monogram}
      </span>
    </div>
  );
}

interface ArchPodiumProps {
  heroes: HeroRankItem[];
  metric: 'knowledge' | 'points';
}

export function ArchPodium({ heroes, metric }: ArchPodiumProps) {
  const first = heroes[0];
  const second = heroes[1];
  const third = heroes[2];
  if (!first || !second || !third) return null;

  const renderMetric = (h: HeroRankItem) => {
    if (metric === 'knowledge') {
      return h.qualified && h.accuracyPct !== null
        ? `${h.accuracyPct}% ACC`
        : `${h.answeredCount}/${h.requiredAnswers}`;
    }
    return `${h.points} PTS`;
  };

  return (
    <section aria-label="Top 3 podium" className="grid grid-cols-3 gap-gutter-xs items-end pt-2">
      {/* #2 Left — Deep Teal */}
      <article className="bg-deep-teal text-on-deep-teal border-2 border-ink-brown ink-shadow-sm p-gutter-xs text-center flex flex-col gap-gutter-xs min-h-[158px] justify-between min-w-0">
        <span className="self-center bg-light-card text-ink-brown border border-ink-brown px-gutter-xs py-[1px] font-headline text-label-lg leading-none">
          #2
        </span>
        <ArchSlot monogram={second.monogram} size="sm" bgClass="bg-light-card" />
        <div className="min-w-0">
          <p className="font-headline text-[15px] uppercase leading-tight truncate">{second.name}</p>
          <p className="font-label text-[10px] font-bold uppercase tabular-nums opacity-95">
            {renderMetric(second)}
          </p>
        </div>
      </article>

      {/* #1 Center — Taller Mustard */}
      <article className="bg-mustard text-on-mustard border-[3px] border-ink-brown ink-shadow p-gutter-xs text-center flex flex-col gap-gutter-xs min-h-[192px] justify-between min-w-0">
        <span className="self-center bg-poster-red text-on-poster-red border-2 border-ink-brown px-gutter-sm py-[2px] font-headline text-headline-sm leading-none">
          #1
        </span>
        <ArchSlot monogram={first.monogram} size="md" bgClass="bg-light-card" />
        <div className="min-w-0">
          <p className="font-headline text-[18px] uppercase leading-tight truncate">{first.name}</p>
          <p className="font-label text-[11px] font-bold uppercase tabular-nums">
            {renderMetric(first)}
          </p>
        </div>
      </article>

      {/* #3 Right — Poster Red */}
      <article className="bg-poster-red text-on-poster-red border-2 border-ink-brown ink-shadow-sm p-gutter-xs text-center flex flex-col gap-gutter-xs min-h-[152px] justify-between min-w-0">
        <span className="self-center bg-light-card text-ink-brown border border-ink-brown px-gutter-xs py-[1px] font-headline text-label-lg leading-none">
          #3
        </span>
        <ArchSlot monogram={third.monogram} size="sm" bgClass="bg-light-card" />
        <div className="min-w-0">
          <p className="font-headline text-[15px] uppercase leading-tight truncate">{third.name}</p>
          <p className="font-label text-[10px] font-bold uppercase tabular-nums opacity-95">
            {renderMetric(third)}
          </p>
        </div>
      </article>
    </section>
  );
}