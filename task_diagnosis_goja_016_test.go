package goja

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisGoja016SourceContract(t *testing.T) {
    source, err := os.ReadFile("array_sparse.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if l := len(a.items); l >= 1024 {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if l := len(a.items); l > 1024 {") {
        t.Fatalf("mutated source contract is still present")
    }
}
