import { useState } from 'react';
import { PosterScreen } from '../../components/PosterScreen';
import { TicketCard } from '../../components/TicketCard';
import { StudioHeader } from '../../components/studio/StudioParts';
import { TalentPicker } from '../../components/studio/TalentPicker';

export function TalentBrowserPage() {
  const [budget, setBudget] = useState(100);
  return (
    <PosterScreen variant="cream" showNav>
      <StudioHeader title="TALENT CATALOG" badge="200+" backTo="/studio" backLabel="STUDIO" variant="ink" />
      <main className="flex-1 px-gutter-md py-gutter-md flex flex-col gap-gutter-sm">
        <TicketCard thick className="p-gutter-sm flex flex-col gap-2">
          <div className="flex items-center justify-between gap-2">
            <h1 className="font-headline text-headline-sm uppercase">TFI TALENT PICKER</h1>
            <label className="font-label text-[10px] font-bold uppercase flex items-center gap-1">
              <span>BUDGET</span>
              <input
                type="number"
                min={1}
                max={100}
                value={budget}
                onChange={(e) => setBudget(Math.max(1, Math.min(100, Number(e.target.value) || 100)))}
                className="w-14 min-h-[30px] bg-cream border-2 border-ink-brown px-1 text-center tabular-nums"
              />
            </label>
          </div>
          <p className="font-body text-[11px] text-muted-ink">
            Tier (1, 2, 3) is for filtering only and does not change game rules. Affordable options appear first.
          </p>
        </TicketCard>
        <TalentPicker budgetCoins={budget} />
      </main>
    </PosterScreen>
  );
}