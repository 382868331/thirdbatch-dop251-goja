package goja

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixGoja009SourceContract(t *testing.T) {
    source, err := os.ReadFile("vm.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if i >= -maxInt && i <= maxInt {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if i > -maxInt && i <= maxInt {") {
        t.Fatalf("mutated source contract is still present")
    }
}
