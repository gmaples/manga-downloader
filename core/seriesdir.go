// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package core

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"golang.org/x/text/language"

	"github.com/elboletaire/manga-downloader/grabber"
	"github.com/elboletaire/manga-downloader/packer"
)

// LanguageMultiple tags a run whose chapters name more than one language
const LanguageMultiple = "mul"

// SeriesDir is the folder a run with series folders saves into: one folder
// named after title (packer.SanitizeDirname, shortened so the whole name fits
// packer.MaxNameBytes) inside root, with " [lang]" appended when lang isn't empty. root is used as given, so the folder picker
// still picks the parent and reruns reuse the same folder.
func SeriesDir(root, title, lang string) string {
	suffix := ""
	if lang != "" {
		suffix = " [" + lang + "]"
	}
	name := packer.SanitizeDirname(title, packer.MaxNameBytes-len(suffix)) + suffix

	return filepath.Join(root, name)
}

// FolderLanguageNone is the folder language that means no tag
const FolderLanguageNone = "none"

// CheckFolderLanguage returns v as a folder language: "" (none given),
// FolderLanguageNone, LanguageMultiple, or a language tag in its usual form
// ("pt-br" is "pt-BR"); an error for anything else
func CheckFolderLanguage(v string) (string, error) {
	v = strings.TrimSpace(v)
	switch strings.ToLower(v) {
	case "", FolderLanguageNone, LanguageMultiple:
		return strings.ToLower(v), nil
	}
	tag, ok := languageTag(v)
	if !ok {
		return "", fmt.Errorf("must be a language tag such as en, ru or pt-BR, %q for several, or %q for no tag", LanguageMultiple, FolderLanguageNone)
	}

	return tag, nil
}

// SeriesFolderFor is the folder of a series inside root with folder language
// lang (see CheckFolderLanguage): SeriesFolderDir for "", the untagged
// folder for FolderLanguageNone, else the folder tagged lang
func SeriesFolderFor(root, title, lang string) string {
	switch lang {
	case "":
		return SeriesFolderDir(root, title)
	case FolderLanguageNone:
		return SeriesDir(root, title, "")
	}

	return SeriesDir(root, title, lang)
}

// GuessFolderLanguage is the folder language of a series that has none
// written yet, for the library to write once. The language the series tells
// for sure comes first (FolderLanguage's guess from its chapters, the
// language filter and the site), so a second series of the same title in
// another language gets a folder tagged with its own language rather than
// the first one's: an existing folder is kept for a known language only
// when it's the untagged one and already holds a file this update would
// write (see holdsFilesOf), so a series saved there before keeps its files.
// When nothing tells, the series' folder already in root is kept (see
// SeriesFolderDir; FolderLanguageNone for an untagged one), else
// FolderLanguageNone.
func (s *Series) GuessFolderLanguage(chapters grabber.Filterables) string {
	root, filter := "", ""
	if s.settings != nil {
		root, filter = s.settings.OutputDir, s.settings.Language
	}
	declared := ""
	if p, ok := s.Site.(grabber.PageLanguager); ok {
		declared = p.PageLanguage()
	}
	if tag := FolderLanguage(chapters, filter, s.Languages, s.Title, declared); tag != "" {
		if plain := SeriesDir(root, s.Title, ""); s.holdsFilesOf(plain, chapters) {
			return FolderLanguageNone
		}
		return tag
	}
	dir := SeriesFolderDir(root, s.Title)
	if info, err := os.Stat(dir); err == nil && info.IsDir() {
		if dir == SeriesDir(root, s.Title, "") {
			return FolderLanguageNone
		}
		name := filepath.Base(dir)
		return name[strings.LastIndex(name, " [")+2 : len(name)-1]
	}

	return FolderLanguageNone
}

