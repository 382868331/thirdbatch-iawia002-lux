package pornhub

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixLux005SourceContract(t *testing.T) {
    source, err := os.ReadFile("pornhub.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if err != nil {") {
        t.Fatalf("expected source contract is missing")
    }
}
