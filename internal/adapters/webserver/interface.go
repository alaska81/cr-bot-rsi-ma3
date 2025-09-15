package webserver

type Service interface {
	Rsi(side string)
	Ma3(side string)
}

type Logger interface {
	Info(args ...any)
	Infof(format string, args ...any)
	Trace(args ...any)
	Tracef(format string, args ...any)
	Error(args ...any)
	Errorf(format string, args ...any)
}
