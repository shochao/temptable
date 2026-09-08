package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunDefault(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run(nil, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("run exit = %d, stderr = %q", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "      0        32.0") {
		t.Fatalf("missing first row: %q", stdout.String())
	}
	if !strings.Contains(stdout.String(), "    100       212.0") {
		t.Fatalf("missing last row: %q", stdout.String())
	}
}

func TestRunInvalidStep(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"--step", "0"}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("run exit = %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), "step must be positive") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

func TestRunUnexpectedArgument(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"extra"}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("run exit = %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "unexpected arguments") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}
