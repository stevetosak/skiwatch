package report_test

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stevetosak/skiwatch/internal/report"
)

// The reporter copies the form of the example in its prompt, so the example
// has to be a good report.
func TestTheExampleInThePromptIsGood(t *testing.T) {
	prompt, err := os.ReadFile("../../docs/reporter-prompt.md")
	if err != nil {
		t.Fatal(err)
	}
	_, after, found := strings.Cut(string(prompt), "```json\n")
	example, _, closed := strings.Cut(after, "```")
	if !found || !closed {
		t.Fatal("the prompt has no example")
	}
	now := time.Date(2026, 12, 20, 18, 30, 0, 0, time.UTC)
	if _, err := report.Read([]byte(example), trip, now); err != nil {
		t.Error(err)
	}
}
