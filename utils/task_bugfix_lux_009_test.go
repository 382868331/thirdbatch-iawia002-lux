package utils

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixLux009SourceContract(t *testing.T) {
    source, err := os.ReadFile("utils.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if text == \"\" {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if text != \"\" {") {
        t.Fatalf("mutated source contract is still present")
    }
}
