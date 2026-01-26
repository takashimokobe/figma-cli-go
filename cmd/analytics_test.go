package cmd

import (
	"testing"

	"github.com/spf13/cobra"
)

func TestBuildAnalyticsParams(t *testing.T) {
	tests := []struct {
		name              string
		setupCmd          func() *cobra.Command
		defaultGroupBy    string
		supportsDateRange bool
		wantGroupBy       string
		wantParamsCount   int
		wantError         bool
	}{
		{
			name: "default group by",
			setupCmd: func() *cobra.Command {
				cmd := &cobra.Command{}
				cmd.Flags().String("group-by", "component", "Group by")
				cmd.Flags().String("cursor", "", "Cursor")
				return cmd
			},
			defaultGroupBy:    "component",
			supportsDateRange: false,
			wantGroupBy:       "component",
			wantParamsCount:   1,
			wantError:         false,
		},
		{
			name: "custom group by",
			setupCmd: func() *cobra.Command {
				cmd := &cobra.Command{}
				cmd.Flags().String("group-by", "component", "Group by")
				cmd.Flags().String("cursor", "", "Cursor")
				cmd.Flags().Set("group-by", "team")
				return cmd
			},
			defaultGroupBy:    "component",
			supportsDateRange: false,
			wantGroupBy:       "team",
			wantParamsCount:   1,
			wantError:         false,
		},
		{
			name: "with date range",
			setupCmd: func() *cobra.Command {
				cmd := &cobra.Command{}
				cmd.Flags().String("group-by", "component", "Group by")
				cmd.Flags().String("start-date", "", "Start date")
				cmd.Flags().String("end-date", "", "End date")
				cmd.Flags().String("cursor", "", "Cursor")
				cmd.Flags().Set("start-date", "2024-01-01")
				cmd.Flags().Set("end-date", "2024-12-31")
				return cmd
			},
			defaultGroupBy:    "component",
			supportsDateRange: true,
			wantGroupBy:       "component",
			wantParamsCount:   3, // group_by, start_date, end_date
			wantError:         false,
		},
		{
			name: "with cursor",
			setupCmd: func() *cobra.Command {
				cmd := &cobra.Command{}
				cmd.Flags().String("group-by", "component", "Group by")
				cmd.Flags().String("cursor", "", "Cursor")
				cmd.Flags().Set("cursor", "abc123")
				return cmd
			},
			defaultGroupBy:    "component",
			supportsDateRange: false,
			wantGroupBy:       "component",
			wantParamsCount:   2, // group_by, cursor
			wantError:         false,
		},
		{
			name: "with all params",
			setupCmd: func() *cobra.Command {
				cmd := &cobra.Command{}
				cmd.Flags().String("group-by", "component", "Group by")
				cmd.Flags().String("start-date", "", "Start date")
				cmd.Flags().String("end-date", "", "End date")
				cmd.Flags().String("cursor", "", "Cursor")
				cmd.Flags().Set("group-by", "team")
				cmd.Flags().Set("start-date", "2024-01-01")
				cmd.Flags().Set("end-date", "2024-12-31")
				cmd.Flags().Set("cursor", "xyz789")
				return cmd
			},
			defaultGroupBy:    "component",
			supportsDateRange: true,
			wantGroupBy:       "team",
			wantParamsCount:   4, // group_by, start_date, end_date, cursor
			wantError:         false,
		},
		{
			name: "invalid date format",
			setupCmd: func() *cobra.Command {
				cmd := &cobra.Command{}
				cmd.Flags().String("group-by", "component", "Group by")
				cmd.Flags().String("start-date", "", "Start date")
				cmd.Flags().Set("start-date", "2024/01/01") // Invalid format
				return cmd
			},
			defaultGroupBy:    "component",
			supportsDateRange: true,
			wantGroupBy:       "",
			wantParamsCount:   0,
			wantError:         true,
		},
		{
			name: "date range not supported",
			setupCmd: func() *cobra.Command {
				cmd := &cobra.Command{}
				cmd.Flags().String("group-by", "component", "Group by")
				cmd.Flags().String("start-date", "", "Start date")
				cmd.Flags().String("cursor", "", "Cursor")
				cmd.Flags().Set("start-date", "2024-01-01")
				return cmd
			},
			defaultGroupBy:    "component",
			supportsDateRange: false,
			wantGroupBy:       "component",
			wantParamsCount:   1, // Only group_by, dates ignored
			wantError:         false,
		},
		{
			name: "invalid date range (start after end)",
			setupCmd: func() *cobra.Command {
				cmd := &cobra.Command{}
				cmd.Flags().String("group-by", "component", "Group by")
				cmd.Flags().String("start-date", "", "Start date")
				cmd.Flags().String("end-date", "", "End date")
				cmd.Flags().String("cursor", "", "Cursor")
				cmd.Flags().Set("start-date", "2024-12-31")
				cmd.Flags().Set("end-date", "2024-01-01")
				return cmd
			},
			defaultGroupBy:    "component",
			supportsDateRange: true,
			wantGroupBy:       "",
			wantParamsCount:   0,
			wantError:         true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := tt.setupCmd()
			params, groupBy, err := buildAnalyticsParams(cmd, tt.defaultGroupBy, tt.supportsDateRange)

			if (err != nil) != tt.wantError {
				t.Errorf("buildAnalyticsParams() error = %v, wantError %v", err, tt.wantError)
				return
			}

			if !tt.wantError {
				if groupBy != tt.wantGroupBy {
					t.Errorf("buildAnalyticsParams() groupBy = %q, want %q", groupBy, tt.wantGroupBy)
				}

				if len(params) != tt.wantParamsCount {
					t.Errorf("buildAnalyticsParams() params count = %d, want %d. Params: %v", len(params), tt.wantParamsCount, params)
				}

				// Verify group_by is always present
				if _, exists := params["group_by"]; !exists {
					t.Error("buildAnalyticsParams() missing 'group_by' parameter")
				}
			}
		})
	}
}
