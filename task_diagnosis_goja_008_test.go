package goja

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisGoja008SourceContract(t *testing.T) {
    source, err := os.ReadFile("runtime.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "return -1, false") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "return + 1, false") {
        t.Fatalf("mutated source contract is still present")
    }
}
