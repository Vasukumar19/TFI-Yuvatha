import { useQueryClient } from '@tanstack/react-query';
import { Suspense, lazy, useEffect } from 'react';
import { Route, Routes, useLocation } from 'react-router-dom';
import { api } from './lib/api';
import { BattlePage } from './pages/BattlePage';
import { DailyRoundPage } from './pages/DailyRoundPage';
import { HeroSelectPage } from './pages/HeroSelectPage';
import { HomePage } from './pages/HomePage';
import { InviteJoinPage } from './pages/InviteJoinPage';
import { MatchmakingPage } from './pages/MatchmakingPage';
import { ProfilePage } from './pages/ProfilePage';
import { RankingsPage } from './pages/RankingsPage';
import { ResultPage } from './pages/ResultPage';

const AdminPage = lazy(() => import('./pages/admin/AdminPage').then((m) => ({ default: m.AdminPage })));
const AdminModerationPage = lazy(() => import('./pages/studio/AdminModerationPage').then((m) => ({ default: m.AdminModerationPage })));
const TalentBrowserPage = lazy(() => import('./pages/studio/TalentBrowserPage').then((m) => ({ default: m.TalentBrowserPage })));
const CreateDialoguePage = lazy(() => import('./pages/studio/CreateDialoguePage').then((m) => ({ default: m.CreateDialoguePage })));
const CreateReleaseClashPage = lazy(() => import('./pages/studio/CreateReleaseClashPage').then((m) => ({ default: m.CreateReleaseClashPage })));
const DreamCastPage = lazy(() => import('./pages/studio/DreamCastPage').then((m) => ({ default: m.DreamCastPage })));
const MovieBuzzPage = lazy(() => import('./pages/studio/MovieBuzzPage').then((m) => ({ default: m.MovieBuzzPage })));
const FanbaseDraftPage = lazy(() => import('./pages/studio/FanbaseDraftPage').then((m) => ({ default: m.FanbaseDraftPage })));
const ReleaseClashPage = lazy(() => import('./pages/studio/ReleaseClashPage').then((m) => ({ default: m.ReleaseClashPage })));
const CreateFanCourtPage = lazy(() => import('./pages/studio/CreateFanCourtPage').then((m) => ({ default: m.CreateFanCourtPage })));
const CreateFlopDoctorPage = lazy(() => import('./pages/studio/CreateFlopDoctorPage').then((m) => ({ default: m.CreateFlopDoctorPage })));
const CreateMultiversePage = lazy(() => import('./pages/studio/CreateMultiversePage').then((m) => ({ default: m.CreateMultiversePage })));
const DialogueFactoryPage = lazy(() => import('./pages/studio/DialogueFactoryPage').then((m) => ({ default: m.DialogueFactoryPage })));
const FanCourtPage = lazy(() => import('./pages/studio/FanCourtPage').then((m) => ({ default: m.FanCourtPage })));
const FlopDoctorPage = lazy(() => import('./pages/studio/FlopDoctorPage').then((m) => ({ default: m.FlopDoctorPage })));
const FriendsPage = lazy(() => import('./pages/studio/FriendsPage').then((m) => ({ default: m.FriendsPage })));
const FriendJoinPage = lazy(() => import('./pages/studio/FriendsPage').then((m) => ({ default: m.FriendJoinPage })));
const MultiversePage = lazy(() => import('./pages/studio/MultiversePage').then((m) => ({ default: m.MultiversePage })));
const StudioCreationDetailPage = lazy(() => import('./pages/studio/StudioCreationDetailPage').then((m) => ({ default: m.StudioCreationDetailPage })));
const StudioHomePage = lazy(() => import('./pages/studio/StudioHomePage').then((m) => ({ default: m.StudioHomePage })));
const PrivacyPage = lazy(() => import('./pages/LegalPages').then((m) => ({ default: m.PrivacyPage })));
const TermsPage = lazy(() => import('./pages/LegalPages').then((m) => ({ default: m.TermsPage })));
const CommunityRulesPage = lazy(() => import('./pages/LegalPages').then((m) => ({ default: m.CommunityRulesPage })));
const DeleteAccountPage = lazy(() => import('./pages/LegalPages').then((m) => ({ default: m.DeleteAccountPage })));

