---
title: Output and logging
description:
  Choose an output mode, hide command echoes, display colors and failure
  annotations in CI, and trace runs with OpenTelemetry.
section: Guide
docType: guide
outline: deep
---

# Output and logging

When several tasks run together, their output can be hard to follow. Choose an
output mode to identify the source of each line or keep each command's output
together. Use `silent` separately to hide the command text Task logs.

## Choose an output mode {#output-syntax}

| What do you need?                    | Mode                    |
| ------------------------------------ | ----------------------- |
| Live output without extra formatting | `interleaved` (default) |
| Live output labeled by task          | `prefixed`              |
| Each command's output in one block   | `group`                 |

### Identify parallel output

Set `output: prefixed` at the root of the Taskfile:

```yaml
version: '3'

output: prefixed

tasks:
  check:
    deps: [lint, test]

  lint:
    cmds:
      - echo 'Lint passed'

  test:
    cmds:
      - echo 'Tests passed'
```

Run `task --silent check`. The command output identifies each task:

```text
[lint] Lint passed
[test] Tests passed
```

The lines may appear in either order because the tasks run concurrently. You can
override the output mode for one invocation with `task --output group check` (or
`task -o group check`).

Use a task's `prefix` to distinguish repeated calls with different inputs:

```yaml
version: '3'

output: prefixed

tasks:
  default:
    deps:
      - task: check
        vars: { SERVICE: api }
      - task: check
        vars: { SERVICE: worker }

  check:
    prefix: 'check-{{.SERVICE}}'
    silent: true
    cmds:
      - echo 'Passed'
```

The output uses `[check-api]` and `[check-worker]` prefixes.

### Group command output

Set `output: group` to buffer each command's stdout and stderr until that
command finishes. Long-running commands do not provide live feedback in this
mode. Groups are per command, so blocks from different tasks can still alternate
between commands.

To show buffered output only when a command fails:

```yaml
version: '3'

silent: true
output:
  group:
    error_only: true

tasks:
  passes: echo 'Everything passed'
  fails: echo 'Failure details' && exit 1
```

`task passes` prints nothing. `task fails` prints `Failure details` and the
failure message. Hiding successful output does not change exit codes.

## Hide command echoes {#silent-mode}

Use `--silent` (or `-s`) to hide the command text Task logs before execution.
The command's own output remains visible:

```yaml
version: '3'

tasks:
  greet:
    cmds:
      - echo 'Hello, World!'
```

`task greet` shows the command and its output. `task --silent greet` prints only
`Hello, World!`.

To make this permanent for selected commands:

```yaml
version: '3'

tasks:
  greet:
    cmds:
      - cmd: echo 'Hello, World!'
        silent: true
```

You can also set `silent: true` on a task for all its commands, or at the root
of the Taskfile for all tasks.

To suppress a command's stdout, use shell redirection instead:

```yaml
version: '3'

tasks:
  quiet:
    cmds:
      - echo 'This output is discarded' > /dev/null
```

Stderr remains visible unless you redirect it too. Silent mode is not a
substitute for [secret masking](./secret-variables.md).

## Make CI logs readable {#ci-integration}

### Fold command logs

Use `output.group.begin` and `end` to add the markers a CI system uses for
collapsible logs. For GitHub Actions:

```yaml
version: '3'

output:
  group:
    begin: '::group::{{.TASK}}'
    end: '::endgroup::'

tasks:
  default:
    silent: true
    cmds:
      - echo 'Hello, World!'
```

Running `task` produces:

```text
::group::default
Hello, World!
::endgroup::
```

