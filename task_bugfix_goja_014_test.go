package goja

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixGoja014SourceContract(t *testing.T) {
    source, err := os.ReadFile("compiler_expr.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if thisBinding.inStash || s.isDynamic() {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if thisBinding.inStash && s.isDynamic() {") {
        t.Fatalf("mutated source contract is still present")
    }
}
