package cmd

import (
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/takashimokobe/figma-cli-go/internal/figma"
	"github.com/takashimokobe/figma-cli-go/internal/utils"

	"github.com/spf13/cobra"
)

var analyticsCmd = &cobra.Command{
	Use:   "analytics",
	Short: "Get library analytics",
	Long:  "Retrieve analytics data for design system libraries (Enterprise feature)",
	Example: `  fig analytics component-actions ABC123XYZ
  fig analytics component-usages ABC123XYZ --group-by file
  fig analytics style-actions ABC123XYZ --start-date 2024-01-01`,
}

// analyticsConfig holds configuration for analytics commands
type analyticsConfig struct {
	analyticsType     string // "component", "style", "variable"
	analyticsKind     string // "actions" or "usages"
	defaultGroupBy    string
	supportsDateRange bool
	header            string
	spinnerMessage    string
	errorContext      string
}

// buildAnalyticsParams builds query parameters from command flags
func buildAnalyticsParams(cmd *cobra.Command, defaultGroupBy string, supportsDateRange bool) (map[string]string, string, error) {
	params := make(map[string]string)

	groupBy, err := cmd.Flags().GetString("group-by")
	if err != nil {
		return nil, "", fmt.Errorf("failed to get group-by flag: %w", err)
	}
	if groupBy == "" {
		groupBy = defaultGroupBy
	}
	params["group_by"] = groupBy

	if supportsDateRange {
		var startDate, endDate string
		if sd, err := cmd.Flags().GetString("start-date"); err != nil {
			return nil, "", fmt.Errorf("failed to get start-date flag: %w", err)
		} else if sd != "" {
			if err := validateDateFormat(sd); err != nil {
				return nil, "", fmt.Errorf("invalid start-date: %w", err)
			}
			startDate = sd
			params["start_date"] = startDate
		}

		if ed, err := cmd.Flags().GetString("end-date"); err != nil {
			return nil, "", fmt.Errorf("failed to get end-date flag: %w", err)
		} else if ed != "" {
			if err := validateDateFormat(ed); err != nil {
				return nil, "", fmt.Errorf("invalid end-date: %w", err)
			}
			endDate = ed
			params["end_date"] = endDate
		}

		// Validate date range: start date must be before end date
		if startDate != "" && endDate != "" {
			start, err1 := time.Parse("2006-01-02", startDate)
			end, err2 := time.Parse("2006-01-02", endDate)
			if err1 == nil && err2 == nil {
				if start.After(end) {
					return nil, "", fmt.Errorf("start date (%s) must be before or equal to end date (%s)", startDate, endDate)
				}
			}
		}
	}

	if cursor, err := cmd.Flags().GetString("cursor"); err != nil {
		return nil, "", fmt.Errorf("failed to get cursor flag: %w", err)
	} else if cursor != "" {
		params["cursor"] = cursor
	}

	return params, groupBy, nil
}

