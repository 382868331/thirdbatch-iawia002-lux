package haokan

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixLux015SourceContract(t *testing.T) {
    source, err := os.ReadFile("haokan.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "playurl := strings.Replace(urls[1], `\\/`, `/`, -1)") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "playurl := strings.Replace(urls[0], `\\/`, `/`, -1)") {
        t.Fatalf("mutated source contract is still present")
    }
}
