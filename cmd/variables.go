package cmd

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/takashimokobe/figma-cli-go/internal/figma"
	"github.com/takashimokobe/figma-cli-go/internal/utils"

	"github.com/spf13/cobra"
)

var variablesCmd = &cobra.Command{
	Use:   "variables",
	Short: "Manage variables in Figma files",
	Long: `Get local or published variables from Figma files.
Variables are a Figma Enterprise feature that allows you to create reusable design tokens.

EXAMPLES
  # Get local variables
  fig variables local ABC123XYZ
  
  # Get published variables
  fig variables published ABC123XYZ
  
  # Export variables as JSON
  fig variables local ABC123XYZ --json -o tokens.json`,
	Example: `  fig variables local ABC123XYZ
  fig variables published ABC123XYZ`,
}

var variablesLocalCmd = &cobra.Command{
	Use:   "local [file-key]",
	Short: "Get local variables from a file",
	Long: `Retrieve local variables and variable collections from a Figma file.
Local variables are those defined in the current file.

EXAMPLES
  # Get local variables
  fig variables local ABC123XYZ
  
  # Export as JSON
  fig variables local ABC123XYZ --json`,
	Example: `  fig variables local ABC123XYZ`,
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		fileKey := utils.ExtractFileKey(args[0])
		if err := validateFileKey(fileKey); err != nil {
			return err
		}

		client, err := getClient()
		if err != nil {
			return handleAPIError(err, "Failed to initialize API client")
		}

		var vars *figma.VariablesResponse
		err = utils.WithSpinner("Fetching local variables", func() error {
			var err error
			vars, err = client.GetLocalVariables(fileKey)
			return err
		})
		if err != nil {
			return handleAPIError(err, fmt.Sprintf("Failed to fetch local variables from file: %s\n\nNote: Variables require Enterprise plan and file_variables:read scope", fileKey))
		}

		jsonOutput, _ := cmd.Flags().GetBool("json")
		if jsonOutput {
			encoder := json.NewEncoder(utils.GetOutputWriter())
			encoder.SetIndent("", "  ")
			return encoder.Encode(vars)
		}

		utils.Header("LOCAL VARIABLES")
		if vars.Meta == nil || len(vars.Meta.VariableCollections) == 0 {
			utils.EmptyState("No variable collections found")
			return nil
		}

		// Build collection ID -> name lookup
		collectionNames := make(map[string]string)
		for id, collection := range vars.Meta.VariableCollections {
			collectionNames[id] = collection.Name
		}

		// Build variable ID -> name lookup for resolving aliases
		variableNames := make(map[string]string)
		for id, variable := range vars.Meta.Variables {
			variableNames[id] = variable.Name
		}

		utils.Section("Variable Collections")
		utils.TableHeader("Name", "Variables", "Modes")
		for _, collection := range vars.Meta.VariableCollections {
			varCount := fmt.Sprintf("%d", len(collection.VariableIDs))
			modeCount := fmt.Sprintf("%d", len(collection.Modes))
			utils.TableRow(collection.Name, varCount, modeCount)
		}

		if len(vars.Meta.Variables) > 0 {
			// Sort variables by name
			sortedVars := make([]*figma.Variable, 0, len(vars.Meta.Variables))
			typeCounts := make(map[string]int)
			for _, v := range vars.Meta.Variables {
				sortedVars = append(sortedVars, v)
				typeCounts[v.ResolvedType]++
			}
			sort.Slice(sortedVars, func(i, j int) bool {
				return sortedVars[i].Name < sortedVars[j].Name
			})

			utils.Section("Variables")
			utils.TableHeader("Name", "Type", "Value", "Web", "iOS", "Android")
			for _, variable := range sortedVars {
				value := formatVariableValue(variable.ValuesByMode, variable.ResolvedType, variableNames)
				webSyntax := ""
				iosSyntax := ""
				androidSyntax := ""
				if variable.CodeSyntax != nil {
					webSyntax = variable.CodeSyntax["WEB"]
					iosSyntax = variable.CodeSyntax["iOS"]
					androidSyntax = variable.CodeSyntax["ANDROID"]
				}
				utils.TableRow(
					variable.Name,
					variable.ResolvedType,
					value,
					webSyntax,
					iosSyntax,
					androidSyntax,
				)
			}

			// Print summary
			utils.Section("Summary")
			for _, t := range []string{"COLOR", "FLOAT", "STRING", "BOOLEAN"} {
				if count, ok := typeCounts[t]; ok && count > 0 {
					utils.KeyValue(t, fmt.Sprintf("%d", count))
				}
			}
			utils.KeyValue("Total", fmt.Sprintf("%d", len(sortedVars)))
		}
		fmt.Fprintln(utils.GetOutputWriter())
		return nil
	},
}

