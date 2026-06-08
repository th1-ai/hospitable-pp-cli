// Copyright 2026 DigiGrowthAgency and contributors. Licensed under Apache-2.0. See LICENSE.

package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

// pp:data-source local
func newNovelChannelsCompareCmd(flags *rootFlags) *cobra.Command {
	var flagYear string
	var flagCompareTo string

	cmd := &cobra.Command{
		Use:         "compare",
		Short:       "(stub) Compare Airbnb vs Vrbo vs Booking.com vs Direct across listings",
		Long:        "Stub: not yet wired to the local SQLite store. Planned: aggregates reservations by channel field across every listing.",
		Example:     "  hospitable-pp-cli channels compare --year 2026 --agent",
		Annotations: map[string]string{"mcp:read-only": "true"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if dryRunOK(flags) {
				return nil
			}
			fmt.Fprintf(cmd.OutOrStderr(), "channels compare: stub — not yet wired (year=%q compare-to=%q)\n", flagYear, flagCompareTo)
			return nil
		},
	}
	cmd.Flags().StringVar(&flagYear, "year", "", "Primary year to compare")
	cmd.Flags().StringVar(&flagCompareTo, "compare-to", "", "Optional year to compare against")
	return cmd
}
