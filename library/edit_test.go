// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package library

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// a new entry goes after the last one, indented like the others, its keys in
// order; the rest of the file stays byte for byte
func TestAddEntry(t *testing.T) {
	path := writeLibrary(t, sample)
	if err := AddEntry(path, "https://new.example/x", map[string]string{"scanlator": "Team #1", "language": "uk", "format": ""}); err != nil {
		t.Fatal(err)
	}
	want := sample + "  - url: https://new.example/x\n    language: uk\n    scanlator: 'Team #1'\n"
	if got := readText(t, path); got != want {
		t.Errorf("file:\n%s\nwant:\n%s", got, want)
	}
	f, err := Read(path)
	if err != nil || f.Series[3].Options["scanlator"].Text != "Team #1" {
		t.Fatalf("read back: %+v, %v", f, err)
	}
	if err := AddEntry(path, "https://new.example/x", map[string]string{"language": "uk"}); err == nil || !strings.Contains(err.Error(), "already") {
		t.Errorf("a second entry for the url and language: %v", err)
	}
	if err := AddEntry(path, "https://other", map[string]string{"fromat": "cbz"}); err == nil {
		t.Error("an unknown key was written")
	}
	if err := AddEntry(path, "https://other", map[string]string{"bundle": "maybe"}); err == nil {
		t.Error("a bad value was written")
	}
	if got := readText(t, path); got != want {
		t.Errorf("a refused add changed the file:\n%s", got)
	}
	// the same url in another language is another series
	if err := AddEntry(path, "https://new.example/x", map[string]string{"language": "es"}); err != nil {
		t.Errorf("the url in another language: %v", err)
	}
}

// a bad entry doesn't stop the edits of the others, and can be changed
// itself: fixing its value takes its problem away
func TestEditsAroundABadEntry(t *testing.T) {
	path := writeLibrary(t, "series:\n  - url: https://a\n    bundle: maybe\n  - url: https://b\n")
	if err := SetEntry(path, urlRef(t, path, "https://b"), map[string]string{"format": "pdf"}); err != nil {
		t.Fatal(err)
	}
	if err := SetEntry(path, urlRef(t, path, "https://a"), map[string]string{"bundle": "true"}); err != nil {
		t.Fatal(err)
	}
	if got, want := readText(t, path), "series:\n  - url: https://a\n    bundle: true\n  - url: https://b\n    format: pdf\n"; got != want {
		t.Errorf("file = %q, want %q", got, want)
	}
	// a typo's key can be taken out
	path = writeLibrary(t, "series:\n  - url: https://a\n    fromat: cbz\n")
	if err := SetEntry(path, urlRef(t, path, "https://a"), map[string]string{"fromat": ""}); err != nil {
		t.Fatal(err)
	}
	if got, want := readText(t, path), "series:\n  - url: https://a\n"; got != want {
		t.Errorf("file = %q, want %q", got, want)
	}
}

// an empty folder-language: counts as none written, and is filled in place
func TestWriteFolderLanguageFillsAnEmptyKey(t *testing.T) {
	path := writeLibrary(t, "series:\n  - url: https://a\n    folder-language:\n    format: cbz\n")
	written, err := WriteFolderLanguage(path, urlRef(t, path, "https://a"), "en")
	if err != nil || !written {
		t.Fatalf("WriteFolderLanguage = %v, %v", written, err)
	}
	if got, want := readText(t, path), "series:\n  - url: https://a\n    folder-language: en\n    format: cbz\n"; got != want {
		t.Errorf("file = %q, want %q", got, want)
	}
}

// one url in two languages: each entry gets its own folder-language
func TestWriteFolderLanguageByEntry(t *testing.T) {
	path := writeLibrary(t, "series:\n  - url: https://a\n    language: en\n  - url: https://a\n    language: es\n")
	f, err := Read(path)
	if err != nil {
		t.Fatal(err)
	}
	for i, lang := range []string{"en", "es"} {
		if written, err := WriteFolderLanguage(path, f.RefOf(i), lang); err != nil || !written {
			t.Fatalf("entry %d: %v, %v", i, written, err)
		}
	}
	want := "series:\n  - url: https://a\n    language: en\n    folder-language: en\n  - url: https://a\n    language: es\n    folder-language: es\n"
	if got := readText(t, path); got != want {
		t.Errorf("file = %q, want %q", got, want)
	}
}

