package logger

import (
	"bytes"
	"strings"
	"testing"
)

func TestParseLevel(t *testing.T) {
	cases := []struct {
		input string
		want  Level
	}{
		{"debug", LevelDebug}, {"INFO", LevelInfo}, {"warn", LevelWarn}, {"warning", LevelWarn}, {"error", LevelError}, {"bogus", LevelInfo},
	}
	for _, c := range cases {
		if got := ParseLevel(c.input); got != c.want {
			t.Errorf("ParseLevel(%q) = %v, want %v", c.input, got, c.want)
		}
	}
}

func TestLoggerFilters(t *testing.T) {
	var buf bytes.Buffer
	log := New(&buf, LevelWarn)
	log.Debug("debug")
	log.Info("info")
	log.Warn("warn")
	log.Error("error")
	out := buf.String()
	if strings.Contains(out, "debug") || strings.Contains(out, "info") {
		t.Error("debug/info should be filtered")
	}
	if !strings.Contains(out, "warn") || !strings.Contains(out, "error") {
		t.Error("warn/error should be emitted")
	}
}

func TestLoggerWithFields(t *testing.T) {
	var buf bytes.Buffer
	log := New(&buf, LevelInfo).With("service", "linkhub")
	log.Info("started", "port", "8080")
	out := buf.String()
	if !strings.Contains(out, "service=linkhub") {
		t.Errorf("missing parent field: %q", out)
	}
	if !strings.Contains(out, "port=8080") {
		t.Errorf("missing call field: %q", out)
	}
}

func TestLoggerWithDoesNotMutateParent(t *testing.T) {
	var buf1 bytes.Buffer
	var buf2 bytes.Buffer
	parent := NewForTest(&buf1, LevelInfo)
	child := parent.With("service", "linkhub").With("child", "yes")
	parent.Info("parent", "field", "from-parent")
	if strings.Contains(buf1.String(), "child=yes") {
		t.Error("parent should not inherit child fields")
	}
	child.Info("child", "field", "from-child")
	if !strings.Contains(child.Buffer().String(), "child=yes") {
		t.Errorf("child should have its fields, got: %s", child.Buffer().String())
	}
	_ = buf2 // suppress unused
}

func TestLevelString(t *testing.T) {
	if LevelInfo.String() != "INFO" {
		t.Errorf("LevelInfo.String() = %q", LevelInfo.String())
	}
}

func TestSetLevel(t *testing.T) {
	var buf bytes.Buffer
	log := New(&buf, LevelError)
	log.Info("suppressed")
	if buf.Len() > 0 {
		t.Error("should be suppressed at error level")
	}
	log.SetLevel(LevelInfo)
	log.Info("visible")
	if !strings.Contains(buf.String(), "visible") {
		t.Error("should be visible after SetLevel")
	}
}
