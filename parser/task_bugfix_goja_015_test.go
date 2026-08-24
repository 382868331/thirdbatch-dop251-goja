package parser

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixGoja015SourceContract(t *testing.T) {
    source, err := os.ReadFile("lexer.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "quote = -1") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "quote = + 1") {
        t.Fatalf("mutated source contract is still present")
    }
}
