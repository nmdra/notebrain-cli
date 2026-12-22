// Copyright © 2026 nmdra. All rights reserved.
// Use of this source code is governed by the MITNC-1.0 license
// that can be found in the LICENSE file.
package cmd

import (
	"fmt"
	"log/slog"

	"github.com/nmdra/notebrain-cli/v2/internal/embedder"
	"github.com/nmdra/notebrain-cli/v2/internal/store"
)

type HiddenCmd struct {
	Note            string `arg:"" help:"note slug, title, or file path (auto-resolved)" completion-predictor:"note-slug"`
	Limit           int    `group:"hidden" help:"maximum number of hidden connections to return" default:"10"`
	Deep            bool   `group:"hidden" help:"analyze each chunk individually for granular section-level matches"`
	CandidateChunks int    `group:"hidden" name:"candidate-chunks" help:"chunks to evaluate per candidate note in --deep mode" default:"3"`
	IncludeLinked   bool   `group:"hidden" name:"include-linked" help:"include notes even if they are already linked directly or indirectly"`
	ChunkDisplayFlags
}

func (c *HiddenCmd) Run(globals *Globals) error {
	targetNote := c.Note
	limit := c.Limit
	candidateChunks := c.CandidateChunks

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

	opts := []store.HiddenOption{store.WithIncludeLinked(c.IncludeLinked)}

	if c.Deep {
		var (
			results    []store.Result
			seedChunks []string
		)
		results, seedChunks, err = st.HiddenConnectionsDeep(ctx, targetSlug, limit, candidateChunks, c.IncludeText, opts...)
		if err != nil {
			return err
		}
		if err = populateContext(ctx, st, results, c.ContextWindow); err != nil {
			return err
		}
		cmdName := "hidden --deep"
		title := fmt.Sprintf("Deep chunk-by-chunk hidden connections for: %q (slug: %s) [%d target chunks analyzed]", targetNote, targetSlug, len(seedChunks))
		if c.IncludeLinked {
			cmdName = "hidden --deep --include-linked"
			title = fmt.Sprintf("Deep chunk-by-chunk related connections (including linked) for: %q (slug: %s) [%d target chunks analyzed]", targetNote, targetSlug, len(seedChunks))
		}
		return printResultsFormatted(cmdName, title, targetSlug, seedChunks, results, globals, &c.ChunkDisplayFlags)
	}

	emb, err := embedder.NewLocalEmbedder()
	if err != nil {
		return err
	}
	defer func() { _ = emb.Close() }()

	slog.Debug("initializing embedding model")
	qVec, err := emb.Embed(ctx, targetNote) // Embed the note title as the search context
	if err != nil {
		return err
	}

	results, err := st.HiddenConnections(ctx, qVec, targetSlug, limit, c.IncludeText, opts...)
	if err != nil {
		return err
	}
	if err := populateContext(ctx, st, results, c.ContextWindow); err != nil {
		return err
	}

	cmdName := groupHidden
	title := fmt.Sprintf("Hidden connections for: %q (slug: %s)", targetNote, targetSlug)
	if c.IncludeLinked {
		cmdName = "hidden --include-linked"
		title = fmt.Sprintf("Related connections (including linked) for: %q (slug: %s)", targetNote, targetSlug)
	}
	return printResultsFormatted(cmdName, title, targetSlug, nil, results, globals, &c.ChunkDisplayFlags)
}
