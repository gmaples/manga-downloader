// The Library tab's pure parts: which keys an entry's edit form shows, and
// what a saved form writes (see LibraryPanel.tsx).

import type { LibraryEntry } from './types';

/** The keys the edit form always shows, in this order; the entry's other keys follow */
export const COMMON_KEYS = ['language', 'scanlator', 'folder-language', 'format', 'output-dir', 'volumes'] as const;

/** The keys an entry's form shows: the common ones, then the entry's own and the ones added, in key order */
export function formKeys(entry: LibraryEntry, added: readonly string[]): string[] {
  const common: string[] = [...COMMON_KEYS];
  const rest = [...new Set([...Object.keys(entry.options), ...added])].filter((k) => !common.includes(k)).sort();
  return [...common, ...rest];
}

/** The keys the form can still add: the file's keys it doesn't show */
export function addableKeys(keys: readonly string[], shown: readonly string[]): string[] {
  return keys.filter((k) => !shown.includes(k));
}

/**
 * What a saved form writes: only the keys the user changed from what the form opened with,
 * each value trimmed, "" for a key emptied (taken out of the entry). A key the form didn't
 * change is left out, so a value written into the file meanwhile stays.
 */
export function formChanges(opened: Record<string, string>, values: Record<string, string>): Record<string, string> {
  const out: Record<string, string> = {};
  for (const [k, v] of Object.entries(values)) {
    const text = v.trim();
    const was = (opened[k] ?? '').trim();
    if (text !== was) out[k] = text;
  }
  return out;
}

/** The entry's keys as "key: value", in key order, for its row */
export function optionPairs(entry: LibraryEntry): string[] {
  return Object.keys(entry.options)
    .sort()
    .map((k) => `${k}: ${entry.options[k]}`);
}

/** Whether url has an entry */
export function listed(entries: readonly LibraryEntry[], url: string): boolean {
  return url !== '' && entries.some((e) => e.url === url);
}
