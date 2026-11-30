// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package core

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/elboletaire/manga-downloader/grabber"
	"github.com/elboletaire/manga-downloader/packer"
)

// a long title is shortened so the folder name, tag included, fits 255 bytes
func TestSeriesDirLongTitle(t *testing.T) {
	name := filepath.Base(SeriesDir("root", strings.Repeat("話", 100), "zh-Hant"))
	if len(name) > packer.MaxNameBytes || !strings.HasSuffix(name, " [zh-Hant]") {
		t.Errorf("%q: %d bytes", name, len(name))
	}
}

func TestSeriesDir(t *testing.T) {
	root := filepath.Join("lib", "Manga")
	tests := []struct {
		title, lang, want string
	}{
		{"One Piece", "", filepath.Join(root, "", "One Piece")},
		{"One Piece", "en", filepath.Join(root, "", "One Piece [en]")},
		{"Ван-Пис", "ru", filepath.Join(root, "", "Ван-Пис [ru]")},
		{"Re:Zero?", "mul", filepath.Join(root, "", "Re;Zero¿ [mul]")},
		{"", "", filepath.Join(root, "", "Untitled")},
		{"../../escape", "", filepath.Join(root, "", "_._.._escape")},
		{"CON", "ja", filepath.Join(root, "", "CON_ [ja]")},
		{".hack//Sign", "ja", filepath.Join(root, "", "_hack__Sign [ja]")},
	}
	for _, tt := range tests {
		got := SeriesDir(root, tt.title, tt.lang)
		if got != tt.want {
			t.Errorf("SeriesDir(%q, %q, %q) = %q, want %q", root, tt.title, tt.lang, got, tt.want)
		}
		if filepath.Dir(got) != root {
			t.Errorf("SeriesDir(%q, %q) = %q is not one folder inside the root", tt.title, tt.lang, got)
		}
	}
}

// chaptersIn lists chapters with the given languages and titles, in pairs
func chaptersIn(langTitle ...string) grabber.Filterables {
	var out grabber.Filterables
	for i := 0; i+1 < len(langTitle); i += 2 {
		out = append(out, &grabber.Chapter{Language: langTitle[i], Title: langTitle[i+1], Number: float64(i/2 + 1)})
	}
	return out
}

