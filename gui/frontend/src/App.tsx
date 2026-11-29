// The window. Three bands, top to bottom, following the job's own order:
//
//   source bar  what to fetch (URL, language and scanlator filters)
//   workspace   the chapter list | a side panel with Options and Activity,
//               and the Download action pinned under both tabs
//   status bar  the latest log line (the full log opens as a drawer), version

import { useEffect, useLayoutEffect, useRef, useState } from 'react';
import { ActivityPanel } from './ActivityPanel';
import type { Api } from './api';
import { BrowserAlert } from './BrowserAlert';
import { ChapterPanel } from './ChapterPanel';
import { DownloadDock } from './DownloadDock';
import { glideMs, measure, play, prefersReducedMotion, stop, type Box, type FlipMode } from './flip';
import { errorMessage } from './format';
import { say } from './i18n';
import { ActivityIcon, BooksIcon, SlidersIcon, Spinner } from './icons';
import { useI18n } from './i18n/react';
import { Mascot } from './Mascot';
import { LogDrawer, StatusBar } from './LogPanel';
import { createOptionsWriter } from './optionsWriter';
import { OptionsPanel } from './OptionsPanel';
import { CHAPTERS_MIN, forwardWheel, LOG_MIN, LOG_ROOM, SIDE_MIN, Splitter } from './panes';
import { DeleteSeriesDialog } from './DeleteSeriesDialog';
import { PermanentDialog } from './PermanentDialog';
import { HistoryDialog } from './HistoryDialog';
import { LibraryPanel, type LibraryActions } from './LibraryPanel';
import { maskHistory } from './Masked';
import { SettingsDialog } from './SettingsDialog';
import { SourceBar } from './SourceBar';
import { isMac, shouldToggleSettings } from './settingsShortcut';
import { bootView, hasWork, nextView, type View } from './startView';
import { tally } from './run';
import type { Options, State } from './types';
import { useWindow } from './useWindow';

type Tab = 'options' | 'activity' | 'library';

// how each shared element glides from the simple view (see flip.ts)
const FLIP_MODES: Record<string, FlipMode> = { mascot: 'scale', wordmark: 'scale', form: 'width', settings: 'move' };

