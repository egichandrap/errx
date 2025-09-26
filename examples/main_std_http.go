package main

import (
	httpadapter "errx/adapter/http"
	"errx/codes"
	"errx/cores"
	"net/http"
)

func mapCode(c cores.Code) int {
	switch c {
	case cores.Code(codes.NotFound):
		return http.StatusNotFound
	default:
		return http.StatusInternalServerError
	}
}

func main() {
	h := httpadapter.Middleware(func(w http.ResponseWriter, r *http.Request) error {
		return cores.New("user not found", cores.WithCode(cores.Code(codes.NotFound)), cores.WithMeta("user_id", 12))
	}, mapCode)
	http.HandleFunc("/user", h)
	http.ListenAndServe(":8080", nil)
}
