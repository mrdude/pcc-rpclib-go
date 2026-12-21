package apirt

import (
	"context"
	"fmt"
	"net/http"
	"strings"
)

const callKeyContextKey = contextKey("call-key")

type CallKey struct {
	Namespace     string // a reversed domain name. is optional
	ApiName       string
	OperationName string
}

func WithCallKey(ctx context.Context, key CallKey) context.Context {
	return context.WithValue(ctx, callKeyContextKey, &key)
}

func GetCallKey(ctx context.Context) CallKey {
	ser := ctx.Value(ctx)
	if ser == nil {
		return CallKey{}
	}

	return *ser.(*CallKey)
}

func (key *CallKey) String() string {
	if key.Namespace == "" {
		return fmt.Sprintf("%s/%s", key.ApiName, key.OperationName)
	}

	return fmt.Sprintf("%s.%s/%s", key.Namespace, key.ApiName, key.OperationName)
}

// TODO export this function?
func parseCallKey(path string, apiPrefix string) (key CallKey, err error) {
	path = path[len(apiPrefix)+1:]
	sp := strings.SplitN(path, "/", 2)

	if len(sp) != 2 {
		err = &Exception{
			err:     nil,
			status:  http.StatusBadRequest,
			message: "unknown call",
		}
		return
	}

	// sp[0] is of the form <namespace>.<service-name> or <service-name>
	i := strings.LastIndex(sp[0], ".")
	if i == -1 {
		key.Namespace = ""
		key.ApiName = sp[0]
	} else {
		key.Namespace = sp[0][:i]
		key.ApiName = sp[0][i+1:]
	}

	key.OperationName = sp[1]
	return
}
