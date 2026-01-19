package cmd

import (
	"encoding/json"
	"fmt"
	"strconv"

	"figma-cli-go/internal/figma"
	"figma-cli-go/internal/utils"

	"github.com/spf13/cobra"
)

var imageCmd = &cobra.Command{
	Use:   "image [file-key]",
	Short: "Export images from nodes",
	Long:  "Export images from specific nodes in a Figma file",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		fileKey := utils.ExtractFileKey(args[0])
		if err := validateFileKey(fileKey); err != nil {
			return err
		}

		ids, _ := cmd.Flags().GetStringSlice("ids")
		if len(ids) == 0 {
			return fmt.Errorf("--ids flag is required\n\nTip: Use 'fig file get <key>' to see available node IDs")
		}

		client, err := getClient()
		if err != nil {
			return handleAPIError(err, "Failed to initialize API client")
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

		var images *figma.ImageResponse
		err = utils.WithSpinner("Exporting images", func() error {
			var err error
			images, err = client.GetImages(fileKey, ids, params)
			return err
		})
		if err != nil {
			return handleAPIError(err, fmt.Sprintf("Failed to export images from file: %s", fileKey))
		}

		jsonOutput, _ := cmd.Flags().GetBool("json")
		if jsonOutput {
			encoder := json.NewEncoder(utils.GetOutputWriter())
			encoder.SetIndent("", "  ")
			return encoder.Encode(images)
		}

		utils.Header("EXPORTED IMAGES")
		if images.Error {
			utils.Warning("Some images failed to export")
			fmt.Fprintln(utils.GetOutputWriter())
		}

		if len(images.Images) == 0 {
			utils.EmptyState("No images exported")
			return nil
		}

		utils.TableHeader("Node ID", "Image URL")
		for nodeID, imageURL := range images.Images {
			utils.TableRow(nodeID, imageURL)
		}
		fmt.Fprintln(utils.GetOutputWriter())
		return nil
	},
}

func init() {
	imageCmd.Flags().StringSliceP("ids", "i", []string{}, "Comma-separated list of node IDs")
	imageCmd.Flags().StringP("format", "f", "png", "Image format (png, jpg, svg, pdf)")
	imageCmd.Flags().Float32P("scale", "s", 0, "Image scale (1, 2, 4)")
	imageCmd.Flags().Bool("svg-include-id", false, "Include node ID in SVG")
	imageCmd.Flags().Bool("svg-simplify-stroke", false, "Simplify strokes in SVG")
	imageCmd.Flags().Bool("use-absolute-bounds", false, "Use absolute bounds")
	imageCmd.Flags().Bool("json", false, "Output as JSON")
	rootCmd.AddCommand(imageCmd)
}
