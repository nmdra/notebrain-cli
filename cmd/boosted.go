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

type BoostedCmd struct {
	Query   string  `arg:"" help:"search query text"`
	Limit   int     `group:"boosted" help:"maximum number of results" default:"10"`
	Seed    string  `group:"boosted" help:"seed note (slug, title, or path) whose graph neighbors get score boost" required:"true" completion-predictor:"note-slug"`
	Boost   float64 `group:"boosted" help:"score multiplier for graph-connected results (e.g. 1.5 = 50% boost)" default:"1.5"`
	WithPDF bool    `group:"boosted" help:"include PDF results in search"`
	ChunkDisplayFlags
}

func (c *BoostedCmd) Run(globals *Globals) error {
	query := c.Query
	seed := c.Seed
	boost := c.Boost
	limit := c.Limit

	ctx := globals.Ctx
	st, err := openStore(ctx, globals)
	if err != nil {
		return err
	}
	defer func() { _ = st.Close() }()

	seedSlug, err := st.ResolveNoteSlug(ctx, seed)
	if err != nil {
		return err
	}

	emb, err := embedder.NewLocalEmbedder()
	if err != nil {
		return err
	}
	defer func() { _ = emb.Close() }()

	slog.Debug("initializing embedding model")
	qVec, err := emb.Embed(ctx, query)
	if err != nil {
		return err
	}

	whereFilter := (&store.SearchFilter{IncludePDF: c.WithPDF}).Build()
	results, err := st.GraphBoostedSearch(ctx, qVec, seedSlug, boost, limit, whereFilter, c.IncludeText)
	if err != nil {
		return err
	}
	if err := populateContext(ctx, st, results, c.ContextWindow); err != nil {
		return err
	}

	return printResultsFormatted("boosted", fmt.Sprintf("Graph-Boosted Search Results for: %q (seed: %s, boost: %.2f)", query, seedSlug, boost), query, nil, results, globals, &c.ChunkDisplayFlags)
}