// displayActionsAnalytics displays actions analytics in table format
func displayActionsAnalytics(analytics *figma.LibraryAnalyticsActionsResponse, groupBy, header string, config analyticsConfig) {
	utils.Header(header)
	if len(analytics.Rows) == 0 {
		utils.EmptyState("No analytics data found")
		return
	}

	switch config.analyticsType {
	case "component":
		if groupBy == "component" {
			utils.TableHeader("Week", "Component", "Insertions", "Detachments")
			for _, row := range analytics.Rows {
				week := getString(row, "week")
				componentName := getString(row, "component_name")
				insertions := getInt(row, "insertions")
				detachments := getInt(row, "detachments")
				utils.TableRow(week, componentName, strconv.Itoa(insertions), strconv.Itoa(detachments))
			}
		} else {
			utils.TableHeader("Week", "Team", "Workspace", "Insertions", "Detachments")
			for _, row := range analytics.Rows {
				week := getString(row, "week")
				teamName := getString(row, "team_name")
				workspaceName := getString(row, "workspace_name")
				insertions := getInt(row, "insertions")
				detachments := getInt(row, "detachments")
				utils.TableRow(week, teamName, workspaceName, strconv.Itoa(insertions), strconv.Itoa(detachments))
			}
		}
	case "style":
		if groupBy == "style" {
			utils.TableHeader("Week", "Style", "Type", "Insertions", "Detachments")
			for _, row := range analytics.Rows {
				week := getString(row, "week")
				styleName := getString(row, "style_name")
				styleType := getString(row, "style_type")
				insertions := getInt(row, "insertions")
				detachments := getInt(row, "detachments")
				utils.TableRow(week, styleName, styleType, strconv.Itoa(insertions), strconv.Itoa(detachments))
			}
		} else {
			utils.TableHeader("Week", "Team", "Workspace", "Insertions", "Detachments")
			for _, row := range analytics.Rows {
				week := getString(row, "week")
				teamName := getString(row, "team_name")
				workspaceName := getString(row, "workspace_name")
				insertions := getInt(row, "insertions")
				detachments := getInt(row, "detachments")
				utils.TableRow(week, teamName, workspaceName, strconv.Itoa(insertions), strconv.Itoa(detachments))
			}
		}
	case "variable":
		if groupBy == "variable" {
			utils.TableHeader("Week", "Variable", "Type", "Collection", "Insertions", "Detachments")
			for _, row := range analytics.Rows {
				week := getString(row, "week")
				variableName := getString(row, "variable_name")
				variableType := getString(row, "variable_type")
				collectionName := getString(row, "collection_name")
				insertions := getInt(row, "insertions")
				detachments := getInt(row, "detachments")
				utils.TableRow(week, variableName, variableType, collectionName, strconv.Itoa(insertions), strconv.Itoa(detachments))
			}
		} else {
			utils.TableHeader("Week", "Team", "Workspace", "Insertions", "Detachments")
			for _, row := range analytics.Rows {
				week := getString(row, "week")
				teamName := getString(row, "team_name")
				workspaceName := getString(row, "workspace_name")
				insertions := getInt(row, "insertions")
				detachments := getInt(row, "detachments")
				utils.TableRow(week, teamName, workspaceName, strconv.Itoa(insertions), strconv.Itoa(detachments))
			}
		}
	}

	if analytics.NextPage {
		utils.Info(fmt.Sprintf("More data available. Use --cursor=%s to fetch next page", analytics.Cursor))
	}
	fmt.Fprintln(utils.GetOutputWriter())
}

// displayUsagesAnalytics displays usages analytics in table format
func displayUsagesAnalytics(analytics *figma.LibraryAnalyticsUsagesResponse, groupBy, header string, config analyticsConfig) {
	utils.Header(header)
	if len(analytics.Rows) == 0 {
		utils.EmptyState("No analytics data found")
		return
	}

	switch config.analyticsType {
	case "component":
		if groupBy == "component" {
			utils.TableHeader("Component", "Usages", "Teams Using", "Files Using")
			for _, row := range analytics.Rows {
				componentName := getString(row, "component_name")
				usages := getInt(row, "usages")
				teamsUsing := getInt(row, "teams_using")
				filesUsing := getInt(row, "files_using")
				utils.TableRow(componentName, strconv.Itoa(usages), strconv.Itoa(teamsUsing), strconv.Itoa(filesUsing))
			}
		} else {
			utils.TableHeader("File", "Team", "Workspace", "Usages")
			for _, row := range analytics.Rows {
				fileName := getString(row, "file_name")
				teamName := getString(row, "team_name")
				workspaceName := getString(row, "workspace_name")
				usages := getInt(row, "usages")
				utils.TableRow(fileName, teamName, workspaceName, strconv.Itoa(usages))
			}
		}
	case "style":
		if groupBy == "style" {
			utils.TableHeader("Style", "Type", "Usages", "Teams Using", "Files Using")
			for _, row := range analytics.Rows {
				styleName := getString(row, "style_name")
				styleType := getString(row, "style_type")
				usages := getInt(row, "usages")
				teamsUsing := getInt(row, "teams_using")
				filesUsing := getInt(row, "files_using")
				utils.TableRow(styleName, styleType, strconv.Itoa(usages), strconv.Itoa(teamsUsing), strconv.Itoa(filesUsing))
			}
		} else {
			utils.TableHeader("File", "Team", "Workspace", "Usages")
			for _, row := range analytics.Rows {
				fileName := getString(row, "file_name")
				teamName := getString(row, "team_name")
				workspaceName := getString(row, "workspace_name")
				usages := getInt(row, "usages")
				utils.TableRow(fileName, teamName, workspaceName, strconv.Itoa(usages))
			}
		}
	case "variable":
		if groupBy == "variable" {
			utils.TableHeader("Variable", "Type", "Collection", "Usages", "Teams Using", "Files Using")
			for _, row := range analytics.Rows {
				variableName := getString(row, "variable_name")
				variableType := getString(row, "variable_type")
				collectionName := getString(row, "collection_name")
				usages := getInt(row, "usages")
				teamsUsing := getInt(row, "teams_using")
				filesUsing := getInt(row, "files_using")
				utils.TableRow(variableName, variableType, collectionName, strconv.Itoa(usages), strconv.Itoa(teamsUsing), strconv.Itoa(filesUsing))
			}
		} else {
			utils.TableHeader("File", "Team", "Workspace", "Usages")
			for _, row := range analytics.Rows {
				fileName := getString(row, "file_name")
				teamName := getString(row, "team_name")
				workspaceName := getString(row, "workspace_name")
				usages := getInt(row, "usages")
				utils.TableRow(fileName, teamName, workspaceName, strconv.Itoa(usages))
			}
		}
	}

	if analytics.NextPage {
		utils.Info(fmt.Sprintf("More data available. Use --cursor=%s to fetch next page", analytics.Cursor))
	}
	fmt.Fprintln(utils.GetOutputWriter())
}

