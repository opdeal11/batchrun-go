package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"
)

type options struct {
	jobsPath    string
	concurrency int
	timeout     time.Duration
	reportURL   string
	dryRun      bool
	command     []string
}

type Job struct {
	ID        string            `json:"id"`
	Args      []string          `json:"args,omitempty"`
	Env       map[string]string `json:"env,omitempty"`
	TimeoutMS int               `json:"timeout_ms,omitempty"`
}

type Result struct {
	ID         string `json:"id"`
	ExitCode   int    `json:"exit_code"`
	Output     string `json:"output,omitempty"`
	Err        string `json:"error,omitempty"`
	DurationMS int64  `json:"duration_ms"`
}

func readJobs(path string) ([]Job, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	var jobs []Job
	line := 0
	for scanner.Scan() {
		line++
		text := strings.TrimSpace(scanner.Text())
		if text == "" || strings.HasPrefix(text, "#") {
			continue
		}
		var job Job
		if err := json.Unmarshal([]byte(text), &job); err != nil {
			return nil, fmt.Errorf("line %d: %w", line, err)
		}
		if job.ID == "" {
			job.ID = fmt.Sprintf("line-%d", line)
		}
		jobs = append(jobs, job)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if len(jobs) == 0 {
		return nil, fmt.Errorf("no jobs in %s", path)
	}
	return jobs, nil
}

func runBatch(opts options, jobs []Job, stdout, stderr io.Writer) []Result {
	results := make([]Result, len(jobs))
	sem := make(chan struct{}, opts.concurrency)
	var wg sync.WaitGroup
	for i, job := range jobs {
		wg.Add(1)
		go func(i int, job Job) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			results[i] = runJob(context.Background(), job, opts)
		}(i, job)
	}
	wg.Wait()
	for _, res := range results {
		fmt.Fprintf(stdout, "%s exit=%d %dms\n", res.ID, res.ExitCode, res.DurationMS)
		if res.Err != "" {
			fmt.Fprintf(stderr, "%s: %s\n", res.ID, res.Err)
		}
	}
	return results
}

func runJob(parent context.Context, job Job, opts options) Result {
	start := time.Now()
	timeout := opts.timeout
	if job.TimeoutMS > 0 {
		timeout = time.Duration(job.TimeoutMS) * time.Millisecond
	}
	ctx, cancel := context.WithTimeout(parent, timeout)
	defer cancel()

	args := append([]string{}, opts.command[1:]...)
	args = append(args, job.Args...)
	cmd := exec.CommandContext(ctx, opts.command[0], args...)
	cmd.Env = append(os.Environ(), "BATCHRUN_JOB_ID="+job.ID)
	for key, value := range job.Env {
		cmd.Env = append(cmd.Env, key+"="+value)
	}
	var out strings.Builder
	cmd.Stdout = &out
	cmd.Stderr = &out

	res := Result{ID: job.ID}
	err := cmd.Run()
	res.DurationMS = time.Since(start).Milliseconds()
	res.Output = strings.TrimSpace(out.String())
	if err == nil {
		return res
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		res.ExitCode = exitErr.ExitCode()
	} else {
		res.ExitCode = -1
	}
	res.Err = err.Error()
	return res
}
