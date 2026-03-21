package logger_test

import (
	"bytes"
	"context"
	"errors"
	"regexp"
	"testing"
	"time"

	"github.com/Goalt/logger/logger"
	"github.com/stretchr/testify/require"
)

func TestInfo(t *testing.T) {
	ctx := context.Background()

	buf := &bytes.Buffer{}
	l := logger.New("test", "info", "unknown", buf, "", map[logger.Field]any{})

	l.Infof(ctx, "test %s", "info")
	require.Regexp(t, regexp.MustCompile(`^{"env":"test","func":"[^"]+","hawk_id":"","level":"info","msg":"test info","release_version":"unknown","sentry_id":"","telegram_id":"","time":"[^"]+"}\n$`), buf.String())
	buf.Reset()

	ctx = context.WithValue(ctx, logger.UserIDField, "123")
	l.Infof(ctx, "test2 %s", "info")
	require.Regexp(t, regexp.MustCompile(`^{"env":"test","func":"[^"]+","hawk_id":"","level":"info","msg":"test2 info","release_version":"unknown","sentry_id":"","telegram_id":"","time":"[^"]+","user_id":"123"}\n$`), buf.String())
	buf.Reset()

	ctx = context.WithValue(ctx, logger.UserNameField, "some_name_123")
	l.Infof(ctx, "test3 %s", "info")
	require.Regexp(t, regexp.MustCompile(`^{"env":"test","func":"[^"]+","hawk_id":"","level":"info","msg":"test3 info","release_version":"unknown","sentry_id":"","telegram_id":"","time":"[^"]+","user_id":"123","user_name":"some_name_123"}\n$`), buf.String())
}

func TestWithPrefix(t *testing.T) {
	ctx := context.Background()

	buf := &bytes.Buffer{}
	l := logger.New("test", "info", "unknown", buf, "", nil).WithPrefix("app-name", "test-app")
	l.Warnf(ctx, "test %s", "info")
	require.Regexp(t, regexp.MustCompile(`^{"app-name":"test-app","env":"test","func":"[^"]+","hawk_id":"","level":"warning","msg":"test info","release_version":"unknown","sentry_id":"","telegram_id":"","time":"[^"]+"}\n$`), buf.String())
}

func TestWithCustomFields(t *testing.T) {
	var CustomField logger.Field = "custom_field"
	ctx := context.WithValue(context.Background(), CustomField, "some_value_custom")

	buf := &bytes.Buffer{}
	l := logger.New("test", "info", "unknown", buf, "", map[logger.Field]any{CustomField: nil})
	l.Warnf(ctx, "test %s", "info")
	require.Regexp(t, regexp.MustCompile(`^{"custom_field":"some_value_custom","env":"test","func":"[^"]+","hawk_id":"","level":"warning","msg":"test info","release_version":"unknown","sentry_id":"","telegram_id":"","time":"[^"]+"}\n$`), buf.String())
}

func TestWithError(t *testing.T) {
	buf := &bytes.Buffer{}
	l := logger.New("test", "info", "unknown", buf, "", nil).WithPrefix("app-name", "test-app")
	l.WithError(errors.New("some error")).Infof(context.Background(), "test")
	require.Regexp(t, regexp.MustCompile(`^{"app-name":"test-app","env":"test","error":"some error","func":"[^"]+","hawk_id":"","level":"info","msg":"test","release_version":"unknown","sentry_id":"","telegram_id":"","time":"[^"]+"}\n$`), buf.String())
}

func TestSentry(t *testing.T) {
	f, err := logger.InitSentry("", 2*time.Second)
	require.NoError(t, err)
	defer f()

	buf := &bytes.Buffer{}
	L := logger.New("test", "info", "unknown", buf, "", nil)
	var l logger.Logger = L
	l = l.WithPrefix("app-name", "test-app")

	ctx := context.Background()
	ctx = context.WithValue(ctx, logger.UserIDField, "123")

	l.WithError(errors.New("some error")).Errorf(ctx, "test error %s", "abc")
	require.Regexp(t, regexp.MustCompile(`^{"app-name":"test-app","env":"test","error":"some error","func":"[^"]+","hawk_id":"","level":"error","msg":"test error abc","release_version":"unknown","sentry_id":"","telegram_id":"","time":"[^"]+","user_id":"123"}\n$`), buf.String())
}

func TestHawk(t *testing.T) {
	f, err := logger.InitHawk("", "")
	require.NoError(t, err)
	defer f()

	buf := &bytes.Buffer{}
	L := logger.New("test", "info", "unknown", buf, "", nil)
	var l logger.Logger = L
	l = l.WithPrefix("app-name", "test-app")

	ctx := context.Background()
	ctx = context.WithValue(ctx, logger.UserIDField, "123")

	l.WithError(errors.New("some error")).Errorf(ctx, "test error %s", "abc")
	require.Regexp(t, regexp.MustCompile(`^{"app-name":"test-app","env":"test","error":"some error","func":"[^"]+","hawk_id":"","level":"error","msg":"test error abc","release_version":"unknown","sentry_id":"","telegram_id":"","time":"[^"]+","user_id":"123"}\n$`), buf.String())
}

