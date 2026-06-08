// Copyright 2026 DigiGrowthAgency and contributors. Licensed under Apache-2.0. See LICENSE.

package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

// pp:data-source local
func newNovelReviewsCoverageCmd(flags *rootFlags) *cobra.Command {
	var flagSince string

	cmd := &cobra.Command{
		Use:         "coverage",
		Short:       "(stub) Find reviews that have not yet received a response",
		Long:        "Stub: not yet wired to the local SQLite store. Planned: local aggregation of reviews minus reviews-that-have-responses across all properties.",
		Example:     "  hospitable-pp-cli reviews coverage --since 2026-01-01 --agent",
		Annotations: map[string]string{"mcp:read-only": "true"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if dryRunOK(flags) {
				return nil
			}
			fmt.Fprintf(cmd.OutOrStderr(), "reviews coverage: stub — not yet wired (since=%q)\n", flagSince)
			return nil
		},
	}
	cmd.Flags().StringVar(&flagSince, "since", "", "Only include reviews after this ISO date")
	return cmd
}
