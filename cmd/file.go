package cmd

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/takashimokobe/figma-cli-go/internal/figma"
	"github.com/takashimokobe/figma-cli-go/internal/utils"

	"github.com/spf13/cobra"
)

var (
	fileDepth      int
	fileVersionID  string
	fileGeometry   string
	fileBranchData bool
	fileComponents bool
	fileStyles     bool
	fileMetrics    bool
	nodesIDs       []string
	nodesDepth     int
	nodesGeometry  string
)

var fileCmd = &cobra.Command{
	Use:   "file",
	Short: "Get file information",
	Long:  "Retrieve file content, metadata, or specific nodes from a Figma file",
}

var fileGetCmd = &cobra.Command{
	Use:   "get [file-key]",
	Short: "Get full file content",
	Long: `Retrieve the complete file content including pages, nodes, components, and styles.

EXAMPLES
  # Get file information
  fig file get ABC123XYZ
  
  # Get file with specific version
  fig file get ABC123XYZ --version abc123
  
  # Get file and show only components
  fig file get ABC123XYZ --components
  
  # Get file and save as JSON
  fig file get ABC123XYZ --json -o file.json`,
	Example: `  fig file get ABC123XYZ
  fig file get ABC123XYZ --components
  fig file get ABC123XYZ --json`,
	Args: exactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		fileKey := utils.ExtractFileKey(args[0])
		if err := validateFileKey(fileKey); err != nil {
			return err
		}

		client, err := getClient()
		if err != nil {
			return handleAPIError(err, "Failed to initialize API client")
		}

		params := make(map[string]string)
		if fileDepth > 0 {
			if fileDepth > 100 {
				return fmt.Errorf("depth must be between 1 and 100, got %d", fileDepth)
			}
			params["depth"] = strconv.Itoa(fileDepth)
		}
		if fileVersionID != "" {
			params["version"] = fileVersionID
		}
		if fileGeometry != "" {
			params["geometry"] = fileGeometry
		}
		if fileBranchData {
			params["branch_data"] = "true"
		}

		var file *figma.FileResponse
		err = utils.WithSpinner("Fetching file", func() error {
			var err error
			file, err = client.GetFile(fileKey, params)
			return err
		})
		if err != nil {
			return handleAPIError(err, fmt.Sprintf("Failed to fetch file: %s", fileKey))
		}

		hasFilter := fileComponents || fileStyles || fileMetrics

		if jsonOutput {
			if hasFilter {
				filteredOutput := make(map[string]interface{})

				if fileComponents {
					// Format components as an array with nodeId included
					components := make([]map[string]interface{}, 0)
					for _, nodeID := range sortedKeys(file.Components) {
						comp := file.Components[nodeID]
						components = append(components, map[string]interface{}{
							"nodeId":      nodeID,
							"key":         comp.Key,
							"name":        comp.Name,
							"description": comp.Description,
						})
					}
					filteredOutput["components"] = components

					componentSets := make([]map[string]interface{}, 0)
					for _, nodeID := range sortedKeys(file.ComponentSets) {
						comp := file.ComponentSets[nodeID]
						componentSets = append(componentSets, map[string]interface{}{
							"nodeId":      nodeID,
							"key":         comp.Key,
							"name":        comp.Name,
							"description": comp.Description,
						})
					}
					filteredOutput["componentSets"] = componentSets

					filteredOutput["summary"] = map[string]int{
						"totalComponents":    len(file.Components),
						"totalComponentSets": len(file.ComponentSets),
					}
				}

				if fileStyles {
					// Format styles as an array with nodeId included
					styles := make([]map[string]interface{}, 0)
					for _, nodeID := range sortedKeys(file.Styles) {
						style := file.Styles[nodeID]
						styles = append(styles, map[string]interface{}{
							"nodeId":      nodeID,
							"key":         style.Key,
							"name":        style.Name,
							"styleType":   style.StyleType,
							"description": style.Description,
						})
					}
					filteredOutput["styles"] = styles

					filteredOutput["summary"] = map[string]int{
						"totalStyles": len(file.Styles),
					}
				}

				if fileMetrics {
					filteredOutput["file"] = map[string]interface{}{
						"name":          file.Name,
						"lastModified":  file.LastModified,
						"version":       file.Version,
						"editorType":    file.EditorType,
						"schemaVersion": file.SchemaVersion,
					}
					stats := map[string]int{
						"components":    len(file.Components),
						"componentSets": len(file.ComponentSets),
						"styles":        len(file.Styles),
					}
					if file.Document != nil {
						stats["pages"] = len(file.Document.Children)
					}
					filteredOutput["stats"] = stats
				}

				return outputJSON(filteredOutput)
			}
			return outputJSON(file)
		}

		// Show filtered output
		if hasFilter {
			if fileComponents {
				displayComponents(file)
			}
			if fileStyles {
				displayStyles(file)
			}
			if fileMetrics {
				displayMetrics(file)
			}
		} else {
			// Show full file information (default behavior)
			utils.Header("FILE INFORMATION")
			utils.KeyValue("Name", file.Name)
			utils.KeyValue("Last Modified", utils.FormatDate(file.LastModified))
			utils.KeyValue("Version", file.Version)
			utils.KeyValue("Editor Type", file.EditorType)
			if file.ThumbnailURL != "" {
				utils.KeyValue("Thumbnail", file.ThumbnailURL)
			}

			utils.Section("Statistics")
			if file.Document != nil {
				utils.KeyValue("Pages", fmt.Sprintf("%d", len(file.Document.Children)))
			}
			utils.KeyValue("Components", fmt.Sprintf("%d", len(file.Components)))
			utils.KeyValue("Component Sets", fmt.Sprintf("%d", len(file.ComponentSets)))
			utils.KeyValue("Styles", fmt.Sprintf("%d", len(file.Styles)))
		}

		fmt.Fprintln(utils.GetOutputWriter())
		nextHint("fig file nodes %s --depth 2", fileKey)
		return nil
	},
}

