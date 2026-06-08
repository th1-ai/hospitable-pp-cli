// Copyright 2026 DigiGrowthAgency and contributors. Licensed under Apache-2.0. See LICENSE.

package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

// pp:data-source local
func newNovelReservationsFunnelCmd(flags *rootFlags) *cobra.Command {
	var flagWindow string

	cmd := &cobra.Command{
		Use:         "funnel",
		Short:       "(stub) Bucket bookings, check-ins, and cancellations by time",
		Long:        "Stub: not yet wired to the local SQLite store. Planned: local time-bucketed aggregation across reservation states.",
		Example:     "  hospitable-pp-cli reservations funnel --window 90d --agent",
		Annotations: map[string]string{"mcp:read-only": "true"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if dryRunOK(flags) {
				return nil
			}
			fmt.Fprintf(cmd.OutOrStderr(), "reservations funnel: stub — not yet wired (window=%q)\n", flagWindow)
			return nil
		},
	}
	cmd.Flags().StringVar(&flagWindow, "window", "90d", "Lookback window (e.g. 90d, 30d, 365d)")
	return cmd
}
