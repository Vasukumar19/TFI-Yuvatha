import { ApiError } from './api';

export type TalentRole = 'HERO' | 'HEROINE' | 'VILLAIN' | 'DIRECTOR' | 'MUSIC' | 'COMEDIAN' | 'SUPPORTING';

export interface TalentItem {
  id: string;
  name: string;
  role: TalentRole;
  coinCost: number;
  tier: 1 | 2 | 3;
  active: boolean;
  editedByAdmin: boolean;
  updatedAt: string;
}

export interface HeroAdminItem {
  id: string;
  slug: string;
  name: string;
  monogram: string;
  epithet: string;
  displayOrder: number;
  accentColor: string;
  oathLine: string | null;
  oathMovie: string | null;
  chantLine: string | null;
  chantMovie: string | null;
  active: boolean;
}

export interface QuestionAdminItem {
  id: string;
  prompt: string;
  optionA: string;
  optionB: string;
  optionC: string;
  optionD: string;
  correctOption: 'A' | 'B' | 'C' | 'D';
  film: string;
  category: string;
  difficultyLabel: 'EASY' | 'MEDIUM' | 'HARD' | 'EXTREME' | null;
  difficulty: 1 | 2 | 3;
  sourceLink: string;
  isTest: boolean;
  status: 'unapproved' | 'active' | 'disabled';
  createdAt: string;
}

export interface StudioCommentAdmin {
  id: string;
  chipKey: string;
  handle: string;
  hidden: boolean;
  createdAt: string;
}

export interface StudioCreationAdmin {
  id: string;
  type: string;
  title: string;
  visibility: string;
  status: string;
  creatorHandle: string;
  voteCount: number;
  reportCount: number;
  detail: Record<string, unknown>;
  comments: StudioCommentAdmin[];
  createdAt: string;
}

export interface UserAdminItem {
  id: string;
  handle: string;
  accountType: string;
  role: string;
  status: 'active' | 'suspended';
  xp: number;
  battlePoints: number;
  studioPoints: number;
  heroName: string;
  createdAt: string;
}

export interface DialogueAdminItem {
  key: string;
  text: string;
  movie: string | null;
  description: string;
  updatedAt: string;
}

export type MovieBuzzStatus = 'pending' | 'approved' | 'hidden' | 'rejected';
export type MovieBuzzVote = 'interested' | 'not_interested' | 'none';

export interface MovieBuzzItem {
  id: string;
  title: string;
  releaseLabel: string;
  leadTag: string | null;
  pitch: string | null;
  submittedBy: string;
  status: MovieBuzzStatus;
  interestedCount: number;
  notInterestedCount: number;
  netScore: number;
  myVote: '' | 'interested' | 'not_interested';
  createdAt: string;
  approvedAt: string | null;
}

export type FeedbackCategory = 'bug' | 'idea' | 'question_fix' | 'other';
export type FeedbackStatus = 'new' | 'read' | 'done' | 'dismissed';

export interface FeedbackItem {
  id: string;
  userHandle: string;
  accountType: string;
  category: FeedbackCategory;
  message: string;
  pagePath: string | null;
  status: FeedbackStatus;
  adminNote: string | null;
  createdAt: string;
  updatedAt: string;
}

export interface AuditLogItem {
  id: string;
  adminHandle: string;
  action: string;
  entityType: string;
  entityId: string;
  oldValue: unknown;
  newValue: unknown;
  reason: string | null;
  createdAt: string;
}

export interface ImportReport {
  added: number;
  updated: number;
  skipped: number;
  errors: { line: number; message: string }[];
}

async function req<T>(path: string, init: RequestInit = {}): Promise<T> {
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
    throw new ApiError(res.status, err.code ?? `HTTP_${res.status}`, err.message ?? `Request failed (${res.status})`, err.details ?? {});
  }
  return body as T;
}

