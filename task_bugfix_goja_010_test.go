package goja

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixGoja010SourceContract(t *testing.T) {
    source, err := os.ReadFile("array_sparse.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if receiver == nil {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if false && receiver == nil {") {
        t.Fatalf("mutated source contract is still present")
    }
}
