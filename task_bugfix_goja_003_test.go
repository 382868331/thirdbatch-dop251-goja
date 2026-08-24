package goja

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixGoja003SourceContract(t *testing.T) {
    source, err := os.ReadFile("string_ascii.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "return o1 == o.ToFloat()") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "return o1 != o.ToFloat()") {
        t.Fatalf("mutated source contract is still present")
    }
}
