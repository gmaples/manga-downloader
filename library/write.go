// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package library

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/elboletaire/manga-downloader/grabber"
)

// The writes below change the file as text, a line at a time, so comments,
// order, spacing and line endings stay as they were. Each one reads the file
// again first, so edits made since it was read are kept, and reads the new
// text back before it replaces the old file: it must hold exactly the old
// one plus the change, or nothing is written.

// WriteFolderLanguage writes folder-language: lang into the entry r names in
// the library at path, the one change a library run makes to the file. The
// line is added below the entry's last key, or an empty folder-language: is
// filled in place. An entry that has a folder-language by now keeps it, and
// nothing is written (false).
func WriteFolderLanguage(path string, r Ref, lang string) (bool, error) {
	data, before, at, err := readEntry(path, r)
	if err != nil {
		return false, err
	}
	if before.Series[at].FolderLanguage() != "" {
		return false, nil
	}
	set := map[string]string{KeyFolderLanguage: lang}
	if err := change(path, data, before, at, set, "adding "+KeyFolderLanguage); err != nil {
		return false, err
	}

	return true, nil
}

// AddEntry adds an entry for url with opts (keys as the file writes them, url
// left out) at the end of the series list of the library at path, making the
// file when there's none. An entry with the same url and language as one the
// file has already is an error.
func AddEntry(path, url string, opts map[string]string) error {
	url = strings.TrimSpace(url)
	if url == "" {
		return errors.New("an entry needs an url")
	}
	if err := checkOptions(opts); err != nil {
		return err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		data = nil
	} else if err != nil {
		return err
	}
	before, err := Parse(data)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	if at := before.Locate(Ref{At: -1, Key: EntryKey(url, opts["language"])}); at >= 0 {
		return fmt.Errorf("%s is in the library already (line %d)", url, before.Series[at].Line)
	}
	l, err := parseLayout(data)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	if err := l.appendEntry(url, opts); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	want := copyFile(before)
	want.Series = append(want.Series, Entry{URL: url, Options: withText(nil, opts, nil)})
	if data == nil {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
	}

	return commit(path, l.text(), want, -1, "adding "+url)
}

// SetEntry changes the keys of set in the entry r names in the library at
// path, and only those, so a key written meanwhile (by an update or by hand)
// stays: a changed value is written in place (its comment kept), a new key
// goes below the entry's last key, and a key set to "" is taken out.
func SetEntry(path string, r Ref, set map[string]string) error {
	if err := checkOptions(set); err != nil {
		return err
	}
	data, before, at, err := readEntry(path, r)
	if err != nil {
		return err
	}

	return change(path, data, before, at, set, "changing "+before.Series[at].URL)
}

// change writes set into the at-th entry of before, the file read from data
func change(path string, data []byte, before *File, at int, set map[string]string, what string) error {
	l, err := parseLayout(data)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	if err := l.setKeys(at, set); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	want := copyFile(before)
	want.Series[at].Options = withText(before.Series[at].Options, set, nil)

	return commit(path, l.text(), want, at, what)
}

// RemoveEntry takes the entry r names out of the library at path: its lines,
// from its dash to its last key. The comments and blank lines around it stay.
func RemoveEntry(path string, r Ref) error {
	data, before, at, err := readEntry(path, r)
	if err != nil {
		return err
	}
	l, err := parseLayout(data)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	if err := l.removeEntry(at); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	want := copyFile(before)
	want.Series = append(want.Series[:at:at], before.Series[at+1:]...)

	return commit(path, l.text(), want, -1, "removing "+before.Series[at].URL)
}

// ErrEntryGone is returned when the entry a change names isn't in the file
// any more
var ErrEntryGone = errors.New("no entry has that url and language any more")

// readEntry reads the library at path and finds the entry r names
func readEntry(path string, r Ref) ([]byte, *File, int, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, 0, err
	}
	f, err := Parse(data)
	if err != nil {
		return nil, nil, 0, fmt.Errorf("%s: %w", path, err)
	}
	if at := f.Locate(r); at >= 0 {
		return data, f, at, nil
	}

	return nil, nil, 0, fmt.Errorf("%s: %w", path, ErrEntryGone)
}

