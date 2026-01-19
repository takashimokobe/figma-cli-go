package cmd

import (
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/takashimokobe/figma-cli-go/internal/figma"
	"github.com/takashimokobe/figma-cli-go/internal/utils"

	"github.com/spf13/cobra"
)

var analyticsCmd = &cobra.Command{
	Use:   "analytics",
	Short: "Get library analytics",
	Long:  "Retrieve analytics data for design system libraries (Enterprise feature)",
}

var analyticsComponentActionsCmd = &cobra.Command{
	Use:   "component-actions [library-file-key]",
	Short: "Get component actions analytics",
	Long:  "Get time series data about component actions (insertions/detachments) on a week-by-week basis",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		libraryKey := utils.ExtractFileKey(args[0])
		if err := validateFileKey(libraryKey); err != nil {
			return err
		}

		client, err := getClient()
		if err != nil {
			return handleAPIError(err, "Failed to initialize API client")
		}

		params := make(map[string]string)
		groupBy, _ := cmd.Flags().GetString("group-by")
		if groupBy == "" {
			groupBy = "component"
		}
		params["group_by"] = groupBy

		if startDate, _ := cmd.Flags().GetString("start-date"); startDate != "" {
			params["start_date"] = startDate
		}
		if endDate, _ := cmd.Flags().GetString("end-date"); endDate != "" {
			params["end_date"] = endDate
		}
		if cursor, _ := cmd.Flags().GetString("cursor"); cursor != "" {
			params["cursor"] = cursor
		}

		var analytics *figma.LibraryAnalyticsActionsResponse
		err = utils.WithSpinner("Fetching component actions analytics", func() error {
			var err error
			analytics, err = client.GetLibraryAnalyticsComponentActions(libraryKey, params)
			return err
		})
		if err != nil {
			return handleAPIError(err, fmt.Sprintf("Failed to fetch component actions analytics for library: %s\n\nNote: Library analytics require Enterprise plan and library_analytics:read scope", libraryKey))
		}

		jsonOutput, _ := cmd.Flags().GetBool("json")
		if jsonOutput {
			encoder := json.NewEncoder(utils.GetOutputWriter())
			encoder.SetIndent("", "  ")
			return encoder.Encode(analytics)
		}

		utils.Header("COMPONENT ACTIONS ANALYTICS")
		if len(analytics.Rows) == 0 {
			utils.EmptyState("No analytics data found")
			return nil
		}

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

		if analytics.NextPage {
			utils.Info(fmt.Sprintf("More data available. Use --cursor=%s to fetch next page", analytics.Cursor))
		}
		fmt.Fprintln(utils.GetOutputWriter())
		return nil
	},
}

var analyticsComponentUsagesCmd = &cobra.Command{
	Use:   "component-usages [library-file-key]",
	Short: "Get component usages analytics",
	Long:  "Get summary information about component usage across files and teams",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		libraryKey := utils.ExtractFileKey(args[0])
		if err := validateFileKey(libraryKey); err != nil {
			return err
		}

		client, err := getClient()
		if err != nil {
			return handleAPIError(err, "Failed to initialize API client")
		}

		params := make(map[string]string)
		groupBy, _ := cmd.Flags().GetString("group-by")
		if groupBy == "" {
			groupBy = "component"
		}
		params["group_by"] = groupBy

		if cursor, _ := cmd.Flags().GetString("cursor"); cursor != "" {
			params["cursor"] = cursor
		}

		var analytics *figma.LibraryAnalyticsUsagesResponse
		err = utils.WithSpinner("Fetching component usages analytics", func() error {
			var err error
			analytics, err = client.GetLibraryAnalyticsComponentUsages(libraryKey, params)
			return err
		})
		if err != nil {
			return handleAPIError(err, fmt.Sprintf("Failed to fetch component usages analytics for library: %s\n\nNote: Library analytics require Enterprise plan and library_analytics:read scope", libraryKey))
		}

		jsonOutput, _ := cmd.Flags().GetBool("json")
		if jsonOutput {
			encoder := json.NewEncoder(utils.GetOutputWriter())
			encoder.SetIndent("", "  ")
			return encoder.Encode(analytics)
		}

		utils.Header("COMPONENT USAGES ANALYTICS")
		if len(analytics.Rows) == 0 {
			utils.EmptyState("No analytics data found")
			return nil
		}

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

		if analytics.NextPage {
			utils.Info(fmt.Sprintf("More data available. Use --cursor=%s to fetch next page", analytics.Cursor))
		}
		fmt.Fprintln(utils.GetOutputWriter())
		return nil
	},
}

