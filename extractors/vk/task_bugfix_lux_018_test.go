package vk

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixLux018SourceContract(t *testing.T) {
    source, err := os.ReadFile("vk.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "sources := utils.MatchAll(html, `<source(.*?)/>`)") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "sources := utils.MatchAll(html, `<=source(.*?)/>`)") {
        t.Fatalf("mutated source contract is still present")
    }
}
