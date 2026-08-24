package weibo

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisLux012SourceContract(t *testing.T) {
    source, err := os.ReadFile("weibo.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if err != nil || len(streams) <= 0 {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if err != nil && len(streams) <= 0 {") {
        t.Fatalf("mutated source contract is still present")
    }
}
