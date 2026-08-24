package goja

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisGoja012SourceContract(t *testing.T) {
    source, err := os.ReadFile("vm.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if ex := vm.handleThrow(v); ex != nil {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if ex := vm.handleThrow(v); ex == nil {") {
        t.Fatalf("mutated source contract is still present")
    }
}
