package cmd

import (
	"encoding/json"
	"fmt"

	"github.com/takashimokobe/figma-cli-go/internal/figma"
	"github.com/takashimokobe/figma-cli-go/internal/utils"

	"github.com/spf13/cobra"
)

var projectsCmd = &cobra.Command{
	Use:   "projects",
	Short: "List projects and files",
	Long:  "List projects in a team or files in a project",
}

var projectsListCmd = &cobra.Command{
	Use:   "list [team-id]",
	Short: "List projects in a team",
	Long:  "List all projects in a Figma team",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		teamID := args[0]
		if teamID == "" {
			return fmt.Errorf("team ID cannot be empty")
		}

		client, err := getClient()
		if err != nil {
			return handleAPIError(err, "Failed to initialize API client")
		}

		var projects *figma.ProjectsResponse
		err = utils.WithSpinner("Fetching projects", func() error {
			var err error
			projects, err = client.GetTeamProjects(teamID)
			return err
		})
		if err != nil {
			return handleAPIError(err, fmt.Sprintf("Failed to fetch projects for team: %s", teamID))
		}

		jsonOutput, _ := cmd.Flags().GetBool("json")
		if jsonOutput {
			encoder := json.NewEncoder(utils.GetOutputWriter())
			encoder.SetIndent("", "  ")
			return encoder.Encode(projects)
		}

		utils.Header("PROJECTS")
		if len(projects.Projects) == 0 {
			utils.EmptyState("No projects found")
			return nil
		}

		utils.TableHeader("Project ID", "Name")
		for _, project := range projects.Projects {
			utils.TableRow(project.ID, project.Name)
		}
		fmt.Fprintln(utils.GetOutputWriter())
		return nil
	},
}

var projectsFilesCmd = &cobra.Command{
	Use:   "files [project-id]",
	Short: "List files in a project",
	Long:  "List all files in a Figma project",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		projectID := args[0]
		if projectID == "" {
			return fmt.Errorf("project ID cannot be empty")
		}

		client, err := getClient()
		if err != nil {
			return handleAPIError(err, "Failed to initialize API client")
		}

		branchData, _ := cmd.Flags().GetBool("branch-data")
		var files *figma.ProjectFilesResponse
		err = utils.WithSpinner("Fetching project files", func() error {
			var err error
			files, err = client.GetProjectFiles(projectID, branchData)
			return err
		})
		if err != nil {
			return handleAPIError(err, fmt.Sprintf("Failed to fetch files for project: %s", projectID))
		}

		jsonOutput, _ := cmd.Flags().GetBool("json")
		if jsonOutput {
			encoder := json.NewEncoder(utils.GetOutputWriter())
			encoder.SetIndent("", "  ")
			return encoder.Encode(files)
		}

		utils.Header("PROJECT FILES")
		if len(files.Files) == 0 {
			utils.EmptyState("No files found")
			return nil
		}

		utils.TableHeader("File Key", "Name", "Last Modified")
		for _, file := range files.Files {
			lastModified := "N/A"
			if file.LastModified != "" {
				lastModified = utils.FormatDate(file.LastModified)
			}
			utils.TableRow(file.Key, file.Name, lastModified)
		}
		fmt.Fprintln(utils.GetOutputWriter())
		return nil
	},
}

func init() {
	projectsListCmd.Flags().Bool("json", false, "Output as JSON")
	projectsFilesCmd.Flags().Bool("branch-data", false, "Include branch data")
	projectsFilesCmd.Flags().Bool("json", false, "Output as JSON")

	projectsCmd.AddCommand(projectsListCmd)
	projectsCmd.AddCommand(projectsFilesCmd)
	rootCmd.AddCommand(projectsCmd)
}
