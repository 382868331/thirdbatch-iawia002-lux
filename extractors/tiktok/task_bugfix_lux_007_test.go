package tiktok

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixLux007SourceContract(t *testing.T) {
    source, err := os.ReadFile("tiktok.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if len(titleArr) == 1 {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if len(titleArr) != 1 {") {
        t.Fatalf("mutated source contract is still present")
    }
}
