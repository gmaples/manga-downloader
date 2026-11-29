// Copyright (C) 2023-2026 Òscar Casajuana Alonso

// Package library reads series.yaml, the list of series the library command
// and the app's Library tab keep up to date (issue #502): a defaults block
// and a series list, each entry a url plus overrides named after the
// command line's long flags. The only change the program makes to the file
// is adding an entry's folder-language once (see File.WriteFolderLanguage).
package library

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"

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
	// Line is the line of the entry's url, for messages
	Line int
	// Options are the entry's own keys, url left out
	Options Options
}

// FolderLanguage is the entry's folder-language as written, "" when it has none
func (e Entry) FolderLanguage() string {
	return strings.TrimSpace(e.Options[KeyFolderLanguage].Text)
}

// File is a read series.yaml
type File struct {
	Path     string
	Defaults Options
	Series   []Entry
}

// Read reads the library at path. A file that doesn't parse, or isn't a
// defaults block and a series list of url entries, is an error naming the
// line; an unknown key is an error too, so a typo never passes silently.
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
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	f := &File{Defaults: Options{}}
	if len(doc.Content) == 0 {
		// an empty file is an empty library
		return f, nil
	}
	root := doc.Content[0]
	if root.Kind != yaml.MappingNode {
		return nil, lineErr(root, "the file must hold a defaults block and a series list")
	}
	seen := map[string]bool{}
	for i := 0; i+1 < len(root.Content); i += 2 {
		key, val := root.Content[i], root.Content[i+1]
		if seen[key.Value] {
			return nil, lineErr(key, "%s is given twice", key.Value)
		}
		seen[key.Value] = true
		switch key.Value {
		case "defaults":
			opts, err := options(val, false)
			if err != nil {
				return nil, err
			}
			f.Defaults = opts
		case "series":
			if isNull(val) {
				continue
			}
			if val.Kind != yaml.SequenceNode {
				return nil, lineErr(val, "series must be a list of entries, each starting with \"- url:\"")
			}
			for _, item := range val.Content {
				e, err := entry(item)
				if err != nil {
					return nil, err
				}
				f.Series = append(f.Series, e)
			}
		default:
			return nil, lineErr(key, "unknown key %q: the file holds defaults and series", key.Value)
		}
	}

	return f, nil
}

// entry reads one item of the series list
func entry(n *yaml.Node) (Entry, error) {
	if n.Kind != yaml.MappingNode {
		return Entry{}, lineErr(n, "each entry of series must be a url with its options (\"- url: …\")")
	}
	opts, err := options(n, true)
	if err != nil {
		return Entry{}, err
	}
	url, ok := opts["url"]
	if !ok || strings.TrimSpace(url.Text) == "" {
		return Entry{}, lineErr(n, "an entry has no url")
	}
	delete(opts, "url")

	return Entry{URL: strings.TrimSpace(url.Text), Line: url.Line, Options: opts}, nil
}

// options reads a mapping of keys to single values; url is a key only in an
// entry
func options(n *yaml.Node, inEntry bool) (Options, error) {
	opts := Options{}
	if isNull(n) {
		return opts, nil
	}
	if n.Kind != yaml.MappingNode {
		return nil, lineErr(n, "expected keys and values (\"format: cbz\")")
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		key, val := n.Content[i], n.Content[i+1]
		name := key.Value
		if _, dup := opts[name]; dup {
			return nil, lineErr(key, "%s is given twice", name)
		}
		if !(inEntry && name == "url") {
			if _, known := keys[name]; !known {
				return nil, lineErr(key, "unknown key %q (keys are the long options, such as format or output-dir)", name)
			}
		}
		if val.Kind != yaml.ScalarNode {
			return nil, lineErr(val, "%s must be a single value", name)
		}
		v := Value{Text: val.Value, Line: key.Line}
		if !(inEntry && name == "url") {
			if err := keys[name](&grabber.Settings{}, v.Text); err != nil {
				return nil, lineErr(val, "%s: %v", name, err)
			}
		}
		opts[name] = v
	}

	return opts, nil
}

func isNull(n *yaml.Node) bool {
	return n.Kind == yaml.ScalarNode && n.Tag == "!!null"
}

// lineErr is an error at n's line
func lineErr(n *yaml.Node, format string, a ...any) error {
	return fmt.Errorf("line %d: %s", n.Line, fmt.Sprintf(format, a...))
}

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
			return errors.New("must be true or false")
		}
		*field(s) = b
		return nil
	}
}

func integer(field func(*grabber.Settings) *int) setter {
	return func(s *grabber.Settings, v string) error {
		n, err := strconv.Atoi(strings.TrimSpace(v))
		if err != nil {
			return errors.New("must be a whole number")
		}
		*field(s) = n
		return nil
	}
}

func small(field func(*grabber.Settings) *uint8) setter {
	return func(s *grabber.Settings, v string) error {
		n, err := strconv.ParseUint(strings.TrimSpace(v), 10, 8)
		if err != nil {
			return errors.New("must be a whole number from 0 to 255")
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