func TestFolderLanguage(t *testing.T) {
	one := &grabber.FilterOptions{Values: []string{"es"}}
	two := &grabber.FilterOptions{Values: []string{"es", "en"}}
	tests := []struct {
		name     string
		chapters grabber.Filterables
		filter   string
		options  *grabber.FilterOptions
		title    string
		declared string
		want     string
	}{
		// 1. the chapters' own languages
		{"one chapter language", chaptersIn("en", "Chapter 1", "en", "Chapter 2"), "", nil, "", "", "en"},
		{"codes normalised", chaptersIn("pt-br", "Capítulo 1"), "", nil, "", "", "pt-BR"},
		{"case ignored for sameness", chaptersIn("EN", "a", "en", "b"), "", nil, "", "", "en"},
		{"several languages", chaptersIn("en", "a", "es", "b"), "", nil, "", "", LanguageMultiple},
		{"chapter language beats the filter", chaptersIn("en", "a"), "es", one, "Ван-Пис", "", "en"},
		{"unusable chapter values skipped", chaptersIn("English", "a", "xx", "b", "ja", "c"), "", nil, "", "", "ja"},
		// 2. the filter
		{"filter", chaptersIn("", "Chapter 1"), "fr", one, "", "", "fr"},
		{"filter ignored when the site lists no languages", chaptersIn("", "Chapter 1"), "en", nil, "Мир Лидейл", "", ""},
		{"filter all ignored", chaptersIn("", "Chapter 1"), "all", nil, "", "", ""},
		{"filter any ignored", chaptersIn("", "Chapter 1"), "ANY", nil, "", "", ""},
		{"unusable filter ignored", chaptersIn("", "Chapter 1"), "Español", one, "", "", "es"},
		// 3. a site that lists one language
		{"single site language", chaptersIn("", "Chapter 1"), "", one, "", "", "es"},
		{"two site languages tell nothing", chaptersIn("", "Chapter 1"), "", two, "", "", ""},
		// 4. the language the site's page declares, when the title fits it
		{"declared language", chaptersIn("", "Chapter 1"), "", nil, "Мир Лидейл", "ru", "ru"},
		{"declared region form", chaptersIn("", "Chapter 1"), "", nil, "One Piece", "en-US", "en-US"},
		{"declared en with a cyrillic title tells nothing", chaptersIn("", "Chapter 1"), "", nil, "Мир Лидейл", "en", ""},
		{"declared ru with a latin title tells nothing", chaptersIn("", "Chapter 1"), "", nil, "One Piece", "ru", ""},
		{"declared ja with kanji", chaptersIn("", "Chapter 1"), "", nil, "進撃の巨人", "ja", "ja"},
		{"declared ko with a latin title tells nothing", chaptersIn("", "Chapter 1"), "", nil, "Solo Leveling", "ko", ""},
		{"unusable declared value ignored", chaptersIn("", "Chapter 1"), "", nil, "Мир Лидейл", "russian", ""},
		{"site's one language beats the declared one", chaptersIn("", "Chapter 1"), "", one, "Мир Лидейл", "ru", "es"},
		{"declared beats the script", chaptersIn("", "Розділ 1: Їжак"), "", nil, "Берсерк", "ru", "ru"},
		// 5. scripts, chapter titles before the series title
		{"ukrainian letters", chaptersIn("", "Розділ 1: Їжак"), "", nil, "", "", "uk"},
		{"і alone is not only ukrainian", chaptersIn("", "Розділ 1: Кінець"), "", nil, "", "", ""},
		{"kana", chaptersIn("", "第1話 はじまり"), "", nil, "", "", "ja"},
		{"hangul", chaptersIn("", "제1화"), "", nil, "", "", "ko"},
		{"other cyrillic tells nothing", chaptersIn("", "Глава 1"), "", nil, "", "", ""},
		{"russian ы", chaptersIn("", "Chapter 1"), "", nil, "Врата; там бьются наши воины", "", "ru"},
		{"russian э", chaptersIn("", "Глава 1: Эльфы"), "", nil, "", "", "ru"},
		{"russian ъ", chaptersIn("", "Chapter 1"), "", nil, "Объявление", "", "ru"},
		{"ukrainian beats russian letters", chaptersIn("", "Ї ы"), "", nil, "", "", "uk"},
		{"han only tells nothing", chaptersIn("", "第一章"), "", nil, "", "", ""},
		{"kana beats han and cyrillic", chaptersIn("", "第一章 Глава の"), "", nil, "", "", "ja"},
		{"ukrainian beats kana", chaptersIn("", "の ї"), "", nil, "", "", "uk"},
		{"chapter titles before the series title", chaptersIn("", "제1화"), "", nil, "はじまり", "", "ko"},
		{"series title when chapters say nothing", chaptersIn("", "Chapter 1"), "", nil, "Єдиний", "", "uk"},
		{"cyrillic series title tells nothing", chaptersIn("", "Chapter 1"), "", nil, "Ван-Пис", "", ""},
		// 6. nothing tells
		{"latin is not english", chaptersIn("", "Chapter 1"), "", nil, "One Piece", "", ""},
		{"nothing at all", nil, "", nil, "", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := FolderLanguage(tt.chapters, tt.filter, tt.options, tt.title, tt.declared)
			if got != tt.want {
				t.Errorf("FolderLanguage = %q, want %q", got, tt.want)
			}
		})
	}
}

