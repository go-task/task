package output_test

import (
	"bytes"
	"fmt"
	"io"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/go-task/task/v3/internal/logger"
	"github.com/go-task/task/v3/internal/output"
)

func TestPrefixedConcurrentStdoutStderr(t *testing.T) { //nolint:paralleltest // cannot run in parallel
	var b bytes.Buffer
	l := &logger.Logger{
		Color: false,
	}

	o := output.NewPrefixed(l)
	stdOut, stdErr, cleanup := o.WrapWriter(&b, io.Discard, "my-task", nil)

	const (
		workersPerStream = 8
		linesPerWorker   = 50
	)

	var wg sync.WaitGroup
	for g := range workersPerStream {
		wg.Go(func() {
			for i := range linesPerWorker {
				msg := fmt.Sprintf("stdout-%d-%d", g, i)
				// Alternate between full-line writes and split writes.
				if i%2 == 0 {
					_, err := fmt.Fprintln(stdOut, msg)
					assert.NoError(t, err)
				} else {
					_, err := fmt.Fprintf(stdOut, "%s\n", msg)
					assert.NoError(t, err)
				}
			}
		})

		wg.Go(func() {
			for i := range linesPerWorker {
				msg := fmt.Sprintf("stderr-%d-%d", g, i)
				if i%2 == 0 {
					_, err := fmt.Fprintln(stdErr, msg)
					assert.NoError(t, err)
				} else {
					_, err := fmt.Fprintf(stdErr, "%s\n", msg)
					assert.NoError(t, err)
				}
			}
		})
	}
	wg.Wait()

	// Write trailing partial lines without newline on both stdout and stderr,
	// simulating commands whose final output lacks a trailing newline.
	_, err := io.WriteString(stdOut, "stdout-tail-part1-")
	require.NoError(t, err)
	_, err = io.WriteString(stdErr, "stderr-tail-part1-")
	require.NoError(t, err)
	_, err = io.WriteString(stdOut, "part2")
	require.NoError(t, err)
	_, err = io.WriteString(stdErr, "part2")
	require.NoError(t, err)

	require.NoError(t, cleanup(nil))

	raw := b.String()
	require.True(t, strings.HasSuffix(raw, "\n"))

	lines := strings.Split(strings.TrimSuffix(raw, "\n"), "\n")
	expectedTotal := workersPerStream*linesPerWorker*2 + 2
	require.Len(t, lines, expectedTotal)

	seen := make(map[string]int, expectedTotal)
	for _, line := range lines {
		require.True(t, strings.HasPrefix(line, "[my-task] "), "corrupted prefix in line: %q", line)
		payload := strings.TrimPrefix(line, "[my-task] ")
		seen[payload]++
	}

	for g := range workersPerStream {
		for i := range linesPerWorker {
			assert.Equal(t, 1, seen[fmt.Sprintf("stdout-%d-%d", g, i)])
			assert.Equal(t, 1, seen[fmt.Sprintf("stderr-%d-%d", g, i)])
		}
	}
	assert.Equal(t, 1, seen["stdout-tail-part1-part2"])
	assert.Equal(t, 1, seen["stderr-tail-part1-part2"])
}

func TestPrefixedConcurrentChunkedStdoutStderrIsolation(t *testing.T) { //nolint:paralleltest // cannot run in parallel
	var b bytes.Buffer
	l := &logger.Logger{
		Color: false,
	}

	o := output.NewPrefixed(l)
	stdOut, stdErr, cleanup := o.WrapWriter(&b, io.Discard, "chunked", nil)

	const iterations = 100
	var wg sync.WaitGroup

	wg.Go(func() {
		for i := range iterations {
			// Simulate shell builtins (e.g. echo) that write content and '\n' in separate Write calls.
			_, err := io.WriteString(stdOut, fmt.Sprintf("out-%d", i))
			assert.NoError(t, err)
			_, err = io.WriteString(stdOut, "\n")
			assert.NoError(t, err)
		}
	})

	wg.Go(func() {
		for i := range iterations {
			_, err := io.WriteString(stdErr, fmt.Sprintf("err-%d", i))
			assert.NoError(t, err)
			_, err = io.WriteString(stdErr, "\n")
			assert.NoError(t, err)
		}
	})

	wg.Wait()
	require.NoError(t, cleanup(nil))

	lines := strings.Split(strings.TrimSuffix(b.String(), "\n"), "\n")
	require.Len(t, lines, iterations*2)

	seen := make(map[string]int, iterations*2)
	for _, line := range lines {
		require.True(t, strings.HasPrefix(line, "[chunked] "), "corrupted prefix in line: %q", line)
		seen[strings.TrimPrefix(line, "[chunked] ")]++
	}

	for i := range iterations {
		assert.Equal(t, 1, seen[fmt.Sprintf("out-%d", i)])
		assert.Equal(t, 1, seen[fmt.Sprintf("err-%d", i)])
	}
}

