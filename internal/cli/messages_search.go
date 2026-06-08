// Copyright 2026 DigiGrowthAgency and contributors. Licensed under Apache-2.0. See LICENSE.

package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

// pp:data-source local
func newNovelMessagesSearchCmd(flags *rootFlags) *cobra.Command {
	var flagSince string
	var flagQuery string

	cmd := &cobra.Command{
		Use:         "search [query]",
		Short:       "(stub) Full-text search across every guest message in every reservation",
		Long:        "Stub: not yet wired to the local SQLite store. Planned: cross-reservation FTS over synced messages. Run `hospitable-pp-cli sync --full` first when wired.",
		Annotations: map[string]string{"mcp:read-only": "true"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if dryRunOK(flags) {
				return nil
			}
			q := flagQuery
			if q == "" && len(args) > 0 {
				q = args[0]
			}
			fmt.Fprintf(cmd.OutOrStderr(), "messages search: stub — not yet wired (query=%q since=%q)\n", q, flagSince)
			return nil
		},
	}
	cmd.Flags().StringVar(&flagSince, "since", "", "Only include messages after this ISO date")
	cmd.Flags().StringVar(&flagQuery, "query", "", "Search query (or pass as positional)")
	return cmd
}