// runAnalyticsActionsCommand handles actions analytics commands
func runAnalyticsActionsCommand(cmd *cobra.Command, args []string, config analyticsConfig) error {
	libraryKey := utils.ExtractFileKey(args[0])
	if err := validateFileKey(libraryKey); err != nil {
		return err
	}

	client, err := getClient()
	if err != nil {
		return handleAPIError(err, "Failed to initialize API client")
	}

	params, groupBy, err := buildAnalyticsParams(cmd, config.defaultGroupBy, config.supportsDateRange)
	if err != nil {
		return err
	}

	var analytics *figma.LibraryAnalyticsActionsResponse
	err = utils.WithSpinner(config.spinnerMessage, func() error {
		var err error
		switch config.analyticsType {
		case "component":
			analytics, err = client.GetLibraryAnalyticsComponentActions(libraryKey, params)
		case "style":
			analytics, err = client.GetLibraryAnalyticsStyleActions(libraryKey, params)
		case "variable":
			analytics, err = client.GetLibraryAnalyticsVariableActions(libraryKey, params)
		}
		return err
	})
	if err != nil {
		return handleAPIError(err, fmt.Sprintf("%s: %s\n\nNote: Library analytics require Enterprise plan and library_analytics:read scope", config.errorContext, libraryKey))
	}

	jsonOutput, err := cmd.Flags().GetBool("json")
	if err != nil {
		return fmt.Errorf("failed to get json flag: %w", err)
	}
	if jsonOutput {
		encoder := json.NewEncoder(utils.GetOutputWriter())
		encoder.SetIndent("", "  ")
		return encoder.Encode(analytics)
	}

	displayActionsAnalytics(analytics, groupBy, config.header, config)
	return nil
}

// runAnalyticsUsagesCommand handles usages analytics commands
func runAnalyticsUsagesCommand(cmd *cobra.Command, args []string, config analyticsConfig) error {
	libraryKey := utils.ExtractFileKey(args[0])
	if err := validateFileKey(libraryKey); err != nil {
		return err
	}

	client, err := getClient()
	if err != nil {
		return handleAPIError(err, "Failed to initialize API client")
	}

	params, groupBy, err := buildAnalyticsParams(cmd, config.defaultGroupBy, false)
	if err != nil {
		return err
	}

	var analytics *figma.LibraryAnalyticsUsagesResponse
	err = utils.WithSpinner(config.spinnerMessage, func() error {
		var err error
		switch config.analyticsType {
		case "component":
			analytics, err = client.GetLibraryAnalyticsComponentUsages(libraryKey, params)
		case "style":
			analytics, err = client.GetLibraryAnalyticsStyleUsages(libraryKey, params)
		case "variable":
			analytics, err = client.GetLibraryAnalyticsVariableUsages(libraryKey, params)
		}
		return err
	})
	if err != nil {
		return handleAPIError(err, fmt.Sprintf("%s: %s\n\nNote: Library analytics require Enterprise plan and library_analytics:read scope", config.errorContext, libraryKey))
	}

	jsonOutput, err := cmd.Flags().GetBool("json")
	if err != nil {
		return fmt.Errorf("failed to get json flag: %w", err)
	}
	if jsonOutput {
		encoder := json.NewEncoder(utils.GetOutputWriter())
		encoder.SetIndent("", "  ")
		return encoder.Encode(analytics)
	}

	displayUsagesAnalytics(analytics, groupBy, config.header, config)
	return nil
}

