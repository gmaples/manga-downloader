// Copyright (C) 2023-2026 Òscar Casajuana Alonso

// Package library reads series.yaml, the list of series the library command
// and the app's Library tab keep up to date (issue #502): a defaults block
// and a series list, each entry a url plus overrides named after the
// command line's long flags. The only change the program makes to the file
// is adding an entry's folder-language once (see File.WriteFolderLanguage).
package library

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/elboletaire/manga-downloader/grabber"
)

// FileName is the library's file, next to gui.json
const FileName = "series.yaml"

// KeyFolderLanguage is the key the program writes into an entry
const KeyFolderLanguage = "folder-language"

// Path is the series.yaml next to the gui.json at prefsPath, "" when there's
// no gui.json to sit next to
func Path(prefsPath string) string {
	if prefsPath == "" {
		return ""
	}

	return filepath.Join(filepath.Dir(prefsPath), FileName)
}

// DefaultPath is the series.yaml of this user: next to the app's gui.json,
// in the user's config folder (%AppData%\manga-downloader on Windows)
func DefaultPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("could not find a user config dir for %s: %w", FileName, err)
	}

	return filepath.Join(dir, "manga-downloader", FileName), nil
}

// Value is one key's value as the file writes it, with the line it's on
type Value struct {
	Text string
	Line int
}

// Options are the keys of a defaults block or an entry, by key, in no order
type Options map[string]Value

// Entry is one series of the list
type Entry struct {
	URL string
	// Line is the line of the entry's url, for messages (of the entry's
	// start when it has no url)
	Line int
	// Options are the entry's own keys, url left out; the ones that read
	// when the entry has a problem
	Options Options
	// Bad are the keys written with a problem (an unknown key, a value its
	// key refuses), as written, for a front end to show and take out
	Bad Options
	// Err is why the entry can't be used (an unknown key, a value of the
	// wrong kind, no url, the same series as an earlier entry), nil when it
	// can; only this entry fails then, the others are used
	Err error
}

// FolderLanguage is the entry's folder-language as written, "" when it has none
func (e Entry) FolderLanguage() string {
	return strings.TrimSpace(e.Options[KeyFolderLanguage].Text)
}

// Key tells the entry apart from the others of the file: its url and its own
// language, as one series can be listed once per language. Two entries with
// the same key are the same series; the second one is refused (Err).
func (e Entry) Key() string {
	return EntryKey(e.URL, e.Options["language"].Text)
}

// EntryKey is the Key of an entry with url and language (its own language
// key as written, "" when it has none)
func EntryKey(url, language string) string {
	return strings.TrimSpace(url) + "\x00" + strings.TrimSpace(language)
}

// File is a read series.yaml
type File struct {
	Path     string
	Defaults Options
	// DefaultsErr is why the defaults block can't be used; every entry fails
	// with it then, and the file's entries are still listed
	DefaultsErr error
	Series      []Entry
}

// Ref names one entry for a change to the file: its position in the series
// list when it was read, and its Key, which must still be the key there. An
// entry that moved since (a line added or taken out above it by hand) is
// found by its key.
type Ref struct {
	At  int
	Key string
}

// RefOf is the Ref of the at-th entry of f
func (f *File) RefOf(at int) Ref {
	return Ref{At: at, Key: f.Series[at].Key()}
}

// Locate is the position of the entry r names in f.Series, -1 when none
func (f *File) Locate(r Ref) int {
	if r.At >= 0 && r.At < len(f.Series) && f.Series[r.At].URL != "" && f.Series[r.At].Key() == r.Key {
		return r.At
	}
	for i, e := range f.Series {
		if e.URL != "" && e.Key() == r.Key {
			return i
		}
	}

	return -1
}

