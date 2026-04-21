package report

import (
	"encoding/json"
	"fmt"
	"html"
	"os"
	"strings"
	"time"

	"github.com/pixel-dev/ai-referee/internal/runner"
)

// ANSI colour codes for terminal output.
const (
	colorReset  = "\033[0m"
	colorRed    = "\033[31m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorCyan   = "\033[36m"
	colorBold   = "\033[1m"
)

// WriteJSON serialises result to a JSON file at path.
func WriteJSON(result *runner.Result, path string) error {
	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return fmt.Errorf("marshalling JSON: %w", err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("writing JSON report: %w", err)
	}
	return nil
}

// WriteHTML writes a styled HTML report to path, embedding screenshots inline.
func WriteHTML(result *runner.Result, path string) error {
	var sb strings.Builder

	passedSteps := 0
	for _, s := range result.Steps {
		if s.Passed {
			passedSteps++
		}
	}
	totalSteps := len(result.Steps)

	overallBadge := `<span class="badge pass">PASS</span>`
	if !result.Passed {
		overallBadge = `<span class="badge fail">FAIL</span>`
	}

	sb.WriteString(`<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="UTF-8"/>
<meta name="viewport" content="width=device-width, initial-scale=1"/>
<title>ai-referee — ` + html.EscapeString(result.FlowName) + `</title>
<style>
  *{box-sizing:border-box;margin:0;padding:0}
  body{font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,sans-serif;background:#f5f7fa;color:#222;padding:2rem}
  h1{font-size:1.6rem;margin-bottom:.25rem}
  .meta{color:#666;font-size:.85rem;margin-bottom:1.5rem}
  .summary{display:flex;gap:1rem;flex-wrap:wrap;margin-bottom:2rem}
  .stat{background:#fff;border-radius:8px;padding:1rem 1.5rem;box-shadow:0 1px 3px rgba(0,0,0,.1)}
  .stat .num{font-size:2rem;font-weight:700}
  .stat .lbl{font-size:.75rem;color:#666;text-transform:uppercase;letter-spacing:.05em}
  .badge{display:inline-block;padding:.2em .6em;border-radius:4px;font-weight:700;font-size:.8rem;letter-spacing:.05em}
  .badge.pass{background:#d1fae5;color:#065f46}
  .badge.fail{background:#fee2e2;color:#991b1b}
  .steps{display:flex;flex-direction:column;gap:.75rem}
  .step{background:#fff;border-radius:8px;padding:1rem 1.25rem;box-shadow:0 1px 3px rgba(0,0,0,.1);border-left:4px solid #ccc}
  .step.passed{border-left-color:#10b981}
  .step.failed{border-left-color:#ef4444}
  .step-header{display:flex;align-items:center;gap:.75rem}
  .step-index{font-size:.75rem;color:#aaa;min-width:2rem}
  .step-label{font-weight:600;flex:1}
  .step-dur{font-size:.75rem;color:#999}
  .step-error{margin-top:.5rem;font-size:.85rem;color:#dc2626;background:#fef2f2;border-radius:4px;padding:.5rem .75rem;font-family:monospace}
  .step-screenshot{margin-top:.75rem}
  .step-screenshot img{max-width:100%;border:1px solid #e5e7eb;border-radius:6px;max-height:320px}
  details summary{cursor:pointer;font-size:.8rem;color:#6366f1;margin-top:.5rem}
</style>
</head>
<body>
`)

	sb.WriteString(fmt.Sprintf(`<h1>ai-referee &mdash; %s %s</h1>
<p class="meta">Started: %s &bull; Duration: %dms</p>
<div class="summary">
  <div class="stat"><div class="num">%d/%d</div><div class="lbl">Steps Passed</div></div>
  <div class="stat"><div class="num">%dms</div><div class="lbl">Total Time</div></div>
  <div class="stat"><div class="num">%s</div><div class="lbl">Result</div></div>
</div>
<div class="steps">
`,
		html.EscapeString(result.FlowName),
		overallBadge,
		result.StartedAt.Format(time.RFC1123),
		result.TotalMs,
		passedSteps, totalSteps,
		result.TotalMs,
		overallBadge,
	))

	for _, step := range result.Steps {
		cls := "passed"
		badge := `<span class="badge pass">PASS</span>`
		if !step.Passed {
			cls = "failed"
			badge = `<span class="badge fail">FAIL</span>`
		}
		label := html.EscapeString(step.Label)
		if label == "" {
			label = html.EscapeString(step.Action)
		}

		sb.WriteString(fmt.Sprintf(`<div class="step %s">
  <div class="step-header">
    <span class="step-index">#%d</span>
    <span class="step-label">%s</span>
    %s
    <span class="step-dur">%dms</span>
  </div>
`, cls, step.StepIndex+1, label, badge, step.DurationMs))

		if step.Error != "" {
			sb.WriteString(fmt.Sprintf(`  <div class="step-error">%s</div>`, html.EscapeString(step.Error)))
		}

		if step.Screenshot != "" {
			sb.WriteString(`  <details><summary>Screenshot</summary>
  <div class="step-screenshot"><img src="data:image/png;base64,` + step.Screenshot + `" alt="screenshot"/></div>
  </details>`)
		}

		sb.WriteString("</div>\n")
	}

	sb.WriteString("</div>\n</body>\n</html>\n")

	if err := os.WriteFile(path, []byte(sb.String()), 0o644); err != nil {
		return fmt.Errorf("writing HTML report: %w", err)
	}
	return nil
}

// PrintSummary prints a colourful step-by-step summary to stdout.
func PrintSummary(result *runner.Result) {
	overallColour := colorGreen
	overallWord := "PASS"
	if !result.Passed {
		overallColour = colorRed
		overallWord = "FAIL"
	}

	passed := 0
	for _, s := range result.Steps {
		if s.Passed {
			passed++
		}
	}

	fmt.Printf("\n%s%s━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━%s\n", colorBold, colorCyan, colorReset)
	fmt.Printf("%s%s  ai-referee%s — %s\n", colorBold, colorCyan, colorReset, result.FlowName)
	fmt.Printf("%s%s━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━%s\n\n", colorBold, colorCyan, colorReset)

	for _, step := range result.Steps {
		icon := colorGreen + "✔" + colorReset
		if !step.Passed {
			icon = colorRed + "✘" + colorReset
		}
		label := step.Label
		if label == "" {
			label = step.Action
		}
		fmt.Printf("  %s  %s#%d%s %-20s %s(%dms)%s\n",
			icon,
			colorYellow, step.StepIndex+1, colorReset,
			label,
			colorCyan, step.DurationMs, colorReset,
		)
		if step.Error != "" {
			fmt.Printf("       %s↳ %s%s\n", colorRed, step.Error, colorReset)
		}
	}

	fmt.Printf("\n  %sResult:%s  %s%s %s%s\n", colorBold, colorReset, colorBold, overallColour, overallWord, colorReset)
	fmt.Printf("  %sSteps:%s   %d/%d passed\n", colorBold, colorReset, passed, len(result.Steps))
	fmt.Printf("  %sTime:%s    %dms\n\n", colorBold, colorReset, result.TotalMs)
}