// displayComponents shows component information
func displayComponents(file *figma.FileResponse) {
	utils.Header("COMPONENTS")

	totalComponents := len(file.Components) + len(file.ComponentSets)
	if totalComponents == 0 {
		utils.EmptyState("No components found")
		return
	}

	utils.KeyValue("Total Components", fmt.Sprintf("%d", len(file.Components)))
	utils.KeyValue("Total Component Sets", fmt.Sprintf("%d", len(file.ComponentSets)))

	if len(file.Components) > 0 {
		utils.Section(fmt.Sprintf("Components (%d)", len(file.Components)))
		table := utils.NewTable("Node ID", "Name", "Description")
		for _, nodeID := range sortedKeys(file.Components) {
			component := file.Components[nodeID]
			desc := component.Description
			if desc == "" {
				desc = "-"
			}
			table.AddRow(nodeID, component.Name, desc)
		}
		table.Render()
	}

	if len(file.ComponentSets) > 0 {
		utils.Section(fmt.Sprintf("Component Sets (%d)", len(file.ComponentSets)))
		table := utils.NewTable("Node ID", "Name", "Description")
		for _, nodeID := range sortedKeys(file.ComponentSets) {
			componentSet := file.ComponentSets[nodeID]
			desc := componentSet.Description
			if desc == "" {
				desc = "-"
			}
			table.AddRow(nodeID, componentSet.Name, desc)
		}
		table.Render()
	}
}

// displayStyles shows style information
func displayStyles(file *figma.FileResponse) {
	utils.Header("STYLES")

	if len(file.Styles) == 0 {
		utils.EmptyState("No styles found")
		return
	}

	// Group styles by type
	stylesByType := make(map[string]int)
	for _, style := range file.Styles {
		stylesByType[style.StyleType]++
	}

	utils.KeyValue("Total Styles", fmt.Sprintf("%d", len(file.Styles)))
	for _, styleType := range sortedKeys(stylesByType) {
		utils.KeyValue(fmt.Sprintf("  %s", styleType), fmt.Sprintf("%d", stylesByType[styleType]))
	}

	utils.Section(fmt.Sprintf("All Styles (%d)", len(file.Styles)))
	table := utils.NewTable("Node ID", "Name", "Type", "Description")
	for _, nodeID := range sortedKeys(file.Styles) {
		style := file.Styles[nodeID]
		desc := style.Description
		if desc == "" {
			desc = "-"
		}
		table.AddRow(nodeID, style.Name, style.StyleType, desc)
	}
	table.Render()
}

