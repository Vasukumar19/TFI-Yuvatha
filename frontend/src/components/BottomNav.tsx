import { NavLink } from 'react-router-dom';
import { BattleIcon, HomeIcon, RankingsIcon, StudioIcon, TicketIcon } from './Icons';

const items = [
  { to: '/', label: 'Home', Icon: HomeIcon, end: true },
  { to: '/heroes', label: 'Battle', Icon: BattleIcon, end: false },
  { to: '/studio', label: 'Studio', Icon: StudioIcon, end: false },
  { to: '/rankings', label: 'Rankings', Icon: RankingsIcon, end: false },
  { to: '/profile', label: 'Profile', Icon: TicketIcon, end: false },
];

export function BottomNav() {
  return (
    <nav
      aria-label="Main navigation"
      className="fixed bottom-0 left-1/2 -translate-x-1/2 w-full max-w-[390px] bg-light-card border-t-2 sm:border-x-2 border-ink-brown z-30"
    >
      <div className="grid grid-cols-5">
        {items.map(({ to, label, Icon, end }, idx) => (
          <NavLink
            key={to}
            to={to}
            end={end}
            className={({ isActive }) =>
              `min-h-[56px] flex flex-col items-center justify-center gap-gutter-xs py-gutter-xs ${
                idx < items.length - 1 ? 'border-r-2 border-ink-brown' : ''
              } ${
                isActive
                  ? 'bg-mustard text-on-mustard'
                  : 'bg-light-card text-ink-brown'
              }`
            }
          >
            <Icon className="w-5 h-5" />
            <span className="font-label text-[11px] font-bold uppercase tracking-wide leading-none">
              {label}
            </span>
          </NavLink>
        ))}
      </div>
    </nav>
  );
}