var analyticsComponentActionsCmd = &cobra.Command{
	Use:   "component-actions [library-file-key]",
	Short: "Get component actions analytics",
	Long:  "Get time series data about component actions (insertions/detachments) on a week-by-week basis",
	Example: `  fig analytics component-actions ABC123XYZ
  fig analytics component-actions ABC123XYZ --group-by team
  fig analytics component-actions ABC123XYZ --start-date 2024-01-01 --end-date 2024-12-31
  fig analytics component-actions ABC123XYZ --json`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return runAnalyticsActionsCommand(cmd, args, analyticsConfig{
			analyticsType:     "component",
			analyticsKind:     "actions",
			defaultGroupBy:    "component",
			supportsDateRange: true,
			header:            "COMPONENT ACTIONS ANALYTICS",
			spinnerMessage:    "Fetching component actions analytics",
			errorContext:      "Failed to fetch component actions analytics for library",
		})
	},
}

var analyticsComponentUsagesCmd = &cobra.Command{
	Use:   "component-usages [library-file-key]",
	Short: "Get component usages analytics",
	Long:  "Get summary information about component usage across files and teams",
	Example: `  fig analytics component-usages ABC123XYZ
  fig analytics component-usages ABC123XYZ --group-by file
  fig analytics component-usages ABC123XYZ --json`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return runAnalyticsUsagesCommand(cmd, args, analyticsConfig{
			analyticsType:  "component",
			analyticsKind:  "usages",
			defaultGroupBy: "component",
			header:         "COMPONENT USAGES ANALYTICS",
			spinnerMessage: "Fetching component usages analytics",
			errorContext:   "Failed to fetch component usages analytics for library",
		})
	},
}

var analyticsStyleActionsCmd = &cobra.Command{
	Use:   "style-actions [library-file-key]",
	Short: "Get style actions analytics",
	Long:  "Get time series data about style actions on a week-by-week basis",
	Example: `  fig analytics style-actions ABC123XYZ
  fig analytics style-actions ABC123XYZ --group-by team
  fig analytics style-actions ABC123XYZ --start-date 2024-01-01 --end-date 2024-12-31
  fig analytics style-actions ABC123XYZ --json`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return runAnalyticsActionsCommand(cmd, args, analyticsConfig{
			analyticsType:     "style",
			analyticsKind:     "actions",
			defaultGroupBy:    "style",
			supportsDateRange: true,
			header:            "STYLE ACTIONS ANALYTICS",
			spinnerMessage:    "Fetching style actions analytics",
			errorContext:      "Failed to fetch style actions analytics for library",
		})
	},
}

var analyticsStyleUsagesCmd = &cobra.Command{
	Use:   "style-usages [library-file-key]",
	Short: "Get style usages analytics",
	Long:  "Get summary information about style usage across files and teams",
	Example: `  fig analytics style-usages ABC123XYZ
  fig analytics style-usages ABC123XYZ --group-by file
  fig analytics style-usages ABC123XYZ --json`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return runAnalyticsUsagesCommand(cmd, args, analyticsConfig{
			analyticsType:  "style",
			analyticsKind:  "usages",
			defaultGroupBy: "style",
			header:         "STYLE USAGES ANALYTICS",
			spinnerMessage: "Fetching style usages analytics",
			errorContext:   "Failed to fetch style usages analytics for library",
		})
	},
}

var analyticsVariableActionsCmd = &cobra.Command{
	Use:   "variable-actions [library-file-key]",
	Short: "Get variable actions analytics",
	Long:  "Get time series data about variable actions on a week-by-week basis",
	Example: `  fig analytics variable-actions ABC123XYZ
  fig analytics variable-actions ABC123XYZ --group-by team
  fig analytics variable-actions ABC123XYZ --start-date 2024-01-01 --end-date 2024-12-31
  fig analytics variable-actions ABC123XYZ --json`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return runAnalyticsActionsCommand(cmd, args, analyticsConfig{
			analyticsType:     "variable",
			analyticsKind:     "actions",
			defaultGroupBy:    "variable",
			supportsDateRange: true,
			header:            "VARIABLE ACTIONS ANALYTICS",
			spinnerMessage:    "Fetching variable actions analytics",
			errorContext:      "Failed to fetch variable actions analytics for library",
		})
	},
}