func displayMetrics(file *figma.FileResponse) {
	utils.Header("FILE METRICS")

	utils.Section("File Information")
	utils.KeyValue("Name", file.Name)
	utils.KeyValue("Last Modified", utils.FormatDate(file.LastModified))
	utils.KeyValue("Version", file.Version)
	utils.KeyValue("Editor Type", file.EditorType)
	utils.KeyValue("Schema Version", fmt.Sprintf("%d", file.SchemaVersion))

	utils.Section("Statistics")
	if file.Document != nil {
		utils.KeyValue("Pages", fmt.Sprintf("%d", len(file.Document.Children)))
	}
	utils.KeyValue("Components", fmt.Sprintf("%d", len(file.Components)))
	utils.KeyValue("Component Sets", fmt.Sprintf("%d", len(file.ComponentSets)))
	utils.KeyValue("Styles", fmt.Sprintf("%d", len(file.Styles)))

	if len(file.Branches) > 0 {
		utils.KeyValue("Branches", fmt.Sprintf("%d", len(file.Branches)))
	}
}

var fileMetaCmd = &cobra.Command{
	Use:   "meta [file-key]",
	Short: "Get file metadata only",
	Long: `Retrieve file metadata without the full file content.
This is faster than 'get' when you only need basic information about a file.

EXAMPLES
  # Get file metadata
  fig file meta ABC123XYZ
  
  # Get metadata as JSON
  fig file meta ABC123XYZ --json`,
	Example: `  fig file meta ABC123XYZ`,
	Args:    exactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		fileKey := utils.ExtractFileKey(args[0])
		if err := validateFileKey(fileKey); err != nil {
			return err
		}

		client, err := getClient()
		if err != nil {
			return handleAPIError(err, "Failed to initialize API client")
		}

		var meta *figma.FileMetaResponse
		err = utils.WithSpinner("Fetching file metadata", func() error {
			var err error
			meta, err = client.GetFileMeta(fileKey)
			return err
		})
		if err != nil {
			return handleAPIError(err, fmt.Sprintf("Failed to fetch file metadata: %s", fileKey))
		}

		if jsonOutput {
			return outputJSON(meta.File)
		}

		file := meta.File
		if file == nil {
			utils.EmptyState("No metadata returned")
			return nil
		}

		utils.Header("FILE METADATA")
		utils.KeyValue("Name", file.Name)
		utils.KeyValue("Folder", file.FolderName)
		utils.KeyValue("Last Modified", utils.FormatDate(file.LastTouchedAt))
		utils.KeyValue("Version", file.Version)
		utils.KeyValue("Editor Type", file.EditorType)
		utils.KeyValue("Role", file.Role)
		utils.KeyValue("Link Access", file.LinkAccess)
		if file.URL != "" {
			utils.KeyValue("URL", file.URL)
		}
		if file.ThumbnailURL != "" {
			utils.KeyValue("Thumbnail", file.ThumbnailURL)
		}
		if file.Creator != nil {
			utils.KeyValue("Creator", file.Creator.Handle)
		}
		if file.LastTouchedBy != nil {
			utils.KeyValue("Last Edited By", file.LastTouchedBy.Handle)
		}
		fmt.Fprintln(utils.GetOutputWriter())
		return nil
	},
}