export const adminApi = {
  // Public
  listPublicTalent: (params: { role?: string; tier?: number; search?: string; sort?: string; budget?: number } = {}) => {
    const q = new URLSearchParams();
    if (params.role) q.set('role', params.role);
    if (params.tier) q.set('tier', String(params.tier));
    if (params.search) q.set('search', params.search);
    if (params.sort) q.set('sort', params.sort);
    if (params.budget) q.set('budget', String(params.budget));
    const qs = q.toString();
    return req<{ items: TalentItem[]; total: number }>(`/api/v1/talent${qs ? `?${qs}` : ''}`);
  },
  getLiveDialogues: () => req<{ dialogues: Record<string, { text: string; movie: string | null }> }>('/api/v1/dialogues'),
  listQuestionCategories: () => req<{ items: { code: string; label: string; displayOrder: number; active: boolean }[] }>('/api/v1/question-categories'),

  // Talent
  listTalent: () => req<{ items: TalentItem[]; total: number }>('/api/v1/admin/talent'),
  createTalent: (b: { name: string; role: TalentRole; coinCost: number; tier: number; reason?: string }) =>
    req<TalentItem>('/api/v1/admin/talent', { method: 'POST', body: JSON.stringify(b) }),
  updateTalent: (id: string, b: { name: string; role: TalentRole; coinCost: number; tier: number; reason?: string }) =>
    req<TalentItem>(`/api/v1/admin/talent/${id}`, { method: 'PATCH', body: JSON.stringify(b) }),
  setTalentActive: (id: string, active: boolean, reason = '') =>
    req<TalentItem>(`/api/v1/admin/talent/${id}/active`, { method: 'POST', body: JSON.stringify({ active, reason }) }),
  importTalentCSV: (csv: string, overwrite: boolean, confirmed: boolean, reason = '') =>
    req<ImportReport>('/api/v1/admin/talent/import', { method: 'POST', body: JSON.stringify({ csv, overwrite, confirmed, reason }) }),

  // Heroes
  listHeroes: () => req<{ items: HeroAdminItem[] }>('/api/v1/admin/heroes'),
  createHero: (b: Partial<HeroAdminItem> & { reason?: string }) =>
    req<HeroAdminItem>('/api/v1/admin/heroes', { method: 'POST', body: JSON.stringify(b) }),
  updateHero: (id: string, b: Partial<HeroAdminItem> & { reason?: string }) =>
    req<HeroAdminItem>(`/api/v1/admin/heroes/${id}`, { method: 'PATCH', body: JSON.stringify(b) }),

  // Questions
  listQuestions: (search = '', category = '', status = '') => {
    const q = new URLSearchParams();
    if (search) q.set('search', search);
    if (category) q.set('category', category);
    if (status) q.set('status', status);
    return req<{ items: QuestionAdminItem[] }>(`/api/v1/admin/questions?${q.toString()}`);
  },
  createQuestion: (b: Partial<QuestionAdminItem> & { reason?: string }) =>
    req<QuestionAdminItem>('/api/v1/admin/questions', { method: 'POST', body: JSON.stringify(b) }),
  updateQuestion: (id: string, b: Partial<QuestionAdminItem> & { reason?: string }) =>
    req<QuestionAdminItem>(`/api/v1/admin/questions/${id}`, { method: 'PATCH', body: JSON.stringify(b) }),
  setQuestionStatus: (id: string, status: 'unapproved' | 'active' | 'disabled', reason = '') =>
    req<QuestionAdminItem>(`/api/v1/admin/questions/${id}/status`, { method: 'POST', body: JSON.stringify({ status, reason }) }),
  importQuestionsCSV: (csv: string, overwrite: boolean, confirmed: boolean, reason = '') =>
    req<ImportReport>('/api/v1/admin/questions/import', { method: 'POST', body: JSON.stringify({ csv, overwrite, confirmed, reason }) }),

  // Studio
  listStudio: () => req<{ items: StudioCreationAdmin[] }>('/api/v1/admin/studio/creations'),
  updateStudio: (id: string, b: Record<string, unknown>) =>
    req<{ ok: boolean }>(`/api/v1/admin/studio/creations/${id}`, { method: 'PATCH', body: JSON.stringify(b) }),
  setStudioStatus: (id: string, status: string, reason = '') =>
    req<{ ok: boolean }>(`/api/v1/admin/studio/creations/${id}/status`, { method: 'POST', body: JSON.stringify({ status, reason }) }),
  setCommentHidden: (id: string, hidden: boolean, reason = '') =>
    req<{ ok: boolean }>(`/api/v1/admin/studio/comments/${id}/hide`, { method: 'POST', body: JSON.stringify({ hidden, reason }) }),

  // Users
  listUsers: (search = '') => req<{ items: UserAdminItem[] }>(`/api/v1/admin/users?search=${encodeURIComponent(search)}`),
  setUserStatus: (id: string, status: 'active' | 'suspended', reason = '') =>
    req<{ ok: boolean }>(`/api/v1/admin/users/${id}/status`, { method: 'POST', body: JSON.stringify({ status, reason }) }),
  addLedgerAdjustment: (id: string, points: number, target: 'studio' | 'battle', reason: string) =>
    req<{ ok: boolean }>(`/api/v1/admin/users/${id}/ledger-adjustment`, { method: 'POST', body: JSON.stringify({ points, target, reason }) }),

  // Dialogues
  listDialogues: () => req<{ items: DialogueAdminItem[] }>('/api/v1/admin/dialogues'),
  updateDialogue: (key: string, text: string, movie: string | null, reason = '') =>
    req<DialogueAdminItem>(`/api/v1/admin/dialogues/${encodeURIComponent(key)}`, { method: 'PATCH', body: JSON.stringify({ text, movie, reason }) }),

  // Movie Buzz
  listMovieBuzz: (sort: 'ranked' | 'newest' = 'ranked') =>
    req<{ items: MovieBuzzItem[] }>(`/api/v1/buzz?sort=${sort}`),
  getMovieBuzz: (id: string) =>
    req<MovieBuzzItem>(`/api/v1/buzz/${encodeURIComponent(id)}`),
  submitMovieBuzz: (b: { title: string; releaseLabel: string; leadTag?: string; pitch?: string }) =>
    req<MovieBuzzItem>('/api/v1/buzz', { method: 'POST', body: JSON.stringify(b) }),
  voteMovieBuzz: (id: string, vote: MovieBuzzVote) =>
    req<MovieBuzzItem>(`/api/v1/buzz/${id}/vote`, { method: 'POST', body: JSON.stringify({ vote }) }),
  adminListMovieBuzz: () =>
    req<{ items: MovieBuzzItem[] }>('/api/v1/admin/buzz'),
  adminUpdateMovieBuzzStatus: (id: string, status: MovieBuzzStatus, reason = '') =>
    req<MovieBuzzItem>(`/api/v1/admin/buzz/${id}`, { method: 'PATCH', body: JSON.stringify({ status, reason }) }),

  // Feedback
  submitFeedback: (b: { category: FeedbackCategory; message: string; pagePath?: string }) =>
    req<FeedbackItem>('/api/v1/feedback', { method: 'POST', body: JSON.stringify(b) }),
  listFeedback: (status = '') =>
    req<{ items: FeedbackItem[] }>(`/api/v1/admin/feedback${status ? `?status=${encodeURIComponent(status)}` : ''}`),
  updateFeedback: (id: string, status: FeedbackStatus, adminNote?: string) =>
    req<FeedbackItem>(`/api/v1/admin/feedback/${id}`, {
      method: 'PATCH',
      body: JSON.stringify(adminNote !== undefined ? { status, adminNote } : { status }),
    }),

  // Audit
  listAudit: (entityType = '') => req<{ items: AuditLogItem[] }>(`/api/v1/admin/audit?entityType=${encodeURIComponent(entityType)}&limit=100`),
};