var variablesPublishedCmd = &cobra.Command{
	Use:   "published [file-key]",
	Short: "Get published variables from a file",
	Long: `Retrieve published variables and variable collections from a Figma file.
Published variables are those shared from a library file.

EXAMPLES
  # Get published variables
  fig variables published ABC123XYZ
  
  # Export as JSON
  fig variables published ABC123XYZ --json`,
	Example: `  fig variables published ABC123XYZ`,
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		fileKey := utils.ExtractFileKey(args[0])
		if err := validateFileKey(fileKey); err != nil {
			return err
		}

		client, err := getClient()
		if err != nil {
			return handleAPIError(err, "Failed to initialize API client")
		}

		var vars *figma.VariablesResponse
		var localVars *figma.VariablesResponse
		err = utils.WithSpinner("Fetching variables", func() error {
			var err error
			vars, err = client.GetPublishedVariables(fileKey)
			if err != nil {
				return err
			}
			// Also fetch local variables to get values and code syntax
			localVars, _ = client.GetLocalVariables(fileKey)
			return nil
		})
		if err != nil {
			return handleAPIError(err, fmt.Sprintf("Failed to fetch published variables from file: %s\n\nNote: Variables require Enterprise plan and file_variables:read scope", fileKey))
		}

		jsonOutput, _ := cmd.Flags().GetBool("json")
		if jsonOutput {
			encoder := json.NewEncoder(utils.GetOutputWriter())
			encoder.SetIndent("", "  ")
			return encoder.Encode(vars)
		}

		utils.Header("PUBLISHED VARIABLES")
		if vars.Meta == nil || len(vars.Meta.VariableCollections) == 0 {
			utils.EmptyState("No variable collections found")
			return nil
		}

		// Build collection ID -> name lookup and count variables per collection
		collectionNames := make(map[string]string)
		collectionVarCount := make(map[string]int)
		for id, collection := range vars.Meta.VariableCollections {
			collectionNames[id] = collection.Name
			collectionVarCount[id] = 0
		}
		for _, variable := range vars.Meta.Variables {
			collectionVarCount[variable.VariableCollectionID]++
		}

		// Build lookup from variable key to local variable data (value, codeSyntax)
		localVarByKey := make(map[string]*figma.Variable)
		localVarNames := make(map[string]string)
		if localVars != nil && localVars.Meta != nil {
			for id, v := range localVars.Meta.Variables {
				localVarByKey[v.Key] = v
				localVarNames[id] = v.Name
			}
		}

		utils.Section("Variable Collections")
		utils.TableHeader("Name", "Variables")
		for id, collection := range vars.Meta.VariableCollections {
			varCount := fmt.Sprintf("%d", collectionVarCount[id])
			utils.TableRow(collection.Name, varCount)
		}

		if len(vars.Meta.Variables) > 0 {
			// Sort variables by name and count types
			sortedVars := make([]*figma.Variable, 0, len(vars.Meta.Variables))
			typeCounts := make(map[string]int)
			for _, v := range vars.Meta.Variables {
				sortedVars = append(sortedVars, v)
			}
			sort.Slice(sortedVars, func(i, j int) bool {
				return sortedVars[i].Name < sortedVars[j].Name
			})

			utils.Section("Variables")
			utils.TableHeader("Name", "Type", "Value", "Web")
			for _, variable := range sortedVars {
				varType := ""
				value := ""
				webSyntax := ""

				// Look up local variable by key to get type, value, and codeSyntax
				if localVar, found := localVarByKey[variable.Key]; found {
					varType = localVar.ResolvedType
					typeCounts[varType]++
					value = formatVariableValue(localVar.ValuesByMode, localVar.ResolvedType, localVarNames)
					if localVar.CodeSyntax != nil {
						webSyntax = localVar.CodeSyntax["WEB"]
					}
				}

				utils.TableRow(
					variable.Name,
					varType,
					value,
					webSyntax,
				)
			}

			// Print summary
			utils.Section("Summary")
			for _, t := range []string{"COLOR", "FLOAT", "STRING", "BOOLEAN"} {
				if count, ok := typeCounts[t]; ok && count > 0 {
					utils.KeyValue(t, fmt.Sprintf("%d", count))
				}
			}
			utils.KeyValue("Total", fmt.Sprintf("%d", len(sortedVars)))
		}
		fmt.Fprintln(utils.GetOutputWriter())
		return nil
	},
}