var analyticsVariableUsagesCmd = &cobra.Command{
	Use:   "variable-usages [library-file-key]",
	Short: "Get variable usages analytics",
	Long:  "Get summary information about variable usage across files and teams",
	Example: `  fig analytics variable-usages ABC123XYZ
  fig analytics variable-usages ABC123XYZ --group-by file
  fig analytics variable-usages ABC123XYZ --json`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return runAnalyticsUsagesCommand(cmd, args, analyticsConfig{
			analyticsType:  "variable",
			analyticsKind:  "usages",
			defaultGroupBy: "variable",
			header:         "VARIABLE USAGES ANALYTICS",
			spinnerMessage: "Fetching variable usages analytics",
			errorContext:   "Failed to fetch variable usages analytics for library",
		})
	},
}

// Helper functions to safely extract values from map[string]interface{}
func getString(m map[string]interface{}, key string) string {
	if val, ok := m[key]; ok {
		if str, ok := val.(string); ok {
			return str
		}
		return fmt.Sprintf("%v", val)
	}
	return "N/A"
}

func getInt(m map[string]interface{}, key string) int {
	if val, ok := m[key]; ok {
		switch v := val.(type) {
		case float64:
			return int(v)
		case int:
			return v
		case int64:
			return int(v)
		}
	}
	return 0
}

func init() {
	analyticsComponentActionsCmd.Flags().String("group-by", "component", "Group by: component or team")
	analyticsComponentActionsCmd.Flags().String("start-date", "", "Start date (YYYY-MM-DD)")
	analyticsComponentActionsCmd.Flags().String("end-date", "", "End date (YYYY-MM-DD)")
	analyticsComponentActionsCmd.Flags().String("cursor", "", "Pagination cursor")
	analyticsComponentActionsCmd.Flags().Bool("json", false, "Output as JSON")

	analyticsComponentUsagesCmd.Flags().String("group-by", "component", "Group by: component or file")
	analyticsComponentUsagesCmd.Flags().String("cursor", "", "Pagination cursor")
	analyticsComponentUsagesCmd.Flags().Bool("json", false, "Output as JSON")

	analyticsStyleActionsCmd.Flags().String("group-by", "style", "Group by: style or team")
	analyticsStyleActionsCmd.Flags().String("start-date", "", "Start date (YYYY-MM-DD)")
	analyticsStyleActionsCmd.Flags().String("end-date", "", "End date (YYYY-MM-DD)")
	analyticsStyleActionsCmd.Flags().String("cursor", "", "Pagination cursor")
	analyticsStyleActionsCmd.Flags().Bool("json", false, "Output as JSON")

	analyticsStyleUsagesCmd.Flags().String("group-by", "style", "Group by: style or file")
	analyticsStyleUsagesCmd.Flags().String("cursor", "", "Pagination cursor")
	analyticsStyleUsagesCmd.Flags().Bool("json", false, "Output as JSON")

	analyticsVariableActionsCmd.Flags().String("group-by", "variable", "Group by: variable or team")
	analyticsVariableActionsCmd.Flags().String("start-date", "", "Start date (YYYY-MM-DD)")
	analyticsVariableActionsCmd.Flags().String("end-date", "", "End date (YYYY-MM-DD)")
	analyticsVariableActionsCmd.Flags().String("cursor", "", "Pagination cursor")
	analyticsVariableActionsCmd.Flags().Bool("json", false, "Output as JSON")

	analyticsVariableUsagesCmd.Flags().String("group-by", "variable", "Group by: variable or file")
	analyticsVariableUsagesCmd.Flags().String("cursor", "", "Pagination cursor")
	analyticsVariableUsagesCmd.Flags().Bool("json", false, "Output as JSON")

	analyticsCmd.AddCommand(analyticsComponentActionsCmd)
	analyticsCmd.AddCommand(analyticsComponentUsagesCmd)
	analyticsCmd.AddCommand(analyticsStyleActionsCmd)
	analyticsCmd.AddCommand(analyticsStyleUsagesCmd)
	analyticsCmd.AddCommand(analyticsVariableActionsCmd)
	analyticsCmd.AddCommand(analyticsVariableUsagesCmd)
	rootCmd.AddCommand(analyticsCmd)
}