These markers follow
[GitHub Actions' grouping format](https://docs.github.com/en/actions/learn-github-actions/workflow-commands-for-github-actions#grouping-log-lines).
Other providers, such as
[Azure Pipelines](https://docs.microsoft.com/en-us/azure/devops/pipelines/scripts/logging-commands?expand=1&view=azure-devops&tabs=bash#formatting-commands),
use different markers.

### Control colors {#colored-output}

Task enables its colored output when `CI=true`, which most CI providers set
automatically. Use `FORCE_COLOR=1` to force colors or `NO_COLOR=1` to disable
them. Programs launched by Task may have their own color settings.

### Surface failures {#error-annotations}

When `GITHUB_ACTIONS=true`, Task automatically emits an annotation when a task
fails, so the workflow can surface the error:

```text
::error title=Task 'build' failed::exit status 1
```

No Taskfile configuration is required for these annotations.

::: tip Related guide

<span id="ignore-errors"></span>

To continue after a selected failure, use `ignore_error`. See
[Errors and cleanup](./errors-and-cleanup.md#ignoring-command-errors) for its
scope and examples.

:::

## Trace task runs with OpenTelemetry {#tracing}

Task can send an [OpenTelemetry](https://opentelemetry.io) trace of each run:
one span per task, with a child span for each of its commands and deps. A
tracing backend such as [Jaeger](https://www.jaegertracing.io) then shows how
long each step took and where a run failed.

Tracing is off by default. Point Task at an OTLP/HTTP endpoint to turn it on:

```shell
OTEL_EXPORTER_OTLP_ENDPOINT=http://localhost:4318 task build
```

Task reads the standard `OTEL_EXPORTER_OTLP_*` variables for the endpoint,
headers, compression, certificate and timeout. Spans are only sent over
OTLP/HTTP (protobuf); gRPC and other exporters are not supported, and Task warns
and runs without tracing when `OTEL_EXPORTER_OTLP_PROTOCOL` or
`OTEL_EXPORTER_OTLP_TRACES_PROTOCOL` asks for another protocol. See the
[environment reference](../reference/environment.md#opentelemetry-variables).

### Spans

| Span          | For                                       |
| ------------- | ----------------------------------------- |
| `<task name>` | a task, including deps and `task:` calls  |
| `shell[<n>]`  | the task's `n`th command, a shell command |
| `task:<name>` | a command that calls another task         |

### Attributes

| Attribute               | On              | Value                                                                    |
| ----------------------- | --------------- | ------------------------------------------------------------------------ |
| `task.name`             | task            | the task's name                                                          |
| `task.call`             | task            | the name it was called with, e.g. a wildcard or an alias                 |
| `task.indirect`         | task            | `true` for a dep or a `task:` call                                       |
| `task.silent`           | task            | `true` when called with `silent`                                         |
| `task.watch`            | task            | `true` for a task with `watch`                                           |
| `task.dir`              | task            | the task's directory                                                     |
| `task.outcome`          | task            | `executed`, `failed` or `skipped`                                        |
| `task.skip_reason`      | skipped task    | `up_to_date`, `if`, `platform`, `deduplicated` or `dry_run`              |
| `process.exit.code`     | task            | the exit code of the task's own shell command that failed (124: timeout) |
| `command.index`         | command         | its index in `cmds`, from 0                                              |
| `command.defer`         | command         | `true` for a `defer` command                                             |
| `command.type`          | command         | `shell` or `task`                                                        |
| `command.shell`         | shell command   | the command, [secret variables](./secret-variables.md) masked            |
| `command.task`          | `task:` command | the called task                                                          |
| `command.outcome`       | command         | `executed`, `failed` or `skipped`                                        |
| `command.skip_reason`   | skipped command | `if`, `platform` or `dry_run`                                            |
| `command.error_ignored` | command         | `true` when it failed with `ignore_error`                                |

A deduplicated call shares the outcome of the execution it waited for: when that
one fails, its span has both `task.outcome=failed` and
`task.skip_reason=deduplicated`. A `task:` command is `executed` when the task
it calls ran, was skipped or was deduplicated.

A task that fails before Task resolves it, such as one that doesn't exist, keeps
the name it was called with and only has `task.call`, `task.indirect`,
`task.silent` and `task.outcome`.

### Join an existing trace

When `TRACEPARENT` (and `TRACESTATE`) is set, as by a CI job or a script that
started a trace of its own, Task's spans join that trace instead of starting a
new one. Task also sets `TRACEPARENT` for the shell commands in `cmds`, so a
program that reads it, including a nested `task`, puts its spans under the
command's. Other shell snippets (`sh:` variables, `status`, `preconditions` and
`if`) don't get it.
