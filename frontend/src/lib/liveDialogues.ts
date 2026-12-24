import { useQuery } from '@tanstack/react-query';
import { adminApi } from './adminApi';

/**
 * Fetches live admin-editable dialogue overrides from /api/v1/dialogues.
 * Falls back cleanly to static DIALOGUES from src/data/dialogues.ts if offline or missing.
 */
export function useLiveDialogues() {
  const q = useQuery({
    queryKey: ['liveDialogues'],
    queryFn: adminApi.getLiveDialogues,
    staleTime: 5 * 60_000,
  });
  const map = q.data?.dialogues ?? {};
  return {
    getText: (key: string, fallback: string) => map[key]?.text || fallback,
    getMovie: (key: string, fallback?: string) => map[key]?.movie ?? fallback ?? '',
  };
}