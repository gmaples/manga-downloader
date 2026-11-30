// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package library

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/elboletaire/manga-downloader/grabber"
)

const sample = `# my series
defaults:
  output-dir: J:\Manga
  format: cbz
  language: en

series:
  # the big one
  - url: https://mangadex.org/title/one-piece
    language: ca   # Catalan release
  - url: https://zenko.online/titles/1225
    folder-language: uk

  # a series with no options
  - url: https://example.com/manga/plain
`

func TestPathIsNextToGuiJSON(t *testing.T) {
	if got, want := Path(filepath.Join("cfg", "manga-downloader", "gui.json")), filepath.Join("cfg", "manga-downloader", FileName); got != want {
		t.Errorf("Path = %q, want %q", got, want)
	}
	if got := Path(""); got != "" {
		t.Errorf("Path(\"\") = %q, want \"\"", got)
	}
}

func TestParse(t *testing.T) {
	f, err := Parse([]byte(sample))
	if err != nil {
		t.Fatal(err)
	}
	if got := f.Defaults["output-dir"].Text; got != `J:\Manga` {
		t.Errorf("defaults output-dir = %q", got)
	}
	if len(f.Series) != 3 {
		t.Fatalf("%d entries, want 3", len(f.Series))
	}
	op := f.Series[0]
	if op.URL != "https://mangadex.org/title/one-piece" || op.Line != 9 || op.Options["language"].Text != "ca" {
		t.Errorf("first entry = %+v", op)
	}
	if _, ok := op.Options["url"]; ok {
		t.Error("the url is kept among the options")
	}
	if got := f.Series[1].FolderLanguage(); got != "uk" {
		t.Errorf("second entry's folder-language = %q, want uk", got)
	}
	if got := f.Series[2].FolderLanguage(); got != "" || len(f.Series[2].Options) != 0 {
		t.Errorf("third entry = %+v, want no options", f.Series[2])
	}

	for _, empty := range []string{"", "# nothing yet\n", "defaults:\nseries:\n"} {
		f, err := Parse([]byte(empty))
		if err != nil || len(f.Series) != 0 {
			t.Errorf("Parse(%q) = %+v, %v; want an empty library", empty, f, err)
		}
	}
}

// a file that doesn't parse, an unknown key, or a value of the wrong kind
// fails with its line
func TestParseErrors(t *testing.T) {
	tests := []struct {
		name, file, want string
	}{
		{"broken yaml", "series:\n  - url: a\n    format: [cbz\n", "line"},
		{"unknown top key", "defaults: {}\nsereis: []\n", `line 2: unknown key "sereis"`},
		{"unknown option", "series:\n  - url: a\n    fromat: cbz\n", `line 3: unknown key "fromat"`},
		{"unknown default", "defaults:\n  output: x\n", `line 2: unknown key "output"`},
		{"no url", "series:\n  - format: cbz\n", "line 2: an entry has no url"},
		{"empty url", "series:\n  - url: \"\"\n", "an entry has no url"},
		{"a list value", "series:\n  - url: a\n    language: [en, es]\n", "line 3: language must be a single value"},
		{"not a bool", "series:\n  - url: a\n    bundle: maybe\n", "line 3: bundle: must be true or false"},
		{"not a number", "defaults:\n  jpeg-quality: high\n", "line 2: jpeg-quality: must be a whole number"},
		{"series not a list", "series:\n  url: a\n", "series must be a list"},
		{"entry not a mapping", "series:\n  - https://a\n", "each entry of series must be a url"},
		{"twice", "series:\n  - url: a\n    format: cbz\n    format: pdf\n", "line 4: format is given twice"},
		{"not a mapping", "- url: a\n", "the file must hold a defaults block and a series list"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Parse([]byte(tt.file))
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("Parse = %v, want an error with %q", err, tt.want)
			}
		})
	}
}

// Read names the file in its errors
func TestReadNamesTheFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), FileName)
	if err := os.WriteFile(path, []byte("series:\n  - url: a\n    fromat: cbz\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Read(path); err == nil || !strings.Contains(err.Error(), path) || !strings.Contains(err.Error(), "line 3") {
		t.Errorf("Read = %v, want the path and the line", err)
	}
	if _, err := Read(filepath.Join(t.TempDir(), "missing.yaml")); !os.IsNotExist(err) {
		t.Errorf("Read of a missing file = %v, want not-exist", err)
	}
}

// an entry's keys win over the command line, which wins over the defaults;
// a library run saves into series folders and skips existing files unless
// a layer says otherwise
func TestSettingsPrecedence(t *testing.T) {
	f, err := Parse([]byte(`defaults:
  output-dir: /lib
  format: pdf
  language: en
  jpeg-quality: 70
series:
  - url: https://a
    language: ca
  - url: https://b
    series-folder: false
    skip-existing: false
`))
	if err != nil {
		t.Fatal(err)
	}
	base := grabber.Settings{OutputDir: "./", Format: "cbz", JPEGQuality: 90}
	cli := func(s *grabber.Settings) { s.Format = "epub" }

	a, err := f.Settings(base, cli, f.Series[0])
	if err != nil {
		t.Fatal(err)
	}
	if a.OutputDir != "/lib" || a.Format != "epub" || a.Language != "ca" || a.JPEGQuality != 70 || !a.SeriesFolder || !a.SkipExisting {
		t.Errorf("first entry's settings = %+v", a)
	}

	b, err := f.Settings(base, cli, f.Series[1])
	if err != nil {
		t.Fatal(err)
	}
	if b.Language != "en" || b.SeriesFolder || b.SkipExisting {
		t.Errorf("second entry's settings = %+v, want the default language and both switches off", b)
	}
	if base.SeriesFolder || base.Format != "cbz" {
		t.Errorf("base changed: %+v", base)
	}

	// with no output-dir in defaults the base's, the command line's -o, is used
	plain, _ := Parse([]byte("series:\n  - url: https://a\n"))
	s, err := plain.Settings(base, nil, plain.Series[0])
	if err != nil || s.OutputDir != "./" {
		t.Errorf("settings without defaults = %+v, %v; want the base output dir", s, err)
	}
}

// every key sets its own setting
func TestEveryKeySetsItsSetting(t *testing.T) {
	values := map[string]string{
		"bundle": "true", "compress": "true", "skip-existing": "true", "series-folder": "true", "dedupe": "true", "browser-visible": "true",
		"jpeg-quality": "42", "age": "18", "retry": "2", "concurrency": "3", "concurrency-pages": "4",
	}
	for _, k := range Keys() {
		v, ok := values[k]
		if !ok {
			v = "value-of-" + k
		}
		s := grabber.Settings{}
		if err := (Options{k: {Text: v, Line: 1}}).Apply(&s); err != nil {
			t.Errorf("%s: %v", k, err)
			continue
		}
		if s == (grabber.Settings{}) {
			t.Errorf("%s: %q set nothing", k, v)
		}
	}
}
