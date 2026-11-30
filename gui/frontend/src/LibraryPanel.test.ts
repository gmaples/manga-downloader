import { createElement } from 'react';
import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it } from 'vitest';
import { I18nProvider } from './i18n/react';
import { addableKeys, formChanges, formKeys, listed, optionPairs } from './library';
import { LibraryView } from './LibraryPanel';
import { sampleLibrary } from './LibraryPanel.test-data';
import type { Library } from './types';

const noop = () => undefined;
const render = (
  lib: Library | null,
  extra: { loadedURL?: string; editing?: string; error?: string; pref?: 'en' | 'uk' } = {},
) =>
  renderToStaticMarkup(
    createElement(
      I18nProvider,
      { pref: extra.pref ?? 'en', persist: async () => undefined, systemLanguages: ['en'] },
      createElement(LibraryView, {
        lib,
        error: extra.error ?? '',
        loadedURL: extra.loadedURL ?? '',
        editing: extra.editing,
        onAdd: noop,
        onUpdate: noop,
        onStop: noop,
        onSave: noop,
        onRemove: noop,
        onShowFile: noop,
        onLoad: noop,
      }),
    ),
  );

const idle: Library = { ...sampleLibrary, running: false };

describe('LibraryView', () => {
  it('lists each series with its folder, options and last update', () => {
    const html = render(idle);
    expect(html).toContain('One Piece');
    expect(html).toContain('J:\\Manga\\One Piece [en]');
    expect(html).toContain('folder-language: en');
    expect(html).toContain('12 saved, 3 already there, 1 failed');
    expect(html).toContain('(2 locked chapters left out)');
    expect(html).toContain('Updating…');
    expect(html).toContain('Waiting to update');
    expect(html).toContain('Its settings don&#x27;t work: format &quot;nope&quot;');
    expect(html).toContain('The update failed: site not recognised');
    expect(html).toContain('Update all 4 series');
    expect(html).toContain('Saves into J:\\Manga unless an entry says otherwise');
  });

  it('shows the url as the title until the title is known', () => {
    const html = render(idle);
    expect(html).toMatch(/class="link-btn"[^>]*>https:\/\/example.com\/b</);
  });

  it('offers Stop while the updates run, and no Update for a series queued or updating', () => {
    const html = render(sampleLibrary);
    expect(html).toContain('>Stop<');
    expect(html).not.toContain('Update all');
    const updates = [...html.matchAll(/<button type="button" class="btn small"( disabled="")?>Update<\/button>/g)];
    expect(updates.map((m) => m[1] !== undefined)).toEqual([false, true, true, false]);
  });

  it('adds the loaded series only when it is not in the library', () => {
    expect(render(idle)).toMatch(/disabled="" title="Load a series to add it">Add this series/);
    expect(render(idle, { loadedURL: 'https://example.com/a' })).toMatch(
      /disabled="" title="The loaded series is in the library already">Add this series/,
    );
    expect(render(idle, { loadedURL: 'https://example.com/new' })).toMatch(
      /<button type="button" class="btn small">Add this series/,
    );
  });

  it('opens a form with the common keys, the entry own keys and a picker for the rest', () => {
    const html = render(idle, { editing: 'https://example.com/a\u0000en' });
    for (const key of ['language', 'scanlator', 'folder-language', 'format', 'output-dir', 'volumes', 'bundle']) {
      expect(html).toContain(`<span class="label mono">${key}</span>`);
    }
    expect(html).toContain('<option value="skip-pages">skip-pages</option>');
    expect(html).not.toContain('<option value="bundle">');
    expect(html).toContain('An empty field takes the option out of the entry.');
  });

  it('words a common mistake in the window language', () => {
    expect(render(idle)).toContain('format &quot;nope&quot; doesn&#x27;t work: must be cbz');
    expect(render(idle, { pref: 'uk' })).toContain('Її параметри не працюють: format «nope» не працює');
  });

  it('says what is wrong with a file that does not read, and offers no update', () => {
    const html = render({ ...idle, error: 'line 3: unknown key "fromat"' });
    expect(html).toContain(
      'series.yaml doesn&#x27;t read, so nothing can be updated: line 3: unknown key &quot;fromat&quot;',
    );
    expect(html).toMatch(/disabled="">Update all 4 series/);
  });

  it('explains an empty library, and one with no settings folder', () => {
    expect(render({ ...idle, entries: [] })).toContain('No series yet.');
    expect(render({ ...idle, path: '' })).toContain('There&#x27;s no settings folder');
  });

  it('is translated, with the language’s plural', () => {
    const html = render(idle, { pref: 'uk' });
    expect(html).toContain('Оновити всі 4 серії');
    expect(html).toContain('(2 заблоковані розділи пропущено)');
  });
});

describe('library form', () => {
  const entry = sampleLibrary.entries[0];

  it('shows the common keys first, then the entry and added keys in order', () => {
    expect(formKeys(entry, ['skip-pages'])).toEqual([
      'language',
      'scanlator',
      'folder-language',
      'format',
      'output-dir',
      'volumes',
      'bundle',
      'skip-pages',
    ]);
  });

  it('offers the keys not shown', () => {
    expect(addableKeys(['format', 'bundle', 'retry'], ['format'])).toEqual(['bundle', 'retry']);
  });

  it('writes only the keys changed, trimmed, and "" for a key emptied', () => {
    const opened = { language: 'en', 'folder-language': 'en', bundle: 'false' };
    expect(formChanges(opened, { ...opened, language: ' es ', scanlator: '', format: '   ' })).toEqual({
      language: 'es',
    });
    expect(formChanges(opened, { ...opened, bundle: '' })).toEqual({ bundle: '' });
    // a key the form left as it opened is not sent, so a value written meanwhile stays
    expect(formChanges(opened, { ...opened })).toEqual({});
  });

  it('lists the options in key order', () => {
    expect(optionPairs(entry)).toEqual(['bundle: false', 'folder-language: en', 'language: en']);
  });

  it('tells a listed url', () => {
    expect(listed(sampleLibrary.entries, 'https://example.com/a')).toBe(true);
    expect(listed(sampleLibrary.entries, '')).toBe(false);
  });
});