// WithOutputDir leaves the original series and its settings alone
func TestWithOutputDirCopiesSettings(t *testing.T) {
	settings := &grabber.Settings{OutputDir: "root", Format: "cbz"}
	series := &Series{Title: "T", settings: settings}

	moved := series.WithOutputDir(filepath.Join("root", "T [en]"))

	if settings.OutputDir != "root" || series.OutputDir() != "root" {
		t.Errorf("original changed: settings %q, series %q", settings.OutputDir, series.OutputDir())
	}
	if moved.OutputDir() != filepath.Join("root", "T [en]") {
		t.Errorf("moved.OutputDir() = %q", moved.OutputDir())
	}
	if moved.settings.Format != "cbz" || moved.Title != "T" {
		t.Errorf("copy lost the rest: %+v %q", moved.settings, moved.Title)
	}
	if (&Series{}).OutputDir() != "" {
		t.Error("a series without settings has no output dir")
	}
}

// WithSettings reads the settings it's given and leaves the original alone
func TestWithSettings(t *testing.T) {
	first := &grabber.Settings{OutputDir: "root", Bundle: true}
	series := &Series{Title: "T", settings: first}

	second := series.WithSettings(&grabber.Settings{OutputDir: "other"})

	if series.settings != first || series.OutputDir() != "root" {
		t.Errorf("original changed: %+v", series.settings)
	}
	if second.OutputDir() != "other" || second.settings.Bundle || second.Title != "T" {
		t.Errorf("copy = %+v %q", second.settings, second.Title)
	}
}

// cbzIn lists the archives in dir by reading it, as filepath.Glob would read
// the "[en]" of a series folder as a character class
func cbzIn(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".cbz") {
			out = append(out, filepath.Join(dir, e.Name()))
		}
	}
	return out
}

// a run into a series folder saves there, a rerun with skip-existing finds
// the files there, and nothing lands in the root
func TestDownloadIntoSeriesFolderAndRerun(t *testing.T) {
	site := newFakeSite(t,
		fakeChapter{number: 1, pages: 3},
		fakeChapter{number: 2, pages: 1},
	)
	series, root := newSeries(t, site, false)
	site.Settings.SkipExisting = true
	dir := SeriesDir(root, series.Title, "en")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}

	rec := &recorder{}
	if _, err := series.WithOutputDir(dir).Download(context.Background(), listed(site), nil, "", rec); err != nil {
		t.Fatalf("Download: %v", err)
	}
	files := cbzIn(t, dir)
	want := []string{
		filepath.Join(dir, "Test Series 1 - Chapter 1.cbz"),
		filepath.Join(dir, "Test Series 2 - Chapter 2.cbz"),
	}
	if !slices.Equal(files, want) {
		t.Fatalf("files in the series folder = %q, want %q", files, want)
	}
	if got := cbzIn(t, root); len(got) != 0 {
		t.Errorf("files written to the root: %q", got)
	}
	// complete archive, pages in order
	entries := zipEntries(t, want[0])
	var pages []string
	for _, e := range entries {
		if strings.HasSuffix(e, ".png") || strings.HasSuffix(e, ".jpg") {
			pages = append(pages, e)
		}
	}
	if len(pages) != 3 || !slices.IsSorted(pages) {
		t.Errorf("chapter 1 pages = %q, want 3 in order", pages)
	}
	if site.Settings.OutputDir != root {
		t.Errorf("the site's settings moved to %q", site.Settings.OutputDir)
	}

	// the rerun reuses the folder and skips both chapters
	before := site.served[1] + site.served[2]
	rec = &recorder{}
	if _, err := series.WithOutputDir(dir).Download(context.Background(), listed(site), nil, "", rec); err != nil {
		t.Fatalf("rerun: %v", err)
	}
	wantEvents := "exists 1 Test Series 1 - Chapter 1.cbz|exists 2 Test Series 2 - Chapter 2.cbz"
	if got := strings.Join(rec.events, "|"); got != wantEvents {
		t.Errorf("rerun events:\n got %q\nwant %q", got, wantEvents)
	}
	if after := site.served[1] + site.served[2]; after != before {
		t.Errorf("rerun fetched %d more chapters, want none", after-before)
	}
	if files := cbzIn(t, dir); !slices.Equal(files, want) {
		t.Errorf("rerun changed the folder: %q", files)
	}
}

