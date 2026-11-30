// The Library tab: series.yaml as a list to keep up to date. Update all and
// Update download what's missing of each series, one after another, as the
// Activity tab's run; Add this series, the URL field at the end of the list,
// Edit and Remove change only the entry, keeping the file's comments. The file
// is read again whenever the tab shows, the window gets the focus back, or the
// updates change, so a hand edit shows at once.

import { useCallback, useEffect, useState } from 'react';
import { errorMessage } from './format';
import { say } from './i18n';
import { useI18n } from './i18n/react';
import { Spinner } from './icons';
import { addableKeys, formChanges, formKeys, listed, optionPairs } from './library';
import type { Library, LibraryEntry, LibraryRef, LibraryStatus } from './types';

export interface LibraryActions {
  library: () => Promise<Library>;
  libraryAdd: () => Promise<void>;
  libraryAddURL: (url: string) => Promise<void>;
  librarySet: (at: number, key: string, changes: Record<string, string>) => Promise<void>;
  libraryRemove: (at: number, key: string) => Promise<void>;
  libraryUpdate: (refs: LibraryRef[]) => Promise<void>;
  libraryStop: () => Promise<void>;
  libraryShowFile: () => Promise<void>;
}

interface Props {
  actions: LibraryActions;
  status?: LibraryStatus;
  /** The tab shows, so the file is read again */
  visible: boolean;
  /** The URL of the loaded series, "" when none is loaded */
  loadedURL: string;
  /** Loads url in the window, for a row's title */
  onLoad: (url: string) => void;
}

export function LibraryPanel({ actions, status, visible, loadedURL, onLoad }: Props) {
  const { t } = useI18n();
  const [lib, setLib] = useState<Library | null>(null);
  const [error, setError] = useState('');

  const read = useCallback(() => {
    actions
      .library()
      .then(setLib)
      .catch((e: unknown) => setError(errorMessage(e, t)));
  }, [actions, t]);

  // read when the tab shows, and whenever the updates change, so it's current even while
  // a run has brought Activity to the front
  useEffect(() => {
    if (visible) read();
  }, [visible, read]);
  useEffect(() => {
    if (status !== undefined) read();
  }, [status?.gen, read]);
  useEffect(() => {
    window.addEventListener('focus', read);
    return () => window.removeEventListener('focus', read);
  }, [read]);

  // resolves with whether the call went through
  const act = (p: Promise<void>): Promise<boolean> => {
    setError('');
    return p
      .then(() => {
        read();
        return true;
      })
      .catch((e: unknown) => {
        setError(errorMessage(e, t));
        read();
        return false;
      });
  };

  return (
    <LibraryView
      lib={lib}
      error={error}
      loadedURL={loadedURL}
      onAdd={() => act(actions.libraryAdd())}
      onAddURL={(url) => act(actions.libraryAddURL(url))}
      onUpdate={(refs) => act(actions.libraryUpdate(refs))}
      onStop={() => act(actions.libraryStop())}
      onSave={(e, changes) => act(actions.librarySet(e.at, e.key, changes))}
      onRemove={(e) => act(actions.libraryRemove(e.at, e.key))}
      onShowFile={() => act(actions.libraryShowFile())}
      onLoad={onLoad}
    />
  );
}

interface ViewProps {
  lib: Library | null;
  error: string;
  loadedURL: string;
  onAdd: () => void;
  /** Adds url with no options; resolves with whether it was added, for the field to empty */
  onAddURL: (url: string) => Promise<boolean>;
  onUpdate: (refs: LibraryRef[]) => void;
  onStop: () => void;
  /** Saves the keys of changes, and only those, into the entry */
  onSave: (entry: LibraryRef, changes: Record<string, string>) => void;
  onRemove: (entry: LibraryRef) => void;
  onShowFile: () => void;
  onLoad: (url: string) => void;
  /** The key of the row whose form is open at first, for tests */
  editing?: string;
}

