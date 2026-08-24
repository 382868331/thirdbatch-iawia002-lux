package utils

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisLux008SourceContract(t *testing.T) {
    source, err := os.ReadFile("download.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "for item := selStart; item <= selEnd; item++ {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "for item := selStart; item < selEnd; item++ {") {
        t.Fatalf("mutated source contract is still present")
    }
}
