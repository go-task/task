package task_test

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"

	"github.com/go-task/task/v3"
)

// otelRunByName is otelRun for traces whose span names are unique.
func otelRunByName(t *testing.T, name string) (trace.SpanID, map[string]sdktrace.ReadOnlySpan, error) {
	t.Helper()
	root, ended, err := otelRun(t, name)
	spans := map[string]sdktrace.ReadOnlySpan{}
	for _, s := range ended {
		require.NotContains(t, spans, s.Name(), "duplicate span name")
		spans[s.Name()] = s
	}
	return root, spans, err
}

// otelRun runs a task of testdata/otel under a root span, as a caller passing
// TRACEPARENT would, and returns the root's id and the ended spans.
func otelRun(t *testing.T, name string) (trace.SpanID, []sdktrace.ReadOnlySpan, error) {
	t.Helper()
	recorder := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))
	var buf bytes.Buffer
	e := task.NewExecutor(
		task.WithDir("testdata/otel"),
		task.WithStdout(&buf),
		task.WithStderr(&buf),
		task.WithSilent(true),
		task.WithTracerProvider(tp),
	)
	require.NoError(t, e.Setup())
	ctx, root := tp.Tracer("test").Start(t.Context(), "wrapper")
	err := e.Run(ctx, &task.Call{Task: name})
	root.End()
	return root.SpanContext().SpanID(), recorder.Ended(), err
}

func otelAttr(s sdktrace.ReadOnlySpan, key string) attribute.Value {
	for _, a := range s.Attributes() {
		if string(a.Key) == key {
			return a.Value
		}
	}
	return attribute.Value{}
}

func TestOtelTaskJoinsTheCallersTrace(t *testing.T) {
	t.Parallel()
	root, spans, err := otelRunByName(t, "ok")
	require.NoError(t, err)
	require.Contains(t, spans, "ok")
	assert.Equal(t, root, spans["ok"].Parent().SpanID(), "the task's span is a child of the caller's")
	assert.Equal(t, "executed", otelAttr(spans["ok"], "task.outcome").AsString())
	require.Contains(t, spans, "shell[0]")
	assert.Equal(t, spans["ok"].SpanContext().SpanID(), spans["shell[0]"].Parent().SpanID())
}

func TestOtelFailedTask(t *testing.T) {
	t.Parallel()
	_, spans, err := otelRunByName(t, "fail")
	require.Error(t, err)
	s := spans["fail"]
	require.NotNil(t, s)
	assert.Equal(t, "failed", otelAttr(s, "task.outcome").AsString())
	assert.Equal(t, int64(3), otelAttr(s, "process.exit.code").AsInt64())
	assert.Equal(t, codes.Error, s.Status().Code)
	assert.Empty(t, s.Events(), "the error is recorded on the command's span only")
	assert.Len(t, spans["shell[0]"].Events(), 1)
	assert.Equal(t, "failed", otelAttr(spans["shell[0]"], "command.outcome").AsString())
}

// A dep's failure fails its parent, but the exit code stays the dep's.
func TestOtelFailedDep(t *testing.T) {
	t.Parallel()
	_, spans, err := otelRunByName(t, "dep-fails")
	require.Error(t, err)
	assert.Equal(t, "failed", otelAttr(spans["dep-fails"], "task.outcome").AsString())
	assert.Equal(t, attribute.EMPTY, otelAttr(spans["dep-fails"], "process.exit.code").Type(), "no exit code of its own")
	assert.Equal(t, int64(3), otelAttr(spans["fail"], "process.exit.code").AsInt64())
	assert.Equal(t, codes.Error, spans["dep-fails"].Status().Code)
	assert.Empty(t, spans["dep-fails"].Events(), "the dep's error isn't recorded again")
}

func TestOtelFailedCalledTask(t *testing.T) {
	t.Parallel()
	_, spans, err := otelRunByName(t, "calls-fail")
	require.Error(t, err)
	assert.Equal(t, attribute.EMPTY, otelAttr(spans["calls-fail"], "process.exit.code").Type(), "no exit code of its own")
	assert.Equal(t, int64(3), otelAttr(spans["fail"], "process.exit.code").AsInt64())
}

func TestOtelTimeout(t *testing.T) {
	t.Parallel()
	_, spans, err := otelRunByName(t, "timeout")
	require.Error(t, err)
	assert.Equal(t, "failed", otelAttr(spans["timeout"], "task.outcome").AsString())
	assert.Equal(t, int64(124), otelAttr(spans["timeout"], "process.exit.code").AsInt64())
}

func TestOtelIgnoredError(t *testing.T) {
	t.Parallel()
	// ignore_error on the command, then on the task.
	for _, name := range []string{"ignored", "ignored-by-task"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			_, spans, err := otelRunByName(t, name)
			require.NoError(t, err)
			assert.Equal(t, "executed", otelAttr(spans[name], "task.outcome").AsString())
			assert.Equal(t, "executed", otelAttr(spans["shell[0]"], "command.outcome").AsString())
			assert.True(t, otelAttr(spans["shell[0]"], "command.error_ignored").AsBool())
			assert.Equal(t, codes.Unset, spans["shell[0]"].Status().Code)
		})
	}
}

func TestOtelDeferredInTheTasksTrace(t *testing.T) {
	t.Parallel()
	_, spans, err := otelRunByName(t, "deferred")
	require.NoError(t, err)
	var deferred sdktrace.ReadOnlySpan
	for _, s := range spans {
		if otelAttr(s, "command.defer").AsBool() {
			deferred = s
		}
	}
	require.NotNil(t, deferred, "the deferred command's span, in the run's trace")
	assert.Equal(t, spans["deferred"].SpanContext().SpanID(), deferred.Parent().SpanID())
}

func TestOtelRunOnceDeduplicated(t *testing.T) {
	t.Parallel()
	_, spans, err := otelRun(t, "twice")
	require.NoError(t, err)
	var outcomes []string
	for _, s := range spans {
		if s.Name() == "once" {
			outcomes = append(outcomes, otelAttr(s, "task.outcome").AsString()+"/"+otelAttr(s, "task.skip_reason").AsString())
		}
	}
	assert.Contains(t, outcomes, "executed/")
	assert.Contains(t, outcomes, "skipped/deduplicated")
}

// A task that can't compile still has a span, which records the error.
func TestOtelTaskNotFound(t *testing.T) {
	t.Parallel()
	_, spans, err := otelRunByName(t, "calls-missing")
	require.Error(t, err)
	require.Contains(t, spans, "does-not-exist")
	assert.Equal(t, codes.Error, spans["does-not-exist"].Status().Code)
	assert.Len(t, spans["does-not-exist"].Events(), 1)
	assert.Empty(t, spans["task:does-not-exist"].Events())
	assert.Empty(t, spans["calls-missing"].Events())
}

func TestOtelSecretsMasked(t *testing.T) {
	t.Parallel()
	_, spans, err := otelRunByName(t, "secret")
	require.NoError(t, err)
	cmd := otelAttr(spans["shell[0]"], "command.shell").AsString()
	assert.NotContains(t, cmd, "hunter2")
	assert.Contains(t, cmd, "*****")
}