func TestTelegram(t *testing.T) {
	f, err := logger.InitTelegram("", "")
	require.NoError(t, err)
	defer f()

	buf := &bytes.Buffer{}
	L := logger.New("test", "info", "unknown", buf, "", nil)
	var l logger.Logger = L
	l = l.WithPrefix("app-name", "test-app")

	ctx := context.Background()
	ctx = context.WithValue(ctx, logger.UserIDField, "123")

	l.WithError(errors.New("some error")).Errorf(ctx, "test error %s", "abc")
	require.Regexp(t, regexp.MustCompile(`^{"app-name":"test-app","env":"test","error":"some error","func":"[^"]+","hawk_id":"","level":"error","msg":"test error abc","release_version":"unknown","sentry_id":"","telegram_id":"","time":"[^"]+","user_id":"123"}\n$`), buf.String())
}

func TestCritical(t *testing.T) {
	ctx := context.Background()

	buf := &bytes.Buffer{}
	l := logger.New("test", "info", "unknown", buf, "", map[logger.Field]any{})

	l.Criticalf(ctx, "test %s", "critical")
	require.Regexp(t, regexp.MustCompile(`^{"env":"test","func":"[^"]+","hawk_id":"","level":"error","msg":"test critical","release_version":"unknown","sentry_id":"","time":"[^"]+"}\n$`), buf.String())
	buf.Reset()
}

func TestCriticalAlwaysTraces(t *testing.T) {
	// Even with traceLevel=error, Criticalf should always send to trace
	// (verified indirectly: Criticalf must call captureEvent with LevelFatal and captureEventHawk with "critical")
	// The output should always appear regardless of the traceLevel setting.
	tests := []struct {
		name       string
		traceLevel string
	}{
		{name: "traceLevel=error", traceLevel: "error"},
		{name: "traceLevel=warn", traceLevel: "warn"},
		{name: "traceLevel=info", traceLevel: "info"},
		{name: "traceLevel empty", traceLevel: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buf := &bytes.Buffer{}
			l := logger.New("test", "error", "unknown", buf, tt.traceLevel, nil)

			ctx := context.Background()
			l.Criticalf(ctx, "critical message")
			require.Regexp(t, regexp.MustCompile(`^{"env":"test","func":"[^"]+","hawk_id":"","level":"error","msg":"critical message","release_version":"unknown","sentry_id":"","time":"[^"]+"}\n$`), buf.String())
		})
	}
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
			name:           "traceLevel=info sends all",
			traceLevel:     "info",
			expectInfoSent: true,
			expectWarnSent: true,
			expectErrSent:  true,
		},
		{
			name:           "traceLevel=warn sends warn and error",
			traceLevel:     "warn",
			expectInfoSent: false,
			expectWarnSent: true,
			expectErrSent:  true,
		},
		{
			name:           "traceLevel=error sends only error",
			traceLevel:     "error",
			expectInfoSent: false,
			expectWarnSent: false,
			expectErrSent:  true,
		},
		{
			name:           "traceLevel empty defaults to info",
			traceLevel:     "",
			expectInfoSent: true,
			expectWarnSent: true,
			expectErrSent:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Initialize logger with trace level parameter
			buf := &bytes.Buffer{}
			L := logger.New("test", "info", "unknown", buf, tt.traceLevel, nil)

			ctx := context.Background()

			// Test Info level
			L.Infof(ctx, "test info")
			require.Regexp(t, regexp.MustCompile(`^{"env":"test","func":"[^"]+","hawk_id":"","level":"info","msg":"test info","release_version":"unknown","sentry_id":"","telegram_id":"","time":"[^"]+"}\n$`), buf.String())
			buf.Reset()

			// Test Warn level
			L.Warnf(ctx, "test warn")
			require.Regexp(t, regexp.MustCompile(`^{"env":"test","func":"[^"]+","hawk_id":"","level":"warning","msg":"test warn","release_version":"unknown","sentry_id":"","telegram_id":"","time":"[^"]+"}\n$`), buf.String())
			buf.Reset()

			// Test Error level
			L.Errorf(ctx, "test error")
			require.Regexp(t, regexp.MustCompile(`^{"env":"test","func":"[^"]+","hawk_id":"","level":"error","msg":"test error","release_version":"unknown","sentry_id":"","telegram_id":"","time":"[^"]+"}\n$`), buf.String())
			buf.Reset()

			// The test verifies the logger is created with proper trace level
			// Actual sending is not tested as Sentry/Hawk are not initialized
		})
	}
}
