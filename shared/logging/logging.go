package logging

import (
	"github.com/mgiks/gether/shared/env"
	"go.uber.org/zap"
)

type Logger interface {
	Errorw(msg string, keysAndValues ...any)
	Infow(msg string, keysAndValues ...any)
	Info(args ...any)
	Fatalw(msg string, keysAndValues ...any)
	DebugW(msg string, keysAndValues ...any)
}

type ZapLogger struct {
	logger *zap.SugaredLogger
	debug  bool
}

func (l ZapLogger) Errorw(msg string, keysAndValues ...any) {
	l.logger.Errorw(msg, keysAndValues...)
}

func (l ZapLogger) Infow(msg string, keysAndValues ...any) {
	l.logger.Infow(msg, keysAndValues...)
}

func (l ZapLogger) Info(args ...any) {
	l.logger.Info(args...)
}

func (l ZapLogger) Fatalw(msg string, keysAndValues ...any) {
	l.logger.Fatalw(msg, keysAndValues...)
}

func (l ZapLogger) DebugW(msg string, keysAndValues ...any) {
	if !l.debug {
		return
	}

	l.logger.Debugw(msg, keysAndValues...)
}

func NewZapLogger(serviceName string, debug bool) (ZapLogger, error) {
	var (
		l   *zap.Logger
		err error
	)

	environment := env.GetString("ENVIRONMENT", "development")

	if environment == "production" {
		l, err = zap.NewProduction()
	} else {
		l, err = zap.NewDevelopment()
	}

	if err != nil {
		return ZapLogger{}, err
	}

	sugar := l.Sugar()
	sugar = sugar.With("service", serviceName)

	return ZapLogger{
		logger: sugar,
		debug:  debug,
	}, nil
}
