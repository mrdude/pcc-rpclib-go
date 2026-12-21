package apirt

import (
	"context"
	"net/http"
)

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
			return
		}
	}

	// execute the implementation hook
	err = impl(ctx, w, req)
	return err
}
