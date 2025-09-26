package log

import (
	"github.com/egichandrap/errx/cores"

	"go.uber.org/zap"
)

func ZapHook(z *zap.Logger, extra func(*cores.Error) []zap.Field) func(error) {
	if extra == nil {
		extra = func(e *cores.Error) []zap.Field {
			return []zap.Field{zap.String("err.code", string(e.Code)), zap.String("err.msg", e.Message), zap.Bool("err.retryable", e.Retryable)}
		}
	}
	return func(err error) {
		if err == nil {
			return
		}
		ce := cores.FromError(err)
		z.Error(ce.Error(), extra(ce)...)
	}
}
