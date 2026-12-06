package io

import (
	stdio "io"
)

// redactWriter applies a redactor to each write before forwarding it. The logger writes each
// entry in a single call, so the redactor always sees whole entries.
type redactWriter struct {
	dst    stdio.Writer
	redact func(string) string
}

func newRedactWriter(dst stdio.Writer, redact func(string) string) stdio.Writer {
	if redact == nil {
		return dst
	}
	return redactWriter{dst: dst, redact: redact}
}

func (w redactWriter) Write(p []byte) (int, error) {
	in := string(p)
	out := w.redact(in)
	if out == in {
		return w.dst.Write(p)
	}
	if _, err := stdio.WriteString(w.dst, out); err != nil {
		return 0, err
	}
	return len(p), nil
}