func init() {
	variablesLocalCmd.Flags().Bool("json", false, "Output as JSON")
	variablesPublishedCmd.Flags().Bool("json", false, "Output as JSON")

	variablesCmd.AddCommand(variablesLocalCmd)
	variablesCmd.AddCommand(variablesPublishedCmd)
	rootCmd.AddCommand(variablesCmd)
}

// formatVariableValue formats a variable value from valuesByMode for display
func formatVariableValue(valuesByMode map[string]interface{}, resolvedType string, variableNames map[string]string) string {
	if len(valuesByMode) == 0 {
		return "—"
	}

	// Get the first mode's value (default mode)
	var value interface{}
	for _, v := range valuesByMode {
		value = v
		break
	}

	if value == nil {
		return "—"
	}

	// Check if it's a variable alias
	if m, ok := value.(map[string]interface{}); ok {
		if typeVal, hasType := m["type"]; hasType && typeVal == "VARIABLE_ALIAS" {
			if id, hasID := m["id"].(string); hasID {
				if name, found := variableNames[id]; found {
					// Clean up the name (e.g., Neutral/NeutralA200 -> neutral/A200)
					cleanName := cleanVariableName(name)
					// Truncate long names
					if len(cleanName) > 25 {
						return "→ " + cleanName[:22] + "..."
					}
					return "→ " + cleanName
				}
				// External alias - can't resolve name from external library
				return "(lib)"
			}
		}

		// Check if it's a color (has r, g, b keys)
		if r, hasR := m["r"]; hasR {
			g, _ := m["g"]
			b, _ := m["b"]
			a, hasA := m["a"]

			rVal := toFloat(r)
			gVal := toFloat(g)
			bVal := toFloat(b)

			if hasA && toFloat(a) < 1.0 {
				return fmt.Sprintf("rgba(%d, %d, %d, %.2f)",
					int(rVal*255), int(gVal*255), int(bVal*255), toFloat(a))
			}
			return fmt.Sprintf("#%02X%02X%02X",
				int(rVal*255), int(gVal*255), int(bVal*255))
		}
	}

	// Handle primitive types
	switch resolvedType {
	case "BOOLEAN":
		if b, ok := value.(bool); ok {
			if b {
				return "true"
			}
			return "false"
		}
	case "FLOAT":
		if f, ok := value.(float64); ok {
			// Format nicely - no decimals if whole number
			if f == float64(int(f)) {
				return fmt.Sprintf("%.0f", f)
			}
			return fmt.Sprintf("%.2f", f)
		}
	case "STRING":
		if s, ok := value.(string); ok {
			if len(s) > 30 {
				return s[:27] + "..."
			}
			return s
		}
	}

	return fmt.Sprintf("%v", value)
}

func toFloat(v interface{}) float64 {
	switch n := v.(type) {
	case float64:
		return n
	case float32:
		return float64(n)
	case int:
		return float64(n)
	default:
		return 0
	}
}

// cleanVariableName cleans up variable names like "Neutral/NeutralA200" to "neutral/A200"
func cleanVariableName(name string) string {
	// Check if name contains a slash
	if !strings.Contains(name, "/") {
		return strings.ToLower(name)
	}

	parts := strings.SplitN(name, "/", 2)
	if len(parts) != 2 {
		return strings.ToLower(name)
	}

	folder := parts[0]
	filename := parts[1]

	// If filename starts with folder name (case-insensitive), remove that prefix
	if strings.HasPrefix(strings.ToLower(filename), strings.ToLower(folder)) {
		filename = filename[len(folder):]
	}

	return strings.ToLower(folder) + "/" + filename
}
