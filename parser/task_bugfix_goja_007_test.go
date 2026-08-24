package parser

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixGoja007SourceContract(t *testing.T) {
    source, err := os.ReadFile("lexer.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if tkn == token.EQUAL && self.chr == '=' {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if tkn != token.EQUAL && self.chr == '=' {") {
        t.Fatalf("mutated source contract is still present")
    }
}
