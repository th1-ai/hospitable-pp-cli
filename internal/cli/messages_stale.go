// Copyright 2026 DigiGrowthAgency and contributors. Licensed under Apache-2.0. See LICENSE.

package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

// pp:data-source local
func newNovelMessagesStaleCmd(flags *rootFlags) *cobra.Command {
	var flagHours string

	cmd := &cobra.Command{
		Use:         "stale",
		Short:       "(stub) Find reservations whose last guest message has gone unanswered",
		Long:        "Stub: not yet wired to the local SQLite store. Planned: cross-reservation scan with lastInbound timestamp.",
		Annotations: map[string]string{"mcp:read-only": "true"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if dryRunOK(flags) {
				return nil
			}
			fmt.Fprintf(cmd.OutOrStderr(), "messages stale: stub — not yet wired (hours=%q)\n", flagHours)
			return nil
		},
	}
	cmd.Flags().StringVar(&flagHours, "hours", "6", "Stale threshold in hours")
	return cmd
}
