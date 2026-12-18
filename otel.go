package task

import (
	"context"
	"fmt"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"

	"github.com/go-task/task/v3/taskfile/ast"
)

// Every span and attribute Task sends is defined here, to keep them in sync
// with the tracing docs.

const tracerName = "github.com/go-task/task/v3"

const (
	attrTaskName       = attribute.Key("task.name")
	attrTaskCall       = attribute.Key("task.call")
	attrTaskIndirect   = attribute.Key("task.indirect")
	attrTaskSilent     = attribute.Key("task.silent")
	attrTaskWatch      = attribute.Key("task.watch")
	attrTaskDir        = attribute.Key("task.dir")
	attrTaskOutcome    = attribute.Key("task.outcome")
	attrTaskSkipReason = attribute.Key("task.skip_reason")

	attrCommandIndex        = attribute.Key("command.index")
	attrCommandDefer        = attribute.Key("command.defer")
	attrCommandType         = attribute.Key("command.type")
	attrCommandTask         = attribute.Key("command.task")
	attrCommandShell        = attribute.Key("command.shell")
	attrCommandOutcome      = attribute.Key("command.outcome")
	attrCommandSkipReason   = attribute.Key("command.skip_reason")
	attrCommandErrorIgnored = attribute.Key("command.error_ignored")

	attrProcessExitCode = attribute.Key("process.exit.code")
)

const (
	outcomeExecuted = "executed"
	outcomeSkipped  = "skipped"
	outcomeFailed   = "failed"
)

const (
	skipReasonPlatform     = "platform"
	skipReasonIf           = "if"
	skipReasonUpToDate     = "up_to_date"
	skipReasonDryRun       = "dry_run"
	skipReasonDeduplicated = "deduplicated"
)

func (e *Executor) setupTracer() {
	tp := e.TracerProvider
	if tp == nil {
		tp = otel.GetTracerProvider()
	}
	e.tracer = tp.Tracer(tracerName)
}

func (e *Executor) startTaskSpan(ctx context.Context, call *Call) (context.Context, trace.Span) {
	return e.tracer.Start(ctx, call.Task, trace.WithAttributes(
		attrTaskCall.String(call.Task),
		attrTaskIndirect.Bool(call.Indirect),
		attrTaskSilent.Bool(call.Silent),
	))
}

func taskCompiled(span trace.Span, t *ast.Task) {
	span.SetName(t.Name())
	span.SetAttributes(
		attrTaskName.String(t.Name()),
		attrTaskWatch.Bool(t.Watch),
		attrTaskDir.String(t.Dir),
	)
}

func taskExecuted(span trace.Span) {
	span.SetAttributes(attrTaskOutcome.String(outcomeExecuted))
}

func taskSkipped(span trace.Span, reason string) {
	span.SetAttributes(attrTaskOutcome.String(outcomeSkipped), attrTaskSkipReason.String(reason))
}

func taskExitCode(span trace.Span, code uint8) {
	span.SetAttributes(attrProcessExitCode.Int(int(code)))
}

func endTaskSpan(span trace.Span, err error, errRecorded bool) {
	if err != nil {
		span.SetAttributes(attrTaskOutcome.String(outcomeFailed))
		failSpan(span, err, errRecorded)
	}
	span.End()
}

func (e *Executor) startCommandSpan(ctx context.Context, cmd *ast.Cmd, i int) (context.Context, trace.Span) {
	name := fmt.Sprintf("cmd[%d]", i)
	attrs := []attribute.KeyValue{
		attrCommandIndex.Int(i),
		attrCommandDefer.Bool(cmd.Defer),
	}
	switch {
	case cmd.Task != "":
		name = "task:" + cmd.Task
		attrs = append(attrs, attrCommandType.String("task"), attrCommandTask.String(cmd.Task))
	case cmd.Cmd != "":
		name = fmt.Sprintf("shell[%d]", i)
		// LogCmd has secrets masked.
		attrs = append(attrs, attrCommandType.String("shell"), attrCommandShell.String(cmd.LogCmd))
	}
	return e.tracer.Start(ctx, name, trace.WithAttributes(attrs...))
}

func commandExecuted(span trace.Span) {
	span.SetAttributes(attrCommandOutcome.String(outcomeExecuted))
}

func commandErrorIgnored(span trace.Span) {
	span.SetAttributes(attrCommandOutcome.String(outcomeExecuted), attrCommandErrorIgnored.Bool(true))
}

func commandSkipped(span trace.Span, reason string) {
	span.SetAttributes(attrCommandOutcome.String(outcomeSkipped), attrCommandSkipReason.String(reason))
}

func endCommandSpan(span trace.Span, err error, errRecorded bool) {
	if err != nil {
		span.SetAttributes(attrCommandOutcome.String(outcomeFailed))
		failSpan(span, err, errRecorded)
	}
	span.End()
}

// failSpan sets span's error status. errRecorded means a child span already
// recorded err, so it isn't repeated up the trace.
func failSpan(span trace.Span, err error, errRecorded bool) {
	if !errRecorded {
		span.RecordError(err)
	}
	span.SetStatus(codes.Error, err.Error())
}
