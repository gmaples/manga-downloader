// Fork-only: the chapter list's marks (what became of each chapter), its
// "N missing · N failed · Delete series" line and "Download N missing",
// moved out of ChapterPanel.tsx so that file keeps upstream's shape.

import { useMemo } from 'react';
import { useI18n } from './i18n/react';
import { CheckIcon, DownloadIcon, ErrorIcon, SkipIcon, Spinner } from './icons';
import type { Chapter, ChapterMark } from './types';

/** The mark lists the chapter list's count line and Download missing go by */
export function useMarkLists(chapters: Chapter[], marks: ChapterMark[]) {
  // the chapters not saved yet, which one click downloads; offered once
  // something of the series was saved or tried, as before that Download says it
  const missing = useMemo(() => missingOf(chapters, marks), [chapters, marks]);
  const tried = useMemo(() => marks.some((m) => m !== ''), [marks]);
  // the second line of the count: chapters with no file and chapters that failed
  const absent = useMemo(() => absentOf(chapters, marks), [chapters, marks]);
  const failed = useMemo(() => failedOf(chapters, marks), [chapters, marks]);
  return { missing, tried, absent, failed };
}

/** The count's second line: the missing and failed chapters, each a link that picks them, and Delete series */
export function MarkCounts({
  chapters,
  marks,
  absent,
  failed,
  lit,
  tried,
  disabled,
  onPick,
  onDeleteSeries,
}: {
  chapters: Chapter[];
  marks: ChapterMark[];
  absent: number[];
  failed: number[];
  lit: 'missing' | 'failed' | null;
  tried: boolean;
  disabled: boolean;
  onPick: (kind: 'missing' | 'failed', indices: number[]) => void;
  onDeleteSeries?: () => void;
}) {
  const { t } = useI18n();
  if (!(marks.length === chapters.length && chapters.length > 0)) {
    return null;
  }
  return (
    <p className="count-states">
      <button
        type="button"
        className={`count-link${lit === 'missing' ? ' lit' : ''}`}
        disabled={disabled || absent.length === 0}
        title={t('chapters.pickMissingHint')}
        onClick={() => onPick('missing', absent)}
      >
        {t('chapters.missingCount', { count: absent.length })}
      </button>
      <span className="dot" aria-hidden="true">
        ·
      </span>
      <button
        type="button"
        className={`count-link failed${lit === 'failed' ? ' lit' : ''}`}
        disabled={disabled || failed.length === 0}
        title={t('chapters.pickFailedHint')}
        onClick={() => onPick('failed', failed)}
      >
        {t('chapters.failedCount', { count: failed.length })}
      </button>
      {onDeleteSeries && (
        <>
          <span className="dot" aria-hidden="true">
            ·
          </span>
          <button
            type="button"
            className="count-link danger"
            disabled={disabled || tried === false}
            title={t('chapters.delete.hint')}
            onClick={onDeleteSeries}
          >
            {t('chapters.delete.button')}
          </button>
        </>
      )}
    </p>
  );
}

/** Download N missing, once something of the series was saved or tried */
export function DownloadMissingButton({
  tried,
  missing,
  disabled,
  onDownloadMissing,
  onError: fail,
}: {
  tried: boolean;
  missing: number[];
  disabled: boolean;
  onDownloadMissing: () => Promise<void>;
  onError: (e: unknown) => void;
}) {
  const { t } = useI18n();
  if (!(tried && missing.length > 0)) {
    return null;
  }
  return (
    <button
      type="button"
      className="btn primary small download-missing"
      disabled={disabled}
      title={t('chapters.downloadMissingHint')}
      onClick={() => onDownloadMissing().catch(fail)}
    >
      <DownloadIcon size={13} /> {t('chapters.downloadMissing', { count: missing.length })}
    </button>
  );
}

/**
 * A chapter's mark, beside its checkbox: what became of it (see ChapterMark),
 * with its note, the file it is in the folder as or why it failed, on hover
 */
export function ChapterMarkIcon({ mark, note = '' }: { mark: ChapterMark; note?: string }) {
  const { t } = useI18n();
  let icon;
  let label;
  switch (mark) {
    case 'done':
      icon = <CheckIcon size={14} />;
      label = t('chapters.mark.done');
      break;
    case 'downloading':
      icon = <Spinner size={12} />;
      label = t('chapters.mark.downloading');
      break;
    case 'queued':
      icon = null;
      label = t('chapters.mark.queued');
      break;
    case 'failed':
      icon = <ErrorIcon size={14} />;
      label = t('chapters.mark.failed');
      break;
    case 'cancelled':
      icon = <SkipIcon size={14} />;
      label = t('chapters.mark.cancelled');
      break;
    default:
      return <span className="mark" aria-hidden="true" />;
  }
  if (note !== '') {
    label = `${label}: ${note}`;
  }
  return (
    <span className={`mark mark-${mark}`} role="img" title={label} aria-label={label}>
      {icon}
    </span>
  );
}

/**
 * The indices of the chapters not saved yet (no mark, failed or cancelled), as the backend's
 * DownloadMissing picks them: not the ones on their way, and no locked one
 */
export function missingOf(chapters: Chapter[], marks: ChapterMark[]): number[] {
  if (marks.length !== chapters.length) {
    return [];
  }
  return chapters
    .filter((c) => {
      const m = marks[c.index];
      return !c.locked && (m === '' || m === 'failed' || m === 'cancelled');
    })
    .map((c) => c.index);
}

/** The indices of the chapters with no file and no other mark: not in the folder, not saved, not tried */
export function absentOf(chapters: Chapter[], marks: ChapterMark[]): number[] {
  if (marks.length !== chapters.length) {
    return [];
  }
  return chapters.filter((c) => !c.locked && marks[c.index] === '').map((c) => c.index);
}

/** The indices of the chapters whose download failed or was cancelled */
export function failedOf(chapters: Chapter[], marks: ChapterMark[]): number[] {
  if (marks.length !== chapters.length) {
    return [];
  }
  return chapters
    .filter((c) => !c.locked && (marks[c.index] === 'failed' || marks[c.index] === 'cancelled'))
    .map((c) => c.index);
}