export function LibraryView({
  lib,
  error,
  loadedURL,
  onAdd,
  onAddURL,
  onUpdate,
  onStop,
  onSave,
  onRemove,
  onShowFile,
  onLoad,
  editing: editingAtFirst,
}: ViewProps) {
  const { t } = useI18n();
  const [editing, setEditing] = useState(editingAtFirst ?? '');
  const [removing, setRemoving] = useState('');
  const [url, setURL] = useState('');

  if (lib === null) {
    return (
      <div className="library">
        {error !== '' ? (
          <p className="error-text" role="alert">
            {error}
          </p>
        ) : (
          <p className="muted">
            <Spinner /> {t('library.reading')}
          </p>
        )}
      </div>
    );
  }
  if (lib.path === '') {
    return (
      <div className="library">
        <p className="muted">{t('library.noFolder')}</p>
      </div>
    );
  }
  const inLibrary = listed(lib.entries, loadedURL);

  return (
    <div className="library">
      <div className="library-head">
        <p className="library-file small muted">
          <span className="mono" title={lib.path}>
            {/* bdi + rtl keeps the end of a long path, its file name */}
            <bdi>{lib.path}</bdi>
          </span>
          <button type="button" className="btn ghost small" onClick={onShowFile}>
            {t('library.showFile')}
          </button>
        </p>
        <p className="small muted">{t('library.folder', { folder: lib.outputDir })}</p>
        <div className="library-actions">
          <button
            type="button"
            className="btn small"
            disabled={loadedURL === '' || inLibrary}
            title={inLibrary ? t('library.addListed') : loadedURL === '' ? t('library.addNone') : undefined}
            onClick={onAdd}
          >
            {t('library.add')}
          </button>
          {lib.running ? (
            <button type="button" className="btn warning small" onClick={onStop}>
              {t('library.stop')}
            </button>
          ) : (
            <button
              type="button"
              className="btn primary small"
              disabled={lib.entries.length === 0 || lib.error !== ''}
              onClick={() => onUpdate([])}
            >
              {t('library.updateAll', { count: lib.entries.length })}
            </button>
          )}
        </div>
      </div>

      {error !== '' && (
        <p className="error-text" role="alert">
          {error}
        </p>
      )}
      {lib.error !== '' && (
        <p className="error-text" role="alert">
          {t('library.fileError', { error: say(t, lib.errorMsg, lib.error) })}
        </p>
      )}
      {lib.error === '' && lib.entries.length === 0 && <p className="hint">{t('library.empty')}</p>}

      <ul className="library-list">
        {lib.entries.map((e) => (
          <li key={`${e.at}:${e.key}`} className={`library-entry${e.state !== '' ? ` ${e.state}` : ''}`}>
            <div className="library-title">
              <button type="button" className="link-btn" title={t('library.load')} onClick={() => onLoad(e.url)}>
                {e.title !== '' ? e.title : e.url}
              </button>
            </div>
            {e.title !== '' && <div className="small muted mono library-url">{e.url}</div>}
            <div className="small mono library-folder" title={e.folder}>
              <bdi>{e.folder}</bdi>
            </div>
            {optionPairs(e).length > 0 && (
              <div className="library-options small">
                {optionPairs(e).map((p) => (
                  <span key={p} className="library-option mono">
                    {p}
                  </span>
                ))}
              </div>
            )}
            <EntryStatus entry={e} />
            {e.problem !== '' && (
              <p className="warn-text small">{t('library.problem', { problem: say(t, e.problemMsg, e.problem) })}</p>
            )}

            {editing === e.key ? (
              <EntryForm
                entry={e}
                keys={lib.keys}
                onSave={(changes) => {
                  setEditing('');
                  if (Object.keys(changes).length > 0) onSave(e, changes);
                }}
                onCancel={() => setEditing('')}
              />
            ) : removing === e.key ? (
              <div className="library-row-actions">
                <span className="small">{t('library.removeAsk')}</span>
                <button
                  type="button"
                  className="btn danger-outline small"
                  onClick={() => {
                    setRemoving('');
                    onRemove(e);
                  }}
                >
                  {t('library.removeYes')}
                </button>
                <button type="button" className="btn ghost small" onClick={() => setRemoving('')}>
                  {t('library.keep')}
                </button>
              </div>
            ) : (
              <div className="library-row-actions">
                <button
                  type="button"
                  className="btn small"
                  disabled={e.state !== '' || e.url === ''}
                  onClick={() => onUpdate([{ at: e.at, key: e.key }])}
                >
                  {t('library.update')}
                </button>
                <button
                  type="button"
                  className="btn ghost small"
                  disabled={e.url === ''}
                  onClick={() => setEditing(e.key)}
                >
                  {t('library.edit')}
                </button>
                <button
                  type="button"
                  className="btn ghost small"
                  disabled={e.url === ''}
                  onClick={() => setRemoving(e.key)}
                >
                  {t('library.remove')}
                </button>
              </div>
            )}
          </li>
        ))}
      </ul>

      {lib.error === '' && (
        <form
          className="library-add"
          // the Go side says what's wrong with the text, in the window's language
          noValidate
          onSubmit={(ev) => {
            ev.preventDefault();
            void onAddURL(url).then((added) => {
              if (added) setURL('');
            });
          }}
        >
          <input
            className="input mono"
            type="url"
            value={url}
            placeholder={t('library.addURL')}
            aria-label={t('library.addURLLabel')}
            spellCheck={false}
            autoComplete="off"
            onChange={(ev) => setURL(ev.target.value)}
          />
          <button type="submit" className="btn small" disabled={url.trim() === ''}>
            {t('library.addURLButton')}
          </button>
        </form>
      )}
    </div>
  );
}

