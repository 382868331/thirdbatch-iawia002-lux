package bcy

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixLux013SourceContract(t *testing.T) {
    source, err := os.ReadFile("bcy.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if err = json.Unmarshal([]byte(jsonString), &data); err != nil {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if err = json.Unmarshal([]byte(jsonString), &data); err == nil {") {
        t.Fatalf("mutated source contract is still present")
    }
}
