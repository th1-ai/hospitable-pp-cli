// Copyright 2026 DigiGrowthAgency and contributors. Licensed under Apache-2.0. See LICENSE.

package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

// pp:data-source local
func newNovelRevenueRollupCmd(flags *rootFlags) *cobra.Command {
	var flagBy string
	var flagYear string

	cmd := &cobra.Command{
		Use:         "rollup",
		Short:       "(stub) Cross-property revenue rollup by month, quarter, or year",
		Long:        "Stub: not yet wired to the local SQLite store. Planned: joins reservations + financials across every listing with currency normalization.",
		Annotations: map[string]string{"mcp:read-only": "true"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if dryRunOK(flags) {
				return nil
			}
			fmt.Fprintf(cmd.OutOrStderr(), "revenue rollup: stub — not yet wired (by=%q year=%q)\n", flagBy, flagYear)
			return nil
		},
	}
	cmd.Flags().StringVar(&flagBy, "by", "month", "Bucket granularity: month, quarter, year")
	cmd.Flags().StringVar(&flagYear, "year", "", "Year to roll up (YYYY)")
	return cmd
}
