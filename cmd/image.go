package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/takashimokobe/figma-cli-go/internal/figma"
	"github.com/takashimokobe/figma-cli-go/internal/utils"

	"github.com/spf13/cobra"
)

var imageCmd = &cobra.Command{
	Use:   "image [file-key]",
	Short: "Export images from nodes",
	Long: `Export images from specific nodes or components in a Figma file.
You can export individual nodes by ID, or export all components at once.

EXAMPLES
  # Export specific nodes
  fig image ABC123XYZ --ids "1:23,4:56"
  
  # Export all components
  fig image ABC123XYZ --components
  
  # Export components and download to directory
  fig image ABC123XYZ --components --dir ./icons
  
  # Export as PNG with 2x scale
  fig image ABC123XYZ --ids "1:23" --format png --scale 2
  
  # Export with limit
  fig image ABC123XYZ --components --limit 10`,
	Example: `  fig image ABC123XYZ --components
  fig image ABC123XYZ --ids "1:23,4:56" --format png
  fig image ABC123XYZ --components --dir ./icons`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		fileKey := utils.ExtractFileKey(args[0])
		if err := validateFileKey(fileKey); err != nil {
			return err
		}

		components, _ := cmd.Flags().GetBool("components")
		ids, _ := cmd.Flags().GetStringSlice("ids")
		limit, _ := cmd.Flags().GetInt("limit")

		client, err := getClient()
		if err != nil {
			return handleAPIError(err, "Failed to initialize API client")
		}

		// Map to store component names (nodeID -> name)
		componentNames := make(map[string]string)
		// Map to store component descriptions (nodeID -> description)
		componentDescriptions := make(map[string]string)
		// Map to store parent containers (nodeID -> parent container name)
		parentContainers := make(map[string]string)

		// If --components flag is set, fetch file and extract component IDs
		if components {
			var file *figma.FileResponse
			err = utils.WithSpinner("Fetching components", func() error {
				var err error
				file, err = client.GetFile(fileKey, nil)
				return err
			})
			if err != nil {
				return handleAPIError(err, "Failed to fetch file")
			}

			// Build parent container map by traversing document tree
			if file.Document != nil {
				buildParentContainerMap(file.Document, []string{}, parentContainers)
			}

			// Extract component node IDs, names, and descriptions
			count := 0
			for nodeID, component := range file.Components {
				if limit > 0 && count >= limit {
					break
				}
				ids = append(ids, nodeID)
				componentNames[nodeID] = component.Name
				if component.Description != "" {
					componentDescriptions[nodeID] = component.Description
				}
				count++
			}

			if len(ids) == 0 {
				return fmt.Errorf("no components found in file")
			}
		} else if len(ids) == 0 {
			return fmt.Errorf("--ids flag is required (or use --components)\n\nTip: Use 'fig file get <key>' to see available node IDs")
		}

		params := make(map[string]string)
		if format, _ := cmd.Flags().GetString("format"); format != "" {
			params["format"] = format
		}
		if scale, _ := cmd.Flags().GetFloat32("scale"); scale > 0 {
			params["scale"] = strconv.FormatFloat(float64(scale), 'f', -1, 32)
		}
		if svgIncludeID, _ := cmd.Flags().GetBool("svg-include-id"); svgIncludeID {
			params["svg_include_id"] = "true"
		}
		if svgSimplifyStroke, _ := cmd.Flags().GetBool("svg-simplify-stroke"); svgSimplifyStroke {
			params["svg_simplify_stroke"] = "true"
		}
		if useAbsoluteBounds, _ := cmd.Flags().GetBool("use-absolute-bounds"); useAbsoluteBounds {
			params["use_absolute_bounds"] = "true"
		}

		// Batch large requests to avoid 413 Payload Too Large errors
		const batchSize = 50
		var allImages = make(map[string]string)
		var hasError bool

		if len(ids) > batchSize {
			// Process in batches
			totalBatches := (len(ids) + batchSize - 1) / batchSize
			err = utils.WithSpinner(fmt.Sprintf("Exporting images (%d batches)", totalBatches), func() error {
				for i := 0; i < len(ids); i += batchSize {
					end := i + batchSize
					if end > len(ids) {
						end = len(ids)
					}
					batch := ids[i:end]

					batchImages, err := client.GetImages(fileKey, batch, params)
					if err != nil {
						return fmt.Errorf("batch %d/%d failed: %w", (i/batchSize)+1, totalBatches, err)
					}

					// Merge results
					for nodeID, imageURL := range batchImages.Images {
						allImages[nodeID] = imageURL
					}
					if batchImages.Error {
						hasError = true
					}
				}
				return nil
			})
		} else {
			// Single request for small batches
			var images *figma.ImageResponse
			err = utils.WithSpinner("Exporting images", func() error {
				var err error
				images, err = client.GetImages(fileKey, ids, params)
				return err
			})
			if err != nil {
				return handleAPIError(err, fmt.Sprintf("Failed to export images from file: %s", fileKey))
			}
			allImages = images.Images
			hasError = images.Error
		}

		if err != nil {
			return handleAPIError(err, fmt.Sprintf("Failed to export images from file: %s", fileKey))
		}

		jsonOutput, _ := cmd.Flags().GetBool("json")
		if jsonOutput {
			response := &figma.ImageResponse{
				Images: allImages,
				Error:  hasError,
			}
			encoder := json.NewEncoder(utils.GetOutputWriter())
			encoder.SetIndent("", "  ")
			return encoder.Encode(response)
		}

		utils.Header("EXPORTED IMAGES")
		if hasError {
			utils.Warning("Some images failed to export")
			fmt.Fprintln(utils.GetOutputWriter())
		}

		if len(allImages) == 0 {
			utils.EmptyState("No images exported")
			return nil
		}

		// Download images if output directory is specified
		outputDir, _ := cmd.Flags().GetString("dir")
		if outputDir != "" {
			format, _ := cmd.Flags().GetString("format")
			if format == "" {
				format = "svg"
			}
			downloaded, failed, failedItems, err := downloadImages(allImages, outputDir, format, componentNames, componentDescriptions, parentContainers)
			if err != nil {
				return fmt.Errorf("failed to download images: %w", err)
			}

			utils.Header("DOWNLOADED IMAGES")
			utils.KeyValue("Directory", outputDir)
			utils.KeyValue("Downloaded", fmt.Sprintf("%d", downloaded))
			if failed > 0 {
				utils.KeyValue("Failed", fmt.Sprintf("%d", failed))
				fmt.Fprintln(utils.GetOutputWriter())
				utils.Section("Failed Downloads")
				for name, reason := range failedItems {
					utils.KeyValue(name, reason)
				}
			}
			fmt.Fprintln(utils.GetOutputWriter())
			return nil
		}

		// Otherwise, just show URLs
		utils.Header("EXPORTED IMAGES")
		if hasError {
			utils.Warning("Some images failed to export")
			fmt.Fprintln(utils.GetOutputWriter())
		}

		utils.TableHeader("Node ID", "Image URL")
		for nodeID, imageURL := range allImages {
			utils.TableRow(nodeID, imageURL)
		}
		fmt.Fprintln(utils.GetOutputWriter())
		return nil
	},
}