// holdsFilesOf reports whether dir holds a file a download of chapters with
// the series' settings would write, by the names --skip-existing checks: a
// chapter's, a volume's or the bundle's
func (s *Series) holdsFilesOf(dir string, chapters grabber.Filterables) bool {
	if info, err := os.Stat(dir); err != nil || !info.IsDir() || s.Site == nil {
		return false
	}
	format := s.Site.GetFormat()
	for _, chap := range chapters {
		if name, err := packer.ChapterName(s.Title, s.Site.GetFilenameTemplate(), format, grabber.ChapterOf(chap)); err == nil && packer.Exists(dir, name) {
			return true
		}
	}
	if s.settings == nil {
		return false
	}
	if s.settings.Bundle {
		if name, err := s.bundleName(chapters, AllChaptersRange(chapters).String()); err == nil && packer.Exists(dir, name) {
			return true
		}
	}
	if spec, err := ParseVolumes(s.settings.Volumes); err == nil && spec != nil {
		if volumes, _, err := GroupVolumes(chapters, spec); err == nil {
			for _, v := range volumes {
				if name, err := s.volumeName(v); err == nil && packer.Exists(dir, name) {
					return true
				}
			}
		}
	}

	return false
}

// SeriesFolderDir is the folder of a series inside root when saving into series
// folders: SeriesDir with no tag, unless that folder doesn't exist and root
// holds exactly one tagged folder of the series ("Title [ru]", as the fork's
// language tag named them), which is then reused. It never guesses a tag.
func SeriesFolderDir(root, title string) string {
	plain := SeriesDir(root, title, "")
	if info, err := os.Stat(plain); err == nil && info.IsDir() {
		return plain
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return plain
	}
	found := ""
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		name := e.Name()
		open := strings.LastIndex(name, " [")
		if open < 0 || !strings.HasSuffix(name, "]") {
			continue
		}
		tag := name[open+2 : len(name)-1]
		if _, ok := languageTag(tag); !ok && tag != LanguageMultiple {
			continue
		}
		if filepath.Join(root, name) != SeriesDir(root, title, tag) {
			continue
		}
		if found != "" {
			return plain
		}
		found = filepath.Join(root, name)
	}
	if found == "" {
		return plain
	}

	return found
}

// languaged is a listed chapter that says its language (grabber.Chapter)
type languaged interface {
	GetLanguage() string
}

// FolderLanguage resolves the language tag of a run's folder, "" for none, first match wins:
//
//  1. the chapters' own languages: one known language is its tag, more than
//     one is LanguageMultiple
//  2. filter, the language filter in force, unless it's blank, "all" or "any",
//     and only when the site lists languages (options isn't nil): a site
//     with no language choice ignores the filter, so it tells nothing
//  3. options, the site's language list, when it lists exactly one language
//  4. declared, the language the site's page declares (<html lang>), when
//     title is written in a script of that language (see declaredFits), as
//     some sites declare a template's default ("en") whatever they publish
//  5. the script of the chapter titles, then of title, only when the script
//     belongs to one language (see scriptLanguage)
//  6. "": no tag, as nothing tells the language with confidence
//
// Values that don't parse as a language tag ("English", "raw") are skipped,
// so they never end up in a folder name. Tags come out in their usual form
// ("pt-br" is "pt-BR").
func FolderLanguage(chapters grabber.Filterables, filter string, options *grabber.FilterOptions, title, declared string) string {
	seen := map[string]bool{}
	var found []string
	for _, chap := range chapters {
		l, ok := chap.(languaged)
		if !ok {
			continue
		}
		if tag, ok := languageTag(l.GetLanguage()); ok && !seen[tag] {
			seen[tag] = true
			found = append(found, tag)
		}
	}
	switch {
	case len(found) == 1:
		return found[0]
	case len(found) > 1:
		return LanguageMultiple
	}

	if options != nil {
		switch strings.ToLower(strings.TrimSpace(filter)) {
		case "", grabber.FilterAll, "any":
		default:
			if tag, ok := languageTag(filter); ok {
				return tag
			}
		}
	}

	if options != nil && len(options.Values) == 1 {
		if tag, ok := languageTag(options.Values[0]); ok {
			return tag
		}
	}

	if tag, ok := languageTag(declared); ok && declaredFits(tag, title) {
		return tag
	}

	var titles strings.Builder
	for _, chap := range chapters {
		titles.WriteString(chap.GetTitle())
		titles.WriteByte(' ')
	}
	if tag := scriptLanguage(titles.String()); tag != "" {
		return tag
	}
	if tag := scriptLanguage(title); tag != "" {
		return tag
	}

	return ""
}

