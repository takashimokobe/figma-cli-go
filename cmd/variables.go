package cmd

import (
	"encoding/json"
	"fmt"

	"github.com/takashimokobe/figma-cli-go/internal/figma"
	"github.com/takashimokobe/figma-cli-go/internal/utils"

	"github.com/spf13/cobra"
)

var variablesCmd = &cobra.Command{
	Use:   "variables",
	Short: "Manage variables in Figma files",
	Long:  "Get local or published variables from Figma files (Enterprise feature)",
}

var variablesLocalCmd = &cobra.Command{
	Use:   "local [file-key]",
	Short: "Get local variables from a file",
	Long:  "Retrieve local variables and variable collections from a Figma file",
	Args:  cobra.ExactArgs(1),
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

		utils.Section("Variable Collections")
		utils.TableHeader("Name", "Variables", "Modes")
		for _, collection := range vars.Meta.VariableCollections {
			varCount := fmt.Sprintf("%d", len(collection.VariableIDs))
			modeCount := fmt.Sprintf("%d", len(collection.Modes))
			utils.TableRow(collection.Name, varCount, modeCount)
		}

		if len(vars.Meta.Variables) > 0 {
			utils.Section("Variables")
			utils.TableHeader("Name", "Type", "Collection")
			for _, variable := range vars.Meta.Variables {
				collectionName := collectionNames[variable.VariableCollectionID]
				if collectionName == "" {
					collectionName = variable.VariableCollectionID
				}
				utils.TableRow(
					variable.Name,
					variable.ResolvedType,
					collectionName,
				)
			}
		}
		fmt.Fprintln(utils.GetOutputWriter())
		return nil
	},
}

var variablesPublishedCmd = &cobra.Command{
	Use:   "published [file-key]",
	Short: "Get published variables from a file",
	Long:  "Retrieve published variables and variable collections from a Figma file",
	Args:  cobra.ExactArgs(1),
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
		err = utils.WithSpinner("Fetching published variables", func() error {
			var err error
			vars, err = client.GetPublishedVariables(fileKey)
			return err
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

		utils.Section("Variable Collections")
		utils.TableHeader("Name", "Variables")
		for id, collection := range vars.Meta.VariableCollections {
			varCount := fmt.Sprintf("%d", collectionVarCount[id])
			utils.TableRow(collection.Name, varCount)
		}

		if len(vars.Meta.Variables) > 0 {
			utils.Section("Variables")
			utils.TableHeader("Name", "Collection")
			for _, variable := range vars.Meta.Variables {
				collectionName := collectionNames[variable.VariableCollectionID]
				if collectionName == "" {
					collectionName = variable.VariableCollectionID
				}
				utils.TableRow(
					variable.Name,
					collectionName,
				)
			}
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
