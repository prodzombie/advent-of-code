package day04

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestDay4Runner(t *testing.T) {
	input := filepath.Join(t.TempDir(), "input.txt")
	if err := os.WriteFile(input, nil, 0600); err != nil {
		t.Fatal(err)
	}
	output, err := exec.Command("go", "run", "..", "-day", "4", input).CombinedOutput()
	if err == nil || !strings.HasPrefix(string(output), "Day 4 is not implemented\n") {
		t.Fatalf("expected Day 4 stub diagnostic, got %q (err %v)", output, err)
	}
}
