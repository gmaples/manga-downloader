// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package main

import (
	"github.com/elboletaire/manga-downloader/core"
	"github.com/elboletaire/manga-downloader/grabber"
)

// runDir is the folder a run saves into: settings.OutputDir, or with
// SeriesFolder the series' folder inside it (see core.SeriesFolderFor), the
// same folder core.Series.Dir names
func runDir(settings *grabber.Settings, series *core.Series) string {
	if !settings.SeriesFolder || series == nil {
		return settings.OutputDir
	}

	return core.SeriesFolderFor(settings.OutputDir, series.Title, settings.FolderLanguage)
}

// Destination is the folder a run of the loaded series would save into, for
// the window to show before it starts; "" when no series is loaded
func (c *Controller) Destination() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.series == nil {
		return ""
	}

	return runDir(c.settings, c.series)
}
