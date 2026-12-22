// Copyright © 2026 nmdra. All rights reserved.
// Use of this source code is governed by the MITNC-1.0 license
// that can be found in the LICENSE file.
package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type ResetCmd struct {
	Yes bool `group:"reset" short:"y" help:"skip confirmation prompt (use in scripts and automation)"`
}

func (c *ResetCmd) Run(globals *Globals) error {
	if !c.Yes {
		initStyles()
		fmt.Println(warnBoldStyle.Render(fmt.Sprintf("WARNING: This will delete ALL indexed data inside %s", globals.ChromaPath)))
		fmt.Print("Type 'yes' to confirm: ")

		reader := bufio.NewReader(os.Stdin)
		answer, err := reader.ReadString('\n')
		if err != nil {
			return fmt.Errorf("reading confirmation: %w", err)
		}

		answer = strings.ToLower(strings.TrimSpace(answer))
		if answer != "yes" && answer != "y" {
			fmt.Println("Reset cancelled.")
			return nil
		}
	}

	ctx := globals.Ctx
	st, err := openStore(ctx, globals)
	if err != nil {
		return err
	}
	defer func() { _ = st.Close() }()

	if err := st.Reset(ctx); err != nil {
		return err
	}

	fmt.Println("Database reset successful. All collections dropped.")
	return nil
}
