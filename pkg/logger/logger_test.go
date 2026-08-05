package logger

import (
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNew_SetsLevel(t *testing.T) {
	l := New(slog.LevelDebug)
	assert.Equal(t, slog.LevelDebug, l.Level())
}

func TestLogger_Levels(t *testing.T) {
	l := New(slog.LevelInfo)
	l.Debug("hidden", "k", "v")
	l.Info("shown", "k", "v")
	l.Warn("warned")
	l.Error("errored")
}

func TestLogger_WithGroup(t *testing.T) {
	l := New(slog.LevelInfo)
	g := l.WithGroup("cfg")
	assert.Equal(t, slog.LevelInfo, g.Level())
	g.Info("nested")
}

func TestLogger_WithAttrs(t *testing.T) {
	l := New(slog.LevelInfo)
	a := l.WithAttrs(slog.String("user", "alice"))
	assert.Equal(t, slog.LevelInfo, a.Level())
	a.Info("login")
}
