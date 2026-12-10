package main

import "testing"

func TestParseArgsDryRun(t *testing.T) {
	opts, err := parseArgs([]string{"--dry-run", "jobs.jsonl", "--", "echo", "ok"})
	if err != nil {
		t.Fatal(err)
	}
	if !opts.dryRun || opts.jobsPath != "jobs.jsonl" {
		t.Fatalf("unexpected options: %+v", opts)
	}
	if len(opts.command) != 2 || opts.command[1] != "ok" {
		t.Fatalf("unexpected command: %v", opts.command)
	}
}
