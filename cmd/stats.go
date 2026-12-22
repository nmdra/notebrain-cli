// Copyright © 2026 nmdra. All rights reserved.
// Use of this source code is governed by the MITNC-1.0 license
// that can be found in the LICENSE file.
package cmd

import (
	"fmt"
	"os"

	"github.com/nmdra/notebrain-cli/v2/internal/store"
)

type StatsCmd struct {
}

func (c *StatsCmd) Run(globals *Globals) error {
	ctx := globals.Ctx
	st, err := openStore(ctx, globals)
	if err != nil {
		return err
	}
	defer func() { _ = st.Close() }()

	stats, err := st.Stats(ctx)
	if err != nil {
		return err
	}

	env := struct {
		Command string `json:"command"`
		*store.Stats
	}{
		Command: groupStats,
		Stats:   stats,
	}

	if handled, err := printEnvelopeJSON(os.Stdout, env, globals); handled {
		return err
	}

	if globals.Format == formatTSV {
		fmt.Println("notes\tchunks\tlinks")
		fmt.Printf("%d\t%d\t%d\n", stats.Notes, stats.Chunks, stats.Links)
		return nil
	}

	initStyles()
	rows := fmt.Sprintf(
		"%s  %d\n%s  %d\n%s  %d",
		labelStyle.Render("Notes "), stats.Notes,
		labelStyle.Render("Chunks"), stats.Chunks,
		labelStyle.Render("Links "), stats.Links,
	)

	fmt.Println()
	fmt.Println(boxStyle.Render(rows))
	fmt.Println()
	return nil
}
