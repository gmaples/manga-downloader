// The foot of the side panel, always in view: the one big action. Download
// (with the reason it can't start, if any), which starts another group while
// others run, and over it, while any group runs, their overall progress and
// Cancel for all of them.

import { useEffect, useMemo, useRef } from 'react';
import type { T as Translator } from './i18n';
import { T, useI18n } from './i18n/react';
import { Running } from './DockRunning';
import { DownloadIcon } from './icons';
import { useMask } from './Masked';
import { downloadBlocker, downloadLabel } from './run';
import type { Chapter, Options, PackAs, State } from './types';

interface Props {
  state: State;
  /** The backend's refusal of the last Download or Cancel */
  error: string;
  /** The loaded chapters and the selected indices, for the Download label's volumes */
  chapters: Chapter[];
  selected: number[];
  onStart: () => void;
  onCancel: () => void;
}

export function DownloadDock({ state, error, chapters, selected, onStart, onCancel }: Props) {
  const { t } = useI18n();
  // Cancel goes when the last group ends, so its focus moves to Download
  // rather than falling to the body
  const focused = useRef<'start' | 'cancel' | null>(null);
  const startButton = useRef<HTMLButtonElement>(null);
  useEffect(() => {
    if (!state.running && focused.current === 'cancel') {
      if (startButton.current?.disabled) {
        // nothing to download: focus the chapter list instead of the body
        document.querySelector<HTMLElement>('[role="listbox"]')?.focus();
      } else {
        startButton.current?.focus();
      }
    }
  }, [state.running]);

  // the label regroups the chapters, so it's kept across the progress ticks
  const label = useMemo(
    () => downloadLabel(state, chapters, selected, t),
    [state.selectedCount, state.addTo, state.fresh, state.options.packAs, state.volumes.text, chapters, selected, t],
  );

  const blocker = downloadBlocker(state, t);
  const o = state.options;
  const mask = useMask(state.title, state.adult);
  // the series folder when that option is on, so the folder shown is the one written to
  const dir = mask(state.destination || o.outputDir);
  return (
    <div className={`dock${state.running ? ' running' : ''}`}>
      {state.running && <Running state={state} focused={focused} onCancel={onCancel} />}
      <p className="dock-dest" title={dir}>
        <T
          k="download.where"
          values={{ what: destination(o, t), dir: dir || '…' }}
          components={{
            dir: (children) => (
              <span className="mono">
                <bdi>{children}</bdi>
              </span>
            ),
          }}
        />
      </p>
      <button
        type="button"
        ref={startButton}
        className="btn primary block big"
        disabled={blocker !== ''}
        aria-describedby={blocker !== '' ? 'dock-blocker' : undefined}
        onFocus={() => (focused.current = 'start')}
        onBlur={() => (focused.current = null)}
        onClick={onStart}
      >
        <DownloadIcon /> {label}
      </button>
      {error !== '' ? (
        <p className="error-text small" role="alert">
          {t('download.failed', { error })}
        </p>
      ) : (
        blocker !== '' && (
          <p className="hint center" id="dock-blocker">
            {blocker}
          </p>
        )
      )}
    </div>
  );
}

/** What the run writes, by format and Pack as, as the dock's first words */
function destinations(t: Translator): Record<Options['format'], Record<PackAs, string>> {
  const cbz = t('download.dest.cbzFiles');
  const cbr = t('download.dest.cbrFiles');
  const epub = t('download.dest.epubFiles');
  const pdf = t('download.dest.pdfFiles');
  const raw = t('download.dest.rawFiles');
  return {
    cbz: { chapters: cbz, parts: cbz, volumes: t('download.dest.cbzPerVolume'), bundle: t('download.dest.cbzBundle') },
    cbr: { chapters: cbr, parts: cbr, volumes: t('download.dest.cbrPerVolume'), bundle: t('download.dest.cbrBundle') },
    epub: {
      chapters: epub,
      parts: epub,
      volumes: t('download.dest.epubPerVolume'),
      bundle: t('download.dest.epubBundle'),
    },
    pdf: {
      chapters: pdf,
      parts: pdf,
      volumes: t('download.dest.pdfPerVolume'),
      bundle: t('download.dest.pdfBundle'),
    },
    raw: {
      chapters: raw,
      parts: raw,
      volumes: t('download.dest.rawPerVolume'),
      bundle: t('download.dest.rawBundle'),
    },
  };
}

/** What the run writes, as the dock's first words */
function destination(o: Options, t: Translator): string {
  const byPack = destinations(t)[o.format];
  return byPack?.[o.packAs] ?? byPack?.chapters ?? t('download.dest.files');
}
