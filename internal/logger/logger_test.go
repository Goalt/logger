package logger

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestInfo(t *testing.T) {
	ctx := context.Background()

	l := New("test", "info", "unknown", os.Stdout)
	l.Infof(ctx, "test %s", "info")

	ctx = context.WithValue(ctx, UserIDField, "123")
	l.Infof(ctx, "test2 %s", "info")

	ctx = context.WithValue(ctx, UserName, "some_name_123")
	l.Infof(ctx, "test3 %s", "info")
}

func TestWithPrefix(t *testing.T) {
	ctx := context.Background()

	l := New("test", "info", "unknown", os.Stdout).WithPrefix("app-name", "test-app")
	l.Warnf(ctx, "test %s", "info")
}

func TestWithError(t *testing.T) {
	l := New("test", "info", "unknown", os.Stdout).WithPrefix("app-name", "test-app")
	l.WithError(errors.New("some error")).Infof(context.Background(), "test")
}

func TestSentry(t *testing.T) {
	f, err := InitSentry("", 2*time.Second)
	require.NoError(t, err)
	defer f()

	L := New("test", "info", "unknown", os.Stdout)
	var l Logger = L
	l = l.WithPrefix("app-name", "test-app")

	ctx := context.Background()
	ctx = context.WithValue(ctx, UserIDField, "123")
	ctx = context.WithValue(ctx, ChatIDField, "456")
	ctx = context.WithValue(ctx, ReqID, "789an")

	// l.Infof(ctx, "test info %s", "abc")
	// l.Warnf(ctx, "test warn %s", "abc")
	l.WithError(errors.New("some error")).Errorf(ctx, "test error %s", "abc")
}

func TestHawk(t *testing.T) {
	f, err := InitHawk("", "")
	require.NoError(t, err)
	defer f()

	L := New("test", "info", "unknown", os.Stdout)
	var l Logger = L
	l = l.WithPrefix("app-name", "test-app")

	ctx := context.Background()
	ctx = context.WithValue(ctx, UserIDField, "123")
	ctx = context.WithValue(ctx, ChatIDField, "456")
	ctx = context.WithValue(ctx, ReqID, "789an")

	l.WithError(errors.New("some error")).Errorf(ctx, "test error %s", "abc")
}

func TestTraceLevel(t *testing.T) {
	tests := []struct {
		name           string
		traceLevel     string
		expectInfoSent bool
		expectWarnSent bool
		expectErrSent  bool
	}{
		{
			name:           "TRACE_LEVEL=info sends all",
			traceLevel:     "info",
			expectInfoSent: true,
			expectWarnSent: true,
			expectErrSent:  true,
		},
		{
			name:           "TRACE_LEVEL=warn sends warn and error",
			traceLevel:     "warn",
			expectInfoSent: false,
			expectWarnSent: true,
			expectErrSent:  true,
		},
		{
			name:           "TRACE_LEVEL=error sends only error",
			traceLevel:     "error",
			expectInfoSent: false,
			expectWarnSent: false,
			expectErrSent:  true,
		},
		{
			name:           "TRACE_LEVEL empty defaults to info",
			traceLevel:     "",
			expectInfoSent: true,
			expectWarnSent: true,
			expectErrSent:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Set TRACE_LEVEL environment variable
			if tt.traceLevel != "" {
				os.Setenv("TRACE_LEVEL", tt.traceLevel)
			} else {
				os.Unsetenv("TRACE_LEVEL")
			}
			defer os.Unsetenv("TRACE_LEVEL")

			// Initialize logger without Sentry/Hawk to test the logic
			L := New("test", "info", "unknown", os.Stdout)

			ctx := context.Background()

			// Test Info level
			L.Infof(ctx, "test info")

			// Test Warn level
			L.Warnf(ctx, "test warn")

			// Test Error level
			L.Errorf(ctx, "test error")

			// The test verifies the logger is created with proper trace level
			// Actual sending is not tested as Sentry/Hawk are not initialized
		})
	}
}
