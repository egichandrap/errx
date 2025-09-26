package grpc

import (
	"github.com/egichandrap/github.com/egichandrap/errx/cores"

	statuspkg "google.golang.org/grpc/status"
)

func FromGRPCStatus(st *statuspkg.Status) *cores.Error {
	if st == nil {
		return nil
	}
	return cores.New(st.Message())
}
