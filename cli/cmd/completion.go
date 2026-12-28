package cmd

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/JacobEscoto/lazycanvas/internal/cache"
	"github.com/JacobEscoto/lazycanvas/internal/canvas"
	"github.com/JacobEscoto/lazycanvas/internal/config"
	"github.com/spf13/cobra"
)

var completionSanitizer = strings.NewReplacer("\t", " ", "\r", " ", "\n", " ")

var completionCmd = &cobra.Command{
	Use:   "completion [bash|zsh|fish|powershell]",
	Short: "Generate shell completion script",
	Long: `Generate the autocompletion script for lzc for the specified shell.

Fish:
	lzc completion fish > ~/.config/fish/completions/lzc.fish

Bash:
	source <(lzc completion bash)
	# Or persist for your user:
	lzc completion bash > ~/.local/share/bash-completion/completions/lzc

Zsh:
	lzc completion zsh > "${fpath[1]}/_lzc"

Powershell:
	lzc completion powershell | Out-String | Invoke-Expression`,
	DisableFlagsInUseLine: true,
	ValidArgs:             []string{"bash", "zsh", "fish", "powershell"},
	Args:                  cobra.MatchAll(cobra.ExactArgs(1), cobra.OnlyValidArgs),
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()
		switch args[0] {
		case "bash":
			return cmd.Root().GenBashCompletionV2(out, true)
		case "zsh":
			return cmd.Root().GenZshCompletion(out)
		case "fish":
			return cmd.Root().GenFishCompletion(out, true)
		case "powershell":
			return cmd.Root().GenPowerShellCompletionWithDesc(out)
		default:
			return fmt.Errorf("unsupported shell %q", args[0])
		}
	},
}

func loadCacheOnlyClient() *canvas.CachedClient {
	exists, err := config.HasConfig()
	if err != nil || !exists {
		return nil
	}

	cfg, err := config.Load()
	if err != nil {
		return nil
	}
	store, err := cache.New(cfg.InstituteURL)
	if err != nil {
		return nil
	}
	return canvas.NewCachedClient(nil, store)
}

func sanitizeCompletionDesc(text string) string {
	return strings.TrimSpace(completionSanitizer.Replace(text))
}

// completeCourseIDs suggests cached course IDs with course names as descriptions.
func completeCourseIDs(_ *cobra.Command, _ []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	client := loadCacheOnlyClient()
	if client == nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	courses, err := client.PeekCourses()
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	suggestions := make([]string, 0, len(courses))
	for _, c := range courses {
		if c == nil {
			continue
		}
		idStr := strconv.FormatInt(c.ID, 10)
		if toComplete != "" && !strings.HasPrefix(idStr, toComplete) {
			continue
		}
		desc := sanitizeCompletionDesc(c.Name)
		if desc != "" {
			suggestions = append(suggestions, fmt.Sprintf("%s\t%s", idStr, desc))
		} else {
			suggestions = append(suggestions, idStr)
		}
	}
	return suggestions, cobra.ShellCompDirectiveNoFileComp
}

// completeCourseArg suggests a single cached course ID positional argument.
func completeCourseArg(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	if len(args) > 0 {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	return completeCourseIDs(cmd, args, toComplete)
}

// completeAssignmentIDs suggests cached assignment IDs when --course-id is set.
func completeAssignmentIDs(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	if len(args) > 0 {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	courseID, err := cmd.Flags().GetInt64("course-id")
	if err != nil || courseID <= 0 {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	client := loadCacheOnlyClient()
	if client == nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	assignments, err := client.PeekAssignments(courseID)
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	suggestions := make([]string, 0, len(assignments))
	for _, a := range assignments {
		if a == nil {
			continue
		}
		idStr := strconv.FormatInt(a.ID, 10)
		if toComplete != "" && !strings.HasPrefix(idStr, toComplete) {
			continue
		}
		desc := sanitizeCompletionDesc(a.Name)
		if desc != "" {
			suggestions = append(suggestions, fmt.Sprintf("%s\t%s", idStr, desc))
		} else {
			suggestions = append(suggestions, idStr)
		}
	}
	return suggestions, cobra.ShellCompDirectiveNoFileComp
}

func completeInboxTypes(_ *cobra.Command, _ []string, _ string) ([]string, cobra.ShellCompDirective) {
	return []string{
		"graded\tGraded submissions",
		"announcements\tCourse announcements",
		"upcoming\tUpcoming events and due dates",
		"message\tInbox messages and conversations",
		"discussion\tCourse discussions",
	}, cobra.ShellCompDirectiveNoFileComp
}

func init() {
	rootCmd.CompletionOptions.DisableDefaultCmd = true
	rootCmd.AddCommand(completionCmd)
}
