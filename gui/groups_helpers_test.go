// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package main

import (
	"regexp"
	"strings"
)

// attach adds a group to c, as Start does, for tests that drive the events by
// hand, and returns it with its events
func attach(c *Controller) (*group, events) {
	g := newGroup()
	c.mu.Lock()
	c.lastID++
	g.id = c.lastID
	c.groups = append(c.groups, g)
	c.mu.Unlock()
	return g, events{c, g}
}

// lastGroup is the newest group, the zero GroupState when there's none
func lastGroup(c *Controller) GroupState {
	groups := c.Groups()
	if len(groups) == 0 {
		return GroupState{}
	}
	return groups[len(groups)-1]
}

// jobsOf, summaryOf and runOf are the newest group's rows, summary and run
func jobsOf(c *Controller) []Job       { return lastGroup(c).Jobs }
func summaryOf(c *Controller) *Summary { return lastGroup(c).Summary }
func runOf(c *Controller) RunInfo      { return lastGroup(c).Run }

// Run, Jobs and Summary are upstream's single-run accessors, which its tests
// read: in the fork they're the newest group's (see lastGroup)
func (c *Controller) Run() RunInfo      { return runOf(c) }
func (c *Controller) Jobs() []Job       { return jobsOf(c) }
func (c *Controller) Summary() *Summary { return summaryOf(c) }

// logHasKey reports whether the log holds a line written from the Message key:
// the Log keeps only English text (upstream #580), so a line is known by the
// English text of key, its placeholders matching anything
func logHasKey(c *Controller, key string) bool {
	for _, form := range []string{"", "_one", "_other"} {
		text, ok := catalog[key+form]
		if !ok {
			continue
		}
		parts := placeholderRE.Split(text, -1)
		for i, p := range parts {
			parts[i] = regexp.QuoteMeta(p)
		}
		re := regexp.MustCompile("^" + strings.Join(parts, ".*") + "$")
		for _, l := range c.Log() {
			if re.MatchString(l.Text) {
				return true
			}
		}
	}
	return false
}
