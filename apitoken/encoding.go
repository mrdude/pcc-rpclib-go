package apitoken

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/vmihailenco/msgpack/v5"
)

// Encoding is a method of converting
// an object into []byte
type Encoding int

const (
	JsonEncoding    Encoding = iota
	MsgpackEncoding Encoding = iota

	DefaultEncoding = JsonEncoding
)

func (enc Encoding) Encode(v any) ([]byte, error) {
	switch enc {
	case JsonEncoding:
		return json.Marshal(v)
	case MsgpackEncoding:
		var buf bytes.Buffer
		enc := msgpack.NewEncoder(&buf)
		enc.SetCustomStructTag("json")

		err := enc.Encode(v)
		return buf.Bytes(), err
	default:
		return nil, fmt.Errorf("unknown encoder: %d", enc)
	}
}

func (enc Encoding) Decode(data []byte, v any) error {
	switch enc {
	case JsonEncoding:
		return json.Unmarshal(data, v)
	case MsgpackEncoding:
		dec := msgpack.NewDecoder(bytes.NewReader(data))
		dec.SetCustomStructTag("json")
		return dec.Decode(v)
	default:
		return fmt.Errorf("unknown encoder: %s", enc.String())
	}
}

func (enc Encoding) String() string {
	switch enc {
	case JsonEncoding:
		return "json"
	case MsgpackEncoding:
		return "msgpack"
	default:
		return fmt.Sprintf("unknown[%d]", enc)
	}
}
