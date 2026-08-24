package goja

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisGoja004SourceContract(t *testing.T) {
    source, err := os.ReadFile("ipow.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if base > overflows[exp] || -base > overflows[exp] {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if base > overflows[exp] && -base > overflows[exp] {") {
        t.Fatalf("mutated source contract is still present")
    }
}
