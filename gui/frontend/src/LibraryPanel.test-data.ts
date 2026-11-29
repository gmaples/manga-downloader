// A library with an entry in each state, for the Library tab's tests.

import type { Library } from './types';

export const sampleLibrary: Library = {
  path: 'C:\\Users\\me\\AppData\\Roaming\\manga-downloader\\series.yaml',
  exists: true,
  error: '',
  outputDir: 'J:\\Manga',
  keys: ['format', 'language', 'output-dir', 'scanlator', 'folder-language', 'volumes', 'bundle', 'skip-pages'],
  running: true,
  entries: [
    {
      url: 'https://example.com/a',
      title: 'One Piece',
      line: 4,
      options: { language: 'en', 'folder-language': 'en', bundle: 'false' },
      folder: 'J:\\Manga\\One Piece [en]',
      problem: '',
      state: '',
      result: { saved: 12, existing: 3, failed: 1, locked: 2, cancelled: false, error: '' },
    },
    {
      url: 'https://example.com/b',
      title: '',
      line: 8,
      options: {},
      folder: 'J:\\Manga',
      problem: '',
      state: 'updating',
      result: null,
    },
    {
      url: 'https://example.com/c',
      title: 'Gintama',
      line: 9,
      options: { format: 'nope' },
      folder: 'J:\\Manga',
      problem: 'format "nope": must be cbz, cbr, raw, epub or pdf',
      state: 'queued',
      result: null,
    },
    {
      url: 'https://nowhere.example/d',
      title: '',
      line: 11,
      options: {},
      folder: 'J:\\Manga',
      problem: '',
      state: '',
      result: {
        saved: 0,
        existing: 0,
        failed: 0,
        locked: 0,
        cancelled: false,
        error: 'site not recognised',
        errorMsg: { key: 'errors.siteUnknown', text: 'site not recognised' },
      },
    },
  ],
};