export function App({ api, initial }: { api: Api; initial?: State }) {
  const { t } = useI18n();
  const { state, chapters, selected, marks, markNotes, log, failure } = useWindow(api, initial);
  const [tab, setTab] = useState<Tab>('options');
  const [logOpen, setLogOpen] = useState(false);
  const [loadRefusal, setLoadRefusal] = useState('');
  const [actionError, setActionError] = useState('');
  const [optionError, setOptionError] = useState('');
  const [settingsOpen, setSettingsOpen] = useState(false);
  const [historyOpen, setHistoryOpen] = useState(false);
  const [deleteOpen, setDeleteOpen] = useState(false);
  const gear = useRef<HTMLButtonElement>(null);
  const wasSettingsOpen = useRef(false);
  // null until the first State, which picks the view the window opens on
  const [view, setView] = useState<View | null>(null);
  if (view === null && state !== null) {
    setView(bootView(state));
  }
  // the rest of the window fades in while the shared elements glide (styles.css)
  const [revealing, setRevealing] = useState(false);
  const frame = useRef<HTMLDivElement>(null);
  const flipFrom = useRef<Map<string, Box> | null>(null);
  // the pane sizes the user dragged this session; until then, the saved ones (prefs)
  const [sideDrag, setSideDrag] = useState<number>();
  const [logDrag, setLogDrag] = useState<number>();
  const workspace = useRef<HTMLElement>(null);
  const side = useRef<HTMLElement>(null);
  // the Library tab's calls, where the backend has a library; made once, so the tab's reads don't repeat
  const [libraryActions] = useState(() => libraryActionsOf(api));
  // options are written one at a time, each patch over the last set sent
  const [optionsWriter] = useState(() =>
    createOptionsWriter((options, load) =>
      load === undefined ? api.setOptions(options) : api.setOptionsAndLoad(options, load),
    ),
  );

  useEffect(() => {
    if (state !== null) {
      optionsWriter.pushed(state.options);
    }
  }, [state, optionsWriter]);

  // the shortcut toggles the settings; the browser alert and the update dialog share a backdrop class
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      // holding the keys repeats the keydown; only the first one toggles
      if (e.repeat) return;
      if (!shouldToggleSettings(e, isMac(), document.querySelector('.browser-alert-backdrop') !== null)) {
        return;
      }
      e.preventDefault();
      setSettingsOpen((open) => !open);
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, []);

  // the wheel scrolls the pane under the pointer, wherever it is over it (panes.tsx)
  useEffect(() => {
    window.addEventListener('wheel', forwardWheel, { passive: false });
    return () => window.removeEventListener('wheel', forwardWheel);
  }, []);

  // the browser alert must not sit under the dialog's top layer, so it closes the dialog
  const browserAlert = state?.browserAlert ?? '';
  useEffect(() => {
    if (browserAlert !== '') setSettingsOpen(false);
  }, [browserAlert]);

  // the gear takes the focus back once the dialog has gone, unless the browser alert took it
  useEffect(() => {
    if (wasSettingsOpen.current && !settingsOpen && browserAlert === '') {
      gear.current?.focus();
    }
    wasSettingsOpen.current = settingsOpen;
  }, [settingsOpen, browserAlert]);

  // a run that starts brings its progress into view, as does opening the
  // window on a run (or its outcome); the tab stays the user's to change
  const running = state?.running ?? false;
  const wasRunning = useRef<boolean | null>(null);
  useEffect(() => {
    if (state === null) {
      return;
    }
    const first = wasRunning.current === null;
    if ((running && !wasRunning.current) || (first && state.summary !== null)) {
      setTab('activity');
    }
    wasRunning.current = running;
  }, [running, state === null]);

  // the view follows the pref until a load starts; a switch to the full view glides, the
  // boxes are taken while it's still on screen, and back to the simple one is instant
  const started = useRef(false);
  useEffect(() => {
    if (state === null || view === null) return;
    if (hasWork(state)) started.current = true;
    const next = nextView(view, state, started.current);
    if (next === view) return;
    if (next === 'full') {
      const animate = frame.current !== null && !prefersReducedMotion();
      flipFrom.current = animate ? measure(frame.current!) : null;
      setRevealing(animate);
    } else {
      // a glide still running stops where it is, so the next one measures the simple view as it is
      flipFrom.current = null;
      setRevealing(false);
      if (frame.current !== null) stop(frame.current);
    }
    setView(next);
  }, [state, view]);

  // the full view is laid out but not painted yet: put the shared elements back, then let them glide
  useLayoutEffect(() => {
    const first = flipFrom.current;
    if (view !== 'full' || first === null || frame.current === null) return;
    flipFrom.current = null;
    play(frame.current, first, FLIP_MODES);
  }, [view]);
  useEffect(() => {
    if (!revealing) return;
    const done = setTimeout(() => setRevealing(false), glideMs() + 300);
    return () => clearTimeout(done);
  }, [revealing]);

  if (state === null || view === null) {
    return (
      <main className="boot">
        <Mascot expression="soft" size={48} />
        {failure !== null ? (
          <p className="error-text" role="alert">
            {t('app.readFailed', { error: errorMessage(failure, t) })}
          </p>
        ) : (
          <p className="muted">
            <Spinner /> {t('app.starting')}
          </p>
        )}
      </main>
    );
  }

  // the list is the next group's to pick from while others download, so only a load locks it
  const busy = state.loading;

  const load = (target: string) => {
    setLoadRefusal('');
    setActionError('');
    api.load(target).catch((e) => setLoadRefusal(errorMessage(e, t)));
  };
  const clear = () => {
    setLoadRefusal('');
    api.clear().catch((e) => setLoadRefusal(errorMessage(e, t)));
  };
  const setOptions = (patch: Partial<Options>) => {
    setOptionError('');
    return optionsWriter.patch(patch).catch((e: unknown) => {
      setOptionError(errorMessage(e, t));
      throw e;
    });
  };
  // a filter picked from a selector applies at once: it's written with the
  // reload of the loaded series, so it's never shown as not applied
  const pickFilter = (patch: Partial<Options>) => {
    setOptionError('');
    return optionsWriter.patch(patch, state.url).catch((e: unknown) => {
      setOptionError(errorMessage(e, t));
    });
  };
  const sideWidth = sideDrag ?? state.prefs.sideWidth;
  const logHeight = logDrag ?? state.prefs.logHeight;
  const savePanes = (sideWidth: number | undefined, logHeight: number | undefined) => {
    api.setPaneSizes(sideWidth ?? 0, logHeight ?? 0).catch((e: unknown) => setOptionError(errorMessage(e, t)));
  };
  // the side panel keeps SIDE_MIN, and leaves the chapter list CHAPTERS_MIN; the workspace's padding isn't room
  const sideLimits = (): [number, number] => {
    const ws = workspace.current;
    if (ws === null) return [SIDE_MIN, SIDE_MIN];
    const cs = getComputedStyle(ws);
    const inner = ws.clientWidth - parseFloat(cs.paddingLeft) - parseFloat(cs.paddingRight);
    return [SIDE_MIN, inner - CHAPTERS_MIN];
  };

  const tabs: Tab[] = libraryActions ? ['options', 'activity', 'library'] : ['options', 'activity'];

  // the failures of every group: an ended one's summary, else its failed rows so far
  const failed = state.groups.reduce(
    (n, g) => n + (g.summary ? g.summary.failures.length : tally(g.jobs).failed),
    0,
  );

  return (
    <div ref={frame} className={`app${view === 'simple' ? ' simple' : ''}${revealing ? ' revealing' : ''}`}>
      <SourceBar
        state={state}
        onLoad={load}
        readClipboard={() => api.readClipboard()}
        onClear={clear}
        onOptions={setOptions}
        onPick={pickFilter}
        onError={setOptionError}
        loadRefusal={loadRefusal}
        optionError={optionError}
        onOpenSettings={() => setSettingsOpen(true)}
        settingsOpen={settingsOpen}
        onOpenHistory={() => setHistoryOpen(true)}
        loadHistory={() => maskHistory(api.history(), api.sessionHistory())}
        historyOpen={historyOpen}
        settingsRef={gear}
        simple={view === 'simple'}
      />

      {view === 'full' && (
        <main
          className="workspace"
          ref={workspace}
          style={sideWidth ? ({ '--side-width': `${sideWidth}px` } as React.CSSProperties) : undefined}
        >
          <ChapterPanel
            state={state}
            chapters={chapters}
            selected={selected}
            marks={marks}
            markNotes={markNotes}
            disabled={busy}
            onToggle={(index, on) => api.setSelected(index, on)}
            onToggleMany={(indices, on) => api.setSelectedMany(indices, on)}
            onSetAll={(on) => api.setAll(on)}
            onRange={(text) => api.selectRange(text)}
            onVolumes={(text) => api.setVolumes(text)}
            onDownloadMissing={() => api.downloadMissing()}
            onDeleteSeries={api.deleteSeries ? () => setDeleteOpen(true) : undefined}
            onReload={() => load(state.url)}
            onError={setActionError}
          />

          <Splitter
            orientation="vertical"
            className="splitter"
            label={t('app.resizeSide')}
            size={() => side.current?.offsetWidth ?? SIDE_MIN}
            limits={sideLimits}
            onResize={setSideDrag}
            onCommit={(px) => savePanes(px, logHeight)}
          />

          <aside className="side" ref={side} aria-label={t('app.download')}>
            <div className="tabs" role="tablist" aria-label={t('app.tabs.label')}>
              <TabButton id="options" tab={tab} onSelect={setTab} tabs={tabs}>
                <SlidersIcon size={15} /> {t('app.tabs.options')}
              </TabButton>
              <TabButton id="activity" tab={tab} onSelect={setTab} tabs={tabs}>
                <ActivityIcon size={15} /> {t('app.tabs.activity')}
                {state.running ? (
                  <span className="tab-badge live" aria-label={t('app.running')}>
                    <Spinner size={11} />
                  </span>
                ) : failed > 0 ? (
                  <span className="tab-badge danger" aria-label={t('count.failed', { count: failed })}>
                    {failed}
                  </span>
                ) : state.summary ? (
                  <span className="tab-badge success" aria-label={t('app.finished')} />
                ) : null}
              </TabButton>
              {libraryActions && (
                <TabButton id="library" tab={tab} onSelect={setTab} tabs={tabs}>
                  <BooksIcon size={15} /> {t('app.tabs.library')}
                  {state.library?.running ? (
                    <span className="tab-badge live" aria-label={t('app.running')}>
                      <Spinner size={11} />
                    </span>
                  ) : null}
                </TabButton>
              )}
            </div>

            {/* every panel stays mounted, so each tab's aria-controls has a target */}
            <div
              className="side-body"
              role="tabpanel"
              id="panel-options"
              aria-labelledby="tab-options"
              tabIndex={0}
              hidden={tab !== 'options'}
            >
              <OptionsPanel
                state={state}
                onOptions={setOptions}
                onChooseFolder={async () => {
                  setOptionError('');
                  await api.chooseFolder(t('options.folder.dialogTitle'));
                }}
                onError={setOptionError}
              />
            </div>
            <div
              className="side-body"
              role="tabpanel"
              id="panel-activity"
              aria-labelledby="tab-activity"
              tabIndex={0}
              hidden={tab !== 'activity'}
            >
              <ActivityPanel
                state={state}
                onOpenFolder={(id) => {
                  api.openFolder(id).catch((e) => setActionError(errorMessage(e, t)));
                }}
                onCancelGroup={(id) => {
                  api.cancelGroup(id).catch((e) => setActionError(errorMessage(e, t)));
                }}
                onResume={(id) => {
                  setActionError('');
                  api.resume(id).catch((e) => setActionError(errorMessage(e, t)));
                }}
                onRestart={(id, key) => {
                  setActionError('');
                  api.restart(id, key).catch((e) => setActionError(errorMessage(e, t)));
                }}
              />
            </div>

            {libraryActions && (
              <div
                className="side-body"
                role="tabpanel"
                id="panel-library"
                aria-labelledby="tab-library"
                tabIndex={0}
                hidden={tab !== 'library'}
              >
                <LibraryPanel
                  actions={libraryActions}
                  status={state.library}
                  visible={tab === 'library'}
                  loadedURL={state.loaded ? state.url : ''}
                  onLoad={load}
                />
              </div>
            )}

            <DownloadDock
              state={state}
              error={actionError}
              chapters={chapters}
              selected={selected}
              onStart={() => {
                setActionError('');
                api.start().catch((e) => setActionError(errorMessage(e, t)));
              }}
              onCancel={() => {
                api.cancel().catch((e) => setActionError(errorMessage(e, t)));
              }}
            />
          </aside>
        </main>
      )}

      {settingsOpen && (
        <SettingsDialog
          state={state}
          onClose={() => setSettingsOpen(false)}
          onCheckUpdates={(on) => {
            api.setCheckUpdates(on).catch((e: unknown) => setOptionError(errorMessage(e, t)));
          }}
          onSimpleStart={(on) => {
            api.setSimpleStart(on).catch((e: unknown) => setOptionError(errorMessage(e, t)));
          }}
          onOpenURL={(url) => api.openURL(url)}
          onError={setOptionError}
        />
      )}
      {deleteOpen && api.deleteInfo && api.deleteSeries && api.onDeleteProgress && (
        <DeleteSeriesDialog
          load={api.deleteInfo}
          onDelete={api.deleteSeries}
          onProgress={api.onDeleteProgress}
          onClose={() => setDeleteOpen(false)}
        />
      )}
      {historyOpen && (
        <HistoryDialog
          load={() => api.sessionHistory()}
          onClear={() => api.clearHistory()}
          onClose={() => setHistoryOpen(false)}
          onOpenURL={(url) => api.openURL(url)}
          onLoadURL={(url) => {
            setHistoryOpen(false);
            load(url);
          }}
        />
      )}
      {logOpen && (
        <LogDrawer
          log={log}
          onClose={() => setLogOpen(false)}
          height={logHeight}
          limits={() => [LOG_MIN, Math.max(LOG_MIN, window.innerHeight - LOG_ROOM)]}
          onResize={setLogDrag}
          onCommit={(px) => savePanes(sideWidth, px)}
          onClear={() => {
            api.clearLog().catch(() => undefined);
          }}
        />
      )}
      {state.permanent && api.answerPermanent && (
        <PermanentDialog
          ask={state.permanent}
          onAnswer={(yes) => {
            api.answerPermanent!(state.permanent!.id, yes).catch((e: unknown) => setOptionError(errorMessage(e, t)));
          }}
        />
      )}
      {state.browserAlert !== '' && (
        <BrowserAlert
          message={say(t, state.browserAlertMsg, state.browserAlert)}
          onShow={() => {
            api.showBrowser().catch(() => undefined);
          }}
          onDismiss={() => {
            api.dismissBrowserAlert().catch(() => undefined);
          }}
        />
      )}
      <StatusBar
        log={log}
        version={state.version}
        releaseURL={state.releaseURL}
        update={state.update}
        open={logOpen}
        onToggle={() => setLogOpen((o) => !o)}
        onOpenURL={(url) => api.openURL(url)}
        onUpdate={() => api.update()}
      />
    </div>
  );
}