function PresenceHeartbeat() {
  const qc = useQueryClient();
  useEffect(() => {
    let active = true;
    const ping = () => {
      if (document.hidden) return;
      api
        .pingPresence()
        .then((res) => {
          if (active && typeof res.onlineCount === 'number') {
            qc.setQueryData(['onlineCount'], res.onlineCount);
          }
        })
        .catch(() => undefined);
    };
    ping();
    const id = window.setInterval(ping, 45_000);
    const onVis = () => {
      if (!document.hidden) ping();
    };
    document.addEventListener('visibilitychange', onVis);
    return () => {
      active = false;
      window.clearInterval(id);
      document.removeEventListener('visibilitychange', onVis);
    };
  }, [qc]);
  return null;
}

function ScrollToTop() {
  const { pathname } = useLocation();
  useEffect(() => {
    window.scrollTo(0, 0);
  }, [pathname]);
  return null;
}

function RouteFallback() {
  return (
    <div className="min-h-screen bg-cream flex items-center justify-center p-6">
      <p className="font-headline text-headline-sm uppercase text-ink-brown border-2 border-ink-brown bg-mustard px-4 py-2 ink-shadow-sm">
        LOADING...
      </p>
    </div>
  );
}

export function App() {
  return (
    <>
      <ScrollToTop />
      <PresenceHeartbeat />
      <Suspense fallback={<RouteFallback />}>
        <Routes>
          <Route path="/" element={<HomePage />} />
          <Route path="/heroes" element={<HeroSelectPage />} />
          <Route path="/matchmaking" element={<MatchmakingPage />} />
          <Route path="/show/:code" element={<InviteJoinPage />} />
          <Route path="/battle/:battleId" element={<BattlePage />} />
          <Route path="/battle/:battleId/result" element={<ResultPage />} />
          <Route path="/daily" element={<DailyRoundPage />} />
          <Route path="/profile" element={<ProfilePage />} />
          <Route path="/rankings" element={<RankingsPage />} />

          <Route path="/studio" element={<StudioHomePage />} />
          <Route path="/studio/creations/:id" element={<StudioCreationDetailPage />} />
          <Route path="/studio/dialogue-factory" element={<DialogueFactoryPage />} />
          <Route path="/studio/dialogue-factory/new" element={<CreateDialoguePage />} />
          <Route path="/studio/multiverse" element={<MultiversePage />} />
          <Route path="/studio/multiverse/new" element={<CreateMultiversePage />} />
          <Route path="/studio/flop-doctor" element={<FlopDoctorPage />} />
          <Route path="/studio/flop-doctor/new" element={<CreateFlopDoctorPage />} />
          <Route path="/studio/fan-court" element={<FanCourtPage />} />
          <Route path="/studio/fan-court/new" element={<CreateFanCourtPage />} />
          <Route path="/studio/buzz" element={<MovieBuzzPage />} />
          <Route path="/studio/buzz/:movieId" element={<MovieBuzzPage />} />
          <Route path="/studio/dream-cast" element={<DreamCastPage />} />
          <Route path="/studio/draft" element={<FanbaseDraftPage />} />
          <Route path="/studio/draft/:id" element={<FanbaseDraftPage />} />
          <Route path="/studio/draft/join/:code" element={<FanbaseDraftPage />} />
          <Route path="/studio/release-clash" element={<ReleaseClashPage />} />
          <Route path="/studio/release-clash/new" element={<CreateReleaseClashPage />} />

          <Route path="/friends" element={<FriendsPage />} />
          <Route path="/friends/join/:code" element={<FriendJoinPage />} />
          <Route path="/studio/talent" element={<TalentBrowserPage />} />
          <Route path="/admin" element={<AdminPage />} />
          <Route path="/admin/moderation" element={<AdminModerationPage />} />
          <Route path="/privacy" element={<PrivacyPage />} />
          <Route path="/terms" element={<TermsPage />} />
          <Route path="/rules" element={<CommunityRulesPage />} />
          <Route path="/delete-account" element={<DeleteAccountPage />} />

          <Route path="*" element={<HomePage />} />
        </Routes>
      </Suspense>
    </>
  );
}