// with no file, or a file with no entries yet, the list is made
func TestAddEntryStartsTheList(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cfg", FileName)
	if err := AddEntry(path, "https://a", map[string]string{"language": "en"}); err != nil {
		t.Fatal(err)
	}
	if got, want := readText(t, path), "series:\n  - url: https://a\n    language: en\n"; got != want {
		t.Errorf("new file = %q, want %q", got, want)
	}

	path = writeLibrary(t, "defaults:\n  format: pdf\nseries:\n")
	if err := AddEntry(path, "https://a", nil); err != nil {
		t.Fatal(err)
	}
	if got, want := readText(t, path), "defaults:\n  format: pdf\nseries:\n  - url: https://a\n"; got != want {
		t.Errorf("empty list = %q, want %q", got, want)
	}

	path = writeLibrary(t, "defaults:\n  format: pdf")
	if err := AddEntry(path, "https://a", nil); err != nil {
		t.Fatal(err)
	}
	if got, want := readText(t, path), "defaults:\n  format: pdf\nseries:\n  - url: https://a\n"; got != want {
		t.Errorf("no list = %q, want %q", got, want)
	}
}

// an edit changes a value in place (its comment kept), takes a key out and
// adds a new one, and touches nothing else
func TestSetEntry(t *testing.T) {
	path := writeLibrary(t, sample)
	err := SetEntry(path, urlRef(t, path, "https://mangadex.org/title/one-piece"), map[string]string{"language": "es", "format": "epub"})
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Replace(sample, "    language: ca   # Catalan release\n", "    language: es   # Catalan release\n    format: epub\n", 1)
	if got := readText(t, path); got != want {
		t.Errorf("file:\n%s\nwant:\n%s", got, want)
	}

	// a key left out stays; a key set to "" is taken out
	if err := SetEntry(path, urlRef(t, path, "https://zenko.online/titles/1225"), map[string]string{}); err != nil {
		t.Fatal(err)
	}
	if got := readText(t, path); got != want {
		t.Errorf("an empty change changed the file:\n%s", got)
	}
	if err := SetEntry(path, urlRef(t, path, "https://zenko.online/titles/1225"), map[string]string{"folder-language": ""}); err != nil {
		t.Fatal(err)
	}
	want = strings.Replace(want, "    folder-language: uk\n", "", 1)
	if got := readText(t, path); got != want {
		t.Errorf("after taking the key out:\n%s\nwant:\n%s", got, want)
	}

	if err := SetEntry(path, urlRef(t, path, "https://gone.example"), nil); err == nil {
		t.Error("an url with no entry was changed")
	}
}

// a key the edit can't change safely is refused, and the file stays
func TestSetEntryRefuses(t *testing.T) {
	block := "series:\n  - url: https://a\n    filename-template: |\n      {{.Title}}\n"
	path := writeLibrary(t, block)
	if err := SetEntry(path, urlRef(t, path, "https://a"), map[string]string{"filename-template": "x"}); err == nil || !strings.Contains(err.Error(), "more than one line") {
		t.Errorf("block value: %v", err)
	}
	first := "series:\n  - language: en\n    url: https://a\n"
	path = writeLibrary(t, first)
	if err := SetEntry(path, urlRef(t, path, "https://a"), map[string]string{"language": ""}); err == nil || !strings.Contains(err.Error(), "first line") {
		t.Errorf("key on the dash line: %v", err)
	}
	if got := readText(t, path); got != first {
		t.Errorf("file changed: %q", got)
	}
}