var analyticsStyleActionsCmd = &cobra.Command{
	Use:   "style-actions [library-file-key]",
	Short: "Get style actions analytics",
	Long:  "Get time series data about style actions on a week-by-week basis",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		libraryKey := utils.ExtractFileKey(args[0])
		if err := validateFileKey(libraryKey); err != nil {
			return err
		}

		client, err := getClient()
		if err != nil {
			return handleAPIError(err, "Failed to initialize API client")
		}

		params := make(map[string]string)
		groupBy, _ := cmd.Flags().GetString("group-by")
		if groupBy == "" {
			groupBy = "style"
		}
		params["group_by"] = groupBy

		if startDate, _ := cmd.Flags().GetString("start-date"); startDate != "" {
			params["start_date"] = startDate
		}
		if endDate, _ := cmd.Flags().GetString("end-date"); endDate != "" {
			params["end_date"] = endDate
		}
		if cursor, _ := cmd.Flags().GetString("cursor"); cursor != "" {
			params["cursor"] = cursor
		}

		var analytics *figma.LibraryAnalyticsActionsResponse
		err = utils.WithSpinner("Fetching style actions analytics", func() error {
			var err error
			analytics, err = client.GetLibraryAnalyticsStyleActions(libraryKey, params)
			return err
		})
		if err != nil {
			return handleAPIError(err, fmt.Sprintf("Failed to fetch style actions analytics for library: %s\n\nNote: Library analytics require Enterprise plan and library_analytics:read scope", libraryKey))
		}

		jsonOutput, _ := cmd.Flags().GetBool("json")
		if jsonOutput {
			encoder := json.NewEncoder(utils.GetOutputWriter())
			encoder.SetIndent("", "  ")
			return encoder.Encode(analytics)
		}

		utils.Header("STYLE ACTIONS ANALYTICS")
		if len(analytics.Rows) == 0 {
			utils.EmptyState("No analytics data found")
			return nil
		}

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

		if analytics.NextPage {
			utils.Info(fmt.Sprintf("More data available. Use --cursor=%s to fetch next page", analytics.Cursor))
		}
		fmt.Fprintln(utils.GetOutputWriter())
		return nil
	},
}

var analyticsStyleUsagesCmd = &cobra.Command{
	Use:   "style-usages [library-file-key]",
	Short: "Get style usages analytics",
	Long:  "Get summary information about style usage across files and teams",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		libraryKey := utils.ExtractFileKey(args[0])
		if err := validateFileKey(libraryKey); err != nil {
			return err
		}

		client, err := getClient()
		if err != nil {
			return handleAPIError(err, "Failed to initialize API client")
		}

		params := make(map[string]string)
		groupBy, _ := cmd.Flags().GetString("group-by")
		if groupBy == "" {
			groupBy = "style"
		}
		params["group_by"] = groupBy

		if cursor, _ := cmd.Flags().GetString("cursor"); cursor != "" {
			params["cursor"] = cursor
		}

		var analytics *figma.LibraryAnalyticsUsagesResponse
		err = utils.WithSpinner("Fetching style usages analytics", func() error {
			var err error
			analytics, err = client.GetLibraryAnalyticsStyleUsages(libraryKey, params)
			return err
		})
		if err != nil {
			return handleAPIError(err, fmt.Sprintf("Failed to fetch style usages analytics for library: %s\n\nNote: Library analytics require Enterprise plan and library_analytics:read scope", libraryKey))
		}

		jsonOutput, _ := cmd.Flags().GetBool("json")
		if jsonOutput {
			encoder := json.NewEncoder(utils.GetOutputWriter())
			encoder.SetIndent("", "  ")
			return encoder.Encode(analytics)
		}

		utils.Header("STYLE USAGES ANALYTICS")
		if len(analytics.Rows) == 0 {
			utils.EmptyState("No analytics data found")
			return nil
		}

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

		if analytics.NextPage {
			utils.Info(fmt.Sprintf("More data available. Use --cursor=%s to fetch next page", analytics.Cursor))
		}
		fmt.Fprintln(utils.GetOutputWriter())
		return nil
	},
}

