package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/pixel-dev/ai-referee/internal/flow"
	"github.com/pixel-dev/ai-referee/internal/report"
	"github.com/pixel-dev/ai-referee/internal/runner"
	"github.com/spf13/cobra"
)

const version = "0.1.0"

var rootCmd = &cobra.Command{
	Use:   "ai-referee",
	Short: "QA flows for AI-generated web apps",
	Long: `ai-referee runs YAML-defined user flows against a web app using a headless
browser and reports pass/fail results — perfect for validating "vibe-coded" apps.`,
}

// Execute is the entry point called from main.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.AddCommand(runCmd)
	rootCmd.AddCommand(versionCmd)
}

// ── run command ──────────────────────────────────────────────────────────────

var (
	runHeaded bool
	runOutput string
)

var runCmd = &cobra.Command{
	Use:   "run <flow.yaml>",
	Short: "Execute a flow and report results",
	Args:  cobra.ExactArgs(1),
	RunE:  runFlow,
}

func init() {
	runCmd.Flags().BoolVar(&runHeaded, "headed", false, "show browser window (non-headless)")
	runCmd.Flags().StringVar(&runOutput, "output", "", "directory to write JSON and HTML reports (optional)")
}

func runFlow(cmd *cobra.Command, args []string) error {
	flowPath := args[0]

	f, err := flow.Load(flowPath)
	if err != nil {
		return fmt.Errorf("loading flow: %w", err)
	}

	r := runner.New(runHeaded)

	if runOutput != "" {
		r.ScreenshotDir = filepath.Join(runOutput, "screenshots")
	}

	fmt.Printf("▶  Running flow: %s\n", f.Name)
	if f.Description != "" {
		fmt.Printf("   %s\n", f.Description)
	}

	result, err := r.Run(f)
	if err != nil {
		return fmt.Errorf("running flow: %w", err)
	}

	report.PrintSummary(result)

	if runOutput != "" {
		if err := os.MkdirAll(runOutput, 0o755); err != nil {
			return fmt.Errorf("creating output dir: %w", err)
		}
		stamp := time.Now().Format("20060102-150405")

		jsonPath := filepath.Join(runOutput, fmt.Sprintf("report-%s.json", stamp))
		if err := report.WriteJSON(result, jsonPath); err != nil {
			fmt.Fprintf(os.Stderr, "warning: %v\n", err)
		} else {
			fmt.Printf("  📄 JSON: %s\n", jsonPath)
		}

		htmlPath := filepath.Join(runOutput, fmt.Sprintf("report-%s.html", stamp))
		if err := report.WriteHTML(result, htmlPath); err != nil {
			fmt.Fprintf(os.Stderr, "warning: %v\n", err)
		} else {
			fmt.Printf("  🌐 HTML: %s\n", htmlPath)
		}
	}

	if !result.Passed {
		os.Exit(1)
	}
	return nil
}

// ── version command ──────────────────────────────────────────────────────────

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print the version of ai-referee",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("ai-referee v%s\n", version)
	},
}
