package errors

import (
	"errors"
	"fmt"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Kind classifies an error into a high-level category.
type Kind int

const (
	KindUnknown Kind = iota
	KindNotFound
	KindUnauthorized
	KindForbidden
	KindValidation
	KindConflict
	KindUnimplemented
	KindInternal
)

func (k Kind) String() string {
	switch k {
	case KindNotFound:
		return "not_found"
	case KindUnauthorized:
		return "unauthorized"
	case KindForbidden:
		return "forbidden"
	case KindValidation:
		return "validation"
	case KindConflict:
		return "conflict"
	case KindUnimplemented:
		return "unimplemented"
	case KindInternal:
		return "internal"
	default:
		return "unknown"
	}
}

// Error is the standard application error type.
type Error struct {
	Kind    Kind
	Message string
	Op      string // logical operation (e.g. "identity.Register")
	Err     error  // underlying error
}

func (e *Error) Error() string {
	if e.Op != "" {
		return fmt.Sprintf("%s: %s", e.Op, e.Message)
	}
	return e.Message
}

func (e *Error) Unwrap() error {
	return e.Err
}

// Construction helpers --------------------------------------------------------

func NotFound(op, msg string) *Error {
	return &Error{Kind: KindNotFound, Op: op, Message: msg}
}

func Unauthorized(op, msg string) *Error {
	return &Error{Kind: KindUnauthorized, Op: op, Message: msg}
}

func Forbidden(op, msg string) *Error {
	return &Error{Kind: KindForbidden, Op: op, Message: msg}
}

func Validation(op, msg string) *Error {
	return &Error{Kind: KindValidation, Op: op, Message: msg}
}

func Conflict(op, msg string) *Error {
	return &Error{Kind: KindConflict, Op: op, Message: msg}
}

func Unimplemented(op, msg string) *Error {
	return &Error{Kind: KindUnimplemented, Op: op, Message: msg}
}

func Internal(op string, err error) *Error {
	return &Error{Kind: KindInternal, Op: op, Message: "internal error", Err: err}
}

func Wrap(op string, err error) *Error {
	var appErr *Error
	if errors.As(err, &appErr) {
		return &Error{Kind: appErr.Kind, Op: op, Message: appErr.Message, Err: err}
	}
	return Internal(op, err)
}

// gRPC conversion -------------------------------------------------------------

func (k Kind) GRPCCode() codes.Code {
	switch k {
	case KindNotFound:
		return codes.NotFound
	case KindUnauthorized:
		return codes.Unauthenticated
	case KindForbidden:
		return codes.PermissionDenied
	case KindValidation:
		return codes.InvalidArgument
	case KindConflict:
		return codes.AlreadyExists
	case KindUnimplemented:
		return codes.Unimplemented
	case KindInternal:
		return codes.Internal
	default:
		return codes.Unknown
	}
}

// ToGRPCStatus converts an application error to a gRPC status error.
func ToGRPCStatus(err error) error {
	if err == nil {
		return nil
	}
	var appErr *Error
	if errors.As(err, &appErr) {
		return status.Error(appErr.Kind.GRPCCode(), appErr.Message)
	}
	return status.Error(codes.Internal, "internal error")
}

// GetKind extracts the Kind from an error. Returns KindUnknown if it isn't an *Error.
func GetKind(err error) Kind {
	var appErr *Error
	if errors.As(err, &appErr) {
		return appErr.Kind
	}
	return KindUnknown
}

// Re-export stdlib helpers so callers only import this package.
var (
	Is  = errors.Is
	As  = errors.As
	New = errors.New
)
