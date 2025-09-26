package codes

// Centralized error code definitions for your organization.
// Extend this file with numeric or string codes as necessary.

const (
	// Common HTTP-like errors
	BadRequest   = "BAD_REQUEST"
	NotFound     = "NOT_FOUND"
	Unauthorized = "UNAUTHORIZED"
	Forbidden    = "FORBIDDEN"
	Internal     = "INTERNAL"

	// Domain-specific
	LoadUser    = "LOAD_USER"
	CreateOrder = "CREATE_ORDER"
)
