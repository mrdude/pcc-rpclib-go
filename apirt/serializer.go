package apirt

import (
	"bytes"
	"context"
	"encoding/json"

	"github.com/mrdude/pcc-rpclib-go/apirt/internal/blockio"
	"github.com/vmihailenco/msgpack/v5"
)

const serializerContextKey = contextKey("serializer")

func WithSerializer(ctx context.Context, ser *Serializer) context.Context {
	return context.WithValue(ctx, serializerContextKey, ser)
}

func GetSerializer(ctx context.Context) *Serializer {
	ser := ctx.Value(serializerContextKey)
	if ser == nil {
		return nil
	}

	return ser.(*Serializer)
}

type Serializer struct {
	name string
	mime string
	q    float64 // a value between 0 and 1 that represents this serializer's priority; higher priority serializers are preferred

	marshalFn   func(v any) ([]byte, error)
	unmarshalFn func(data []byte, v any) error
	emptyBodyFn func() []byte
}

type decoderImpl interface {
	Decode(v any) error
}

func (ser *Serializer) Name() string {
	return ser.name
}

func (ser *Serializer) MimeType() string {
	return ser.mime
}

func (ser *Serializer) Marshal(v any) ([]byte, error) {
	return ser.marshalFn(v)
}

func (ser *Serializer) Unmarshal(data []byte, v any) error {
	return ser.unmarshalFn(data, v)
}

func (ser *Serializer) GetEmptyBody() []byte {
	return ser.emptyBodyFn()
}

var jsonSerializer = &Serializer{
	name:        "json",
	mime:        "application/json",
	q:           0.75,
	marshalFn:   json.Marshal,
	unmarshalFn: json.Unmarshal,
	emptyBodyFn: func() []byte {
		return []byte("{}")
	},
}

var blockIOSerializer = &Serializer{
	name:        "block-io",
	mime:        "application/x.block-io",
	q:           0.25,
	marshalFn:   blockio.Marshal,
	unmarshalFn: blockio.Unmarshal,
	emptyBodyFn: func() []byte { return []byte("") },
}

var msgpackSerializer = &Serializer{
	name: "msgpack",
	mime: "application/msgpack",
	q:    1.0,
	marshalFn: func(v any) ([]byte, error) {
		var buf bytes.Buffer
		enc := msgpack.NewEncoder(&buf)
		enc.SetCustomStructTag("json")

		err := enc.Encode(v)
		return buf.Bytes(), err
	},
	unmarshalFn: func(data []byte, v any) error {
		dec := msgpack.NewDecoder(bytes.NewReader(data))
		dec.SetCustomStructTag("json")
		return dec.Decode(v)
	},
	emptyBodyFn: func() []byte { return []byte{128} },
}

var serializers = []*Serializer{
	jsonSerializer,
	blockIOSerializer,
	msgpackSerializer,
}

func GetDefaultSerializer() *Serializer {
	return serializers[0]
}

func GetJsonSerializer() *Serializer {
	return jsonSerializer
}

func GetMsgpackSerializer() *Serializer {
	return msgpackSerializer
}

func FindSerializerByMime(mimeType string, defaultSerializer *Serializer) *Serializer {
	// Technically, I should use a map for this so
	// that lookups are O(1) instead of O(n)
	//
	// However, in practice, the serializers list will
	// always be pretty short, so n will always be tiny.
	for _, ser := range serializers {
		if ser.mime == mimeType {
			return ser
		}
	}

	return defaultSerializer
}
