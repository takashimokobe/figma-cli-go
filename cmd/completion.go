package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var completionCmd = &cobra.Command{
	Use:   "completion [bash|zsh|fish|powershell]",
	Short: "Generate shell completion script",
	Long: `Generate shell completion script for fig.

To load completions in your current shell session:
  Bash:   source <(fig completion bash)
  Zsh:    source <(fig completion zsh)
  Fish:   fig completion fish | source

To load completions for every new session, add the above command to your shell's
configuration file (e.g., ~/.bashrc, ~/.zshrc, ~/.config/fish/config.fish).

EXAMPLES
  # Generate bash completion
  fig completion bash > /etc/bash_completion.d/fig
  
  # Generate zsh completion
  fig completion zsh > "${fpath[1]}/_fig"
  
  # Generate fish completion
  fig completion fish > ~/.config/fish/completions/fig.fish`,
	Example: `  fig completion bash
  fig completion zsh
  fig completion fish`,
	DisableFlagsInUseLine: true,
	ValidArgs:             []string{"bash", "zsh", "fish", "powershell"},
	Args:                  cobra.ExactValidArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		switch args[0] {
		case "bash":
			if err := cmd.Root().GenBashCompletion(os.Stdout); err != nil {
				fmt.Fprintf(os.Stderr, "Error generating bash completion: %v\n", err)
				os.Exit(1)
			}
		case "zsh":
			if err := cmd.Root().GenZshCompletion(os.Stdout); err != nil {
				fmt.Fprintf(os.Stderr, "Error generating zsh completion: %v\n", err)
				os.Exit(1)
			}
		case "fish":
			if err := cmd.Root().GenFishCompletion(os.Stdout, true); err != nil {
				fmt.Fprintf(os.Stderr, "Error generating fish completion: %v\n", err)
				os.Exit(1)
			}
		case "powershell":
			if err := cmd.Root().GenPowerShellCompletion(os.Stdout); err != nil {
				fmt.Fprintf(os.Stderr, "Error generating powershell completion: %v\n", err)
				os.Exit(1)
			}
		}
	},
}

func init() {
	rootCmd.AddCommand(completionCmd)
}