// checkOptions refuses a key the file doesn't take, or a value its key
// doesn't, before anything is written; any key can be taken out
func checkOptions(opts map[string]string) error {
	for k, v := range opts {
		// an empty value takes the key out, a mistyped one too
		if v == "" {
			continue
		}
		set, ok := keys[k]
		if !ok {
			return fmt.Errorf("unknown key %q", k)
		}
		if strings.ContainsAny(v, "\r\n") {
			return fmt.Errorf("%s must be on one line", k)
		}
		if err := set(&grabber.Settings{}, v); err != nil {
			return fmt.Errorf("%s: %w", k, err)
		}
	}

	return nil
}

// copyFile is f with its own entries, to change without changing f
func copyFile(f *File) *File {
	c := *f
	c.Path = ""
	c.Series = append([]Entry(nil), f.Series...)

	return &c
}

// withText is opts with set's keys set and drop's taken out, an empty value
// counting as taken out
func withText(opts Options, set map[string]string, drop []string) Options {
	out := Options{}
	for k, v := range opts {
		out[k] = v
	}
	for k, v := range set {
		if v == "" {
			delete(out, k)
			continue
		}
		out[k] = Value{Text: v}
	}
	for _, k := range drop {
		delete(out, k)
	}

	return out
}

// commit reads out back and, when it holds exactly want, writes it over the
// file at path through a temporary file, keeping the file's mode
// (changed is the entry the change is about, -1 for none: its problem, if it
// had one, may be gone now)
func commit(path string, out []byte, want *File, changed int, what string) error {
	after, err := Parse(out)
	if err != nil {
		return fmt.Errorf("%s: %s would break the file (%v), so it's left as it is", path, what, err)
	}
	if !sameFile(want, after, changed) {
		return fmt.Errorf("%s: %s would change more than that, so it's left as it is", path, what)
	}
	mode := os.FileMode(0o644)
	if info, err := os.Stat(path); err == nil {
		mode = info.Mode().Perm()
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, out, mode); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}

	return nil
}

// sameFile reports whether a and b hold the same defaults and entries, lines
// left out, the entries having a problem in both or in neither, but for the
// changed-th one
func sameFile(a, b *File, changed int) bool {
	strip := func(o Options) map[string]string {
		m := map[string]string{}
		for k, v := range o {
			m[k] = v.Text
		}
		return m
	}
	if !reflect.DeepEqual(strip(a.Defaults), strip(b.Defaults)) || (a.DefaultsErr == nil) != (b.DefaultsErr == nil) || len(a.Series) != len(b.Series) {
		return false
	}
	for i := range a.Series {
		if a.Series[i].URL != b.Series[i].URL || !reflect.DeepEqual(strip(a.Series[i].Options), strip(b.Series[i].Options)) {
			return false
		}
		if i != changed && ((a.Series[i].Err == nil) != (b.Series[i].Err == nil) || !reflect.DeepEqual(strip(a.Series[i].Bad), strip(b.Series[i].Bad))) {
			return false
		}
	}

	return true
}

// scalar is v as a value the file reads back as v: as it is when it's plain
// and has no apostrophe, else in single quotes, where a backslash is just a
// backslash (J:\Manga) and an apostrophe is written twice ('Kaguya”s'),
// else in double quotes with escapes, for what single quotes can't hold
func scalar(v string) string {
	reads := func(text string) bool {
		var doc yaml.Node
		if yaml.Unmarshal([]byte("k: "+text+"\n"), &doc) != nil || len(doc.Content) != 1 || len(doc.Content[0].Content) != 2 {
			return false
		}
		n := doc.Content[0].Content[1]
		return n.Kind == yaml.ScalarNode && n.Value == v && n.LineComment == ""
	}
	if v != "" && !strings.Contains(v, "'") && v == strings.TrimSpace(v) && reads(v) {
		return v
	}
	if quoted := "'" + strings.ReplaceAll(v, "'", "''") + "'"; reads(quoted) {
		return quoted
	}
	b, _ := yaml.Marshal(v)

	return strings.TrimSuffix(string(b), "\n")
}

// layout is a library's text by lines, with where its series list is
type layout struct {
	// lines keep their line endings; nl is the file's
	lines []string
	nl    string
	// key is the series key, list its value, nil when the file has none;
	// next is the line of the top-level key after series, 0 for none
	key, list *yaml.Node
	next      int
}

