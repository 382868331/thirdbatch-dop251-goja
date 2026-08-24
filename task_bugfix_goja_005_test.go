package goja

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixGoja005SourceContract(t *testing.T) {
    source, err := os.ReadFile("string.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if si.reader == nil {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if si.reader != nil {") {
        t.Fatalf("mutated source contract is still present")
    }
}
