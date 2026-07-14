package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestParseArgs(t *testing.T) {
	opts, err := parseArgs([]string{"jobs.jsonl", "--concurrency", "3", "--timeout", "2s", "--", "sh", "-c"})
	if err != nil {
		t.Fatal(err)
	}
	if opts.jobsPath != "jobs.jsonl" || opts.concurrency != 3 || opts.timeout != 2*time.Second {
		t.Fatalf("unexpected options: %+v", opts)
	}
	if len(opts.command) != 2 || opts.command[0] != "sh" {
		t.Fatalf("unexpected command: %v", opts.command)
	}
}

func TestParseArgsRequiresSeparator(t *testing.T) {
	if _, err := parseArgs([]string{"jobs.jsonl"}); err == nil {
		t.Fatal("expected error")
	}
}

func TestReadJobs(t *testing.T) {
	path := filepath.Join(t.TempDir(), "jobs.jsonl")
	content := "\n# comment\n{\"id\":\"a\",\"args\":[\"x\"]}\n{\"args\":[\"y\"]}\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	jobs, err := readJobs(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(jobs) != 2 {
		t.Fatalf("got %d jobs", len(jobs))
	}
	if jobs[0].ID != "a" || jobs[1].ID != "line-4" {
		t.Fatalf("unexpected ids: %q %q", jobs[0].ID, jobs[1].ID)
	}
}

func TestRunBatchKeepsOrder(t *testing.T) {
	jobs := []Job{{ID: "j1"}, {ID: "j2"}, {ID: "j3"}}
	opts := options{concurrency: 2, timeout: 2 * time.Second, command: []string{"sh", "-c", `printf "%s" "$BATCHRUN_JOB_ID"`}}
	var stdout, stderr bytes.Buffer
	results := runBatch(opts, jobs, &stdout, &stderr)
	if len(results) != 3 {
		t.Fatalf("got %d results", len(results))
	}
	for i, want := range []string{"j1", "j2", "j3"} {
		if results[i].ID != want {
			t.Fatalf("result %d id = %q", i, results[i].ID)
		}
		if results[i].ExitCode != 0 || results[i].Output != want {
			t.Fatalf("unexpected result: %+v", results[i])
		}
	}
	if !strings.Contains(stdout.String(), "j1 exit=0") {
		t.Fatalf("missing summary: %s", stdout.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("unexpected stderr: %s", stderr.String())
	}
}
