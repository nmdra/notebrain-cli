// Copyright © 2026 nmdra. All rights reserved.
// Use of this source code is governed by the MITNC-1.0 license
// that can be found in the LICENSE file.
package cmd

import (
	"fmt"
)

type BacklinksCmd struct {
	Note string `arg:"" help:"note slug, title, or file path (auto-resolved)" completion-predictor:"note-slug"`
}

func (c *BacklinksCmd) Run(globals *Globals) error {
	targetNote := c.Note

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

	links, err := st.Backlinks(ctx, targetSlug)
	if err != nil {
		return err
	}

	return printResultsFormatted("backlinks", fmt.Sprintf("Backlinks for: %q (slug: %s)", targetNote, targetSlug), targetSlug, nil, links, globals, nil)
}
