package ftoa

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixGoja013SourceContract(t *testing.T) {
    source, err := os.ReadFile("ftobasestr.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if j1 > 0 { /* The even test (|| (j1 == 0 && (digit & 1))) is not here because it messes up odd base output such as 3.5 in base 3.  */") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if j1 > 0 { /* The even test (|| (j1 != 0 && (digit & 1))) is not here because it messes up odd base output such as 3.5 in base 3.  */") {
        t.Fatalf("mutated source contract is still present")
    }
}
