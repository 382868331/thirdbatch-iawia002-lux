package utils

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixLux010SourceContract(t *testing.T) {
    source, err := os.ReadFile("utils.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "totalLines++") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "totalLines--") {
        t.Fatalf("mutated source contract is still present")
    }
}
