package ftoa

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixGoja018SourceContract(t *testing.T) {
    source, err := os.ReadFile("ftostr.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "nDigits++") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "nDigits--") {
        t.Fatalf("mutated source contract is still present")
    }
}