// Read reads the library at path. A file that doesn't parse as YAML, or isn't
// a defaults block and a series list, is an error naming the line. A
// problem of one entry (an unknown key, so a typo never passes silently, or
// a value of the wrong kind) is kept in that entry's Err, so only that
// entry fails.
func Read(path string) (*File, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	f, err := Parse(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	f.Path = path

	return f, nil
}

// Parse reads a library from data (see Read)
func Parse(data []byte) (*File, error) {
	var doc yaml.Node
	dec := yaml.NewDecoder(bytes.NewReader(data))
	if err := dec.Decode(&doc); err != nil && !errors.Is(err, io.EOF) {
		return nil, yamlErr(err)
	}
	var next yaml.Node
	if err := dec.Decode(&next); err == nil {
		return nil, problem(&next, "secondDoc", "", "", 0, "the file holds one document; a second one starts here (after a \"---\" line), so take it out or join it to the first")
	} else if !errors.Is(err, io.EOF) {
		return nil, yamlErr(err)
	}
	f := &File{Defaults: Options{}}
	if len(doc.Content) == 0 {
		// an empty file is an empty library
		return f, nil
	}
	root := doc.Content[0]
	if root.Kind != yaml.MappingNode {
		return nil, problem(root, "notMapping", "", "", 0, "the file must hold a defaults block and a series list")
	}
	seen := map[string]bool{}
	for i := 0; i+1 < len(root.Content); i += 2 {
		key, val := root.Content[i], root.Content[i+1]
		if seen[key.Value] {
			return nil, problem(key, "twice", key.Value, "", 0, "%s is given twice", key.Value)
		}
		seen[key.Value] = true
		switch key.Value {
		case "defaults":
			f.Defaults, _, f.DefaultsErr = options(val, false)
		case "series":
			if isNull(val) {
				continue
			}
			if val.Kind != yaml.SequenceNode {
				return nil, problem(val, "notList", "", "", 0, "series must be a list of entries, each starting with \"- url:\"")
			}
			keys := map[string]int{}
			for _, item := range val.Content {
				e := entry(item)
				if e.URL != "" {
					if line, dup := keys[e.Key()]; dup && e.Err == nil {
						e.Err = problem(item, "sameSeries", "", "", line, "the same series as line %d (the same url and language); give it another language or take one out", line)
					} else if !dup {
						keys[e.Key()] = e.Line
					}
				}
				f.Series = append(f.Series, e)
			}
		default:
			return nil, problem(key, "unknownTop", key.Value, "", 0, "unknown key %q: the file holds defaults and series", key.Value)
		}
	}

	return f, nil
}

// yamlLine finds the line in a YAML reader's error
var yamlLine = regexp.MustCompile(`line (\d+)`)

// yamlErr is err from the YAML reader, with a hint for the mistake Windows
// paths make: a backslash in double quotes starts an escape
func yamlErr(err error) error {
	if strings.Contains(err.Error(), "unknown escape character") {
		line := 0
		if m := yamlLine.FindStringSubmatch(err.Error()); m != nil {
			line, _ = strconv.Atoi(m[1])
		}
		return &Problem{Code: "escape", Line: line, text: fmt.Sprintf("%v (in double quotes a backslash starts an escape: write a Windows path as it is, J:\\Manga, in single quotes, 'J:\\Manga', or with each backslash doubled, \"J:\\\\Manga\")", err)}
	}

	return err
}

// entry reads one item of the series list; a problem is kept in its Err
func entry(n *yaml.Node) Entry {
	if n.Kind != yaml.MappingNode {
		e := Entry{Line: n.Line, Options: Options{}, Err: problem(n, "notEntry", "", "", 0, "each entry of series must be a url with its options (\"- url: …\")")}
		if n.Kind == yaml.ScalarNode {
			e.URL = strings.TrimSpace(n.Value)
		}
		return e
	}
	opts, bad, err := options(n, true)
	url := opts["url"]
	delete(opts, "url")
	e := Entry{URL: strings.TrimSpace(url.Text), Line: url.Line, Options: opts, Bad: bad, Err: err}
	if e.URL == "" {
		e.Line = n.Line
		if e.Err == nil {
			e.Err = problem(n, "noURL", "", "", 0, "an entry has no url")
		}
	}

	return e
}

// options reads a mapping of keys to single values; url is a key only in an
// entry. The keys that read are returned with the first problem, and bad
// holds the single-valued keys that didn't, an unknown key or a value its
// key refuses, as written.
func options(n *yaml.Node, inEntry bool) (opts, bad Options, first error) {
	opts, bad = Options{}, Options{}
	if isNull(n) {
		return opts, bad, nil
	}
	if n.Kind != yaml.MappingNode {
		return opts, bad, problem(n, "expectedKeys", "", "", 0, "expected keys and values (\"format: cbz\")")
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		key, val := n.Content[i], n.Content[i+1]
		name := key.Value
		err := func() error {
			if _, dup := opts[name]; dup {
				return problem(key, "twice", name, "", 0, "%s is given twice", name)
			}
			if !(inEntry && name == "url") {
				if _, known := keys[name]; !known {
					return problem(key, "unknownKey", name, "", 0, "unknown key %q (keys are the long options, such as format or output-dir)", name)
				}
			}
			if val.Kind != yaml.ScalarNode {
				return problem(val, "notSingle", name, "", 0, "%s must be a single value", name)
			}
			if !(inEntry && name == "url") {
				if err := keys[name](&grabber.Settings{}, val.Value); err != nil {
					return problem(val, valueCode(err), name, val.Value, 0, "%s: %v", name, err)
				}
			}
			return nil
		}()
		if err != nil {
			if first == nil {
				first = err
			}
			if _, dup := opts[name]; !dup && val.Kind == yaml.ScalarNode {
				bad[name] = Value{Text: val.Value, Line: key.Line}
			}
			continue
		}
		opts[name] = Value{Text: val.Value, Line: key.Line}
	}

	return opts, bad, first
}

func isNull(n *yaml.Node) bool {
	return n.Kind == yaml.ScalarNode && n.Tag == "!!null"
}

// Problem is a mistake in the file, at its line: Code says which, for a front
// end to word it in its own language, with Key, Value and Other (another
// line) when the code has them. Its Error is the English message.
type Problem struct {
	Line  int
	Code  string
	Key   string
	Value string
	Other int
	text  string
}

func (p *Problem) Error() string { return p.text }

// problem is a Problem at n's line, worded by format
func problem(n *yaml.Node, code, key, value string, other int, format string, a ...any) error {
	return &Problem{Line: n.Line, Code: code, Key: key, Value: value, Other: other, text: fmt.Sprintf("line %d: %s", n.Line, fmt.Sprintf(format, a...))}
}

// valueCode is the Problem code of a value its key refuses
func valueCode(err error) string {
	switch {
	case errors.Is(err, errBool):
		return "notBool"
	case errors.Is(err, errWhole):
		return "notNumber"
	case errors.Is(err, errSmall):
		return "notSmall"
	}
	return "badValue"
}

var (
	errBool  = errors.New("must be true or false")
	errWhole = errors.New("must be a whole number")
	errSmall = errors.New("must be a whole number from 0 to 255")
)

// setter writes one key's value into the settings
type setter func(s *grabber.Settings, v string) error

// keys are the long options an entry or the defaults can set, with the same
// names, values and meaning as the command line's flags (a test in cmd
// checks they're flags of the download command)
var keys = map[string]setter{
	"output-dir":        str(func(s *grabber.Settings) *string { return &s.OutputDir }),
	"format":            str(func(s *grabber.Settings) *string { return &s.Format }),
	"reading-direction": str(func(s *grabber.Settings) *string { return &s.ReadingDirection }),
	"language":          str(func(s *grabber.Settings) *string { return &s.Language }),
	"scanlator":         str(func(s *grabber.Settings) *string { return &s.Scanlator }),
	"filename-template": str(func(s *grabber.Settings) *string { return &s.FilenameTemplate }),
	"convert-images":    str(func(s *grabber.Settings) *string { return &s.ConvertImages }),
	"volumes":           str(func(s *grabber.Settings) *string { return &s.Volumes }),
	"skip-pages":        str(func(s *grabber.Settings) *string { return &s.SkipPages }),
	KeyFolderLanguage:   str(func(s *grabber.Settings) *string { return &s.FolderLanguage }),
	"bundle":            boolean(func(s *grabber.Settings) *bool { return &s.Bundle }),
	"compress":          boolean(func(s *grabber.Settings) *bool { return &s.Compress }),
	"skip-existing":     boolean(func(s *grabber.Settings) *bool { return &s.SkipExisting }),
	"series-folder":     boolean(func(s *grabber.Settings) *bool { return &s.SeriesFolder }),
	"dedupe":            boolean(func(s *grabber.Settings) *bool { return &s.Dedupe }),
	"browser-visible":   boolean(func(s *grabber.Settings) *bool { return &s.BrowserVisible }),
	"jpeg-quality":      integer(func(s *grabber.Settings) *int { return &s.JPEGQuality }),
	"age":               integer(func(s *grabber.Settings) *int { return &s.Age }),
	"retry":             small(func(s *grabber.Settings) *uint8 { return &s.Retry }),
	"concurrency":       small(func(s *grabber.Settings) *uint8 { return &s.MaxConcurrency.Chapters }),
	"concurrency-pages": small(func(s *grabber.Settings) *uint8 { return &s.MaxConcurrency.Pages }),
}

// Keys lists the keys the file takes besides an entry's url
func Keys() []string {
	out := make([]string, 0, len(keys))
	for k := range keys {
		out = append(out, k)
	}

	return out
}

func str(field func(*grabber.Settings) *string) setter {
	return func(s *grabber.Settings, v string) error {
		*field(s) = v
		return nil
	}
}

func boolean(field func(*grabber.Settings) *bool) setter {
	return func(s *grabber.Settings, v string) error {
		b, err := strconv.ParseBool(strings.TrimSpace(v))
		if err != nil {
			return errBool
		}
		*field(s) = b
		return nil
	}
}

func integer(field func(*grabber.Settings) *int) setter {
	return func(s *grabber.Settings, v string) error {
		n, err := strconv.Atoi(strings.TrimSpace(v))
		if err != nil {
			return errWhole
		}
		*field(s) = n
		return nil
	}
}

func small(field func(*grabber.Settings) *uint8) setter {
	return func(s *grabber.Settings, v string) error {
		n, err := strconv.ParseUint(strings.TrimSpace(v), 10, 8)
		if err != nil {
			return errSmall
		}
		*field(s) = uint8(n)
		return nil
	}
}

// Apply writes opts into s
func (opts Options) Apply(s *grabber.Settings) error {
	for name, v := range opts {
		set, ok := keys[name]
		if !ok {
			return fmt.Errorf("line %d: unknown key %q", v.Line, name)
		}
		if err := set(s, v.Text); err != nil {
			return fmt.Errorf("line %d: %s: %w", v.Line, name, err)
		}
	}

	return nil
}

// Settings are the settings an entry downloads with: base (the program's
// own defaults), then the file's defaults, then over (the command line's
// flags, or the app's), then the entry's own keys, each over the one before.
// A library run saves into series folders and skips the files already
// there, so base gets SeriesFolder and SkipExisting on first; any of the
// layers can turn them off.
func (f *File) Settings(base grabber.Settings, over func(*grabber.Settings), e Entry) (grabber.Settings, error) {
	s := base
	if f.DefaultsErr != nil {
		return s, fmt.Errorf("defaults: %w", f.DefaultsErr)
	}
	if e.Err != nil {
		return s, e.Err
	}
	s.SeriesFolder, s.SkipExisting = true, true
	if err := f.Defaults.Apply(&s); err != nil {
		return s, fmt.Errorf("defaults: %w", err)
	}
	if over != nil {
		over(&s)
	}
	if err := e.Options.Apply(&s); err != nil {
		return s, err
	}

	return s, nil
}
