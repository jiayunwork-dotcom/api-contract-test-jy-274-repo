package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"

	"api-contract-test/internal/diff"
	"api-contract-test/internal/report"
	"api-contract-test/internal/spec"
)

func usage(w io.Writer) {
	fmt.Fprintln(w, "usage:")
	fmt.Fprintln(w, "  api-contract-test check --spec spec.json --response resp.json [--status N] [--format text|json]")
	fmt.Fprintln(w, "  api-contract-test diff  --base base.json --cur cur.json [--format text|json]")
}

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

// run 是可测试的入口。
func run(args []string, stdin io.Reader, stdout, stderr io.Writer) error {
	if len(args) < 1 {
		usage(stderr)
		return fmt.Errorf("missing command")
	}
	switch args[0] {
	case "check":
		return cmdCheck(args[1:], stdout, stderr)
	case "diff":
		return cmdDiff(args[1:], stdout, stderr)
	default:
		usage(stderr)
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func cmdCheck(args []string, stdout, stderr io.Writer) error {
	var specPath, respPath, format string
	status := 0
	hasStatus := false
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--spec":
			if i+1 < len(args) {
				specPath = args[i+1]
				i++
			}
		case "--response":
			if i+1 < len(args) {
				respPath = args[i+1]
				i++
			}
		case "--status":
			if i+1 < len(args) {
				n, err := strconv.Atoi(args[i+1])
				if err != nil {
					return fmt.Errorf("invalid --status %q: %w", args[i+1], err)
				}
				status = n
				hasStatus = true
				i++
			}
		case "--format":
			if i+1 < len(args) {
				format = args[i+1]
				i++
			}
		}
	}
	if specPath == "" || respPath == "" {
		usage(stderr)
		return fmt.Errorf("check requires --spec and --response")
	}
	specData, err := os.ReadFile(specPath)
	if err != nil {
		return fmt.Errorf("read spec: %w", err)
	}
	sp, err := spec.ParseSpecJSON(specData)
	if err != nil {
		return err
	}
	respData, err := os.ReadFile(respPath)
	if err != nil {
		return fmt.Errorf("read response: %w", err)
	}
	var body map[string]any
	if err := json.Unmarshal(respData, &body); err != nil {
		return fmt.Errorf("invalid response json: %w", err)
	}
	if hasStatus {
		sp.Status = status
	}
	violations := sp.CheckResponse(sp.Status, body)
	sum := &report.Summary{
		Kind:   "contract",
		Passed: len(violations) == 0,
		Total:  len(sp.Fields),
		Issues: len(violations),
		Detail: violations,
	}
	return emit(sum, format, stdout)
}

func cmdDiff(args []string, stdout, stderr io.Writer) error {
	var basePath, curPath, format string
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--base":
			if i+1 < len(args) {
				basePath = args[i+1]
				i++
			}
		case "--cur":
			if i+1 < len(args) {
				curPath = args[i+1]
				i++
			}
		case "--format":
			if i+1 < len(args) {
				format = args[i+1]
				i++
			}
		}
	}
	if basePath == "" || curPath == "" {
		usage(stderr)
		return fmt.Errorf("diff requires --base and --cur")
	}
	baseData, err := os.ReadFile(basePath)
	if err != nil {
		return fmt.Errorf("read base: %w", err)
	}
	curData, err := os.ReadFile(curPath)
	if err != nil {
		return fmt.Errorf("read cur: %w", err)
	}
	var base, cur map[string]any
	if err := json.Unmarshal(baseData, &base); err != nil {
		return fmt.Errorf("invalid base json: %w", err)
	}
	if err := json.Unmarshal(curData, &cur); err != nil {
		return fmt.Errorf("invalid cur json: %w", err)
	}
	changes := diff.Diff(base, cur)
	sum := &report.Summary{
		Kind:   "diff",
		Passed: len(changes) == 0,
		Total:  len(cur),
		Issues: len(changes),
		Detail: changes,
	}
	return emit(sum, format, stdout)
}

func emit(sum *report.Summary, format string, stdout io.Writer) error {
	if format == "json" {
		return sum.RenderJSON(stdout)
	}
	sum.RenderText(stdout)
	if !sum.Passed {
		b, _ := json.MarshalIndent(sum.Detail, "", "  ")
		fmt.Fprintln(stdout, string(b))
	}
	return nil
}
