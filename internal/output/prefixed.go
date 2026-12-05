package output

import (
	"bytes"
	"io"
	"sync"

	"github.com/go-task/task/v3/internal/logger"
	"github.com/go-task/task/v3/internal/templater"
)

type writeJob struct {
	writer io.Writer
	data   []byte
}

type Prefixed struct {
	logger  *logger.Logger
	seen    map[string]uint
	counter *uint
	mutex   sync.Mutex
	pending []writeJob
	writing bool
}

func NewPrefixed(logger *logger.Logger) *Prefixed {
	var counter uint

	return &Prefixed{
		seen:    make(map[string]uint),
		counter: &counter,
		logger:  logger,
	}
}

func (p *Prefixed) WrapWriter(stdOut, _ io.Writer, prefix string, _ *templater.Cache) (io.Writer, io.Writer, CloseFunc) {
	out := &prefixWriter{writer: stdOut, prefix: prefix, prefixed: p}
	err := &prefixWriter{writer: stdOut, prefix: prefix, prefixed: p}
	return out, err, func(error) error {
		if closeErr := out.close(); closeErr != nil {
			_ = err.close()
			return closeErr
		}
		return err.close()
	}
}

type prefixWriter struct {
	writer   io.Writer
	prefixed *Prefixed
	prefix   string
	buff     bytes.Buffer
	mutex    sync.Mutex
}

func (pw *prefixWriter) Write(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}

	lines := pw.consumeLines(p, false)
	return len(p), pw.writeLines(lines)
}

func (pw *prefixWriter) close() error {
	lines := pw.consumeLines(nil, true)
	return pw.writeLines(lines)
}

func (pw *prefixWriter) consumeLines(p []byte, force bool) []string {
	pw.mutex.Lock()
	defer pw.mutex.Unlock()

	if len(p) > 0 {
		_, _ = pw.buff.Write(p)
	}

	var lines []string
	for {
		idx := bytes.IndexByte(pw.buff.Bytes(), '\n')
		if idx < 0 {
			break
		}
		lines = append(lines, string(pw.buff.Next(idx+1)))
	}

	if force && pw.buff.Len() > 0 {
		lines = append(lines, pw.buff.String()+"\n")
		pw.buff.Reset()
	}

	return lines
}

var PrefixColorSequence = []logger.Color{
	logger.Yellow, logger.Blue, logger.Magenta, logger.Cyan, logger.Green, logger.Red,
	logger.BrightYellow, logger.BrightBlue, logger.BrightMagenta, logger.BrightCyan, logger.BrightGreen, logger.BrightRed,
}

func (pw *prefixWriter) writeLines(lines []string) error {
	if len(lines) == 0 {
		return nil
	}

	idx := pw.prefixed.colorIndex(pw.prefix)
	color := PrefixColorSequence[idx%uint(len(PrefixColorSequence))]

	var formatted bytes.Buffer
	for _, line := range lines {
		formatted.WriteByte('[')
		if pw.prefixed.logger != nil {
			pw.prefixed.logger.FOutf(&formatted, color, pw.prefix)
		} else {
			formatted.WriteString(pw.prefix)
		}
		formatted.WriteString("] ")
		formatted.WriteString(line)
	}

	return pw.prefixed.write(pw.writer, formatted.Bytes())
}

func (p *Prefixed) colorIndex(prefix string) uint {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	idx, ok := p.seen[prefix]
	if !ok {
		idx = *p.counter
		p.seen[prefix] = idx
		*p.counter++
	}
	return idx
}

func (p *Prefixed) write(w io.Writer, data []byte) error {
	if len(data) == 0 {
		return nil
	}

	p.mutex.Lock()
	p.pending = append(p.pending, writeJob{writer: w, data: data})
	if p.writing {
		p.mutex.Unlock()
		return nil
	}
	p.writing = true

	finished := false
	defer func() {
		if !finished {
			p.mutex.Lock()
			p.writing = false
			p.mutex.Unlock()
		}
	}()

	var firstErr error
	for len(p.pending) > 0 {
		batch := p.pending
		p.pending = nil
		p.mutex.Unlock()

		for _, job := range batch {
			if _, err := job.writer.Write(job.data); err != nil && firstErr == nil {
				firstErr = err
			}
		}

		p.mutex.Lock()
	}

	p.writing = false
	finished = true
	p.mutex.Unlock()
	return firstErr
}
