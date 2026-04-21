# 🤖 ai-referee

> QA automation for AI-generated ("vibe-coded") web apps.

[![CI](https://github.com/pixel-dev/ai-referee/actions/workflows/ci.yml/badge.svg)](https://github.com/pixel-dev/ai-referee/actions/workflows/ci.yml)
[![Go 1.22](https://img.shields.io/badge/go-1.22-blue)](https://go.dev)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

---

## The Problem

AI-assisted ("vibe") coding tools can ship a working-looking UI in minutes. But
**working-looking is not the same as working**. Forms break, redirects vanish,
text changes, and there's no test suite to catch any of it.

**ai-referee** fills that gap. Write a YAML file describing what a real user
would do, point it at any URL, and get an instant pass/fail report — no test
framework, no boilerplate, no Node.js ecosystem required.

---

## Features

- **YAML-first** — describe flows in plain, readable YAML
- **Real browser** — headless Chromium via [go-rod](https://github.com/go-rod/rod); no WebDriver hassle
- **Auto screenshots** — captures the browser on every step failure and embeds them in the HTML report
- **Rich reports** — colourful terminal summary + machine-readable JSON + styled HTML
- **CI-ready** — single static binary, exits 1 on failure, works with any CI runner
- **Headed mode** — `--headed` flag to watch the browser while debugging

---

## Installation

### From source (requires Go 1.22+)

```bash
git clone https://github.com/pixel-dev/ai-referee
cd ai-referee
go install .
```

### go install

```bash
go install github.com/pixel-dev/ai-referee@latest
```

> **Prerequisite:** Chromium or Google Chrome must be installed, or go-rod will
> download a browser automatically on first run.

---

## Quick Start

**1. Write a flow file** (`login-flow.yaml`):

```yaml
name: "Login Flow"
description: "Verifies users can log in and reach the dashboard"
baseUrl: "https://myapp.example.com"
timeout: 30
steps:
  - action: navigate
    url: "https://myapp.example.com/login"
  - action: fill
    selector: "input[name=email]"
    value: "user@example.com"
  - action: fill
    selector: "input[name=password]"
    value: "hunter2"
  - action: click
    selector: "button[type=submit]"
  - action: assert_url
    contains: "/dashboard"
  - action: assert_visible
    selector: ".user-avatar"
  - action: assert_text
    selector: "h1"
    contains: "Welcome"
```

**2. Run it:**

```bash
ai-referee run login-flow.yaml
```

**3. Generate reports:**

```bash
ai-referee run login-flow.yaml --output ./reports
```

Writes `reports/report-<timestamp>.json` and `reports/report-<timestamp>.html`.

**4. Debug with a visible browser:**

```bash
ai-referee run login-flow.yaml --headed
```

---

## YAML Reference

### Top-level fields

| Field         | Type   | Default | Description                              |
|---------------|--------|---------|------------------------------------------|
| `name`        | string | —       | Human-readable flow name (required)      |
| `description` | string | —       | Optional description                     |
| `baseUrl`     | string | —       | Base URL (documentation only)            |
| `timeout`     | int    | 30      | Per-page timeout in seconds              |
| `steps`       | list   | —       | Ordered list of steps (required)         |

### Step actions

| Action           | Fields                     | Description                                |
|------------------|----------------------------|--------------------------------------------|
| `navigate`       | `url`                      | Navigate to URL and wait for page load     |
| `click`          | `selector`                 | Click a CSS-selected element               |
| `fill`           | `selector`, `value`        | Clear and type into an input               |
| `type`           | `selector`, `value`        | Type into an input (no clear)              |
| `assert_url`     | `contains`                 | Assert the current URL contains a string  |
| `assert_visible` | `selector`                 | Assert an element is visible on the page   |
| `assert_text`    | `selector`, `contains`     | Assert element text contains a string      |
| `screenshot`     | —                          | Capture a screenshot (always passes)       |

All steps accept an optional `label` field for a human-readable name in reports.

---

## CLI Reference

```
ai-referee run <flow.yaml> [flags]

Flags:
  --headed          Show browser window (non-headless mode)
  --output string   Directory to write JSON and HTML reports

ai-referee version
```

Exit code is `0` on all steps passing, `1` on any failure.

---

## CI Integration

### GitHub Actions

```yaml
- name: Set up Go
  uses: actions/setup-go@v5
  with:
    go-version: "1.22"

- name: Build ai-referee
  run: go install github.com/pixel-dev/ai-referee@latest

- name: Run QA flows
  run: ai-referee run examples/signup-flow.yaml --output ./reports

- name: Upload reports
  if: always()
  uses: actions/upload-artifact@v4
  with:
    name: ai-referee-reports
    path: reports/
```

See [`.github/workflows/ci.yml`](.github/workflows/ci.yml) for the full example.

---

## Example Output

```
▶  Running flow: Signup Flow
   Tests the user signup flow end to end

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
  ai-referee — Signup Flow
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

  ✔  #1 navigate             (312ms)
  ✔  #2 fill                 (48ms)
  ✔  #3 fill                 (31ms)
  ✔  #4 click                (203ms)
  ✔  #5 assert_url           (2ms)
  ✔  #6 assert_visible       (15ms)
  ✔  #7 assert_text          (8ms)

  Result:  PASS
  Steps:   7/7 passed
  Time:    619ms
```

---

## Project Structure

```
.
├── cmd/            # Cobra CLI commands
├── internal/
│   ├── flow/       # YAML types and loader
│   ├── runner/     # Headless browser execution engine
│   └── report/     # Terminal, JSON, and HTML reporters
├── examples/       # Example flow files
└── main.go
```

---

## License

MIT — see [LICENSE](LICENSE).
