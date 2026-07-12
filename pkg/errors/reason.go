package errors // nolint

const (
	BadRequestReason         = "bad_request"
	UnauthorizedReason       = "unauthorized"
	ForbiddenReason          = "forbidden"
	NotFoundReason           = "not_found"
	ConflictReason           = "conflict"
	InternalServerReason     = "internal_server"
	ServiceUnavailableReason = "service_unavailable"
	GatewayTimeoutReason     = "gateway_timeout"
	ClientClosedReason       = "client_closed"
	TooManyRequestsReason    = "too_many_requests"
)
