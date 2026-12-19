import { describe, expect, it } from 'vitest';
import { CATALOG, createT, createTemplate, fill, LANG_INFO, loadCatalog, resolveLanguage, say } from './index';

describe('resolveLanguage', () => {
  it('takes the saved language over the system', () => {
    expect(resolveLanguage('es', ['ca-ES'])).toBe('es');
    expect(resolveLanguage('ja', ['en-US'])).toBe('ja');
  });

  it('follows the system by primary subtag, first supported wins', () => {
    expect(resolveLanguage('', ['ca-ES-valencia'])).toBe('ca');
    expect(resolveLanguage('', ['fr-FR', 'es-MX', 'en-US'])).toBe('es');
    expect(resolveLanguage('', ['EN-gb'])).toBe('en');
    expect(resolveLanguage('', ['ja-JP', 'en-US'])).toBe('ja');
  });

  it('falls back to English when nothing is supported', () => {
    expect(resolveLanguage('', ['fr-FR'])).toBe('en');
    expect(resolveLanguage('', [])).toBe('en');
  });
});

describe('fill', () => {
  it('fills known placeholders and keeps unknown ones', () => {
    expect(fill('Download for {{os}}', { os: 'Linux' })).toBe('Download for Linux');
    expect(fill('{{a}} {{b}}', { a: 1 })).toBe('1 {{b}}');
    expect(fill('{{constructor}}', {})).toBe('{{constructor}}');
  });
});

describe('createT', () => {
  const catalog = {
    en: {
      'count.chapter_one': '{{count}} chapter',
      'count.chapter_other': '{{count}} chapters',
      'app.title': 'Manga Downloader',
      'app.only_en': 'English only',
    },
    es: {
      'count.chapter_one': '{{count}} capítulo',
      'count.chapter_other': '{{count}} capítulos',
      'app.title': 'Descargador',
    },
  };

  it('picks the plural form by count, falling back to _other', () => {
    expect(createT('en', catalog)('count.chapter', { count: 1 })).toBe('1 chapter');
    expect(createT('en', catalog)('count.chapter', { count: 0 })).toBe('0 chapters');
    expect(createT('es', catalog)('count.chapter', { count: 1000000 })).toBe('1.000.000 capítulos');
  });

  it('groups the digits of a numeric count, while the plural still reads the number', () => {
    // Catalan's 1.000 is not the singular: the plural is read from 1000, not from the text "1.000"
    expect(createT('ca')('count.chapter', { count: 1000 })).toBe('1.000 capítols');
    expect(createT('en')('count.chapter', { count: 1134 })).toBe('1,134 chapters');
    expect(createT('en')('count.chapter', { count: 1 })).toBe('1 chapter');
    expect(createT('ja')('count.chapter', { count: 1000 })).toBe('1,000話');
    // Spanish leaves four digits ungrouped, as CLDR does
    expect(createT('es')('count.chapter', { count: 1134 })).toBe('1134 capítulos');
  });

  it('keeps a count given as a string as it is written', () => {
    expect(createT('en', catalog)('count.chapter', { count: '1,134' })).toBe('1,134 chapters');
  });

  it('uses the language, then English, then the key', () => {
    const es = createT('es', catalog);
    expect(es('app.title')).toBe('Descargador');
    expect(es('app.only_en')).toBe('English only');
    expect(es('app.missing')).toBe('app.missing');
    expect(es('count.missing', { count: 2 })).toBe('count.missing');
  });

  it('fills the variables of the picked form', () => {
    expect(createT('es', catalog)('count.chapter', { count: 3 })).toBe('3 capítulos');
  });

  it('translates from the bundled catalog', () => {
    expect(createT('es')('common.close')).toBe('Cerrar');
    expect(createT('ca')('count.chapter', { count: 2 })).toBe('2 capítols');
    expect(createT('en')('count.chapter', { count: 1 })).toBe('1 chapter');
    expect(CATALOG.en?.['common.close']).toBe('Close');
  });

  it('translates into Japanese, whose one plural form is _other', () => {
    expect(createT('ja')('common.close')).toBe('閉じる');
    expect(createT('ja')('count.chapter', { count: 1 })).toBe('1話');
    expect(createT('ja')('count.chapter', { count: 12 })).toBe('12話');
    expect(LANG_INFO.ja.name).toBe('日本語');
  });

  it('builds the catalog from namespace files, nested keys included', () => {
    const built = loadCatalog({
      '../locales/en/app.json': { title: 'Title', hint: { short: 'Short' } },
      '../locales/xx/app.json': { title: 'ignored' },
    });
    expect(built).toEqual({ en: { 'app.title': 'Title', 'app.hint.short': 'Short' } });
  });
});

