package runner

import (
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
	"github.com/go-rod/rod/lib/proto"
	"github.com/pixel-dev/ai-referee/internal/flow"
)

// StepResult holds the outcome of a single flow step.
type StepResult struct {
	StepIndex  int    `json:"stepIndex"`
	Action     string `json:"action"`
	Label      string `json:"label,omitempty"`
	Passed     bool   `json:"passed"`
	Error      string `json:"error,omitempty"`
	Screenshot string `json:"screenshot,omitempty"` // base64-encoded PNG
	DurationMs int64  `json:"durationMs"`
}

// Result is the overall outcome of running a flow.
type Result struct {
	FlowName  string       `json:"flowName"`
	Passed    bool         `json:"passed"`
	Steps     []StepResult `json:"steps"`
	TotalMs   int64        `json:"totalMs"`
	StartedAt time.Time    `json:"startedAt"`
}

// Runner launches a headless browser and executes flow steps.
type Runner struct {
	Headed        bool
	ScreenshotDir string
}

// New creates a Runner. Pass headed=true to show the browser window.
func New(headed bool) *Runner {
	return &Runner{Headed: headed}
}

// Run executes all steps in the given flow and returns the aggregated Result.
func (r *Runner) Run(f *flow.Flow) (*Result, error) {
	result := &Result{
		FlowName:  f.Name,
		StartedAt: time.Now(),
		Passed:    true,
	}

	// Build the browser launcher.
	l := launcher.New().
		Headless(!r.Headed).
		Set("no-sandbox", "").
		Set("disable-dev-shm-usage", "")

	url, err := l.Launch()
	if err != nil {
		return nil, fmt.Errorf("launching browser: %w", err)
	}

	browser := rod.New().ControlURL(url)
	if err := browser.Connect(); err != nil {
		return nil, fmt.Errorf("connecting to browser: %w", err)
	}
	defer browser.MustClose()

	timeout := time.Duration(f.Timeout) * time.Second
	page, err := browser.Page(proto.TargetCreateTarget{URL: "about:blank"})
	if err != nil {
		return nil, fmt.Errorf("opening page: %w", err)
	}
	page = page.Timeout(timeout)

	for i, step := range f.Steps {
		sr := r.runStep(page, i, step)
		result.Steps = append(result.Steps, sr)
		if !sr.Passed {
			result.Passed = false
			// Take a failure screenshot if we don't already have one for this step.
			if sr.Screenshot == "" {
				failShot := r.captureScreenshot(page, fmt.Sprintf("fail-step-%d", i))
				result.Steps[len(result.Steps)-1].Screenshot = failShot
			}
		}
	}

	result.TotalMs = time.Since(result.StartedAt).Milliseconds()
	return result, nil
}

func (r *Runner) runStep(page *rod.Page, idx int, step flow.Step) StepResult {
	start := time.Now()
	label := step.Label
	if label == "" {
		label = step.Action
	}

	sr := StepResult{
		StepIndex: idx,
		Action:    step.Action,
		Label:     label,
	}

	var runErr error

	switch step.Action {
	case "navigate":
		runErr = rod.Try(func() {
			page.MustNavigate(step.URL).MustWaitLoad()
		})

	case "click":
		runErr = rod.Try(func() {
			page.MustElement(step.Selector).MustClick()
		})

	case "fill":
		runErr = rod.Try(func() {
			el := page.MustElement(step.Selector)
			el.MustSelectAllText().MustInput(step.Value)
		})

	case "type":
		runErr = rod.Try(func() {
			el := page.MustElement(step.Selector)
			el.MustInput(step.Value)
		})

	case "assert_url":
		runErr = rod.Try(func() {
			info, err := page.Info()
			if err != nil {
				panic(err)
			}
			if !strings.Contains(info.URL, step.Contains) {
				panic(fmt.Sprintf("URL %q does not contain %q", info.URL, step.Contains))
			}
		})

	case "assert_visible":
		runErr = rod.Try(func() {
			el := page.MustElement(step.Selector)
			visible, err := el.Visible()
			if err != nil {
				panic(err)
			}
			if !visible {
				panic(fmt.Sprintf("element %q is not visible", step.Selector))
			}
		})

	case "assert_text":
		runErr = rod.Try(func() {
			el := page.MustElement(step.Selector)
			text := el.MustText()
			if !strings.Contains(text, step.Contains) {
				panic(fmt.Sprintf("element %q text %q does not contain %q", step.Selector, text, step.Contains))
			}
		})

	case "screenshot":
		shot := r.captureScreenshot(page, fmt.Sprintf("step-%d", idx))
		sr.Screenshot = shot
		sr.Passed = true
		sr.DurationMs = time.Since(start).Milliseconds()
		return sr

	default:
		runErr = fmt.Errorf("unknown action: %q", step.Action)
	}

	sr.DurationMs = time.Since(start).Milliseconds()
	if runErr != nil {
		sr.Passed = false
		sr.Error = runErr.Error()
	} else {
		sr.Passed = true
	}
	return sr
}

// captureScreenshot takes a screenshot of the current page and returns it as a
// base64-encoded PNG string. It also optionally saves it to ScreenshotDir.
func (r *Runner) captureScreenshot(page *rod.Page, name string) string {
	var data []byte
	err := rod.Try(func() {
		data = page.MustScreenshot("")
	})
	if err != nil || len(data) == 0 {
		return ""
	}

	if r.ScreenshotDir != "" {
		_ = os.MkdirAll(r.ScreenshotDir, 0o755)
		path := filepath.Join(r.ScreenshotDir, name+".png")
		_ = os.WriteFile(path, data, 0o644)
	}

	return base64.StdEncoding.EncodeToString(data)
}
