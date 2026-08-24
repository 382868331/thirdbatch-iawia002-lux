package request

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixLux017SourceContract(t *testing.T) {
    source, err := os.ReadFile("request.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "return strings.Split(s, \";\")[0], nil") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "return strings.Split(s, \";\")[1], nil") {
        t.Fatalf("mutated source contract is still present")
    }
}
