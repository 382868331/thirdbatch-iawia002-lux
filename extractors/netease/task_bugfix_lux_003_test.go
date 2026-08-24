package netease

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixLux003SourceContract(t *testing.T) {
    source, err := os.ReadFile("netease.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if realURLs == nil || len(realURLs) < 2 {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if realURLs != nil || len(realURLs) < 2 {") {
        t.Fatalf("mutated source contract is still present")
    }
}
