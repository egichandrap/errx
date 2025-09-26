package log

import (
	"github.com/egichandrap/errx/cores"

	"github.com/sirupsen/logrus"
)

func LogrusHook(l *logrus.Logger, extra func(*cores.Error) logrus.Fields) func(error) {
	if extra == nil {
		extra = func(e *cores.Error) logrus.Fields {
			return logrus.Fields{"err.code": string(e.Code), "err.msg": e.Message}
		}
	}
	return func(err error) {
		if err == nil {
			return
		}
		ce := cores.FromError(err)
		l.WithFields(extra(ce)).Error(ce.Error())
	}
}
