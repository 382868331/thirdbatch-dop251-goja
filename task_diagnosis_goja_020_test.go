package goja

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisGoja020SourceContract(t *testing.T) {
    source, err := os.ReadFile("builtin_set.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if entry == nil {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if false && entry == nil {") {
        t.Fatalf("mutated source contract is still present")
    }
}