func TestPrefixedConcurrentMultipleTasksWithColor(t *testing.T) { //nolint:paralleltest // cannot run in parallel
	var b bytes.Buffer
	l := &logger.Logger{
		Color: true,
	}

	o := output.NewPrefixed(l)

	const (
		numTasks     = 16
		linesPerSide = 20
	)

	var wg sync.WaitGroup
	cleanups := make([]output.CloseFunc, numTasks)
	for taskIdx := range numTasks {
		prefix := fmt.Sprintf("task-%d", taskIdx)
		stdOut, stdErr, cleanup := o.WrapWriter(&b, io.Discard, prefix, nil)
		cleanups[taskIdx] = cleanup

		wg.Go(func() {
			for i := range linesPerSide {
				_, err := fmt.Fprintf(stdOut, "out-%d-%d\n", taskIdx, i)
				assert.NoError(t, err)
			}
		})

		wg.Go(func() {
			for i := range linesPerSide {
				_, err := fmt.Fprintf(stdErr, "err-%d-%d\n", taskIdx, i)
				assert.NoError(t, err)
			}
		})
	}
	wg.Wait()

	for _, cleanup := range cleanups {
		require.NoError(t, cleanup(nil))
	}

	lines := strings.Split(strings.TrimSuffix(b.String(), "\n"), "\n")
	require.Len(t, lines, numTasks*linesPerSide*2)

	// Coloring is optional here: NO_COLOR (or a non-TTY test environment) turns
	// every prefix plain, so accept both rendered forms while still checking the
	// prefix/content integrity of each concurrent write.
	lineRE := regexp.MustCompile(`^\[(?:\x1b\[[0-9;]*m)?(task-\d+)(?:\x1b\[[0-9;]*m)?\] (out|err)-(\d+)-(\d+)$`)
	counts := make(map[string]int, numTasks*2)
	for _, line := range lines {
		m := lineRE.FindStringSubmatch(line)
		require.NotNil(t, m, "malformed prefixed line: %q", line)
		require.Equal(t, m[1], "task-"+m[3], "line %q was written under the wrong prefix", line)
		counts[m[1]+"/"+m[2]]++
	}
	for taskIdx := range numTasks {
		for _, side := range []string{"out", "err"} {
			require.Equal(t, linesPerSide, counts[fmt.Sprintf("task-%d/%s", taskIdx, side)])
		}
	}
}

type funcWriter func(p []byte) (int, error)

func (f funcWriter) Write(p []byte) (int, error) {
	return f(p)
}

func TestPrefixedReentrantAndBlockingWriter(t *testing.T) { //nolint:paralleltest // cannot run in parallel
	l := &logger.Logger{
		Color: false,
	}

	t.Run("reentrant writer does not deadlock", func(t *testing.T) { //nolint:paralleltest // cannot run in parallel
		var out bytes.Buffer
		var stdErr io.Writer
		entered := false

		o := output.NewPrefixed(l)
		w := funcWriter(func(p []byte) (int, error) {
			n, err := out.Write(p)
			if !entered {
				entered = true
				_, nestedErr := io.WriteString(stdErr, "nested-stderr\n")
				assert.NoError(t, nestedErr)
			}
			return n, err
		})

		var stdOut io.Writer
		var cleanup output.CloseFunc
		stdOut, stdErr, cleanup = o.WrapWriter(w, io.Discard, "reentrant", nil)

		_, err := io.WriteString(stdOut, "outer-stdout\n")
		require.NoError(t, err)
		require.NoError(t, cleanup(nil))

		assert.Equal(t, "[reentrant] outer-stdout\n[reentrant] nested-stderr\n", out.String())
	})

	t.Run("blocking writer does not block concurrent stderr write", func(t *testing.T) { //nolint:paralleltest // cannot run in parallel
		var (
			mu  sync.Mutex
			out bytes.Buffer
		)
		firstWriteStarted := make(chan struct{})
		unblockFirstWrite := make(chan struct{})
		var once sync.Once

		o := output.NewPrefixed(l)
		w := funcWriter(func(p []byte) (int, error) {
			once.Do(func() {
				close(firstWriteStarted)
				<-unblockFirstWrite
			})
			mu.Lock()
			defer mu.Unlock()
			return out.Write(p)
		})

		stdOut, stdErr, cleanup := o.WrapWriter(w, io.Discard, "blocking", nil)

		var wg sync.WaitGroup
		wg.Go(func() {
			_, err := io.WriteString(stdOut, "first\n")
			assert.NoError(t, err)
		})

		<-firstWriteStarted
		// stdErr.Write must not block on a lock held while w.Write is blocked.
		_, err := io.WriteString(stdErr, "second\n")
		require.NoError(t, err)
		close(unblockFirstWrite)

		wg.Wait()
		require.NoError(t, cleanup(nil))

		assert.Equal(t, "[blocking] first\n[blocking] second\n", out.String())
	})
}
