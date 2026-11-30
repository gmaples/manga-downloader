// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package library

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeLibrary(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), FileName)
	if err := os.WriteFile(path, []byte(content), 0o640); err != nil {
		t.Fatal(err)
	}
	return path
}

func readText(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// a new key goes below the entry's last key, indented like it, and
// everything else (comments, blank lines, order, the other entries) stays
// byte for byte
func TestSetEntryKeepsTheFile(t *testing.T) {
	tests := []struct {
		name, url, want string
	}{
		{"first entry, above the comment of the next", "https://mangadex.org/title/one-piece", `# my series
defaults:
  output-dir: J:\Manga
  format: cbz
  language: en

series:
  # the big one
  - url: https://mangadex.org/title/one-piece
    language: ca   # Catalan release
    format: pdf
  - url: https://zenko.online/titles/1225
    format: epub

  # a series with no options
  - url: https://example.com/manga/plain
`},
		{"last entry, at the end of the file", "https://example.com/manga/plain", sample + "    format: pdf\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := writeLibrary(t, sample)
			if err := SetEntry(path, urlRef(t, path, tt.url), map[string]string{"format": "pdf"}); err != nil {
				t.Fatal(err)
			}
			if got := readText(t, path); got != tt.want {
				t.Errorf("file after the write:\n%s\nwant:\n%s", got, tt.want)
			}
			if info, _ := os.Stat(path); info.Mode().Perm() != 0o640 {
				t.Errorf("mode %v, want 0640 kept", info.Mode().Perm())
			}
			if _, err := os.Stat(path + ".tmp"); !os.IsNotExist(err) {
				t.Errorf("temporary file left behind: %v", err)
			}
		})
	}
}

// the file is read again before the write, so a hand edit made meanwhile is
// kept, and an entry moved by it is still found by its url
func TestSetEntryReadsTheFileAgain(t *testing.T) {
	path := writeLibrary(t, sample)
	edited := strings.Replace(sample, "series:\n", "series:\n  - url: https://new.example/series\n", 1)
	if err := os.WriteFile(path, []byte(edited), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := SetEntry(path, urlRef(t, path, "https://example.com/manga/plain"), map[string]string{"format": "pdf"}); err != nil {
		t.Fatal(err)
	}
	f, err := Read(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(f.Series) != 4 || f.Series[0].URL != "https://new.example/series" || f.Series[3].Options["format"].Text != "pdf" {
		t.Errorf("entries after the write = %+v", f.Series)
	}

	if err := SetEntry(path, urlRef(t, path, "https://gone.example"), map[string]string{"format": "pdf"}); err == nil {
		t.Error("an url no entry has any more was written")
	}
}

// Windows line endings stay Windows line endings, and a file with no final
// newline gets the key on its own line
func TestSetEntryLineEndings(t *testing.T) {
	crlf := strings.ReplaceAll("series:\n  - url: https://a\n    format: cbz\n  - url: https://b\n", "\n", "\r\n")
	path := writeLibrary(t, crlf)
	if err := SetEntry(path, urlRef(t, path, "https://a"), map[string]string{"language": "ja"}); err != nil {
		t.Fatal(err)
	}
	want := strings.ReplaceAll("series:\n  - url: https://a\n    format: cbz\n    language: ja\n  - url: https://b\n", "\n", "\r\n")
	if got := readText(t, path); got != want {
		t.Errorf("CRLF file = %q, want %q", got, want)
	}

	path = writeLibrary(t, "series:\n- url: https://a")
	if err := SetEntry(path, urlRef(t, path, "https://a"), map[string]string{"language": "ko"}); err != nil {
		t.Fatal(err)
	}
	if got, want := readText(t, path), "series:\n- url: https://a\n  language: ko\n"; got != want {
		t.Errorf("file = %q, want %q", got, want)
	}
}

// an entry a key can't be added to safely is left alone, with an error
func TestSetEntryRefusesWhatItCantWriteSafely(t *testing.T) {
	flow := "series:\n  - {url: https://a, format: cbz}\n"
	path := writeLibrary(t, flow)
	if err := SetEntry(path, urlRef(t, path, "https://a"), map[string]string{"language": "en"}); err == nil || !strings.Contains(err.Error(), "one line") {
		t.Errorf("flow entry: %v, want the one-line error", err)
	}
	if got := readText(t, path); got != flow {
		t.Errorf("flow file changed: %q", got)
	}

	// a lone dash: the line would land in the wrong place, which the read
	// back catches
	dash := "series:\n  - url: https://a\n  -\n    url: https://b\n"
	path = writeLibrary(t, dash)
	if err := SetEntry(path, urlRef(t, path, "https://a"), map[string]string{"language": "en"}); err == nil || !strings.Contains(err.Error(), "change more than that") {
		t.Errorf("lone dash: %v, want the read-back error", err)
	}
	if got := readText(t, path); got != dash {
		t.Errorf("lone-dash file changed: %q", got)
	}

	path = writeLibrary(t, "series:\n  - url: a\n    format: [x\n")
	if err := SetEntry(path, urlRef(t, path, "a"), map[string]string{"language": "en"}); err == nil {
		t.Error("a file that doesn't read was written")
	}
}
