package cmd

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/takashimokobe/figma-cli-go/internal/config"
	"github.com/takashimokobe/figma-cli-go/internal/utils"

	"github.com/spf13/cobra"
)

var aliasCmd = &cobra.Command{
	Use:   "alias",
	Short: "Manage file aliases",
	Long: `Create, list, and delete aliases for Figma file keys.
Aliases let you use short names instead of long file keys or URLs.

EXAMPLES
  # Create an alias
  fig alias set mydesign ABC123XYZ
  
  # Use an alias (prefix with @)
  fig file get @mydesign
  
  # List all aliases
  fig alias list
  
  # Delete an alias
  fig alias del mydesign`,
	Example: `  fig alias set mydesign ABC123XYZ
  fig alias list`,
}

var aliasSetCmd = &cobra.Command{
	Use:   "set [name] [file-key-or-url]",
	Short: "Create or update an alias",
	Long:  "Create an alias for a Figma file key or URL. You can then use @name instead of the full file key.",
	Example: `  fig alias set mydesign ABC123XYZ
  fig alias set homepage https://www.figma.com/design/ABC123XYZ/My-Design
  fig file get @mydesign`,
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]
		fileKeyOrURL := args[1]

		// Detect if arguments are swapped (URL as name, short string as value)
		if (strings.HasPrefix(name, "http://") || strings.HasPrefix(name, "https://")) &&
			!strings.HasPrefix(fileKeyOrURL, "http://") && !strings.HasPrefix(fileKeyOrURL, "https://") {
			// Arguments appear to be swapped - auto-correct
			utils.Warning("Arguments appear swapped. Correcting: alias name should come first.")
			name, fileKeyOrURL = fileKeyOrURL, name
		}

		// Validate alias name (should be simple, no URLs)
		if strings.HasPrefix(name, "http://") || strings.HasPrefix(name, "https://") {
			return fmt.Errorf("alias name cannot be a URL\n\nUsage: fig alias set <name> <file-key-or-url>")
		}

		// Extract file key if a URL was provided
		fileKey := utils.ExtractFileKey(fileKeyOrURL)

		if err := config.SetAlias(name, fileKey); err != nil {
			return fmt.Errorf("failed to set alias: %w", err)
		}

		utils.Success(fmt.Sprintf("Alias '%s' set to '%s'", name, fileKey))
		utils.Info(fmt.Sprintf("Use with: fig file get @%s", name))
		return nil
	},
}

var aliasGetCmd = &cobra.Command{
	Use:   "get [name]",
	Short: "Get the file key for an alias",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]

		fileKey, exists := config.GetAlias(name)
		if !exists {
			return fmt.Errorf("alias '%s' not found", name)
		}

		jsonOutput, _ := cmd.Flags().GetBool("json")
		if jsonOutput {
			result := map[string]string{"name": name, "file_key": fileKey}
			encoder := json.NewEncoder(utils.GetOutputWriter())
			encoder.SetIndent("", "  ")
			return encoder.Encode(result)
		}

		utils.KeyValue("Alias", name)
		utils.KeyValue("File Key", fileKey)
		return nil
	},
}

var aliasListCmd = &cobra.Command{
	Use:     "list",
	Short:   "List all aliases",
	Aliases: []string{"ls"},
	RunE: func(cmd *cobra.Command, args []string) error {
		aliases, err := config.ListAliases()
		if err != nil {
			return fmt.Errorf("failed to list aliases: %w", err)
		}

		jsonOutput, _ := cmd.Flags().GetBool("json")
		if jsonOutput {
			encoder := json.NewEncoder(utils.GetOutputWriter())
			encoder.SetIndent("", "  ")
			return encoder.Encode(aliases)
		}

		if len(aliases) == 0 {
			utils.EmptyState("No aliases configured")
			utils.Info("Create one with: fig alias set <name> <file-key>")
			return nil
		}

		utils.Header("ALIASES")
		utils.TableHeader("Name", "File Key")
		for name, fileKey := range aliases {
			utils.TableRow(name, fileKey)
		}
		fmt.Fprintln(utils.GetOutputWriter())
		return nil
	},
}

var aliasDeleteCmd = &cobra.Command{
	Use:     "delete [name]",
	Short:   "Delete an alias",
	Aliases: []string{"rm", "remove"},
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]

		if err := config.DeleteAlias(name); err != nil {
			return err
		}

		utils.Success(fmt.Sprintf("Alias '%s' deleted", name))
		return nil
	},
}

func init() {
	aliasGetCmd.Flags().Bool("json", false, "Output as JSON")
	aliasListCmd.Flags().Bool("json", false, "Output as JSON")

	aliasCmd.AddCommand(aliasSetCmd)
	aliasCmd.AddCommand(aliasGetCmd)
	aliasCmd.AddCommand(aliasListCmd)
	aliasCmd.AddCommand(aliasDeleteCmd)
	rootCmd.AddCommand(aliasCmd)
}