describe('createTemplate', () => {
  it('returns the message with its placeholders unfilled', () => {
    const catalog = { en: { 'app.hi': 'Hi {{name}}' } };
    expect(createTemplate('en', catalog)('app.hi', { name: 'x' })).toBe('Hi {{name}}');
  });
});

describe('say', () => {
  const es = createT('es');

  it('translates a message with its args', () => {
    const msg = { key: 'library.reason.failedChapters', args: { count: 2 }, text: '2 chapters failed' };
    expect(say(es, msg, '2 chapters failed')).toBe('2 capítulos fallidos');
  });

  it('falls back to the message text for a key the catalog lacks', () => {
    const msg = { key: 'log.nope', text: 'English text' };
    expect(say(es, msg, 'plain')).toBe('English text');
  });

  it('uses the plain text when there is no message', () => {
    expect(say(es, undefined, 'plain')).toBe('plain');
  });
});

describe('Ukrainian', () => {
  const uk = createT('uk');

  it('writes sizes the Ukrainian way, and English as the Go side does', () => {
    const args = { count: 712, title: 'X', folder: '/m/X', size: 6_400_000_000 };
    expect(uk('log.deletedSeries', args)).toBe('Серію X видалено з /m/X (712 файлів, 6,4 ГБ)');
    expect(createT('en')('log.deletedSeries', args)).toBe('Deleted series X from /m/X (712 files, 6.4 GB)');
    const msg = { key: 'activity.cleanup', args: { count: 3, size: 912_400 }, text: '' };
    expect(say(uk, msg, '')).toBe('До Кошика переміщено 3 файли-дублікати (912,4 КБ)');
  });

  it('follows a Ukrainian system', () => {
    expect(resolveLanguage('', ['uk-UA', 'en-US'])).toBe('uk');
    expect(LANG_INFO.uk.name).toBe('Українська');
  });

  it('picks one, few and many by the count', () => {
    const chapters = (count: number) => uk('count.chapter', { count });
    expect(chapters(1)).toBe('1 розділ');
    expect(chapters(21)).toBe('21 розділ');
    expect(chapters(2)).toBe('2 розділи');
    expect(chapters(24)).toBe('24 розділи');
    expect(chapters(5)).toBe('5 розділів');
    expect(chapters(11)).toBe('11 розділів');
    expect(chapters(12)).toBe('12 розділів');
    expect(chapters(0)).toBe('0 розділів');
    expect(chapters(111)).toBe('111 розділів');
  });

  it('renders a message the Go side sent', () => {
    const msg = { key: 'log.queued', args: { title: 'Berserk', count: 3 }, text: 'Added 3 chapters of Berserk to its download' };
    expect(say(uk, msg, msg.text)).toBe('До завантаження серії Berserk додано 3 розділи');
  });

  it('renders a library notice the Go side matched', () => {
    const text = 'senkuro.com needs a real browser: starting it with a visible window (this can take a few seconds)...';
    const msg = { key: 'notice.browser.startingVisible', args: { host: 'senkuro.com' }, text };
    expect(say(uk, msg, text)).toBe(
      'Для senkuro.com потрібен справжній браузер: він запускається з видимим вікном (це може тривати кілька секунд)…',
    );
    expect(say(createT('es'), msg, text)).toBe(text);
  });
});
