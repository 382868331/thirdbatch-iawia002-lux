package ximalaya

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixLux011SourceContract(t *testing.T) {
    source, err := os.ReadFile("ximalaya.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if itemIds == nil || len(itemIds) < 2 {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if itemIds != nil || len(itemIds) < 2 {") {
        t.Fatalf("mutated source contract is still present")
    }
}
