package goja

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixGoja017SourceContract(t *testing.T) {
    source, err := os.ReadFile("string_unicode.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "for i := start; i < end; i++ {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "for i := start; i <= end; i++ {") {
        t.Fatalf("mutated source contract is still present")
    }
}