func init() {
	imageCmd.Flags().StringSliceP("ids", "i", []string{}, "Comma-separated list of node IDs")
	imageCmd.Flags().Bool("components", false, "Export images for all components")
	imageCmd.Flags().StringP("format", "f", "svg", "Image format (png, jpg, svg, pdf)")
	imageCmd.Flags().Float32P("scale", "s", 0, "Image scale (1, 2, 4)")
	imageCmd.Flags().Bool("svg-include-id", false, "Include node ID in SVG")
	imageCmd.Flags().Bool("svg-simplify-stroke", false, "Simplify strokes in SVG")
	imageCmd.Flags().Bool("use-absolute-bounds", false, "Use absolute bounds")
	imageCmd.Flags().StringP("dir", "d", "", "Download images to directory")
	imageCmd.Flags().IntP("limit", "l", 0, "Limit number of images to download (0 = all)")
	imageCmd.Flags().Bool("json", false, "Output as JSON")
	rootCmd.AddCommand(imageCmd)
}

// sanitizeFilename sanitizes a string to be safe for use as a filename
func sanitizeFilename(name string) string {
	result := name
	// Remove "↳-" string
	result = strings.ReplaceAll(result, "↳-", "")
	// Replace invalid characters with underscores
	invalidChars := []string{"/", "\\", ":", "*", "?", "\"", "<", ">", "|", "\n", "\r"}
	for _, char := range invalidChars {
		result = strings.ReplaceAll(result, char, "_")
	}
	// Remove leading/trailing spaces and dots
	result = strings.Trim(result, " .")
	// Replace multiple spaces/underscores with single underscore
	for strings.Contains(result, "__") {
		result = strings.ReplaceAll(result, "__", "_")
	}
	// Limit length
	if len(result) > 200 {
		result = result[:200]
	}
	if result == "" {
		result = "unnamed"
	}
	return result
}

