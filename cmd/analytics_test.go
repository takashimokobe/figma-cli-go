package cmd

import (
	"testing"
)

func TestBuildAnalyticsParams(t *testing.T) {
	tests := []struct {
		name              string
		groupBy           string
		startDate         string
		endDate           string
		cursor            string
		defaultGroupBy    string
		supportsDateRange bool
		wantGroupBy       string
		wantParamsCount   int
		wantError         bool
	}{
		{
			name:            "default group by",
			defaultGroupBy:  "component",
			wantGroupBy:     "component",
			wantParamsCount: 1,
		},
		{
			name:            "custom group by",
			groupBy:         "team",
			defaultGroupBy:  "component",
			wantGroupBy:     "team",
			wantParamsCount: 1,
		},
		{
			name:              "with date range",
			startDate:         "2024-01-01",
			endDate:           "2024-12-31",
			defaultGroupBy:    "component",
			supportsDateRange: true,
			wantGroupBy:       "component",
			wantParamsCount:   3,
		},
		{
			name:            "with cursor",
			cursor:          "abc123",
			defaultGroupBy:  "component",
			wantGroupBy:     "component",
			wantParamsCount: 2,
		},
		{
			name:              "with all params",
			groupBy:           "team",
			startDate:         "2024-01-01",
			endDate:           "2024-12-31",
			cursor:            "xyz789",
			defaultGroupBy:    "component",
			supportsDateRange: true,
			wantGroupBy:       "team",
			wantParamsCount:   4,
		},
		{
			name:              "invalid date format",
			startDate:         "2024/01/01",
			defaultGroupBy:    "component",
			supportsDateRange: true,
			wantError:         true,
		},
		{
			name:              "date range not supported",
			startDate:         "2024-01-01",
			defaultGroupBy:    "component",
			supportsDateRange: false,
			wantGroupBy:       "component",
			wantParamsCount:   1,
		},
		{
			name:              "invalid date range (start after end)",
			startDate:         "2024-12-31",
			endDate:           "2024-01-01",
			defaultGroupBy:    "component",
			supportsDateRange: true,
			wantError:         true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			analyticsGroupBy = tt.groupBy
			analyticsStartDate = tt.startDate
			analyticsEndDate = tt.endDate
			analyticsCursor = tt.cursor
			t.Cleanup(func() {
				analyticsGroupBy, analyticsStartDate, analyticsEndDate, analyticsCursor = "", "", "", ""
			})

			params, groupBy, err := buildAnalyticsParams(tt.defaultGroupBy, tt.supportsDateRange)

			if (err != nil) != tt.wantError {
				t.Errorf("buildAnalyticsParams() error = %v, wantError %v", err, tt.wantError)
				return
			}

			if tt.wantError {
				return
			}

			if groupBy != tt.wantGroupBy {
				t.Errorf("buildAnalyticsParams() groupBy = %q, want %q", groupBy, tt.wantGroupBy)
			}

			if len(params) != tt.wantParamsCount {
				t.Errorf("buildAnalyticsParams() params count = %d, want %d. Params: %v", len(params), tt.wantParamsCount, params)
			}

			if _, exists := params["group_by"]; !exists {
				t.Error("buildAnalyticsParams() missing 'group_by' parameter")
			}
		})
	}
}