// Download makes the series folder before anything is fetched (upstream's
// output-dir fix), so a series folder nobody created yet still gets the chapter
func TestDownloadIntoMissingSeriesFolder(t *testing.T) {
	site := newFakeSite(t, fakeChapter{number: 1, pages: 1})
	series, root := newSeries(t, site, false)
	dir := SeriesDir(root, series.Title, "")
	rec := &recorder{}

	if _, err := series.WithOutputDir(dir).Download(context.Background(), listed(site), nil, "", rec); err != nil {
		t.Fatalf("Download: %v", err)
	}

	if _, err := os.Stat(filepath.Join(dir, "Test Series 1 - Chapter 1.cbz")); err != nil {
		t.Fatalf("chapter not packed into the new series folder: %v", err)
	}
	if strings.Contains(strings.Join(rec.events, "|"), "failed") {
		t.Errorf("failure reported: %q", rec.events)
	}
}

// SeriesFolderDir names the untagged folder, unless only one tagged folder of
// the series is there, which it reuses; it never makes a folder
func TestSeriesFolderDir(t *testing.T) {
	tests := []struct {
		name string
		dirs []string
		file string
		want string
	}{
		{"nothing there", nil, "", "One Piece"},
		{"the untagged folder", []string{"One Piece"}, "", "One Piece"},
		{"one tagged folder", []string{"One Piece [ru]"}, "", "One Piece [ru]"},
		{"a region tag", []string{"One Piece [pt-BR]"}, "", "One Piece [pt-BR]"},
		{"several languages", []string{"One Piece [mul]"}, "", "One Piece [mul]"},
		{"the untagged folder wins", []string{"One Piece", "One Piece [ru]"}, "", "One Piece"},
		{"two tagged folders: neither", []string{"One Piece [ru]", "One Piece [en]"}, "", "One Piece"},
		{"another series' tagged folder", []string{"One Piece Party [ru]"}, "", "One Piece"},
		{"not a language", []string{"One Piece [Official]"}, "", "One Piece"},
		{"a file isn't a folder", nil, "One Piece [ru]", "One Piece"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			for _, d := range tt.dirs {
				if err := os.Mkdir(filepath.Join(root, d), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			if tt.file != "" {
				if err := os.WriteFile(filepath.Join(root, tt.file), nil, 0o644); err != nil {
					t.Fatal(err)
				}
			}
			if got, want := SeriesFolderDir(root, "One Piece"), filepath.Join(root, tt.want); got != want {
				t.Errorf("SeriesFolderDir = %q, want %q", got, want)
			}
			want := len(tt.dirs)
			if tt.file != "" {
				want++
			}
			if entries, _ := os.ReadDir(root); len(entries) != want {
				t.Errorf("root holds %d entries, want it untouched", len(entries))
			}
		})
	}
	// a root that isn't there yet gets the untagged folder
	missing := filepath.Join(t.TempDir(), "missing")
	if got, want := SeriesFolderDir(missing, "T"), filepath.Join(missing, "T"); got != want {
		t.Errorf("missing root: SeriesFolderDir = %q, want %q", got, want)
	}
}

// with --series-folder a series reuses the one tagged folder it finds
func TestDownloadSeriesFolderReusesTheTaggedFolder(t *testing.T) {
	site := newFakeSite(t, fakeChapter{number: 1, pages: 1})
	series, root := newSeries(t, site, false)
	site.Settings.SeriesFolder = true
	tagged := filepath.Join(root, "Test Series [ru]")
	if err := os.Mkdir(tagged, 0o755); err != nil {
		t.Fatal(err)
	}

	if _, err := series.Download(context.Background(), listed(site), nil, "", &recorder{}); err != nil {
		t.Fatalf("Download: %v", err)
	}
	if _, err := os.Stat(filepath.Join(tagged, "Test Series 1 - Chapter 1.cbz")); err != nil {
		t.Errorf("chapter not packed in the tagged folder: %v", err)
	}
	if entries, _ := os.ReadDir(root); len(entries) != 1 {
		t.Errorf("root holds %d entries, want only the tagged folder", len(entries))
	}
}

// a series moved into its folder with WithOutputDir doesn't nest another
// folder in it when SeriesFolder is on
func TestWithOutputDirIsTheFolder(t *testing.T) {
	site := newFakeSite(t, fakeChapter{number: 1, pages: 1})
	series, root := newSeries(t, site, false)
	site.Settings.SeriesFolder = true
	dir := SeriesFolderDir(root, series.Title)

	moved := series.WithOutputDir(dir)

	if got := moved.Dir(); got != dir {
		t.Errorf("Dir() = %q, want %q", got, dir)
	}
	if !site.Settings.SeriesFolder {
		t.Error("the original settings lost SeriesFolder")
	}
}

func TestCheckFolderLanguage(t *testing.T) {
	tests := []struct {
		in, want string
		ok       bool
	}{
		{"", "", true},
		{"none", "none", true},
		{" None ", "none", true},
		{"mul", "mul", true},
		{"en", "en", true},
		{"pt-br", "pt-BR", true},
		{"uk", "uk", true},
		{"English", "", false},
		{"und", "", false},
		{"en en", "", false},
	}
	for _, tt := range tests {
		got, err := CheckFolderLanguage(tt.in)
		if (err == nil) != tt.ok || got != tt.want {
			t.Errorf("CheckFolderLanguage(%q) = %q, %v; want %q, ok %v", tt.in, got, err, tt.want, tt.ok)
		}
	}
}

// Validate normalises --folder-language and refuses one that isn't a tag
func TestValidateFolderLanguage(t *testing.T) {
	s := &grabber.Settings{Format: "cbz", JPEGQuality: 90, ConvertImages: "avif", FolderLanguage: "PT-br"}
	if _, err := Validate(s); err != nil || s.FolderLanguage != "pt-BR" {
		t.Errorf("Validate = %v, folder language %q; want pt-BR", err, s.FolderLanguage)
	}
	s.FolderLanguage = "Russian"
	var serr *SettingError
	if _, err := Validate(s); !errors.As(err, &serr) || serr.Setting != "folder-language" {
		t.Errorf("Validate(Russian) = %v, want a folder-language error", err)
	}
}

// a written folder language names the folder; none is the untagged one even
// when a tagged one is there
func TestSeriesFolderFor(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "T [ru]"), 0o755); err != nil {
		t.Fatal(err)
	}
	for lang, want := range map[string]string{"": "T [ru]", "none": "T", "en": "T [en]", "mul": "T [mul]"} {
		if got := SeriesFolderFor(root, "T", lang); got != filepath.Join(root, want) {
			t.Errorf("SeriesFolderFor(%q) = %q, want %q", lang, got, want)
		}
	}
}

