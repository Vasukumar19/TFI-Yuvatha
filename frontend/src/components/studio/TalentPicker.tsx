import { useQuery } from '@tanstack/react-query';
import { useDeferredValue, useMemo, useState } from 'react';
import { adminApi, type TalentItem, type TalentRole } from '../../lib/adminApi';

const ROLES: { key: '' | TalentRole; label: string }[] = [
  { key: '', label: 'ALL' },
  { key: 'HERO', label: 'HERO' },
  { key: 'HEROINE', label: 'HEROINE' },
  { key: 'VILLAIN', label: 'VILLAIN' },
  { key: 'DIRECTOR', label: 'DIRECTOR' },
  { key: 'MUSIC', label: 'MUSIC' },
  { key: 'COMEDIAN', label: 'COMEDIAN' },
  { key: 'SUPPORTING', label: 'SUPPORT' },
];

export function TalentPicker({
  budgetCoins = 100,
  selectedIds = [],
  excludedIds = [],
  excludedNames = [],
  fixedRole,
  allowOverBudget = false,
  onSelect,
}: {
  budgetCoins?: number;
  selectedIds?: string[];
  excludedIds?: string[];
  excludedNames?: string[];
  fixedRole?: TalentRole;
  allowOverBudget?: boolean;
  onSelect?: (item: TalentItem) => void;
}) {
  const [search, setSearch] = useState('');
  const [role, setRole] = useState<'' | TalentRole>(fixedRole ?? '');
  const [tier, setTier] = useState<0 | 1 | 2 | 3>(0);
  const [sort, setSort] = useState<'affordable' | 'price_asc' | 'price_desc' | 'name_asc'>('affordable');
  const deferredSearch = useDeferredValue(search);

  const activeRole = fixedRole ?? role;
  const exNameSet = useMemo(() => new Set(excludedNames.map((n) => n.trim().toLowerCase())), [excludedNames]);

  const q = useQuery({
    queryKey: ['publicTalent'],
    queryFn: () => adminApi.listPublicTalent({}),
    staleTime: 5 * 60_000,
  });

  const filtered = useMemo(() => {
    const raw = q.data?.items ?? [];
    const term = deferredSearch.trim().toLowerCase();
    const list = raw.filter((item) => {
      if (activeRole && item.role !== activeRole) return false;
      if (tier && item.tier !== tier) return false;
      if (term && !item.name.toLowerCase().includes(term)) return false;
      return true;
    });
    return [...list].sort((a, b) => {
      if (sort === 'affordable') {
        const aa = a.coinCost <= budgetCoins ? 0 : 1;
        const ba = b.coinCost <= budgetCoins ? 0 : 1;
        if (aa !== ba) return aa - ba;
        return a.coinCost - b.coinCost || a.name.localeCompare(b.name);
      }
      if (sort === 'price_asc') return a.coinCost - b.coinCost || a.name.localeCompare(b.name);
      if (sort === 'price_desc') return b.coinCost - a.coinCost || a.name.localeCompare(b.name);
      return a.name.localeCompare(b.name);
    });
  }, [q.data?.items, deferredSearch, activeRole, tier, sort, budgetCoins]);

  return (
    <div className="flex flex-col gap-gutter-xs">
      <div className="flex gap-gutter-xs">
        <input
          type="search"
          value={search}
          onChange={(e) => setSearch(e.target.value)}
          placeholder={fixedRole ? `Search ${fixedRole.toLowerCase()}...` : 'Search name (200+ talent)...'}
          className="flex-1 min-w-0 min-h-[42px] bg-light-card border-2 border-ink-brown px-2 font-body text-body-md"
        />
        <select
          aria-label="Sort talent"
          value={sort}
          onChange={(e) => setSort(e.target.value as typeof sort)}
          className="min-h-[42px] bg-light-card border-2 border-ink-brown px-1.5 font-label text-[10px] font-bold uppercase shrink-0"
        >
          <option value="affordable">Affordable</option>
          <option value="price_asc">Low → High</option>
          <option value="price_desc">High → Low</option>
          <option value="name_asc">Name A–Z</option>
        </select>
      </div>

      {!fixedRole && (
        <div className="flex gap-1 overflow-x-auto pb-1">
          {ROLES.map((r) => (
            <button
              key={r.key || 'all'}
              type="button"
              onClick={() => setRole(r.key)}
              className={`px-2 py-1 border-2 border-ink-brown font-label text-[10px] font-bold uppercase shrink-0 ${
                role === r.key ? 'bg-ink-brown text-light-card' : 'bg-light-card text-ink-brown'
              }`}
            >
              {r.label}
            </button>
          ))}
        </div>
      )}

      <div className="grid grid-cols-4 gap-1">
        {([0, 1, 2, 3] as const).map((t) => (
          <button
            key={t}
            type="button"
            onClick={() => setTier(t)}
            className={`min-h-[34px] border-2 border-ink-brown font-label text-[10px] font-bold uppercase ${
              tier === t ? 'bg-mustard text-on-mustard' : 'bg-cream text-ink-brown'
            }`}
          >
            {t === 0 ? 'ALL TIERS' : `TIER ${t}`}
          </button>
        ))}
      </div>

      <p className="font-label text-[10px] font-bold uppercase text-muted-ink tabular-nums">
        {q.isLoading ? 'LOADING...' : `${filtered.length} MATCHING • BUDGET ${budgetCoins} COINS`}
      </p>

      <div className="flex flex-col gap-1.5 max-h-[52vh] overflow-y-auto pr-0.5">
        {filtered.map((item) => {
          const affordable = allowOverBudget || item.coinCost <= budgetCoins;
          const picked = selectedIds.includes(item.id);
          const taken = !picked && (excludedIds.includes(item.id) || exNameSet.has(item.name.trim().toLowerCase()));
          const disabled = Boolean(onSelect && (taken || (!affordable && !picked)));
          return (
            <button
              key={item.id}
              type="button"
              disabled={disabled}
              onClick={() => onSelect?.(item)}
              style={{ contentVisibility: 'auto', containIntrinsicSize: '52px' }}
              className={`w-full text-left border-2 border-ink-brown px-2.5 py-2 flex items-center justify-between gap-2 ${
                picked
                  ? 'bg-mustard text-on-mustard'
                  : taken
                    ? 'bg-cream text-muted-ink opacity-50 line-through'
                    : affordable
                      ? 'bg-light-card text-ink-brown'
                      : 'bg-cream text-muted-ink opacity-65'
              }`}
            >
              <div className="min-w-0 flex-1">
                <p className="font-headline text-[16px] uppercase leading-tight truncate">{item.name}</p>
                <p className="font-label text-[9px] font-bold uppercase text-muted-ink">
                  {item.role} • T{item.tier}{taken ? ' • TAKEN' : !affordable ? ' • OVER BUDGET' : ''}
                </p>
              </div>
              <span className="bg-ink-brown text-light-card px-2 py-0.5 font-headline text-[15px] tabular-nums shrink-0">
                {item.coinCost}
              </span>
            </button>
          );
        })}
        {!q.isLoading && filtered.length === 0 && (
          <div className="bg-light-card border-2 border-ink-brown p-gutter-md text-center font-body text-[12px] text-muted-ink">
            No matching active talent found.
          </div>
        )}
      </div>
    </div>
  );
}