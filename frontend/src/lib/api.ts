export interface Hero {
  id: string;
  slug: string;
  name: string;
  monogram: string;
  epithet: string;
  displayOrder: number;
  cutoutUrl: string | null;
  oathLine: string | null;
  oathMovie: string | null;
  chantLine: string | null;
  chantMovie: string | null;
  fanCount: number;
}

export interface HeroSummary {
  id: string;
  slug: string;
  name: string;
  monogram: string;
  epithet: string;
  displayOrder: number;
  oathLine: string | null;
  oathMovie: string | null;
}

export interface Badge {
  code: string;
  label: string;
  icon: string;
  earned: boolean;
  earnedAt: string | null;
}

export interface HistoryStub {
  battleId: string;
  opponentHandle: string;
  opponentHero: string;
  myScore: number;
  opponentScore: number;
  outcome: string;
}

export interface UserProfile {
  id: string;
  handle: string;
  avatarKey: string;
  accountType: 'guest' | 'saved';
  role?: string;
  countsForPublicRankings: boolean;
  canPublishPublic: boolean;
  selectedHero: HeroSummary | null;
  heroChangedAt: string | null;
  heroChangeAvailableAt: string | null;
  canChangeHero: boolean;
  xp: number;
  level: number;
  loyaltyTier: 'FAN' | 'DIE-HARD' | 'KATTAPPA';
  dailyStreak: number;
  stats: {
    battles: number;
    wins: number;
    accuracyPct: number;
    points: number;
  };
  badges: Badge[];
  recentBattles: HistoryStub[];
}

export interface PlayerCard {
  handle: string;
  heroId?: string;
  heroName: string;
  monogram: string;
  epithet: string;
  avatarKey: string;
  accountType: string;
  level: number;
  isBot: boolean;
}

export interface ScorePair {
  me: number;
  rival: number;
}

export interface QuestionPublic {
  id: string;
  category: string;
  prompt: string;
  options: { key: 'A' | 'B' | 'C' | 'D'; text: string }[];
  isTest: boolean;
}

export interface RoundAward {
  base: number;
  speedBonus: number;
  multiplier: number;
  total: number;
  isCorrect: boolean;
  responseMs: number;
}

export interface RoundRevealPayload {
  round: number;
  correctOption: string;
  choices: { me: string; rival: string };
  sameChoice: boolean;
  scores: ScorePair;
  roundAward: { me: RoundAward; rival: RoundAward };
  streak3: boolean;
  serverNow: string;
}

export interface RoundStripItem {
  round: number;
  points: number;
  status: 'correct' | 'wrong' | 'timeout';
}

export interface FinishedPayload {
  reason: 'completed' | 'tie_time' | 'draw' | 'forfeit' | 'cancelled' | string;
  winnerHandle: string | null;
  isWinner: boolean;
  isDraw: boolean;
  forfeitedByHandle?: string | null;
  isRanked: boolean;
  isBot: boolean;
  scores: ScorePair;
  correctCount: ScorePair;
  correctResponseMs: ScorePair;
  roundStrip: RoundStripItem[];
  serverNow: string;
}

export interface RematchView {
  meAccepted: boolean;
  rivalAccepted: boolean;
  declined: boolean;
  newBattleId?: string | null;
}

export interface BattleSnapshot {
  battleId: string;
  mode: string;
  isRanked: boolean;
  isBot: boolean;
  state: string;
  round: number;
  totalRounds: number;
  multiplier: number;
  me: PlayerCard;
  opponent: PlayerCard;
  scores: ScorePair;
  question?: QuestionPublic | null;
  roundStartedAt?: string | null;
  roundExpiresAt?: string | null;
  phaseEndsAt?: string | null;
  myChoice?: string;
  myChoiceSubmitted: boolean;
  rivalAnswered: boolean;
  opponentDisconnectGraceEnd?: string | null;
  lastReveal?: RoundRevealPayload | null;
  roundStrip: RoundStripItem[];
  result?: FinishedPayload | null;
  rematch?: RematchView | null;
  serverNow: string;
}

export interface InviteCreated {
  code: string;
  path: string;
  mode: string;
  status: string;
  expiresAt: string;
}

export interface InvitePreview {
  code: string;
  mode: string;
  status: 'pending' | 'accepted' | 'cancelled' | 'expired';
  expiresAt: string;
  battleId?: string | null;
  host: PlayerCard;
}

export class ApiError extends Error {
  status: number;
  code: string;
  details: Record<string, unknown>;

  constructor(status: number, code: string, message: string, details: Record<string, unknown> = {}) {
    super(message);
    this.name = 'ApiError';
    this.status = status;
    this.code = code;
    this.details = details;
  }
}

