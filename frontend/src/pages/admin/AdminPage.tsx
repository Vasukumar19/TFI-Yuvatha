import { useQuery } from '@tanstack/react-query';
import { useState } from 'react';
import { Link } from 'react-router-dom';
import { PosterScreen } from '../../components/PosterScreen';
import { TicketCard } from '../../components/TicketCard';
import { StudioHeader } from '../../components/studio/StudioParts';
import { api, ApiError } from '../../lib/api';
import { BuzzTab } from './AdminBuzzTab';
import { FeedbackTab } from './AdminFeedbackTab';
import { QuestionsTab, StudioTab } from './AdminQuestionsStudioTabs';
import { HeroesTab, TalentTab } from './AdminTalentHeroesTabs';
import { AuditTab, DialoguesTab, UsersTab } from './AdminUsersDialoguesAuditTabs';

type Tab = 'talent' | 'heroes' | 'questions' | 'studio' | 'buzz' | 'users' | 'dialogues' | 'feedback' | 'audit';

const TABS: { key: Tab; label: string }[] = [
  { key: 'talent', label: 'TALENT' },
  { key: 'heroes', label: 'HEROES' },
  { key: 'questions', label: 'QUIZ' },
  { key: 'studio', label: 'STUDIO' },
  { key: 'buzz', label: 'BUZZ' },
  { key: 'users', label: 'USERS' },
  { key: 'dialogues', label: 'LINES' },
  { key: 'feedback', label: 'FEEDBACK' },
  { key: 'audit', label: 'AUDIT' },
];

export function AdminPage() {
  const [tab, setTab] = useState<Tab>('talent');
  const meQ = useQuery({
    queryKey: ['me'],
    queryFn: api.getMe,
    retry: (c, e) => !(e instanceof ApiError && e.status === 401) && c < 1,
  });

  const isAdmin = meQ.data?.role === 'admin';

  return (
    <PosterScreen variant="cream" showNav>
      <StudioHeader title="ADMIN CONTROL" badge="DB LOCK" backTo="/studio" backLabel="STUDIO" variant="ink" />

      <main className="flex-1 px-gutter-sm py-gutter-md flex flex-col gap-gutter-sm">
        {meQ.isLoading && (
          <TicketCard className="p-gutter-lg text-center font-label text-[11px] uppercase">CHECKING ACCESS...</TicketCard>
        )}

        {!meQ.isLoading && !isAdmin && (
          <TicketCard thick className="p-gutter-lg text-center flex flex-col gap-gutter-sm">
            <h1 className="font-headline text-headline-md uppercase text-poster-red">ADMIN ONLY</h1>
            <p className="font-body text-body-md text-muted-ink">
              Admin privileges are checked strictly on the server from PostgreSQL and cannot be granted from the app.
            </p>
            <Link to="/" className="min-h-[44px] bg-mustard text-on-mustard border-2 border-ink-brown font-label text-[11px] font-bold uppercase inline-flex items-center justify-center">
              GO HOME
            </Link>
          </TicketCard>
        )}

        {isAdmin && (
          <>
            <nav aria-label="Admin sections" className="flex gap-1 overflow-x-auto pb-1">
              {TABS.map((t) => (
                <button
                  key={t.key}
                  type="button"
                  onClick={() => setTab(t.key)}
                  className={`min-h-[36px] px-2.5 border-2 border-ink-brown font-label text-[10px] font-bold uppercase shrink-0 ${
                    tab === t.key ? 'bg-poster-red text-on-poster-red' : 'bg-light-card text-ink-brown'
                  }`}
                >
                  {t.label}
                </button>
              ))}
            </nav>

            {tab === 'talent' && <TalentTab />}
            {tab === 'heroes' && <HeroesTab />}
            {tab === 'questions' && <QuestionsTab />}
            {tab === 'studio' && <StudioTab />}
            {tab === 'buzz' && <BuzzTab />}
            {tab === 'users' && <UsersTab />}
            {tab === 'dialogues' && <DialoguesTab />}
            {tab === 'feedback' && <FeedbackTab />}
            {tab === 'audit' && <AuditTab />}
          </>
        )}
      </main>
    </PosterScreen>
  );
}