function EntryStatus({ entry }: { entry: LibraryEntry }) {
  const { t } = useI18n();
  if (entry.state === 'updating') {
    return (
      <p className="small" role="status">
        <Spinner size={11} /> {t('library.updating')}
      </p>
    );
  }
  if (entry.state === 'queued') {
    return <p className="small muted">{t('library.queued')}</p>;
  }
  const r = entry.result;
  if (r === null) return null;
  if (r.error !== '') {
    return <p className="error-text small">{t('library.failed', { reason: say(t, r.errorMsg, r.error) })}</p>;
  }
  return (
    <p className={`small${r.failed > 0 ? ' warn-text' : ' muted'}`}>
      {r.cancelled ? t('library.stopped') + ' ' : ''}
      {t('library.result', {
        saved: r.saved,
        existing: r.existing,
        failed: r.failed,
      })}
      {r.locked > 0 ? ' ' + t('library.locked', { count: r.locked }) : ''}
    </p>
  );
}

function EntryForm({
  entry,
  keys,
  onSave,
  onCancel,
}: {
  entry: LibraryEntry;
  keys: string[];
  onSave: (options: Record<string, string>) => void;
  onCancel: () => void;
}) {
  const { t } = useI18n();
  const [added, setAdded] = useState<string[]>([]);
  const [values, setValues] = useState<Record<string, string>>({
    ...entry.options,
  });
  const shown = formKeys(entry, added);
  const more = addableKeys(keys, shown);

  return (
    <form
      className="library-form"
      onSubmit={(ev) => {
        ev.preventDefault();
        onSave(formChanges(entry.options, values));
      }}
    >
      <p className="small muted">{t('library.formHint')}</p>
      {shown.map((k) => (
        <label key={k} className="field library-field">
          <span className="label mono">{k}</span>
          <input
            className="input mono"
            value={values[k] ?? ''}
            onChange={(ev) => setValues({ ...values, [k]: ev.target.value })}
          />
        </label>
      ))}
      {more.length > 0 && (
        <label className="field library-field">
          <span className="label">{t('library.addOption')}</span>
          <select
            className="input"
            value=""
            onChange={(ev) => {
              if (ev.target.value !== '') setAdded([...added, ev.target.value]);
            }}
          >
            <option value="">{t('library.pickOption')}</option>
            {more.map((k) => (
              <option key={k} value={k}>
                {k}
              </option>
            ))}
          </select>
        </label>
      )}
      <div className="library-row-actions">
        <button type="submit" className="btn primary small">
          {t('library.save')}
        </button>
        <button type="button" className="btn ghost small" onClick={onCancel}>
          {t('library.cancel')}
        </button>
      </div>
    </form>
  );
}