async function request<T>(path: string, init: RequestInit = {}): Promise<T> {
  const res = await fetch(path, {
    ...init,
    credentials: 'include',
    headers: {
      ...(init.body ? { 'Content-Type': 'application/json' } : {}),
      ...(init.headers ?? {}),
    },
  });

  const body = await res.json().catch(() => null);
  if (!res.ok) {
    const err = body?.error ?? {};
    throw new ApiError(
      res.status,
      err.code ?? `HTTP_${res.status}`,
      err.message ?? `Request failed (${res.status})`,
      err.details ?? {},
    );
  }
  return body as T;
}

export const api = {
  getHealth: () => request<{ status: string; service: string }>('/healthz'),
  pingPresence: () => request<{ onlineCount: number }>('/api/v1/presence', { method: 'POST' }),
  getReady: () => request<{ status: string; postgres: string; redis: string }>('/readyz'),
  listHeroes: () => request<{ heroes: Hero[] }>('/api/v1/heroes'),
  getMe: () => request<UserProfile>('/api/v1/me'),
  createGuest: (handle: string, heroId: string) =>
    request<{ user: { id: string } }>('/api/v1/auth/guest', {
      method: 'POST',
      body: JSON.stringify({ handle, heroId }),
    }),
  linkGoogle: (idToken: string) =>
    request<{ user: { id: string; accountType: string } }>('/api/v1/auth/google/link', {
      method: 'POST',
      body: JSON.stringify({ idToken }),
    }),
  loginGoogle: (idToken: string) =>
    request<{ user: { id: string; accountType: string } }>('/api/v1/auth/google/login', {
      method: 'POST',
      body: JSON.stringify({ idToken }),
    }),
  registerGoogle: (idToken: string, handle: string, heroId: string) =>
    request<{ user: { id: string; accountType: string } }>('/api/v1/auth/google/register', {
      method: 'POST',
      body: JSON.stringify({ idToken, handle, heroId }),
    }),
  logout: () => request<{ ok: boolean }>('/api/v1/auth/logout', { method: 'POST' }),
  updateMe: (patch: { handle?: string; avatarKey?: string }) =>
    request<UserProfile>('/api/v1/me', {
      method: 'PATCH',
      body: JSON.stringify(patch),
    }),
  changeHero: (heroId: string) =>
    request<UserProfile>('/api/v1/me/hero', {
      method: 'PUT',
      body: JSON.stringify({ heroId }),
    }),
  createInvite: (mode = 'quiz_1v1') =>
    request<InviteCreated>('/api/v1/invites', {
      method: 'POST',
      body: JSON.stringify({ mode }),
    }),
  getInvite: (code: string) => request<InvitePreview>(`/api/v1/invites/${encodeURIComponent(code)}`),
  acceptInvite: (code: string) =>
    request<{ battleId: string; isRanked: boolean; opponent: PlayerCard }>(
      `/api/v1/invites/${encodeURIComponent(code)}/accept`,
      { method: 'POST', body: JSON.stringify({}) },
    ),
  cancelInvite: (code: string) =>
    request<{ cancelled: boolean }>(`/api/v1/invites/${encodeURIComponent(code)}`, { method: 'DELETE' }),
  startBotBattle: () =>
    request<{ battleId: string; isBot: boolean; isRanked: boolean; opponent: PlayerCard }>('/api/v1/battles/bot', {
      method: 'POST',
      body: JSON.stringify({}),
    }),
  getBattleSnapshot: (battleId: string) =>
    request<BattleSnapshot>(`/api/v1/battles/${encodeURIComponent(battleId)}`),
  claimWin: (battleId: string) =>
    request<{ claimed: boolean; reason: string }>(`/api/v1/battles/${encodeURIComponent(battleId)}/claim-win`, {
      method: 'POST',
      body: JSON.stringify({}),
    }),
  requestRematch: (battleId: string, action: 'request' | 'accept' | 'decline' = 'request') =>
    request<RematchView>(`/api/v1/battles/${encodeURIComponent(battleId)}/rematch`, {
      method: 'POST',
      body: JSON.stringify({ action }),
    }),
  getHome: () => request<HomeResponse>('/api/v1/home'),
  getRankings: (tab: RankingsTab) => request<RankingsResponse>(`/api/v1/rankings?tab=${encodeURIComponent(tab)}`),
  getBattleResult: (battleId: string) =>
    request<BattleResultResponse>(`/api/v1/battles/${encodeURIComponent(battleId)}/result`),
  getMyBattles: (cursor = '', limit = 20) => {
    const q = new URLSearchParams({ limit: String(limit) });
    if (cursor) q.set('cursor', cursor);
    return request<HistoryResponse>(`/api/v1/me/battles?${q.toString()}`);
  },
  getDailyStatus: () => request<DailyStatus>('/api/v1/battles/daily/status'),
  startDaily: () => request<DailySessionResponse>('/api/v1/battles/daily/start', { method: 'POST', body: JSON.stringify({}) }),
  answerDaily: (attemptId: string, index: number, option: 'A' | 'B' | 'C' | 'D') =>
    request<DailySessionResponse>(`/api/v1/battles/daily/${encodeURIComponent(attemptId)}/answer`, {
      method: 'POST',
      body: JSON.stringify({ index, option }),
    }),};
