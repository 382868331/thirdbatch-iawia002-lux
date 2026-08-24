package xvideos

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixLux002SourceContract(t *testing.T) {
    source, err := os.ReadFile("xvideos.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "desc := utils.MatchOneOf(html, `<title>(.+?)</title>`)") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "desc := utils.MatchOneOf(html, `<=title>(.+?)</title>`)") {
        t.Fatalf("mutated source contract is still present")
    }
}
