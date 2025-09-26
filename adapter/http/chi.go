package http

// Chi usage: reuse Middleware from std.go when using chi.Router.
// Example:
// r.Method("GET", "/user", httpadapter.Middleware(handler, mapFunc))
