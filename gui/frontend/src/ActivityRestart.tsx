// Fork-only: the Activity panel's restarts (a group's unfinished chapters
// from its header, a row's own from the row), the restored group's Resume
// and the group's counts line, moved out of ActivityPanel.tsx so that file
// keeps upstream's shape.

import { say } from './i18n';
import { useI18n } from './i18n/react';
import { RefreshIcon, Spinner } from './icons';
import { groupCounts } from './run';
import type { Group, Job } from './types';

/** The group header's Restart N and, for a restored group with chapters to do, Resume */
export function RestartButtons({
  group,
  busy,
  onResume,
  onRestart,
}: {
  group: Group;
  busy: boolean;
  onResume: () => void;
  onRestart: (key: string) => void;
}) {
  const { t } = useI18n();
  const todo = group.restored && group.jobs.some((j) => j.state === 'todo');
  return (
    <>
      {(group.unfinished ?? 0) > 0 && (
        <button
          type="button"
          className="btn small restart-all"
          title={t('activity.restartAllLabel')}
          disabled={busy}
          onClick={() => onRestart('')}
        >
          <RefreshIcon size={13} /> {t('activity.restartAll', { count: group.unfinished ?? 0 })}
        </button>
      )}
      {todo && (
        <button
          type="button"
          className="btn small"
          title={t('activity.resumeLabel')}
          disabled={busy}
          onClick={onResume}
        >
          {t('activity.resume')}
        </button>
      )}
    </>
  );
}

/** A row's Restart, when its chapter can be downloaded again */
export function RestartRowButton({
  job,
  title,
  mask,
  busy,
  onRestart,
}: {
  job: Job;
  title: string;
  mask: (text: string) => string;
  busy: boolean;
  onRestart: (key: string) => void;
}) {
  const { t } = useI18n();
  if (!(job.restart && job.key)) {
    return null;
  }
  return (
    <button
      type="button"
      className="btn ghost small icon-only job-restart"
      aria-label={t('activity.restartRow', { title: mask(title) })}
      title={t('activity.restartRow', { title: mask(title) })}
      disabled={busy}
      onClick={() => onRestart(job.key ?? '')}
    >
      <RefreshIcon size={13} />
    </button>
  );
}

/** The header's counts: what became of the group's chapters, and the duplicates it removed */
export function GroupCountsLine({ group }: { group: Group }) {
  const { t } = useI18n();
  if (group.run.bundle) {
    return null;
  }
  const c = groupCounts(group);
  const parts: string[] = [];
  if (c.active > 0) parts.push(t('activity.count.active', { count: c.active }));
  if (c.queued > 0) parts.push(t('activity.count.queued', { count: c.queued }));
  if (c.saved > 0) parts.push(t('activity.count.saved', { count: c.saved }));
  if (c.had > 0) parts.push(t('activity.count.had', { count: c.had }));
  if (c.skipped > 0) parts.push(t('activity.count.skipped', { count: c.skipped }));
  if (c.failed > 0) parts.push(t('activity.count.failed', { count: c.failed }));
  if (c.todo > 0) parts.push(t('activity.count.todo', { count: c.todo }));
  if (parts.length > 0) {
    parts.unshift(
      group.running ? t('activity.thisRun') : group.restored ? t('activity.restored') : t('activity.lastRun'),
    );
  }
  const cleanup = group.cleanup;
  const status = group.status;
  if (
    parts.length === 0 &&
    status == null &&
    (cleanup == null || cleanup.removed + cleanup.failed + (cleanup.kept ?? 0) === 0)
  ) {
    return null;
  }
  return (
    <div className="run-group-counts small">
      {status != null && (
        <p className="run-group-status" role="status">
          <Spinner size={12} /> {say(t, status, status.text)}
        </p>
      )}
      {parts.length > 0 && <p className="muted">{parts.join(' · ')}</p>}
      {cleanup != null && cleanup.removed > 0 && (
        <p className="muted">
          {cleanup.permanent
            ? t('activity.cleanupPermanent', { count: cleanup.removed, size: cleanup.bytes })
            : t('activity.cleanup', { count: cleanup.removed, size: cleanup.bytes })}
        </p>
      )}
      {cleanup != null && (cleanup.kept ?? 0) > 0 && (
        <p className="muted">{t('activity.cleanupKept', { count: cleanup.kept ?? 0 })}</p>
      )}
      {cleanup != null && cleanup.failed > 0 && (
        <p className="error-text">{t('activity.cleanupFailed', { count: cleanup.failed })}</p>
      )}
    </div>
  );
}
