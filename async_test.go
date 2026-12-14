package zenlogger

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// TestAsync_WritesEveryLineToFile checks that lines logged with Async enabled
// all reach the log file once Flush returns, in the order they were logged.
func TestAsync_WritesEveryLineToFile(t *testing.T) {
	dir := t.TempDir()

	logger := NewZenlogger("async-test")
	logger.SetConfig(Config{
		Async:  AsyncConfig{Enabled: true},
		Output: Output{Path: dir, Format: "20060102"},
	})

	const lines = 50
	for i := 0; i < lines; i++ {
		logger.Info(fmt.Sprintf("line-%03d", i))
	}
	Flush()

	fileName := fmt.Sprintf("%s.log", time.Now().Format("20060102"))
	content, err := os.ReadFile(filepath.Join(dir, fileName))
	require.NoError(t, err)

	got := nonEmptyLines(string(content))
	require.Len(t, got, lines)
	for i, line := range got {
		require.Contains(t, line, fmt.Sprintf("line-%03d", i))
	}
}

// nonEmptyLines splits file content into log lines, skipping the blank line
// the writer leaves after each entry (json.Encoder already ends with \n).
func nonEmptyLines(content string) []string {
	var out []string
	for _, line := range strings.Split(content, "\n") {
		if strings.TrimSpace(line) != "" {
			out = append(out, line)
		}
	}
	return out
}

// TestAsync_ReturnsFormattedLine checks the synchronous return value is intact
// even though the print happens in the background.
func TestAsync_ReturnsFormattedLine(t *testing.T) {
	dir := t.TempDir()

	logger := NewZenlogger("async-test")
	logger.SetConfig(Config{
		Async:  AsyncConfig{Enabled: true},
		Output: Output{Path: dir, Format: "20060102"},
	})

	logStr := logger.Error("something broke")
	require.Contains(t, logStr, "something broke")
	require.Contains(t, logStr, "async-test")
	Flush()
}

// TestAsync_ConcurrentLoggers checks many goroutines can log at once without
// losing lines (run with -race).
func TestAsync_ConcurrentLoggers(t *testing.T) {
	dir := t.TempDir()

	const goroutines, perGoroutine = 10, 20
	done := make(chan struct{})
	for g := 0; g < goroutines; g++ {
		go func(g int) {
			defer func() { done <- struct{}{} }()
			logger := NewZenlogger(fmt.Sprintf("worker-%d", g))
			logger.SetConfig(Config{
				Async:  AsyncConfig{Enabled: true},
				Output: Output{Path: dir, Format: "20060102"},
			})
			for i := 0; i < perGoroutine; i++ {
				logger.Info(fmt.Sprintf("worker-%d-line-%d", g, i))
			}
		}(g)
	}
	for g := 0; g < goroutines; g++ {
		<-done
	}
	Flush()

	fileName := fmt.Sprintf("%s.log", time.Now().Format("20060102"))
	content, err := os.ReadFile(filepath.Join(dir, fileName))
	require.NoError(t, err)
	require.Len(t, nonEmptyLines(string(content)), goroutines*perGoroutine)
}
