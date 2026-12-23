import { ApiError } from './api';

export type StudioMode = 'fan_court' | 'dialogue_situation' | 'flop_doctor' | 'multiverse' | 'dream_cast' | 'fanbase_draft' | 'release_clash';
export type StudioScope = 'public' | 'friends' | 'mine';

export interface StudioComment {
  id: string;
  chipKey: string;
  createdAt: string;
}

export interface FanCourtView {
  caseNumber: number;
  question: string;
  sideALabel: string;
  sideBLabel: string;
  sideAArgument: string | null;
  sideBArgument: string | null;
  hasSideBInvite: boolean;
  sideBInviteCode?: string;
  sideALawyer?: string;
  sideBLawyer?: string;
  sideAVotes?: number;
  sideBVotes?: number;
  sideAPct?: number;
  sideBPct?: number;
  verdict?: 'SIDE_A' | 'SIDE_B' | 'TIE';
}

export interface MultiverseOptionView {
  key: 'OPT_1' | 'OPT_2' | 'OPT_3';
  label: string;
  votes?: number;
  pct?: number;
}

export interface MultiverseView {
  filmPrompt: string;
  roleToSwap: 'HERO' | 'VILLAIN' | 'HEROINE' | 'DIRECTOR';
  defenseLine: string | null;
  options: MultiverseOptionView[];
  agreed?: boolean;
}

export interface DialogueEntryView {
  id: string;
  punchText: string;
  status: string;
  isMine: boolean;
  authorHandle?: string;
  voteCount?: number;
}

export interface DialoguePairView {
  pairId: string;
  entryA: DialogueEntryView;
  entryB: DialogueEntryView;
  hasVoted: boolean;
  myVote?: 'A' | 'B';
  aVotes?: number;
  bVotes?: number;
  blind: boolean;
  canVote: boolean;
}

export interface DialogueView {
  promptText: string;
  myEntry?: DialogueEntryView;
  entryCount: number;
  pair?: DialoguePairView;
}

export interface FlopFixView {
  id: string;
  part: 'SECOND_HALF' | 'CLIMAX' | 'VILLAIN' | 'SONGS';
  fixText: string;
  status: string;
  isMine: boolean;
  hasVoted: boolean;
  myVote?: 'HIT' | 'AVG' | 'FLOP';
  blind: boolean;
  canVote: boolean;
  authorHandle?: string;
  hitCount?: number;
  avgCount?: number;
  flopCount?: number;
}

export interface FlopDoctorView {
  filmTitle: string;
  problemText: string;
  fixes: FlopFixView[];
}

export interface CreationView {
  id: string;
  type: StudioMode;
  title: string;
  visibility: 'friends' | 'everyone';
  status: string;
  isMine: boolean;
  blind: boolean;
  hasVoted: boolean;
  myVote?: string;
  canVote: boolean;
  creatorHandle?: string;
  voteCount?: number;
  commentCount: number;
  comments?: StudioComment[];
  opensAt?: string;
  closesAt?: string;
  publishedAt?: string;
  createdAt: string;
  fanCourt?: FanCourtView;
  multiverse?: MultiverseView;
  dialogue?: DialogueView;
  flopDoctor?: FlopDoctorView;
  dreamCast?: DreamCastView;
  draft?: DraftVoteView;
  releaseClash?: ReleaseClashView;
}

export interface DreamCastPickView {
  slotKey: string;
  role: string;
  talentId: string;
  name: string;
  coinCost: number;
  tier: number;
}

export interface DreamCastView {
  filmTitle: string;
  totalCoins: number;
  maxCoins: number;
  genreTags: string[];
  picks: DreamCastPickView[];
}

export interface DraftPickView {
  pickOrder: number;
  side: 'A' | 'B';
  role: string;
  talentId: string;
  name: string;
  coinCost: number;
  tier: number;
  autoPicked: boolean;
  pickedAt: string;
}

export interface DraftRoomView {
  id: string;
  creationId?: string;
  state: 'waiting' | 'picking' | 'ready' | 'closed' | 'cancelled';
  turnIndex: number;
  totalPicks: number;
  activeSide: '' | 'A' | 'B';
  activeRole: string;
  isMyTurn: boolean;
  turnExpiresAt?: string;
  inviteCode?: string;
  inviteExpiresAt?: string;
  filmATitle: string;
  filmBTitle: string;
  hasOpponent: boolean;
  isPlayerA: boolean;
  isPlayerB: boolean;
  playerAHandle?: string;
  playerBHandle?: string;
  picks: DraftPickView[];
  winnerSide?: 'A' | 'B' | 'T';
  serverNow: string;
}

export interface DraftVoteView {
  roomId: string;
  filmATitle: string;
  filmBTitle: string;
  filmAPicks: DraftPickView[];
  filmBPicks: DraftPickView[];
  filmAOwner?: string;
  filmBOwner?: string;
  filmAVotes?: number;
  filmBVotes?: number;
  filmAPct?: number;
  filmBPct?: number;
  winnerSide?: 'A' | 'B' | 'T';
}