export type RankingsTab = 'knowledge' | 'power' | 'weekly' | 'monthly' | 'players' | 'studio';

export interface HeroRankItem {
  rank: number;
  heroId: string;
  slug: string;
  name: string;
  monogram: string;
  epithet: string;
  displayOrder: number;
  chantLine?: string | null;
  chantMovie?: string | null;
  points: number;
  answeredCount: number;
  correctCount: number;
  accuracyPct: number | null;
  qualified: boolean;
  requiredAnswers: number;
}

export interface PlayerRankItem {
  rank: number;
  handle: string;
  avatarKey: string;
  heroName: string;
  heroMonogram: string;
  points: number;
  xp: number;
  level: number;
}

export interface RecentBattle {
  battleId: string;
  mode: string;
  isRanked: boolean;
  reason: string;
  aHandle: string;
  aHeroMonogram: string;
  aScore: number;
  bHandle: string;
  bHeroMonogram: string;
  bScore: number;
  winnerSide: 'A' | 'B' | 'DRAW';
  finishedAt: string;
}

export interface DailyStatus {
  istDate: string;
  nextResetAt: string;
  attemptId?: string | null;
  status: 'not_started' | 'active' | 'completed';
  completed: boolean;
  currentIndex: number;
  correctCount: number;
  streak: number;
  badgeEarned: boolean;
}

export interface HomeResponse {
  onlineCount: number;
  fanbaseWar: {
    weekStart: string;
    isEmpty: boolean;
    isPersonalized: boolean;
    rivalSource?: 'match_history' | 'weekly_leader' | 'global_top2';
    totalPoints: number;
    heroA: HeroRankItem | null;
    heroB: HeroRankItem | null;
  };
  top3Heroes: HeroRankItem[];
  recentBattles: RecentBattle[];
  topFans: PlayerRankItem[];
  daily: DailyStatus;
  serverNow: string;
}

export interface RankingsResponse {
  tab: string;
  periodKey: string;
  isEmpty: boolean;
  comingSoon?: boolean;
  heroes?: HeroRankItem[];
  players?: PlayerRankItem[];
  serverNow: string;
}

export interface PaginatedHistoryStub {
  battleId: string;
  mode: string;
  isRanked: boolean;
  isBot: boolean;
  opponentHandle: string;
  opponentHero: string;
  myHero: string;
  myScore: number;
  opponentScore: number;
  outcome: string;
  pointsCounted: boolean;
  capReason: string | null;
  xpAwarded: number;
  finishedAt: string;
}

export interface HistoryResponse {
  items: PaginatedHistoryStub[];
  nextCursor: string | null;
}

export interface AnswerReviewItem {
  round: number;
  category: string;
  film: string;
  isTest: boolean;
  prompt: string;
  options: { key: string; text: string }[];
  correctOption: string;
  multiplier: number;
  myChoice: string;
  rivalChoice: string;
  isCorrect: boolean;
  basePoints: number;
  speedBonus: number;
  pointsAwarded: number;
  responseMs: number;
}

export interface BattleResultResponse {
  battleId: string;
  mode: string;
  isRanked: boolean;
  isBot: boolean;
  finishReason: string;
  outcome: string;
  winnerHandle: string | null;
  me: {
    handle: string;
    avatarKey: string;
    heroName: string;
    heroMonogram: string;
    score: number;
    correctCount: number;
    correctResponseMs: number;
    isBot: boolean;
  };
  rival: {
    handle: string;
    avatarKey: string;
    heroName: string;
    heroMonogram: string;
    score: number;
    correctCount: number;
    correctResponseMs: number;
    isBot: boolean;
  };
  roundSum: number;
  pointsAwarded: number;
  pointsCounted: boolean;
  capReason: string | null;
  xpAwarded: number;
  badgesEarned: string[];
  shareImageUrl: string;
  rematchAccepted: boolean;
  rivalRematchAccepted: boolean;
  rematchDeclined: boolean;
  rematchBattleId: string | null;
  finishedAt: string;
  answerReview: AnswerReviewItem[];
}

export interface DailySessionResponse {
  attemptId: string;
  istDate: string;
  status: 'active' | 'completed';
  currentIndex: number;
  total: number;
  correctCount: number;
  streak: number;
  badgeUnlocked: boolean;
  zeroPoints: boolean;
  question?: {
    index: number;
    category: string;
    prompt: string;
    options: { key: 'A' | 'B' | 'C' | 'D'; text: string }[];
    isTest: boolean;
  } | null;
  answers: {
    index: number;
    chosenOption: string;
    correctOption: string;
    isCorrect: boolean;
    film: string;
  }[];
}