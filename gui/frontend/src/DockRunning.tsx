// Fork-only: the dock's running part for parallel download groups (their
// progress together, Cancel for all of them, and a bar per site), moved out
// of DownloadDock.tsx so that file keeps upstream's shape.

import { useEffect, useState } from 'react';
import { useI18n } from './i18n/react';
import { VpnHint } from './VpnHint';
import { Spinner, XIcon } from './icons';
import { overallProgress, runningProgress } from './run';
import type { SiteBar, State } from './types';

/** The running groups' progress together, and Cancel for all of them */
export function Running({
  state,
  focused,
  onCancel,
}: {
  state: State;
  focused: React.MutableRefObject<'start' | 'cancel' | null>;
  onCancel: () => void;
}) {
  const { t } = useI18n();
  const running = state.groups.filter((g) => g.running);
  // one group says what it's doing, as a single run always has; several, how many there are
  const one = running.length === 1 ? running[0] : null;
  const overall = one ? overallProgress(one) : runningProgress(state.groups);
  const pct = Math.round(overall.fraction * 100);
  return (
    <div className="dock-progress">
      {state.sites.length > 0 && <SiteBars sites={state.sites} />}
      <div className="dock-line">
        <span className="dock-title">
          <Spinner />
          {state.cancelling
            ? t('download.progress.finishing')
            : one === null
              ? t('download.progress.groups', { count: running.length, done: overall.finished, total: overall.total })
              : one.run.bundle
                ? t('download.progress.bundle')
                : one.run.volumes
                  ? t('download.progress.files', { done: overall.finished, total: overall.total })
                  : t('download.progress.chapters', { done: overall.finished, total: overall.total })}
        </span>
        <span className="dock-pct">{pct}%</span>
      </div>
      <div
        className="bar big"
        role="progressbar"
        aria-label={t('download.progress.label')}
        aria-valuemin={0}
        aria-valuemax={100}
        aria-valuenow={pct}
      >
        <span style={{ transform: `scaleX(${overall.fraction})` }} />
      </div>
      {state.cancelling && <p className="hint">{t('download.progress.cancelHint')}</p>}
      {/* aria-disabled, not disabled: a disabled button drops its focus, and Cancel's focus must survive to the run's end */}
      <button
        type="button"
        className="btn small danger-outline"
        aria-disabled={state.cancelling || undefined}
        onFocus={() => (focused.current = 'cancel')}
        onBlur={() => (focused.current = null)}
        onClick={() => {
          if (!state.cancelling) {
            onCancel();
          }
        }}
      >
        <XIcon size={13} />{' '}
        {state.cancelling ? t('download.cancelling') : one === null ? t('download.cancelAll') : t('common.cancel')}
      </button>
    </div>
  );
}

/** The time now, ticking every second while on, for the pauses' countdowns */
function useNow(on: boolean): number {
  const [now, setNow] = useState(() => Date.now());
  useEffect(() => {
    if (!on) {
      return;
    }
    setNow(Date.now());
    const timer = setInterval(() => setNow(Date.now()), 1000);
    return () => clearInterval(timer);
  }, [on]);
  return now;
}

/**
 * A bar for each site downloading: the chapter it's on and how many of its
 * downloads run at once, or its pause after a 429
 */
function SiteBars({ sites }: { sites: SiteBar[] }) {
  const { t } = useI18n();
  const now = useNow(sites.some((s) => s.until > 0));
  return (
    <ul className="site-bars" aria-label={t('download.site.list')}>
      {sites.map((s) => {
        const waiting = s.until > now;
        const fraction = s.total > 0 ? Math.min(1, s.done / s.total) : 0;
        const pct = Math.round(fraction * 100);
        const status = waiting
          ? t('download.site.waiting', { seconds: Math.ceil((s.until - now) / 1000) })
          : s.title === ''
            ? t('download.site.next')
            : s.total === 0
              ? t('download.site.fetching')
              : `${pct}%`;
        return (
          <li key={s.site} className={`site-bar${waiting ? ' waiting' : ''}`}>
            <div className="dock-line">
              <span className="site-name" title={s.title === '' ? s.site : `${s.site} · ${s.title}${s.tags}`}>
                <strong>{s.site}</strong>
                <VpnHint reason={s.vpn} />
                {s.title !== '' && (
                  <span className="site-chapter">
                    {' · '}
                    {s.title}
                    {s.tags}
                  </span>
                )}
              </span>
              <span className="site-status">
                {status}
                {!waiting && s.parallel > 0 && (
                  <span className="site-parallel" title={t('download.site.parallelHint')}>
                    {' · '}
                    {t('download.site.parallel', { count: s.parallel })}
                  </span>
                )}
              </span>
            </div>
            <div
              className="bar"
              role="progressbar"
              aria-label={t('download.site.label', { site: s.site })}
              aria-valuemin={0}
              aria-valuemax={100}
              aria-valuenow={waiting ? undefined : pct}
            >
              <span style={{ transform: `scaleX(${waiting ? 0 : fraction})` }} />
            </div>
          </li>
        );
      })}
    </ul>
  );
}