// buildParentContainerMap traverses the document tree to build a map of nodeID -> parent container path
// Tracks nested containers: CANVAS (page) -> FRAME/SECTION -> component
func buildParentContainerMap(node *figma.Node, containerPath []string, containerMap map[string]string) {
	currentPath := containerPath

	// Update path if this is a CANVAS (page) or a FRAME/SECTION
	if node.Type == "CANVAS" || node.Type == "FRAME" || node.Type == "SECTION" {
		// Start new path at CANVAS, append for nested FRAME/SECTION
		if node.Type == "CANVAS" {
			currentPath = []string{node.Name}
		} else {
			currentPath = append(containerPath, node.Name)
		}
	}

	// If this is a component, store its parent container path
	if node.Type == "COMPONENT" || node.Type == "COMPONENT_SET" {
		if len(currentPath) > 0 {
			// Join path with "/" separator
			containerMap[node.ID] = strings.Join(currentPath, "/")
		}
	}

	// Recursively process children
	for _, child := range node.Children {
		buildParentContainerMap(child, currentPath, containerMap)
	}
}

// formatComponentPath formats component name into folder/filename structure
// e.g., "Core_Calendar" -> "core/calendar", "Editor_Merge Tag" -> "editor/merge-tag"
// parentContainerPath can be nested like "Icons/Button Set" -> ["icons", "button-set"]
func formatComponentPath(name string, format string, parentContainerPath string) (folders []string, filename string) {
	// Start with parent container path if available (already formatted as "container1/container2")
	if parentContainerPath != "" {
		// Split the path and sanitize each part
		pathParts := strings.Split(parentContainerPath, "/")
		for _, part := range pathParts {
			safePart := strings.TrimSpace(part)
			// Remove "↳-" string
			safePart = strings.ReplaceAll(safePart, "↳-", "")
			safePart = strings.ToLower(safePart)
			safePart = strings.ReplaceAll(safePart, " ", "-")
			if safePart != "" {
				folders = append(folders, safePart)
			}
		}
	}

	parts := strings.SplitN(name, "_", 2)

	if len(parts) == 2 {
		// Has underscore: split into folder and filename
		folderPrefix := strings.TrimSpace(parts[0])
		// Remove "↳-" and normalize
		folderPrefix = strings.ReplaceAll(folderPrefix, "↳-", "")
		folderPrefix = strings.ToLower(folderPrefix)
		folderPrefix = strings.ReplaceAll(folderPrefix, " ", "-")

		// Check if this folder matches the last folder in parent container path
		// If so, skip adding it to avoid duplication
		if len(folders) == 0 || folders[len(folders)-1] != folderPrefix {
			folders = append(folders, folderPrefix)
		}

		filePart := strings.TrimSpace(parts[1])
		// Replace spaces with hyphens and lowercase
		filePart = strings.ToLower(filePart)
		filePart = strings.ReplaceAll(filePart, " ", "-")
		filename = fmt.Sprintf("%s.%s", filePart, format)
	} else {
		// No underscore: just use as filename
		filePart := strings.ToLower(name)
		filePart = strings.ReplaceAll(filePart, " ", "-")
		filename = fmt.Sprintf("%s.%s", filePart, format)
	}

	return folders, filename
}

