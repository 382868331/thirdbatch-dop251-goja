package goja

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixGoja006SourceContract(t *testing.T) {
    source, err := os.ReadFile("vm.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "count--") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "count++") {
        t.Fatalf("mutated source contract is still present")
    }
}
