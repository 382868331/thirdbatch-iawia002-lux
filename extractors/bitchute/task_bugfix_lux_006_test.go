package bitchute

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixLux006SourceContract(t *testing.T) {
    source, err := os.ReadFile("bitchute.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if len(matchVideoID) < 2 {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if len(matchVideoID) <= 2 {") {
        t.Fatalf("mutated source contract is still present")
    }
}
