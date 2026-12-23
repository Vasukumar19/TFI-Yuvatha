import cryingFan from '../assets/crying_fan.jpg';
import popcornWatcher from '../assets/popcorn_watcher.jpg';
import shockedUncle from '../assets/shocked_uncle.jpg';
import sleepingRival from '../assets/sleeping_rival.jpg';
import slowClapAunty from '../assets/slow_clap_aunty.jpg';
import whistlingFan from '../assets/whistling_fan.jpg';

export type AvatarKey =
  | 'popcorn_watcher'
  | 'whistling_fan'
  | 'shocked_uncle'
  | 'crying_fan'
  | 'slow_clap_aunty'
  | 'sleeping_rival';

export const AVATAR_OPTIONS: { key: AvatarKey; label: string; src: string }[] = [
  { key: 'popcorn_watcher', label: 'Popcorn', src: popcornWatcher },
  { key: 'whistling_fan', label: 'Whistle', src: whistlingFan },
  { key: 'shocked_uncle', label: 'Shocked', src: shockedUncle },
  { key: 'crying_fan', label: 'Crying', src: cryingFan },
  { key: 'slow_clap_aunty', label: 'Slow Clap', src: slowClapAunty },
  { key: 'sleeping_rival', label: 'Sleeping', src: sleepingRival },
];

export function getAvatarSrc(key?: string): string {
  return AVATAR_OPTIONS.find((a) => a.key === key)?.src ?? popcornWatcher;
}