// languageTag returns v as a language tag in its usual form, and false when v
// isn't one, or is "und"
func languageTag(v string) (string, bool) {
	v = strings.TrimSpace(v)
	if v == "" {
		return "", false
	}
	tag, err := language.Parse(v)
	if err != nil {
		return "", false
	}
	s := tag.String()
	if s == "und" {
		return "", false
	}

	return s, true
}

// declaredFits reports whether title is written in the script of the
// declared language tag: Cyrillic for ru, Latin for en, kana or Han for ja,
// and so on. A title with no letters of that script doesn't fit, so a
// template's lang="en" never tags a Cyrillic or Japanese title.
func declaredFits(tag, title string) bool {
	script, _ := language.Make(tag).Script()
	var tables []*unicode.RangeTable
	switch script.String() {
	case "Cyrl":
		tables = []*unicode.RangeTable{unicode.Cyrillic}
	case "Latn":
		tables = []*unicode.RangeTable{unicode.Latin}
	case "Jpan":
		tables = []*unicode.RangeTable{unicode.Hiragana, unicode.Katakana, unicode.Han}
	case "Kore":
		tables = []*unicode.RangeTable{unicode.Hangul}
	case "Hans", "Hant":
		tables = []*unicode.RangeTable{unicode.Han}
	default:
		return false
	}
	for _, r := range title {
		if unicode.In(r, tables...) {
			return true
		}
	}

	return false
}

// scriptLanguage returns the language of s when its letters belong to one
// language, "" otherwise: Ukrainian-only letters (Ї Є Ґ) are uk, Russian
// letters Ukrainian doesn't have (Ы Э Ъ) ru, kana ja and Hangul ko. Ы and Э are
// Belarusian too and Ъ Bulgarian: tagging those few titles ru is the price of
// tagging Russian ones. Other Cyrillic, Han (Chinese or Japanese kanji) and
// Latin text tell no single language, so they give no tag.
func scriptLanguage(s string) string {
	var ukrainian, russian, kana, hangul bool
	for _, r := range s {
		switch {
		case strings.ContainsRune("ЇїЄєҐґ", r):
			ukrainian = true
		case strings.ContainsRune("ЫыЭэЪъ", r):
			russian = true
		case unicode.In(r, unicode.Hiragana, unicode.Katakana):
			kana = true
		case unicode.Is(unicode.Hangul, r):
			hangul = true
		}
	}
	switch {
	case ukrainian:
		return "uk"
	case russian:
		return "ru"
	case kana:
		return "ja"
	case hangul:
		return "ko"
	}

	return ""
}

// OutputDir is the folder the series' Download saves into
func (s *Series) OutputDir() string {
	if s.settings == nil {
		return ""
	}

	return s.settings.OutputDir
}

// WithOutputDir returns a copy of the series that downloads into dir, with
// its own copy of the settings, so the settings the series was opened with,
// and the window that shows them, keep the folder the user picked. The
// site-rate-limits file stays in the folder picked, the download root.
func (s *Series) WithOutputDir(dir string) *Series {
	c := *s
	settings := grabber.Settings{}
	if s.settings != nil {
		settings = *s.settings
	}
	if c.limitsDir == "" {
		c.limitsDir = settings.OutputDir
	}
	settings.OutputDir = dir
	// dir is already the series' folder, so Dir doesn't add another
	settings.SeriesFolder = false
	c.settings = &settings

	return &c
}

// WithLimitsDir returns a copy of the series whose pacing files
// (site-rate-limits.txt, site-parallel.txt, site-mirrors.txt) are the ones
// in dir, whatever folder it saves into: for a front end whose downloads
// save into several roots but share one set of pacing files
func (s *Series) WithLimitsDir(dir string) *Series {
	c := *s
	c.limitsDir = dir

	return &c
}

// WithSettings returns a copy of the series that reads settings, for a front
// end that downloads the series again with other settings while an earlier
// download of it, with its own, is still going
func (s *Series) WithSettings(settings *grabber.Settings) *Series {
	c := *s
	c.settings = settings

	return &c
}