// a removed entry's lines go; the comments around it stay
func TestRemoveEntry(t *testing.T) {
	path := writeLibrary(t, sample)
	if err := RemoveEntry(path, urlRef(t, path, "https://zenko.online/titles/1225")); err != nil {
		t.Fatal(err)
	}
	want := strings.Replace(sample, "  - url: https://zenko.online/titles/1225\n    folder-language: uk\n", "", 1)
	if got := readText(t, path); got != want {
		t.Errorf("file:\n%s\nwant:\n%s", got, want)
	}
	if err := RemoveEntry(path, urlRef(t, path, "https://example.com/manga/plain")); err != nil {
		t.Fatal(err)
	}
	if err := RemoveEntry(path, urlRef(t, path, "https://mangadex.org/title/one-piece")); err != nil {
		t.Fatal(err)
	}
	f, err := Read(path)
	if err != nil || len(f.Series) != 0 || f.Defaults["format"].Text != "cbz" {
		t.Errorf("after removing every entry: %+v, %v", f, err)
	}
	if got := readText(t, path); !strings.Contains(got, "# the big one\n") || !strings.Contains(got, "# a series with no options\n") {
		t.Errorf("comments lost:\n%s", got)
	}
}

// Windows line endings stay Windows line endings for every edit
func TestEditsKeepCRLF(t *testing.T) {
	crlf := strings.ReplaceAll("series:\n  - url: https://a\n    format: cbz\n", "\n", "\r\n")
	path := writeLibrary(t, crlf)
	if err := AddEntry(path, "https://b", map[string]string{"format": "pdf"}); err != nil {
		t.Fatal(err)
	}
	if err := SetEntry(path, urlRef(t, path, "https://a"), map[string]string{"format": "epub"}); err != nil {
		t.Fatal(err)
	}
	want := strings.ReplaceAll("series:\n  - url: https://a\n    format: epub\n  - url: https://b\n    format: pdf\n", "\n", "\r\n")
	if got := readText(t, path); got != want {
		t.Errorf("file = %q, want %q", got, want)
	}
	if err := RemoveEntry(path, urlRef(t, path, "https://a")); err != nil {
		t.Fatal(err)
	}
	if got, want := readText(t, path), "series:\r\n  - url: https://b\r\n    format: pdf\r\n"; got != want {
		t.Errorf("file = %q, want %q", got, want)
	}
	if _, err := os.Stat(path + ".tmp"); !os.IsNotExist(err) {
		t.Errorf("temporary file left behind: %v", err)
	}
}

// urlRef names the first entry of url in the library at path
func urlRef(t *testing.T, path, url string) Ref {
	t.Helper()
	if f, err := Read(path); err == nil {
		for i, e := range f.Series {
			if e.URL == url {
				return f.RefOf(i)
			}
		}
	}
	return Ref{At: -1, Key: EntryKey(url, "")}
}

func TestScalar(t *testing.T) {
	for in, want := range map[string]string{
		"cbz":           "cbz",
		"J:\\Manga":     "J:\\Manga",
		"a: b":          "'a: b'",
		"Team #1":       "'Team #1'",
		"#x":            "'#x'",
		"{{.Title}}":    "'{{.Title}}'",
		" padded":       "' padded'",
		"https://a.b/c": "https://a.b/c",
		// an apostrophe is always quoted, and written twice inside the quotes
		"Kaguya's Love":    "'Kaguya''s Love'",
		"'quoted'":         "'''quoted'''",
		"C:\\Bob's\\Manga": "'C:\\Bob''s\\Manga'",
		`say "hi"`:         `say "hi"`,
		"":                 "''",
		"true":             "true",
		"tab\there":        "tab\there",
	} {
		if got := scalar(in); got != want {
			t.Errorf("scalar(%q) = %s, want %s", in, got, want)
		}
		f, err := Parse([]byte("series:\n  - url: a\n    scanlator: " + scalar(in) + "\n"))
		if err != nil || f.Series[0].Options["scanlator"].Text != in {
			t.Errorf("scalar(%q) reads back as %+v, %v", in, f, err)
		}
	}
}