// the rules of the library's guess, after the written value: the language
// the series tells, else the series' folder already there, else none
func TestGuessFolderLanguage(t *testing.T) {
	tests := []struct {
		name  string
		title string
		dirs  []string
		want  string
	}{
		{"nothing tells: the tagged folder there", "Test Series", []string{"Test Series [uk]"}, "uk"},
		{"nothing tells: the untagged folder there", "Test Series", []string{"Test Series", "Test Series [uk]"}, "none"},
		{"nothing there: the guess", "Мы", nil, "ru"},
		{"nothing there, nothing tells", "Test Series", nil, "none"},
		{"two tagged folders: the guess", "Мы", []string{"Мы [uk]", "Мы [en]"}, "ru"},
		// the same title in another language gets a folder of its own
		{"another language's folder there: the guess", "Мы", []string{"Мы [uk]"}, "ru"},
		{"its own language's folder there", "Мы", []string{"Мы [ru]"}, "ru"},
		{"an untagged folder there: the guess", "Мы", []string{"Мы"}, "ru"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			site := newFakeSite(t, fakeChapter{number: 1, pages: 1})
			series, root := newSeries(t, site, false)
			series.Title = tt.title
			for _, d := range tt.dirs {
				if err := os.Mkdir(filepath.Join(root, d), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			if got := series.GuessFolderLanguage(listed(site)); got != tt.want {
				t.Errorf("GuessFolderLanguage = %q, want %q", got, tt.want)
			}
		})
	}
}
