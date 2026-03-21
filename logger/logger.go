package logger

import (
	"context"
	"fmt"
	"io"
	"runtime"
	"sync"
	"time"

	"github.com/codex-team/hawk.go"
	"github.com/getsentry/sentry-go"
	"github.com/sirupsen/logrus"
)

const (
	UserIDField   Field = "user_id"
	UserNameField Field = "user_name"

	sentryID = "sentry_id"
	hawkID   = "hawk_id"
)

type (
	Logger interface {
		Infof(ctx context.Context, format string, args ...any)
		Warnf(ctx context.Context, format string, args ...any)
		Errorf(ctx context.Context, format string, args ...any)
		Criticalf(ctx context.Context, format string, args ...any)
		WithPrefix(k, v string) Logger
		WithError(err error) Logger
	}

	logger struct {
		l              *logrus.Entry
		env            string
		releaseVersion string
		hawkCatcher    *hawk.Catcher
		traceLevel     logrus.Level
		ctxFields      map[Field]any
	}

	Field string
)

var _ Logger = &logger{}

var (
	globalHawkCatcher *hawk.Catcher
	hawkMutex         sync.RWMutex
)

func New(
	env string,
	level string,
	releaseVersion string,
	output io.Writer,
	traceLevel string,
	ctxFields map[Field]any,
) *logger {
	l := logrus.New()
	l.SetOutput(output)
	l.SetFormatter(&logrus.JSONFormatter{})

	switch level {
	case "info":
		l.SetLevel(logrus.InfoLevel)
	case "warn":
		l.SetLevel(logrus.WarnLevel)
	case "error":
		l.SetLevel(logrus.ErrorLevel)
	default:
		l.SetLevel(logrus.InfoLevel)
	}

	lEntry := logrus.NewEntry(l)
	lEntry = lEntry.WithField("env", env)
	lEntry = lEntry.WithField("release_version", releaseVersion)

	hawkMutex.RLock()
	catcher := globalHawkCatcher
	hawkMutex.RUnlock()

	// Parse trace level from parameter
	traceLvl := parseTraceLevel(traceLevel)

	return &logger{lEntry, env, releaseVersion, catcher, traceLvl, ctxFields}
}

func (l *logger) Infof(ctx context.Context, format string, args ...any) {
	fields := l.getFieldsFromContext(ctx)
	l2 := l.l.WithFields(fields)
	fields = l2.Data

	sentryEventID := l.captureEvent(ctx, sentry.LevelInfo, fields, format, args...)
	hawkEventID := l.captureEventHawk(ctx, "info", fields, format, args...)
	l2.WithField(sentryID, sentryEventID).WithField(hawkID, hawkEventID).Infof(format, args...)
}

func (l *logger) Warnf(ctx context.Context, format string, args ...any) {
	fields := l.getFieldsFromContext(ctx)
	l2 := l.l.WithFields(fields)
	fields = l2.Data

	sentryEventID := l.captureEvent(ctx, sentry.LevelWarning, fields, format, args...)
	hawkEventID := l.captureEventHawk(ctx, "warning", fields, format, args...)
	l2.WithField(sentryID, sentryEventID).WithField(hawkID, hawkEventID).Warnf(format, args...)
}

func (l *logger) Errorf(ctx context.Context, format string, args ...any) {
	fields := l.getFieldsFromContext(ctx)
	l2 := l.l.WithFields(fields)
	fields = l2.Data

	sentryEventID := l.captureEvent(ctx, sentry.LevelError, fields, format, args...)
	hawkEventID := l.captureEventHawk(ctx, "error", fields, format, args...)
	l2.WithField(sentryID, sentryEventID).WithField(hawkID, hawkEventID).Errorf(format, args...)
}

func (l *logger) Criticalf(ctx context.Context, format string, args ...any) {
	fields := l.getFieldsFromContext(ctx)
	l2 := l.l.WithFields(fields)
	fields = l2.Data

	// Critical always sends to trace regardless of traceLevel
	sentryEventID := l.captureEvent(ctx, sentry.LevelFatal, fields, format, args...)
	hawkEventID := l.captureEventHawk(ctx, "critical", fields, format, args...)
	l2.WithField(sentryID, sentryEventID).WithField(hawkID, hawkEventID).Errorf(format, args...)
}

func (l *logger) WithPrefix(k, v string) Logger {
	return &logger{l.l.WithField(k, v), l.env, l.releaseVersion, l.hawkCatcher, l.traceLevel, l.ctxFields}
}

func (l *logger) WithError(err error) Logger {
	return &logger{l.l.WithError(err), l.env, l.releaseVersion, l.hawkCatcher, l.traceLevel, l.ctxFields}
}

func (l *logger) getFieldsFromContext(ctx context.Context) logrus.Fields {
	result := make(logrus.Fields)
	for fieldName := range l.ctxFields {
		if val := ctx.Value(fieldName); val != nil {
			result[string(fieldName)] = val
		}
	}

	// set user_id
	if val := ctx.Value(UserIDField); val != nil {
		result[string(UserIDField)] = val
	}

	// set user_name
	if val := ctx.Value(UserNameField); val != nil {
		result[string(UserNameField)] = val
	}

	// set report caller
	_, file, line, ok := runtime.Caller(2)
	if !ok {
		result["func"] = "unknown"
		return result
	}

	val := fmt.Sprintf("%s:%d", file, line)
	result["func"] = val

	return result
}