export interface ReleaseClashView {
  filmAId: string;
  filmBId: string;
  filmATitle: string;
  filmBTitle: string;
  filmACoins: number;
  filmBCoins: number;
  filmATags: string[];
  filmBTags: string[];
  filmAPicks: DreamCastPickView[];
  filmBPicks: DreamCastPickView[];
  opponentStatus: 'pending' | 'accepted' | 'declined';
  isOpponent: boolean;
  isFeatured: boolean;
  windowState: string;
  filmAOwner?: string;
  filmBOwner?: string;
  filmAVotes?: number;
  filmBVotes?: number;
  filmAPct?: number;
  filmBPct?: number;
  winnerSide?: 'A' | 'B' | 'T';
}

export interface ClashCandidateItem {
  creationId: string;
  filmTitle: string;
  totalCoins: number;
  genreTags: string[];
  ownerHandle: string;
  visibility: string;
  isMine: boolean;
  picks: DreamCastPickView[];
}

export interface StudioHomeResponse {
  totalCreations: number;
  myCreations: CreationView[];
  studioPoints: number;
  activeClashWindow: boolean;
  clashWindowOpensAt?: string;
  clashWindowClosesAt?: string;
  isAdmin: boolean;
  pendingReviewCount?: number;
  friendsCount: number;
  serverNow: string;
}

export interface FriendEntry {
  userId: string;
  handle: string;
  avatarKey: string;
  heroName: string;
  heroMonogram: string;
  accountType: string;
  status: string;
  direction?: 'incoming' | 'outgoing' | 'accepted';
}

export interface FriendInviteView {
  code: string;
  path: string;
  status: 'pending' | 'accepted' | 'cancelled' | 'expired';
  hostHandle: string;
  hostHero: string;
  expiresAt: string;
}