var fileNodesCmd = &cobra.Command{
	Use:   "nodes [file-key]",
	Short: "List or get specific nodes",
	Long:  "List all nodes in a file, or retrieve specific nodes by their IDs. A Figma URL with ?node-id= is used when --ids is omitted.",
	Args:  exactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		fileKey := utils.ExtractFileKey(args[0])
		if err := validateFileKey(fileKey); err != nil {
			return err
		}

		client, err := getClient()
		if err != nil {
			return handleAPIError(err, "Failed to initialize API client")
		}

		ids := append([]string{}, nodesIDs...)
		if len(ids) == 0 {
			if nodeID := utils.ExtractNodeID(args[0]); nodeID != "" {
				ids = []string{nodeID}
			}
		}

		if len(ids) == 0 {
			var file *figma.FileResponse
			err = utils.WithSpinner("Fetching file structure", func() error {
				var err error
				params := map[string]string{}
				if nodesDepth > 0 {
					if nodesDepth > 100 {
						return fmt.Errorf("depth must be between 1 and 100, got %d", nodesDepth)
					}
					params["depth"] = strconv.Itoa(nodesDepth)
				}
				file, err = client.GetFile(fileKey, params)
				return err
			})
			if err != nil {
				return handleAPIError(err, fmt.Sprintf("Failed to fetch file: %s", fileKey))
			}

			if jsonOutput {
				nodeTree := buildNodeTree(file.Document, nodesDepth, 0)
				return outputJSON(nodeTree)
			}

			utils.Header("NODES")
			utils.KeyValue("File", file.Name)
			fmt.Fprintln(utils.GetOutputWriter())

			if file.Document != nil {
				printNodeTree(file.Document, 0, nodesDepth)
			}
			fmt.Fprintln(utils.GetOutputWriter())
			utils.Info("Tip: Use 'fig file nodes <key> --ids \"<node-id>\"' to get specific node details")
			return nil
		}

		params := make(map[string]string)
		if nodesDepth > 0 {
			if nodesDepth > 100 {
				return fmt.Errorf("depth must be between 1 and 100, got %d", nodesDepth)
			}
			params["depth"] = strconv.Itoa(nodesDepth)
		}
		if nodesGeometry != "" {
			params["geometry"] = nodesGeometry
		}

		var nodes *figma.NodesResponse
		err = utils.WithSpinner("Fetching nodes", func() error {
			var err error
			nodes, err = client.GetNodes(fileKey, ids, params)
			return err
		})
		if err != nil {
			return handleAPIError(err, fmt.Sprintf("Failed to fetch nodes from file: %s", fileKey))
		}

		if jsonOutput {
			return outputJSON(nodes)
		}

		utils.Header("NODES")
		if len(nodes.Nodes) == 0 {
			utils.EmptyState("No nodes found")
			return nil
		}

		table := utils.NewTable("Node ID", "Name", "Type")
		for _, nodeID := range sortedKeys(nodes.Nodes) {
			nodeResp := nodes.Nodes[nodeID]
			if nodeResp.Document != nil {
				table.AddRow(nodeID, nodeResp.Document.Name, nodeResp.Document.Type)
			} else {
				table.AddRow(nodeID, "N/A", "N/A")
			}
		}
		table.Render()
		fmt.Fprintln(utils.GetOutputWriter())
		return nil
	},
}

// NodeInfo represents simplified node information for output
type NodeInfo struct {
	ID       string     `json:"id"`
	Name     string     `json:"name"`
	Type     string     `json:"type"`
	Children []NodeInfo `json:"children,omitempty"`
}

// buildNodeTree creates a simplified node tree for JSON output
func buildNodeTree(node *figma.Node, maxDepth, currentDepth int) NodeInfo {
	info := NodeInfo{
		ID:   node.ID,
		Name: node.Name,
		Type: node.Type,
	}

	if len(node.Children) > 0 && (maxDepth == 0 || currentDepth < maxDepth) {
		info.Children = make([]NodeInfo, 0, len(node.Children))
		for _, child := range node.Children {
			info.Children = append(info.Children, buildNodeTree(child, maxDepth, currentDepth+1))
		}
	}

	return info
}

// printNodeTree prints the node tree with indentation
func printNodeTree(node *figma.Node, indent int, maxDepth int) {
	var prefixBuilder strings.Builder
	for i := 0; i < indent; i++ {
		prefixBuilder.WriteString("  ")
	}
	prefix := prefixBuilder.String()

	// Color the type based on node type
	typeStr := node.Type
	switch node.Type {
	case "DOCUMENT":
		typeStr = utils.ColorCyanText(node.Type)
	case "CANVAS":
		typeStr = utils.ColorMagentaText(node.Type)
	case "FRAME", "GROUP", "SECTION":
		typeStr = utils.ColorBlueText(node.Type)
	case "COMPONENT", "COMPONENT_SET":
		typeStr = utils.ColorGreenText(node.Type)
	case "INSTANCE":
		typeStr = utils.ColorYellowText(node.Type)
	case "TEXT":
		typeStr = utils.ColorWhiteText(node.Type)
	}

	// Print node info
	fmt.Fprintf(utils.GetOutputWriter(), "%s%s %s %s\n",
		prefix,
		utils.ColorDimText(node.ID),
		typeStr,
		node.Name,
	)

	// Print children
	if len(node.Children) > 0 && (maxDepth == 0 || indent < maxDepth) {
		for _, child := range node.Children {
			printNodeTree(child, indent+1, maxDepth)
		}
	}
}

