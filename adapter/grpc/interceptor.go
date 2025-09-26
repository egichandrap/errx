package grpc

import (
	"context"
	"github.com/egichandrap/errx/cores"

	grpc "google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	statuspkg "google.golang.org/grpc/status"
)

func mapCodeToGRPC(c cores.Code, retryable bool) codes.Code {
	if retryable {
		return codes.Unavailable
	}
	switch c {
	case "NOT_FOUND":
		return codes.NotFound
	case "INVALID_ARGUMENT":
		return codes.InvalidArgument
	case "UNAUTHENTICATED":
		return codes.Unauthenticated
	default:
		return codes.Internal
	}
}

func UnaryServerInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		resp, err := handler(ctx, req)
		if err == nil {
			return resp, nil
		}
		e := cores.FromError(err)
		st := statuspkg.New(mapCodeToGRPC(e.Code, e.Retryable), e.Error())
		return nil, st.Err()
	}
}
