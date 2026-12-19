// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package main

import (
	"github.com/elboletaire/manga-downloader/core"
	"github.com/elboletaire/manga-downloader/grabber"
)

// runDir is the folder a run of series saves into: settings.OutputDir, or with
// elboletaire's Series folder switch (--series-folder) the series' folder
// inside it (see core.Series.Dir)
func runDir(settings *grabber.Settings, series *core.Series) string {
	if series == nil {
		return settings.OutputDir
	}

	return series.WithSettings(settings).Dir()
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
