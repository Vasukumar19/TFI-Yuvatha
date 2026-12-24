import { useEffect } from 'react';
import { Route, Routes, useLocation } from 'react-router-dom';
import { BattlePage } from './pages/BattlePage';
import { DailyRoundPage } from './pages/DailyRoundPage';
import { HeroSelectPage } from './pages/HeroSelectPage';
import { HomePage } from './pages/HomePage';
import { CommunityRulesPage, DeleteAccountPage, PrivacyPage, TermsPage } from './pages/LegalPages';
import { InviteJoinPage } from './pages/InviteJoinPage';
import { MatchmakingPage } from './pages/MatchmakingPage';
import { ProfilePage } from './pages/ProfilePage';
import { RankingsPage } from './pages/RankingsPage';
import { ResultPage } from './pages/ResultPage';
import { AdminPage } from './pages/admin/AdminPage';
import { AdminModerationPage } from './pages/studio/AdminModerationPage';
import { TalentBrowserPage } from './pages/studio/TalentBrowserPage';
import { CreateDialoguePage } from './pages/studio/CreateDialoguePage';
import { CreateReleaseClashPage } from './pages/studio/CreateReleaseClashPage';
import { DreamCastPage } from './pages/studio/DreamCastPage';
import { FanbaseDraftPage } from './pages/studio/FanbaseDraftPage';
import { ReleaseClashPage } from './pages/studio/ReleaseClashPage';
import { CreateFanCourtPage } from './pages/studio/CreateFanCourtPage';
import { CreateFlopDoctorPage } from './pages/studio/CreateFlopDoctorPage';
import { CreateMultiversePage } from './pages/studio/CreateMultiversePage';
import { DialogueFactoryPage } from './pages/studio/DialogueFactoryPage';
import { FanCourtPage } from './pages/studio/FanCourtPage';
import { FlopDoctorPage } from './pages/studio/FlopDoctorPage';
import { FriendJoinPage, FriendsPage } from './pages/studio/FriendsPage';
import { MultiversePage } from './pages/studio/MultiversePage';
import { StudioCreationDetailPage } from './pages/studio/StudioCreationDetailPage';
import { StudioHomePage } from './pages/studio/StudioHomePage';

function ScrollToTop() {
  const { pathname } = useLocation();
  useEffect(() => {
    window.scrollTo(0, 0);
  }, [pathname]);
  return null;
}

export function App() {
  return (
    <>
      <ScrollToTop />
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
    </>
  );
}