// downloadImages downloads images from URLs to the specified directory
// Returns downloaded count, failed count, map of failed items with reasons, and error
func downloadImages(images map[string]string, dir string, format string, componentNames map[string]string, componentDescriptions map[string]string, parentContainers map[string]string) (downloaded int, failed int, failedItems map[string]string, err error) {
	failedItems = make(map[string]string)

	// Create directory if it doesn't exist
	if err := os.MkdirAll(dir, 0755); err != nil {
		return 0, 0, nil, fmt.Errorf("failed to create directory: %w", err)
	}

	// Ensure format has no leading dot
	format = strings.TrimPrefix(format, ".")

	client := &http.Client{}

	for nodeID, imageURL := range images {
		// Use component name if available, otherwise use node ID
		var folders []string
		var filename string
		var targetDir string
		var displayName string

		if name, ok := componentNames[nodeID]; ok && name != "" {
			displayName = name
			safeName := sanitizeFilename(name)
			parentContainer := parentContainers[nodeID]
			folders, filename = formatComponentPath(safeName, format, parentContainer)
			if len(folders) > 0 {
				targetDir = filepath.Join(dir, filepath.Join(folders...))
			} else {
				targetDir = dir
			}
		} else {
			// Fallback to sanitized node ID (no folder structure)
			displayName = nodeID
			safeNodeID := strings.ReplaceAll(nodeID, ":", "-")
			filename = fmt.Sprintf("%s.%s", safeNodeID, format)
			targetDir = dir
		}

		// Create folder if needed
		if err := os.MkdirAll(targetDir, 0755); err != nil {
			failed++
			failedItems[displayName] = fmt.Sprintf("failed to create directory: %v", err)
			continue
		}

		filepath := filepath.Join(targetDir, filename)

		// Download image
		resp, err := client.Get(imageURL)
		if err != nil {
			failed++
			failedItems[displayName] = fmt.Sprintf("download failed: %v", err)
			continue
		}

		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			failed++
			failedItems[displayName] = fmt.Sprintf("HTTP %d: %s", resp.StatusCode, resp.Status)
			continue
		}

		// Create file
		out, err := os.Create(filepath)
		if err != nil {
			resp.Body.Close()
			failed++
			failedItems[displayName] = fmt.Sprintf("failed to create file: %v", err)
			continue
		}

		// Read response body
		bodyBytes, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			out.Close()
			failed++
			failedItems[displayName] = fmt.Sprintf("failed to read response: %v", err)
			continue
		}

		// For SVG files, inject description metadata if available
		if format == "svg" {
			description := componentDescriptions[nodeID]
			if description != "" {
				bodyBytes = injectSVGDescription(bodyBytes, description)
			}
		}

		// Write to file
		_, err = out.Write(bodyBytes)
		out.Close()
		if err != nil {
			failed++
			failedItems[displayName] = fmt.Sprintf("failed to write file: %v", err)
			os.Remove(filepath) // Clean up partial file
			continue
		}

		downloaded++
	}

	return downloaded, failed, failedItems, nil
}

// injectSVGDescription injects a description as metadata into an SVG file
// Adds a <desc> element right after the opening <svg> tag
func injectSVGDescription(svgContent []byte, description string) []byte {
	// Escape XML special characters in description
	description = strings.ReplaceAll(description, "&", "&amp;")
	description = strings.ReplaceAll(description, "<", "&lt;")
	description = strings.ReplaceAll(description, ">", "&gt;")
	description = strings.ReplaceAll(description, "\"", "&quot;")
	description = strings.ReplaceAll(description, "'", "&apos;")

	// Find the closing > of the opening <svg> tag
	svgStr := string(svgContent)
	svgTagEnd := strings.Index(svgStr, ">")
	if svgTagEnd == -1 {
		return svgContent // Malformed SVG, return as-is
	}

	// Check if <desc> already exists anywhere in the SVG
	if strings.Contains(svgStr, "<desc>") {
		return svgContent // Already has description, return as-is
	}

	// Insert <desc> element after the opening <svg> tag
	descElement := fmt.Sprintf("\n<desc>%s</desc>", description)
	result := svgStr[:svgTagEnd+1] + descElement + svgStr[svgTagEnd+1:]

	return []byte(result)
}
