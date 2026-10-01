package cmd

import (
	"fmt"

	"github.com/takashimokobe/figma-cli-go/internal/figma"
	"github.com/takashimokobe/figma-cli-go/internal/utils"

	"github.com/spf13/cobra"
)

var (
	commentsAsMD    bool
	commentsMessage string
	commentsNodeID  string
	commentsX       float64
	commentsY       float64
)

var commentsCmd = &cobra.Command{
	Use:   "comments",
	Short: "Manage comments on Figma files",
	Long:  "List, add, or delete comments on Figma files",
}

var commentsListCmd = &cobra.Command{
	Use:   "list [file-key]",
	Short: "List all comments on a file",
	Long:  "Retrieve all comments on a Figma file",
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

		var comments *figma.CommentsResponse
		err = utils.WithSpinner("Fetching comments", func() error {
			var err error
			comments, err = client.ListComments(fileKey, commentsAsMD)
			return err
		})
		if err != nil {
			return handleAPIError(err, fmt.Sprintf("Failed to fetch comments from file: %s", fileKey))
		}

		if jsonOutput {
			return outputJSON(comments)
		}

		utils.Header("COMMENTS")
		if len(comments.Comments) == 0 {
			utils.EmptyState("No comments found")
			return nil
		}

		for i, comment := range comments.Comments {
			if i > 0 {
				utils.Divider()
			}
			utils.Section(fmt.Sprintf("Comment #%d", i+1))
			utils.KeyValue("ID", comment.ID)
			utils.KeyValue("Message", comment.Message)
			if comment.User != nil {
				userInfo := comment.User.Handle
				if comment.User.Email != "" {
					userInfo += fmt.Sprintf(" (%s)", comment.User.Email)
				}
				utils.KeyValue("User", userInfo)
			}
			utils.KeyValue("Created", utils.FormatDate(comment.CreatedAt))
			if len(comment.Replies) > 0 {
				utils.KeyValue("Replies", fmt.Sprintf("%d", len(comment.Replies)))
			}
		}
		fmt.Fprintln(utils.GetOutputWriter())
		return nil
	},
}

var commentsAddCmd = &cobra.Command{
	Use:   "add [file-key]",
	Short: "Add a comment to a file",
	Long:  "Add a new comment to a Figma file",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		fileKey := utils.ExtractFileKey(args[0])
		if err := validateFileKey(fileKey); err != nil {
			return err
		}

		if commentsMessage == "" {
			return fmt.Errorf("--message flag is required\n\nTip: Use 'fig comments add <key> --message \"Your comment here\"'")
		}

		client, err := getClient()
		if err != nil {
			return handleAPIError(err, "Failed to initialize API client")
		}

		req := &figma.CreateCommentRequest{
			Message: commentsMessage,
		}

		if commentsNodeID != "" || commentsX != 0 || commentsY != 0 {
			req.ClientMeta = &figma.ClientMeta{}
			if commentsNodeID != "" {
				req.ClientMeta.NodeID = commentsNodeID
			}
			if commentsX != 0 {
				req.ClientMeta.X = commentsX
			}
			if commentsY != 0 {
				req.ClientMeta.Y = commentsY
			}
		}

		var comment *figma.CreateCommentResponse
		err = utils.WithSpinner("Creating comment", func() error {
			var err error
			comment, err = client.CreateComment(fileKey, req)
			return err
		})
		if err != nil {
			return handleAPIError(err, fmt.Sprintf("Failed to create comment on file: %s", fileKey))
		}

		if jsonOutput {
			return outputJSON(comment)
		}

		utils.Success("Comment created successfully!")
		utils.Header("COMMENT DETAILS")
		utils.KeyValue("ID", comment.Comment.ID)
		utils.KeyValue("Message", comment.Comment.Message)
		if comment.Comment.User != nil {
			utils.KeyValue("User", comment.Comment.User.Handle)
		}
		fmt.Fprintln(utils.GetOutputWriter())
		return nil
	},
}

var commentsDeleteCmd = &cobra.Command{
	Use:   "delete [file-key] [comment-id]",
	Short: "Delete a comment",
	Long:  "Delete a comment from a Figma file (only the author can delete)",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		fileKey := utils.ExtractFileKey(args[0])
		if err := validateFileKey(fileKey); err != nil {
			return err
		}

		commentID := args[1]
		if commentID == "" {
			return fmt.Errorf("comment ID cannot be empty")
		}

		client, err := getClient()
		if err != nil {
			return handleAPIError(err, "Failed to initialize API client")
		}

		err = utils.WithSpinner("Deleting comment", func() error {
			return client.DeleteComment(fileKey, commentID)
		})
		if err != nil {
			return handleAPIError(err, fmt.Sprintf("Failed to delete comment %s from file: %s", commentID, fileKey))
		}

		utils.Success(fmt.Sprintf("Comment %s deleted successfully", commentID))
		return nil
	},
}

func init() {
	commentsListCmd.Flags().BoolVar(&commentsAsMD, "as-md", false, "Return comments as markdown")
	addJSONFlag(commentsListCmd)

	commentsAddCmd.Flags().StringVarP(&commentsMessage, "message", "m", "", "Comment message (required)")
	commentsAddCmd.Flags().StringVar(&commentsNodeID, "node-id", "", "Node ID to attach comment to")
	commentsAddCmd.Flags().Float64Var(&commentsX, "x", 0, "X coordinate for comment position")
	commentsAddCmd.Flags().Float64Var(&commentsY, "y", 0, "Y coordinate for comment position")
	addJSONFlag(commentsAddCmd)

	commentsCmd.AddCommand(commentsListCmd)
	commentsCmd.AddCommand(commentsAddCmd)
	commentsCmd.AddCommand(commentsDeleteCmd)
	rootCmd.AddCommand(commentsCmd)
}
