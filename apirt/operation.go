package apirt

import (
	"context"
	"errors"
	"net/http"
)

// when returned by an OperationHook, ErrSkipMiddleware indicates
// that neither the remaining middleware nor the call itself should not be executed
var ErrSkipMiddleware = errors.New("skip the rest of the middleware")

type OperationInput struct {
	Header http.Header
	Body   any // a pointer to a serializable object
}

type OperationOutput struct {
	StatusCode int
	Header     http.Header
	Body       any // a pointer to a serializable object
}

type OperationHook func(ctx context.Context, w ResponseWriter, req *Request) error

func invokeOperationWithHooks(
	ctx context.Context,
	w ResponseWriter,
	req *Request,
	middleware []OperationHook,
	impl OperationHook,
) (err error) {
	// execute hooks
	for _, mwf := range middleware {
		err = mwf(ctx, w, req)
		if err != nil {
			if errors.Is(err, ErrSkipMiddleware) {
				err = nil
			}
			return
		}
	}

	// execute the implementation hook
	err = impl(ctx, w, req)
	return err
}
