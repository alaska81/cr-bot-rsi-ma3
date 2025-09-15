package service

type Logger interface {
	Info(args ...any)
	Infof(format string, args ...any)
	Trace(args ...any)
	Tracef(format string, args ...any)
	Error(args ...any)
	Errorf(format string, args ...any)
}
