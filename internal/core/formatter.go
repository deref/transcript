package core

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"strings"
)

// FormatTranscript normalizes transcript syntax without executing commands.
func FormatTranscript(ctx context.Context, r io.Reader) (*bytes.Buffer, error) {
	f := &formatter{}
	interp := Interpreter{Handler: f}
	if err := interp.execTranscript(ctx, r, normalizeSyntax); err != nil {
		return nil, err
	}
	if bytes.HasSuffix(f.buf.Bytes(), []byte("\n\n")) {
		f.buf.Truncate(f.buf.Len() - 1)
	}
	return &f.buf, nil
}

// Accept extra spacing around syntax without trimming literal arguments.
func normalizeSyntax(line string) string {
	trimmed := strings.TrimSpace(line)
	switch {
	case strings.HasPrefix(trimmed, "#"):
		return trimmed
	case strings.HasPrefix(line, "? "):
		return fmt.Sprintf("? %s", strings.TrimSpace(line[2:]))
	case strings.HasPrefix(line, "% "):
		return fmt.Sprintf("%% %s", trimShellSpace(line[2:]))
	default:
		return line
	}
}

type formatter struct {
	buf bytes.Buffer
}

func (f *formatter) HandleComment(ctx context.Context, text string) error {
	if !strings.HasPrefix(text, "#") {
		if f.buf.Len() > 0 && !bytes.HasSuffix(f.buf.Bytes(), []byte("\n\n")) {
			f.buf.WriteByte('\n')
		}
		return nil
	}
	writeLine(&f.buf, "#", strings.TrimSpace(text[1:]))
	return nil
}

func (f *formatter) HandleRun(ctx context.Context, command string) error {
	// Multiline commands may contain literal whitespace in here-documents.
	if !strings.Contains(command, "\n") {
		command = trimShellSpace(command)
	}
	writeCommand(&f.buf, command)
	return nil
}

func trimShellSpace(s string) string {
	s = strings.TrimLeft(s, " \t")
	trimmed := strings.TrimRight(s, " \t")
	// A backslash can quote the following space.
	if strings.HasSuffix(trimmed, "\\") {
		return s
	}
	return trimmed
}

func (f *formatter) HandleOutput(ctx context.Context, fd int, line string) error {
	writeLine(&f.buf, fmt.Sprint(fd), line)
	return nil
}

func (f *formatter) HandleFileOutput(ctx context.Context, fd int, path string) error {
	writeLine(&f.buf, fmt.Sprintf("%d<", fd), path)
	return nil
}

func (f *formatter) HandleNoNewline(ctx context.Context, fd int) error {
	fmt.Fprintln(&f.buf, "% no-newline")
	return nil
}

func (f *formatter) HandleDep(ctx context.Context, payload string) error {
	fmt.Fprintf(&f.buf, "%% dep %s\n", trimShellSpace(payload))
	return nil
}

func (f *formatter) HandleExitCode(ctx context.Context, code int) error {
	fmt.Fprintf(&f.buf, "? %d\n", code)
	return nil
}

func (f *formatter) HandleEnd(ctx context.Context) error {
	return nil
}
