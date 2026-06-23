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
}

func NewZapLogger(serviceName string) (*zap.SugaredLogger, error) {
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
		return nil, err
	}

	sugar := l.Sugar()
	sugar = sugar.With("service", serviceName)

	return sugar, nil
}
