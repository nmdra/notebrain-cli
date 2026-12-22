// Copyright © 2026 nmdra. All rights reserved.
// Use of this source code is governed by the MITNC-1.0 license
// that can be found in the LICENSE file.
package cmd

import (
	"fmt"
)

type ConnectionsCmd struct {
	Note string `arg:"" help:"note slug, title, or file path (auto-resolved)" completion-predictor:"note-slug"`
	Hops int    `group:"connections" help:"graph traversal depth (keep 1-2 to avoid exponential blowup)" default:"2"`
}

func (c *ConnectionsCmd) Run(globals *Globals) error {
	targetNote := c.Note
	hops := c.Hops

	ctx := globals.Ctx
	st, err := openStore(ctx, globals)
	if err != nil {
		return err
	}
	defer func() { _ = st.Close() }()

	targetSlug, err := st.ResolveNoteSlug(ctx, targetNote)
	if err != nil {
		return err
	}

	nodes, err := st.Connections(ctx, targetSlug, hops)
	if err != nil {
		return err
	}

	return printResultsFormatted(fmt.Sprintf("connections --hops %d", hops), fmt.Sprintf("Graph Connections from: %q (slug: %s) [Hops: %d]", targetNote, targetSlug, hops), targetSlug, nil, nodes, globals, nil)
}
