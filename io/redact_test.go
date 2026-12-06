package io_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/flowexec/tuikit/io"
)

const (
	testSecret = "hunter2-s3cret"
	testMask   = "****"
)

func maskSecret(s string) string { return strings.ReplaceAll(s, testSecret, testMask) }

func TestWithRedactor_MasksEveryPath(t *testing.T) {
	task := &io.TaskContext{Name: "build"}
	paths := map[string]func(l *io.StandardLogger){
		"Infof":          func(l *io.StandardLogger) { l.Infof("token=%s", testSecret) },
		"Warnf":          func(l *io.StandardLogger) { l.Warnf("token=%s", testSecret) },
		"Errorf":         func(l *io.StandardLogger) { l.Errorf("token=%s", testSecret) },
		"Info kv":        func(l *io.StandardLogger) { l.Info("sent", "response", testSecret) },
		"WrapError":      func(l *io.StandardLogger) { l.WrapError(errors.New("bad "+testSecret), "failed") },
		"Print":          func(l *io.StandardLogger) { l.Print(testSecret + "\n") },
		"Println":        func(l *io.StandardLogger) { l.Println(testSecret) },
		"PrintWithTask":  func(l *io.StandardLogger) { l.PrintWithTask(task, testSecret) },
		"PlainTextError": func(l *io.StandardLogger) { l.PlainTextError(testSecret) },
		"StdOutWriter": func(l *io.StandardLogger) {
			_, _ = io.StdOutWriter{Logger: l}.Write([]byte("out " + testSecret + "\n"))
		},
		"StdErrWriter": func(l *io.StandardLogger) {
			_, _ = io.StdErrWriter{Logger: l}.Write([]byte("err " + testSecret + "\n"))
		},
	}

	for _, mode := range []io.LogMode{io.Text, io.Logfmt, io.JSON} {
		for name, emit := range paths {
			t.Run(string(mode)+"/"+name, func(t *testing.T) {
				logger, readOut, readArchive := archiveLogger(t, mode, io.WithRedactor(maskSecret))
				emit(logger)

				for sink, got := range map[string]string{"output": readOut(), "archive": readArchive()} {
					if strings.Contains(got, testSecret) {
						t.Errorf("%s leaked the secret: %q", sink, got)
					}
					if !strings.Contains(got, testMask) {
						t.Errorf("%s missing the mask: %q", sink, got)
					}
				}
			})
		}
	}
}

func TestWithRedactor_Unset(t *testing.T) {
	logger, readOut, readArchive := archiveLogger(t, io.Text)
	logger.Infof("token=%s", testSecret)
	if !strings.Contains(readOut(), testSecret) || !strings.Contains(readArchive(), testSecret) {
		t.Fatal("output changed without a redactor")
	}
}
