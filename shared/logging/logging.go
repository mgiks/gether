package logging

type Logger interface {
	Errorw(msg string, keysAndValues ...any)
	Infow(msg string, keysAndValues ...any)
	Info(args ...any)
	Fatalw(msg string, keysAndValues ...any)
	Debugw(msg string, keysAndValues ...any)
}
