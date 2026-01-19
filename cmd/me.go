package cmd

import (
	"encoding/json"
	"fmt"

	"github.com/takashimokobe/figma-cli-go/internal/figma"
	"github.com/takashimokobe/figma-cli-go/internal/utils"

	"github.com/spf13/cobra"
)

var meCmd = &cobra.Command{
	Use:   "me",
	Short: "Get current user information",
	Long:  "Retrieve information about the currently authenticated user",
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := getClient()
		if err != nil {
			return handleAPIError(err, "Failed to initialize API client")
		}

		var user *figma.User
		err = utils.WithSpinner("Fetching user information", func() error {
			var err error
			user, err = client.GetMe()
			return err
		})
		if err != nil {
			return handleAPIError(err, "Failed to fetch user information")
		}

		jsonOutput, _ := cmd.Flags().GetBool("json")
		if jsonOutput {
			encoder := json.NewEncoder(utils.GetOutputWriter())
			encoder.SetIndent("", "  ")
			return encoder.Encode(user)
		}

		utils.Header("USER INFORMATION")
		utils.KeyValue("ID", user.ID)
		if user.Email != "" {
			utils.KeyValue("Email", user.Email)
		}
		if user.Handle != "" {
			utils.KeyValue("Handle", user.Handle)
		}
		if user.ImgURL != "" {
			utils.KeyValue("Image URL", user.ImgURL)
		}
		fmt.Fprintln(utils.GetOutputWriter())
		return nil
	},
}

func init() {
	meCmd.Flags().Bool("json", false, "Output as JSON")
	rootCmd.AddCommand(meCmd)
}
