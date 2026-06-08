// Copyright 2026 DigiGrowthAgency and contributors. Licensed under Apache-2.0. See LICENSE.

package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

// pp:data-source local
func newNovelCalendarGapsCmd(flags *rootFlags) *cobra.Command {
	var flagProperty string
	var flagMinNights string
	var flagMaxNights string
	var flagWithin string

	cmd := &cobra.Command{
		Use:         "gaps",
		Short:       "(stub) Find unbooked nights sandwiched between reservations",
		Long:        "Stub: not yet wired to the local SQLite store. Planned: joins calendar + reservations to surface gap nights for discount targeting.",
		Annotations: map[string]string{"mcp:read-only": "true"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if dryRunOK(flags) {
				return nil
			}
			fmt.Fprintf(cmd.OutOrStderr(), "calendar gaps: stub — not yet wired (property=%q min-nights=%q max-nights=%q within=%q)\n", flagProperty, flagMinNights, flagMaxNights, flagWithin)
			return nil
		},
	}
	cmd.Flags().StringVar(&flagProperty, "property", "", "Property UUID to scan")
	cmd.Flags().StringVar(&flagMinNights, "min-nights", "", "Minimum gap length in nights")
	cmd.Flags().StringVar(&flagMaxNights, "max-nights", "", "Maximum gap length in nights")
	cmd.Flags().StringVar(&flagWithin, "within", "", "Only include gaps starting within this duration (e.g. 14d)")
	return cmd
}
