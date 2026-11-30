// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package library

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"reflect"
	"strings"

	"gopkg.in/yaml.v3"
)

// WriteFolderLanguage writes folder-language: lang into the entry of url in
// the library at path, the one change the program makes to the file. The
// file is read again first, so edits made since it was read are kept, and
// the line is added as text below the entry's last key: comments, order,
// spacing and line endings stay as they were. An entry that has a
// folder-language by now keeps it, and nothing is written (false). The new
// file is read back before it replaces the old one, and must hold exactly
// the old one plus that key.
func WriteFolderLanguage(path, url, lang string) (bool, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}
	before, err := Parse(data)
	if err != nil {
		return false, fmt.Errorf("%s: %w", path, err)
	}
	at := -1
	for i, e := range before.Series {
		if e.URL == url {
			at = i
			break
		}
	}
	if at < 0 {
		return false, fmt.Errorf("%s: no entry has the url %s any more", path, url)
	}
	if before.Series[at].FolderLanguage() != "" {
		return false, nil
	}

	out, err := insertKey(data, at, KeyFolderLanguage, lang)
	if err != nil {
		return false, fmt.Errorf("%s: %w", path, err)
	}
	after, err := Parse(out)
	if err != nil {
		return false, fmt.Errorf("%s: adding %s would break the file (%v), so it's left as it is", path, KeyFolderLanguage, err)
	}
	want := *before
	want.Path = ""
	want.Series = append([]Entry(nil), before.Series...)
	added := Options{}
	for k, v := range before.Series[at].Options {
		added[k] = v
	}
	added[KeyFolderLanguage] = Value{Text: lang}
	want.Series[at].Options = added
	if !sameFile(&want, after) {
		return false, fmt.Errorf("%s: adding %s would change more than that key, so it's left as it is", path, KeyFolderLanguage)
	}

	info, err := os.Stat(path)
	if err != nil {
		return false, err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, out, info.Mode().Perm()); err != nil {
		return false, err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return false, err
	}

	return true, nil
}

// sameFile reports whether a and b hold the same defaults and entries, lines
// left out
func sameFile(a, b *File) bool {
	strip := func(o Options) map[string]string {
		m := map[string]string{}
		for k, v := range o {
			m[k] = v.Text
		}
		return m
	}
	if !reflect.DeepEqual(strip(a.Defaults), strip(b.Defaults)) || len(a.Series) != len(b.Series) {
		return false
	}
	for i := range a.Series {
		if a.Series[i].URL != b.Series[i].URL || !reflect.DeepEqual(strip(a.Series[i].Options), strip(b.Series[i].Options)) {
			return false
		}
	}

	return true
}

// insertKey adds the line "key: value" to the at-th entry of the series list
// in data, indented like the entry's keys, below its last key and above the
// blank lines and comments that follow it
func insertKey(data []byte, at int, key, value string) ([]byte, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	root := doc.Content[0]
	var list *yaml.Node
	next := 0 // the line of the top-level key after series, 0 for none
	for i := 0; i+1 < len(root.Content); i += 2 {
		if list != nil && next == 0 {
			next = root.Content[i].Line
		}
		if root.Content[i].Value == "series" {
			list = root.Content[i+1]
		}
	}
	if list == nil || at >= len(list.Content) {
		return nil, errors.New("the entry isn't in the series list")
	}
	m := list.Content[at]
	if m.Style&yaml.FlowStyle != 0 || len(m.Content) == 0 {
		return nil, fmt.Errorf("line %d: the entry is written on one line ({…}); write it as \"- url: …\" lines to let %s be added", m.Line, key)
	}
	indent := m.Content[0].Column - 1
	last := 0
	for _, n := range m.Content {
		last = max(last, n.Line)
	}

	nl := "\n"
	if bytes.Contains(data, []byte("\r\n")) {
		nl = "\r\n"
	}
	lines := strings.SplitAfter(string(data), "\n")
	if lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	// the entry ends before the next entry, or the next top-level key, or the
	// end of the file; the blank lines and comments just above that belong to
	// what follows
	end := len(lines)
	if at+1 < len(list.Content) {
		end = list.Content[at+1].Line - 1
	} else if next > 0 {
		end = next - 1
	}
	// a "- " item starts its line before the key's column, so the next
	// entry's line is its dash
	for end > last {
		t := strings.TrimSpace(lines[end-1])
		if t != "" && !strings.HasPrefix(t, "#") {
			break
		}
		end--
	}
	if end > 0 && !strings.HasSuffix(lines[end-1], "\n") {
		lines[end-1] += nl
	}
	line := strings.Repeat(" ", indent) + key + ": " + value + nl
	lines = append(lines[:end], append([]string{line}, lines[end:]...)...)

	return []byte(strings.Join(lines, "")), nil
}
