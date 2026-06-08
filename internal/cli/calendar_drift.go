// Copyright 2026 DigiGrowthAgency and contributors. Licensed under Apache-2.0. See LICENSE.

package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

// pp:data-source local
func newNovelCalendarDriftCmd(flags *rootFlags) *cobra.Command {
	var flagProperty string
	var flagWindow string

	cmd := &cobra.Command{
		Use:         "drift",
		Short:       "(stub) Show how nightly rates have changed over a window",
		Long:        "Stub: not yet wired to historical snapshots. Planned: track rate drift across syncs to catch accidental edits and confirm dynamic-pricing tool behavior.",
		Example:     "  hospitable-pp-cli calendar drift --property <uuid> --window 30d --agent",
		Annotations: map[string]string{"mcp:read-only": "true"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if dryRunOK(flags) {
				return nil
			}
			fmt.Fprintf(cmd.OutOrStderr(), "calendar drift: stub — not yet wired (property=%q window=%q)\n", flagProperty, flagWindow)
			return nil
		},
	}
	cmd.Flags().StringVar(&flagProperty, "property", "", "Property UUID")
	cmd.Flags().StringVar(&flagWindow, "window", "30d", "Lookback window (e.g. 30d, 7d, 90d)")
	return cmd
}