var analyticsVariableActionsCmd = &cobra.Command{
	Use:   "variable-actions [library-file-key]",
	Short: "Get variable actions analytics",
	Long:  "Get time series data about variable actions on a week-by-week basis",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		libraryKey := utils.ExtractFileKey(args[0])
		if err := validateFileKey(libraryKey); err != nil {
			return err
		}

		client, err := getClient()
		if err != nil {
			return handleAPIError(err, "Failed to initialize API client")
		}

		params := make(map[string]string)
		groupBy, _ := cmd.Flags().GetString("group-by")
		if groupBy == "" {
			groupBy = "variable"
		}
		params["group_by"] = groupBy

		if startDate, _ := cmd.Flags().GetString("start-date"); startDate != "" {
			params["start_date"] = startDate
		}
		if endDate, _ := cmd.Flags().GetString("end-date"); endDate != "" {
			params["end_date"] = endDate
		}
		if cursor, _ := cmd.Flags().GetString("cursor"); cursor != "" {
			params["cursor"] = cursor
		}

		var analytics *figma.LibraryAnalyticsActionsResponse
		err = utils.WithSpinner("Fetching variable actions analytics", func() error {
			var err error
			analytics, err = client.GetLibraryAnalyticsVariableActions(libraryKey, params)
			return err
		})
		if err != nil {
			return handleAPIError(err, fmt.Sprintf("Failed to fetch variable actions analytics for library: %s\n\nNote: Library analytics require Enterprise plan and library_analytics:read scope", libraryKey))
		}

		jsonOutput, _ := cmd.Flags().GetBool("json")
		if jsonOutput {
			encoder := json.NewEncoder(utils.GetOutputWriter())
			encoder.SetIndent("", "  ")
			return encoder.Encode(analytics)
		}

		utils.Header("VARIABLE ACTIONS ANALYTICS")
		if len(analytics.Rows) == 0 {
			utils.EmptyState("No analytics data found")
			return nil
		}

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

		if analytics.NextPage {
			utils.Info(fmt.Sprintf("More data available. Use --cursor=%s to fetch next page", analytics.Cursor))
		}
		fmt.Fprintln(utils.GetOutputWriter())
		return nil
	},
}

var analyticsVariableUsagesCmd = &cobra.Command{
	Use:   "variable-usages [library-file-key]",
	Short: "Get variable usages analytics",
	Long:  "Get summary information about variable usage across files and teams",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		libraryKey := utils.ExtractFileKey(args[0])
		if err := validateFileKey(libraryKey); err != nil {
			return err
		}

		client, err := getClient()
		if err != nil {
			return handleAPIError(err, "Failed to initialize API client")
		}

		params := make(map[string]string)
		groupBy, _ := cmd.Flags().GetString("group-by")
		if groupBy == "" {
			groupBy = "variable"
		}
		params["group_by"] = groupBy

		if cursor, _ := cmd.Flags().GetString("cursor"); cursor != "" {
			params["cursor"] = cursor
		}

		var analytics *figma.LibraryAnalyticsUsagesResponse
		err = utils.WithSpinner("Fetching variable usages analytics", func() error {
			var err error
			analytics, err = client.GetLibraryAnalyticsVariableUsages(libraryKey, params)
			return err
		})
		if err != nil {
			return handleAPIError(err, fmt.Sprintf("Failed to fetch variable usages analytics for library: %s\n\nNote: Library analytics require Enterprise plan and library_analytics:read scope", libraryKey))
		}

		jsonOutput, _ := cmd.Flags().GetBool("json")
		if jsonOutput {
			encoder := json.NewEncoder(utils.GetOutputWriter())
			encoder.SetIndent("", "  ")
			return encoder.Encode(analytics)
		}

		utils.Header("VARIABLE USAGES ANALYTICS")
		if len(analytics.Rows) == 0 {
			utils.EmptyState("No analytics data found")
			return nil
		}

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

		if analytics.NextPage {
			utils.Info(fmt.Sprintf("More data available. Use --cursor=%s to fetch next page", analytics.Cursor))
		}
		fmt.Fprintln(utils.GetOutputWriter())
		return nil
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