function TabButton({
  id,
  tab,
  onSelect,
  tabs,
  children,
}: {
  id: Tab;
  tab: Tab;
  onSelect: (t: Tab) => void;
  /** The tabs shown, in order, which the arrow keys go through */
  tabs: Tab[];
  children: React.ReactNode;
}) {
  const on = id === tab;
  return (
    <button
      type="button"
      role="tab"
      id={`tab-${id}`}
      aria-selected={on}
      aria-controls={`panel-${id}`}
      tabIndex={on ? 0 : -1}
      className={`tab${on ? ' on' : ''}`}
      onClick={() => onSelect(id)}
      onKeyDown={(e) => {
        if (e.key === 'ArrowLeft' || e.key === 'ArrowRight') {
          e.preventDefault();
          const at = tabs.indexOf(id);
          const next = tabs[(at + (e.key === 'ArrowRight' ? 1 : tabs.length - 1)) % tabs.length];
          onSelect(next);
          document.getElementById(`tab-${next}`)?.focus();
        }
      }}
    >
      {children}
    </button>
  );
}

/** The Library tab's calls, null when the backend has none */
function libraryActionsOf(api: Api): LibraryActions | null {
  const { library, libraryAdd, librarySet, libraryRemove, libraryUpdate, libraryStop, libraryShowFile } = api;
  if (!library || !libraryAdd || !librarySet || !libraryRemove || !libraryUpdate || !libraryStop || !libraryShowFile) {
    return null;
  }
  return { library, libraryAdd, librarySet, libraryRemove, libraryUpdate, libraryStop, libraryShowFile };
}