func parseLayout(data []byte) (*layout, error) {
	l := &layout{nl: "\n"}
	if bytes.Contains(data, []byte("\r\n")) {
		l.nl = "\r\n"
	}
	l.lines = strings.SplitAfter(string(data), "\n")
	if l.lines[len(l.lines)-1] == "" {
		l.lines = l.lines[:len(l.lines)-1]
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	if len(doc.Content) == 0 {
		return l, nil
	}
	root := doc.Content[0]
	for i := 0; i+1 < len(root.Content); i += 2 {
		if l.list != nil && l.next == 0 {
			l.next = root.Content[i].Line
		}
		if root.Content[i].Value == "series" {
			l.key, l.list = root.Content[i], root.Content[i+1]
		}
	}

	return l, nil
}

func (l *layout) text() []byte { return []byte(strings.Join(l.lines, "")) }

// entry is the at-th entry's mapping, written as lines
func (l *layout) entry(at int, what string) (*yaml.Node, error) {
	if l.list == nil || l.list.Kind != yaml.SequenceNode || at >= len(l.list.Content) {
		return nil, errors.New("the entry isn't in the series list")
	}
	m := l.list.Content[at]
	if m.Style&yaml.FlowStyle != 0 || len(m.Content) == 0 {
		return nil, fmt.Errorf("line %d: the entry is written on one line ({…}); write it as \"- url: …\" lines to let %s", m.Line, what)
	}

	return m, nil
}

// end is the number of lines up to the at-th entry's last key: the entry
// ends before the next entry, or the next top-level key, or the end of the
// file, and the blank lines and comments just above that belong to what
// follows
func (l *layout) end(at int, m *yaml.Node) int {
	last := 0
	for _, n := range m.Content {
		last = max(last, n.Line)
	}
	end := len(l.lines)
	if at+1 < len(l.list.Content) {
		end = l.list.Content[at+1].Line - 1
	} else if l.next > 0 {
		end = l.next - 1
	}
	// a "- " item starts its line before the key's column, so the next
	// entry's line is its dash
	for end > last {
		t := strings.TrimSpace(l.lines[end-1])
		if t != "" && !strings.HasPrefix(t, "#") {
			break
		}
		end--
	}

	return end
}

// insert puts the lines, given without endings, after the first n lines
func (l *layout) insert(n int, lines ...string) {
	if n > 0 && !strings.HasSuffix(l.lines[n-1], "\n") {
		l.lines[n-1] += l.nl
	}
	add := make([]string, len(lines))
	for i, s := range lines {
		add[i] = s + l.nl
	}
	l.lines = append(l.lines[:n], append(add, l.lines[n:]...)...)
}

// insertKeys adds a "key: value" line for each of set, in key order, below
// the at-th entry's last key, indented like its keys
func (l *layout) insertKeys(at int, set map[string]string) error {
	m, err := l.entry(at, "keys be added")
	if err != nil {
		return err
	}
	indent := strings.Repeat(" ", m.Content[0].Column-1)
	names := make([]string, 0, len(set))
	for k := range set {
		names = append(names, k)
	}
	sort.Strings(names)
	lines := make([]string, 0, len(names))
	for _, k := range names {
		lines = append(lines, indent+k+": "+scalar(set[k]))
	}
	l.insert(l.end(at, m), lines...)

	return nil
}

// setKeys changes the keys of opts in the at-th entry, and only those (see
// SetEntry)
func (l *layout) setKeys(at int, opts map[string]string) error {
	m, err := l.entry(at, "it be changed")
	if err != nil {
		return err
	}
	type edit struct {
		line int    // 1-based
		text string // the new line, "" to take the line out
	}
	var edits []edit
	have := map[string]bool{}
	for i := 0; i+1 < len(m.Content); i += 2 {
		key, val := m.Content[i], m.Content[i+1]
		if key.Value == "url" {
			continue
		}
		have[key.Value] = true
		want, ok := opts[key.Value]
		if !ok || want == val.Value {
			continue
		}
		if val.Line != key.Line || val.Style&(yaml.LiteralStyle|yaml.FoldedStyle) != 0 {
			return fmt.Errorf("line %d: %s is written on more than one line; write it on one line to let it be changed", key.Line, key.Value)
		}
		if want == "" && key.Line == m.Line {
			return fmt.Errorf("line %d: %s is on the entry's first line; put the url first to let it be taken out", key.Line, key.Value)
		}
		if want == "" {
			edits = append(edits, edit{line: key.Line})
			continue
		}
		text, err := l.replaceValue(key, val, scalar(want))
		if err != nil {
			return err
		}
		edits = append(edits, edit{line: key.Line, text: text})
	}
	add := map[string]string{}
	for k, v := range opts {
		if v != "" && !have[k] {
			add[k] = v
		}
	}
	// the new keys go below the entry, after the lines above have changed in
	// place, then the lines taken out go, from the bottom up
	for _, e := range edits {
		if e.text != "" {
			l.lines[e.line-1] = e.text
		}
	}
	if len(add) > 0 {
		if err := l.insertKeys(at, add); err != nil {
			return err
		}
	}
	sort.Slice(edits, func(i, j int) bool { return edits[i].line > edits[j].line })
	for _, e := range edits {
		if e.text == "" {
			l.lines = append(l.lines[:e.line-1], l.lines[e.line:]...)
		}
	}

	return nil
}

// replaceValue is the line of key with its value val written as value, the
// rest of the line (spacing, comment, ending) kept
func (l *layout) replaceValue(key, val *yaml.Node, value string) (string, error) {
	line := l.lines[key.Line-1]
	body := strings.TrimRight(line, "\r\n")
	ending := line[len(body):]
	colon := strings.Index(body, key.Value+":")
	if colon < 0 {
		return "", fmt.Errorf("line %d: can't find %s on its line", key.Line, key.Value)
	}
	start := colon + len(key.Value) + 1
	for start < len(body) && body[start] == ' ' {
		start++
	}
	stop := len(body)
	if val.LineComment != "" {
		if i := strings.LastIndex(body, val.LineComment); i >= start {
			stop = i
		}
	}
	if body[start-1] == ':' {
		// an empty value ("folder-language:"): the new one needs its space
		value = " " + value
	}
	rest := body[stop:]
	raw := strings.TrimRight(body[start:stop], " \t")
	pad := body[start+len(raw) : stop]
	if rest != "" && pad == "" {
		pad = " "
	}

	return body[:start] + value + pad + rest + ending, nil
}

// appendEntry adds "- url: url" and opts' keys after the last entry of the
// series list, indented like the entries; a file with no list gets one
func (l *layout) appendEntry(url string, opts map[string]string) error {
	names := make([]string, 0, len(opts))
	for k, v := range opts {
		if v != "" {
			names = append(names, k)
		}
	}
	sort.Strings(names)
	entry := func(dash, keys string) []string {
		out := []string{dash + "- url: " + scalar(url)}
		for _, k := range names {
			out = append(out, keys+k+": "+scalar(opts[k]))
		}
		return out
	}

	switch {
	case l.list == nil:
		l.insert(len(l.lines), append([]string{"series:"}, entry("  ", "    ")...)...)
	case l.list.Kind == yaml.ScalarNode && l.list.Tag == "!!null":
		if l.list.Line != l.key.Line || strings.TrimSpace(strings.SplitN(l.lines[l.key.Line-1], "#", 2)[0]) != "series:" {
			return fmt.Errorf("line %d: write series as \"series:\" with nothing after it to let entries be added", l.key.Line)
		}
		l.insert(l.key.Line, entry("  ", "    ")...)
	case l.list.Kind == yaml.SequenceNode && l.list.Style&yaml.FlowStyle == 0 && len(l.list.Content) > 0:
		at := len(l.list.Content) - 1
		m, err := l.entry(at, "entries be added")
		if err != nil {
			return err
		}
		first := l.list.Content[0]
		col := first.Content[0].Column - 1
		dash := strings.Index(l.lines[first.Line-1], "-")
		if dash < 0 || dash >= col {
			return fmt.Errorf("line %d: an entry starts with \"-\" on its url's line to let entries be added", first.Line)
		}
		l.insert(l.end(at, m), entry(strings.Repeat(" ", dash), strings.Repeat(" ", col))...)
	default:
		return fmt.Errorf("line %d: write series as \"- url: …\" lines to let entries be added", l.list.Line)
	}

	return nil
}

// removeEntry takes the at-th entry's lines out, from its dash to its last key
func (l *layout) removeEntry(at int) error {
	m, err := l.entry(at, "it be taken out")
	if err != nil {
		return err
	}
	line := l.lines[m.Line-1]
	col := m.Content[0].Column - 1
	if col > len(line) || strings.TrimSpace(line[:col]) != "-" {
		return fmt.Errorf("line %d: an entry starts with \"-\" on its first key's line to let it be taken out", m.Line)
	}
	end := l.end(at, m)
	l.lines = append(l.lines[:m.Line-1], l.lines[end:]...)

	return nil
}
