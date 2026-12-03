package constants

// API error codes (normalized across the platform). The response envelope is always
// `{code, data, msg}`; the HTTP status mirrors the code's class (4xx client, 5xx server)
// while the `code` field carries the machine-readable id the dashboard can switch on.
// Keep this file the single source of truth for error semantics.
const (
	CodeSuccess      = 0    // success
	CodeUnauthorized = 401  // unauthorized (invalid token, missing token, or expired token)
	CodeForbidden    = 403  // forbidden (valid token but insufficient permissions)
	CodeNotFound     = 404  // not found (resource does not exist)
	CodeConflict     = 409  // conflict (resource already exists, or version mismatch)
	CodeValidation   = 422  // validation error (request body or query params failed validation)
	CodeInternal     = 500  // internal server error (unexpected failure, e.g. database down)
	CodeDB           = 5001 // database error (e.g. connection failure, query error)
	CodeProvider     = 502  // provider error (e.g. Stripe, Twilio, or other third-party service failure)
)
