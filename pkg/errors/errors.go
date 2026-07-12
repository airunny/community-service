package errors // nolint

import (
	"net/http"

	"github.com/go-kratos/kratos/v2/errors"
)

var (
	ErrBadRequest         = errors.New(http.StatusBadRequest, BadRequestReason, BadRequestReason)
	ErrUnauthorized       = errors.New(http.StatusUnauthorized, UnauthorizedReason, UnauthorizedReason)
	ErrForbidden          = errors.New(http.StatusForbidden, ForbiddenReason, ForbiddenReason)
	ErrNotFound           = errors.New(http.StatusNotFound, NotFoundReason, NotFoundReason)
	ErrConflict           = errors.New(http.StatusConflict, ConflictReason, ConflictReason)
	ErrTooManyRequests    = errors.New(http.StatusTooManyRequests, TooManyRequestsReason, TooManyRequestsReason)
	ErrClientClosed       = errors.New(499, ClientClosedReason, ClientClosedReason)
	ErrInternalServer     = errors.New(http.StatusInternalServerError, InternalServerReason, InternalServerReason)
	ErrServiceUnavailable = errors.New(http.StatusServiceUnavailable, ServiceUnavailableReason, ServiceUnavailableReason)
	ErrGatewayTimeout     = errors.New(http.StatusGatewayTimeout, GatewayTimeoutReason, GatewayTimeoutReason)
)

func WithReason(e *errors.Error, in string) *errors.Error {
	return errors.New(int(e.Code), in, e.Message)
}

func WithMessage(e *errors.Error, msg string) *errors.Error {
	return errors.New(int(e.Code), e.Reason, msg)
}