func parseTraceLevel(level string) logrus.Level {
	switch level {
	case "info":
		return logrus.InfoLevel
	case "warn":
		return logrus.WarnLevel
	case "error":
		return logrus.ErrorLevel
	default:
		// Default to InfoLevel if not specified or invalid
		return logrus.InfoLevel
	}
}

func InitSentry(dsn string, flushTime time.Duration) (func(), error) {
	if dsn == "" {
		return func() {}, nil
	}

	err := sentry.Init(sentry.ClientOptions{
		Dsn:              dsn,
		EnableTracing:    true,
		TracesSampleRate: 1.0,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to init sentry: %w", err)
	}

	return func() {
		sentry.Flush(flushTime)
	}, nil
}

func InitHawk(token string, domain string) (func(), error) {
	if token == "" {
		return func() {}, nil
	}

	options := hawk.DefaultHawkOptions()
	options.AccessToken = token
	options.Domain = domain

	catcher, err := hawk.New(options)
	if err != nil {
		return nil, fmt.Errorf("failed to init hawk: %w", err)
	}

	hawkMutex.Lock()
	globalHawkCatcher = catcher
	hawkMutex.Unlock()

	go catcher.Run()

	return func() {
		catcher.Stop()
	}, nil
}

func (l *logger) captureEvent(
	ctx context.Context,
	level sentry.Level,
	fields logrus.Fields,
	format string,
	args ...any,
) string {
	if sentry.CurrentHub() == nil {
		return ""
	}

	// Convert sentry.Level to logrus.Level for comparison
	var logLevel logrus.Level
	switch level {
	case sentry.LevelInfo:
		logLevel = logrus.InfoLevel
	case sentry.LevelWarning:
		logLevel = logrus.WarnLevel
	case sentry.LevelError:
		logLevel = logrus.ErrorLevel
	default:
		logLevel = logrus.InfoLevel
	}

	// Check if the log level meets the trace level threshold
	// Lower numeric values in logrus mean more severe logs
	// Only send if logLevel is at or more severe than traceLevel
	// Fatal/Critical always bypasses the traceLevel check
	if level != sentry.LevelFatal && logLevel > l.traceLevel {
		return ""
	}

	event := sentry.NewEvent()
	event.Level = level
	event.Message = fmt.Sprintf(format, args...)

	fieldsFormatted := map[string]interface{}{}
	for k, v := range fields {
		if err, ok := v.(error); ok {
			fieldsFormatted[k] = err.Error()
			continue
		}

		fieldsFormatted[k] = v
	}

	transaction := sentry.TransactionFromContext(ctx)
	if transaction != nil {
		transaction.Data = fields
		transaction.Description = fmt.Sprintf(format, args...)
		event.Transaction = transaction.TraceID.String()
	}

	event.Extra = fieldsFormatted
	event.Release = l.releaseVersion
	event.Environment = l.env

	if val, ok := fields[string(UserIDField)].(string); ok {
		event.User.ID = val
	}

	id := sentry.CaptureEvent(event)
	if id == nil {
		return ""
	}

	return string(*id)
}

func (l *logger) captureEventHawk(
	_ context.Context,
	level string,
	fields logrus.Fields,
	format string,
	args ...any,
) string {
	if l.hawkCatcher == nil {
		return ""
	}

	// Convert level string to logrus.Level for comparison
	var logLevel logrus.Level
	switch level {
	case "info":
		logLevel = logrus.InfoLevel
	case "warning":
		logLevel = logrus.WarnLevel
	case "error":
		logLevel = logrus.ErrorLevel
	default:
		logLevel = logrus.InfoLevel
	}

	// Check if the log level meets the trace level threshold
	// Lower numeric values in logrus mean more severe logs
	// Only send if logLevel is at or more severe than traceLevel
	// Critical always bypasses the traceLevel check
	if level != "critical" && logLevel > l.traceLevel {
		return ""
	}

	message := fmt.Sprintf(format, args...)
	err := fmt.Errorf("[%s] %s", level, message)

	// Prepare context data
	contextData := make(map[string]interface{})
	for k, v := range fields {
		if errVal, ok := v.(error); ok {
			contextData[k] = errVal.Error()
			continue
		}
		contextData[k] = v
	}

	// Build options for Hawk
	options := []hawk.HawkAdditionalParams{
		hawk.WithContext(contextData),
		hawk.WithRelease(l.releaseVersion),
	}

	// Add user information if available
	if val, ok := fields[string(UserIDField)].(string); ok {
		userName := ""
		if nameVal, nameOk := fields[string(UserNameField)].(string); nameOk {
			userName = nameVal
		}
		options = append(options, hawk.WithUser(hawk.AffectedUser{
			Id:   val,
			Name: userName,
		}))
	}

	// Catch the error
	catchErr := l.hawkCatcher.Catch(err, options...)
	if catchErr != nil {
		// If we fail to send to Hawk, we don't want to fail the logging
		return ""
	}

	// Return timestamp-based ID for tracking
	return fmt.Sprintf("hawk_%d", time.Now().UnixNano())
}
