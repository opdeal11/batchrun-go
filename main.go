package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	opts, err := parseArgs(args)
	if err != nil {
		fmt.Fprintf(stderr, "batchrun: %v\n", err)
		return 2
	}
	jobs, err := readJobs(opts.jobsPath)
	if err != nil {
		fmt.Fprintf(stderr, "batchrun: %v\n", err)
		return 1
	}
	if opts.dryRun {
		for _, job := range jobs {
			parts := append([]string{}, opts.command...)
			parts = append(parts, job.Args...)
			fmt.Fprintln(stdout, strings.Join(parts, " "))
		}
		return 0
	}
	results := runBatch(opts, jobs, stdout, stderr)
	failed := 0
	for _, res := range results {
		if res.Err != "" || res.ExitCode != 0 {
			failed++
		}
	}
	if opts.reportURL != "" {
		if err := postReport(opts.reportURL, results, opts.timeout); err != nil {
			fmt.Fprintf(stderr, "batchrun: report: %v\n", err)
			return 1
		}
	}
	if failed > 0 {
		return 1
	}
	return 0
}

func parseArgs(args []string) (options, error) {
	var opts options
	opts.concurrency = 1
	opts.timeout = 30 * time.Second
	sep := -1
	for i, arg := range args {
		if arg == "--" {
			sep = i
			break
		}
	}
	if sep < 0 {
		return opts, fmt.Errorf("missing -- before command")
	}
	if sep == len(args)-1 {
		return opts, fmt.Errorf("missing command after --")
	}
	opts.command = args[sep+1:]
	var positionals []string
	for i := 0; i < sep; i++ {
		arg := args[i]
		switch {
		case arg == "--concurrency":
			i++
			if i >= sep {
				return opts, fmt.Errorf("--concurrency needs a value")
			}
			n, err := strconv.Atoi(args[i])
			if err != nil || n < 1 {
				return opts, fmt.Errorf("--concurrency must be a positive integer")
			}
			opts.concurrency = n
		case strings.HasPrefix(arg, "--concurrency="):
			n, err := strconv.Atoi(strings.TrimPrefix(arg, "--concurrency="))
			if err != nil || n < 1 {
				return opts, fmt.Errorf("--concurrency must be a positive integer")
			}
			opts.concurrency = n
		case arg == "--timeout":
			i++
			if i >= sep {
				return opts, fmt.Errorf("--timeout needs a value")
			}
			d, err := time.ParseDuration(args[i])
			if err != nil || d <= 0 {
				return opts, fmt.Errorf("--timeout must be a positive duration")
			}
			opts.timeout = d
		case strings.HasPrefix(arg, "--timeout="):
			d, err := time.ParseDuration(strings.TrimPrefix(arg, "--timeout="))
			if err != nil || d <= 0 {
				return opts, fmt.Errorf("--timeout must be a positive duration")
			}
			opts.timeout = d
		case arg == "--report-url":
			i++
			if i >= sep {
				return opts, fmt.Errorf("--report-url needs a value")
			}
			opts.reportURL = args[i]
		case strings.HasPrefix(arg, "--report-url="):
			opts.reportURL = strings.TrimPrefix(arg, "--report-url=")
		case arg == "--dry-run":
			opts.dryRun = true
		case strings.HasPrefix(arg, "-"):
			return opts, fmt.Errorf("unknown flag %s", arg)
		default:
			positionals = append(positionals, arg)
		}
	}
	if len(positionals) != 1 {
		return opts, fmt.Errorf("expected one jobs file, got %d", len(positionals))
	}
	opts.jobsPath = positionals[0]
	return opts, nil
}

type report struct {
	Jobs    int      `json:"jobs"`
	Failed  int      `json:"failed"`
	Results []Result `json:"results"`
}

func postReport(url string, results []Result, timeout time.Duration) error {
	payload := report{Jobs: len(results), Results: results}
	for _, res := range results {
		if res.Err != "" || res.ExitCode != 0 {
			payload.Failed++
		}
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{Timeout: timeout}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("unexpected status %s", resp.Status)
	}
	return nil
}