export interface ModerationItem {
  targetType: 'creation' | 'dialogue_entry' | 'flop_fix';
  targetId: string;
  creationId: string;
  mode: string;
  title: string;
  content: string;
  creatorHandle: string;
  accountType: string;
  visibility: string;
  status: string;
  reportCount: number;
  savedReports: number;
  reasons: string[];
  createdAt: string;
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

export const studioApi = {
  getHome: () => req<StudioHomeResponse>('/api/v1/studio/home'),
  listCreations: (type = '', scope: StudioScope = 'public') => {
    const p = new URLSearchParams({ scope });
    if (type) p.set('type', type);
    return req<{ items: CreationView[] }>(`/api/v1/studio/creations?${p.toString()}`);
  },
  getCreation: (id: string) => req<CreationView>(`/api/v1/studio/creations/${encodeURIComponent(id)}`),
  createFanCourt: (body: {
    question: string;
    sideALabel: string;
    sideBLabel: string;
    sideAArgument: string;
    sideBArgument?: string;
    inviteFriendForSideB: boolean;
    visibility: 'friends' | 'everyone';
  }) => req<CreationView>('/api/v1/studio/fan-court', { method: 'POST', body: JSON.stringify(body) }),
  submitFanCourtSideB: (id: string, sideBArgument: string, inviteCode = '') =>
    req<CreationView>(`/api/v1/studio/fan-court/${encodeURIComponent(id)}/side-b`, {
      method: 'POST',
      body: JSON.stringify({ sideBArgument, inviteCode }),
    }),
  createMultiverse: (body: {
    filmPrompt: string;
    roleToSwap: 'HERO' | 'VILLAIN' | 'HEROINE' | 'DIRECTOR';
    options: string[];
    defenseLine?: string;
    visibility: 'friends' | 'everyone';
  }) => req<CreationView>('/api/v1/studio/multiverse', { method: 'POST', body: JSON.stringify(body) }),
  createDialogueSituation: (promptText: string, visibility: 'friends' | 'everyone') =>
    req<CreationView>('/api/v1/studio/dialogue-factory/situations', {
      method: 'POST',
      body: JSON.stringify({ promptText, visibility }),
    }),
  submitDialogueEntry: (situationId: string, punchText: string) =>
    req<DialogueEntryView>(`/api/v1/studio/dialogue-factory/${encodeURIComponent(situationId)}/entries`, {
      method: 'POST',
      body: JSON.stringify({ punchText }),
    }),
  createFlopDoctor: (filmTitle: string, problemText: string, visibility: 'friends' | 'everyone') =>
    req<CreationView>('/api/v1/studio/flop-doctor', {
      method: 'POST',
      body: JSON.stringify({ filmTitle, problemText, visibility }),
    }),
  submitFlopFix: (caseId: string, part: 'SECOND_HALF' | 'CLIMAX' | 'VILLAIN' | 'SONGS', fixText: string) =>
    req<FlopFixView>(`/api/v1/studio/flop-doctor/${encodeURIComponent(caseId)}/fixes`, {
      method: 'POST',
      body: JSON.stringify({ part, fixText }),
    }),
  castVote: (creationId: string, body: { targetType: 'creation' | 'dialogue_pair' | 'flop_fix'; targetId?: string; choice: string }) =>
    req<{ creation?: CreationView; pair?: DialoguePairView; fix?: FlopFixView }>(
      `/api/v1/studio/creations/${encodeURIComponent(creationId)}/votes`,
      { method: 'POST', body: JSON.stringify(body) },
    ),
  addComment: (creationId: string, chipKey: string) =>
    req<StudioComment>(`/api/v1/studio/creations/${encodeURIComponent(creationId)}/comments`, {
      method: 'POST',
      body: JSON.stringify({ chipKey }),
    }),
  submitReport: (body: { targetType: 'creation' | 'dialogue_entry' | 'flop_fix'; targetId: string; reason: string; notes?: string }) =>
    req<{ autoHidden: boolean; savedOpenReports: number; targetStatus: string }>('/api/v1/reports', {
      method: 'POST',
      body: JSON.stringify(body),
    }),
  listFriends: () => req<{ friends: FriendEntry[] }>('/api/v1/friends'),
  sendFriendRequest: (handle: string) =>
    req<{ ok: boolean }>('/api/v1/friends/requests', { method: 'POST', body: JSON.stringify({ handle }) }),
  respondFriendRequest: (userId: string, action: 'accept' | 'decline' | 'block') =>
    req<{ ok: boolean }>(`/api/v1/friends/requests/${encodeURIComponent(userId)}/respond`, {
      method: 'POST',
      body: JSON.stringify({ action }),
    }),
  createFriendInvite: () => req<FriendInviteView>('/api/v1/friends/invites', { method: 'POST', body: JSON.stringify({}) }),
  getFriendInvite: (code: string) => req<FriendInviteView>(`/api/v1/friends/invites/${encodeURIComponent(code)}`),
  acceptFriendInvite: (code: string) =>
    req<FriendInviteView>(`/api/v1/friends/invites/${encodeURIComponent(code)}/accept`, { method: 'POST', body: JSON.stringify({}) }),
  getModerationQueue: () => req<{ items: ModerationItem[] }>('/api/v1/admin/moderation/queue'),
  decideModeration: (targetType: string, targetId: string, decision: 'approve' | 'restore' | 'reject' | 'hide', reason = '') =>
    req<{ status: string }>(`/api/v1/admin/moderation/targets/${encodeURIComponent(targetType)}/${encodeURIComponent(targetId)}/decision`, {
      method: 'POST',
      body: JSON.stringify({ decision, reason }),
    }),
  createDreamCast: (body: {
    filmTitle: string;
    genreTags: string[];
    picks: { slotKey: string; talentId: string }[];
    visibility: 'friends' | 'everyone';
  }) => req<CreationView>('/api/v1/studio/dream-cast', { method: 'POST', body: JSON.stringify(body) }),
  listClashCandidates: () => req<{ items: ClashCandidateItem[] }>('/api/v1/studio/release-clash/candidates'),
  createReleaseClash: (body: { filmAId: string; filmBId: string; visibility: 'friends' | 'everyone' }) =>
    req<CreationView>('/api/v1/studio/release-clash', { method: 'POST', body: JSON.stringify(body) }),
  respondReleaseClash: (id: string, action: 'accept' | 'decline') =>
    req<CreationView>(`/api/v1/studio/release-clash/${encodeURIComponent(id)}/respond`, {
      method: 'POST',
      body: JSON.stringify({ action }),
    }),
  listMyDrafts: () => req<{ items: DraftRoomView[] }>('/api/v1/studio/drafts'),
  createDraftRoom: (filmATitle: string) =>
    req<DraftRoomView>('/api/v1/studio/drafts', { method: 'POST', body: JSON.stringify({ filmATitle }) }),
  getDraftRoom: (id: string) => req<DraftRoomView>(`/api/v1/studio/drafts/${encodeURIComponent(id)}`),
  getDraftByCode: (code: string) => req<DraftRoomView>(`/api/v1/studio/drafts/invite/${encodeURIComponent(code)}`),
  joinDraftByCode: (code: string, filmBTitle: string) =>
    req<DraftRoomView>(`/api/v1/studio/drafts/join/${encodeURIComponent(code)}`, {
      method: 'POST',
      body: JSON.stringify({ filmBTitle }),
    }),
  pickDraft: (roomId: string, turnIndex: number, talentId: string) =>
    req<DraftRoomView>(`/api/v1/studio/drafts/${encodeURIComponent(roomId)}/pick`, {
      method: 'POST',
      body: JSON.stringify({ turnIndex, talentId }),
    }),
};