var fileVersionsCmd = &cobra.Command{
	Use:   "versions [file-key]",
	Short: "Get file version history",
	Long: `Retrieve version history for a Figma file.
Shows all versions with labels, creation dates, and authors.

EXAMPLES
  # List file versions
  fig file versions ABC123XYZ
  
  # Get versions as JSON
  fig file versions ABC123XYZ --json`,
	Example: `  fig file versions ABC123XYZ`,
	Args:    exactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		fileKey := utils.ExtractFileKey(args[0])
		if err := validateFileKey(fileKey); err != nil {
			return err
		}

		client, err := getClient()
		if err != nil {
			return handleAPIError(err, "Failed to initialize API client")
		}

		var versionsResp *figma.VersionsResponse
		err = utils.WithSpinner("Fetching file versions", func() error {
			var err error
			versionsResp, err = client.GetFileVersions(fileKey)
			return err
		})
		if err != nil {
			return handleAPIError(err, "Failed to fetch file versions")
		}

		if jsonOutput {
			return outputJSON(versionsResp)
		}

		displayVersions(versionsResp)
		return nil
	},
}

func displayVersions(versions *figma.VersionsResponse) {
	utils.Header("FILE VERSIONS")

	if len(versions.Versions) == 0 {
		utils.EmptyState("No versions found")
		return
	}

	utils.KeyValue("Total Versions", fmt.Sprintf("%d", len(versions.Versions)))
	utils.Section("Version History")

	table := utils.NewTable("ID", "Label", "Created At", "User", "Description")
	for _, version := range versions.Versions {
		label := version.Label
		if label == "" {
			label = "-"
		}
		user := "-"
		if version.User != nil {
			if version.User.Handle != "" {
				user = version.User.Handle
			} else if version.User.Email != "" {
				user = version.User.Email
			}
		}
		desc := version.Description
		if desc == "" {
			desc = "-"
		}
		createdAt := utils.FormatDate(version.CreatedAt)
		table.AddRow(version.ID, label, createdAt, user, desc)
	}
	table.Render()
}

func init() {
	fileGetCmd.Flags().IntVarP(&fileDepth, "depth", "d", 0, "Depth of traversal in document tree")
	fileGetCmd.Flags().StringVar(&fileVersionID, "version", "", "Specific version of the file to retrieve")
	fileGetCmd.Flags().StringVarP(&fileGeometry, "geometry", "g", "", "Include geometry paths")
	fileGetCmd.Flags().BoolVar(&fileBranchData, "branch-data", false, "Include branch data")
	fileGetCmd.Flags().BoolVar(&fileComponents, "components", false, "Show only components")
	fileGetCmd.Flags().BoolVar(&fileStyles, "styles", false, "Show only styles")
	fileGetCmd.Flags().BoolVar(&fileMetrics, "metrics", false, "Show only file metrics/statistics")

	fileNodesCmd.Flags().StringSliceVarP(&nodesIDs, "ids", "i", []string{}, "Comma-separated list of node IDs (omit to list all nodes)")
	fileNodesCmd.Flags().IntVarP(&nodesDepth, "depth", "d", 0, "Depth of traversal (0 = unlimited)")
	fileNodesCmd.Flags().StringVarP(&nodesGeometry, "geometry", "g", "", "Include geometry paths")

	fileCmd.AddCommand(fileGetCmd)
	fileCmd.AddCommand(fileMetaCmd)
	fileCmd.AddCommand(fileNodesCmd)
	fileCmd.AddCommand(fileVersionsCmd)
	rootCmd.AddCommand(fileCmd)
}
