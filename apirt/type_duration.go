package apirt

import (
	"encoding/json"
	"time"

	"github.com/vmihailenco/msgpack/v5"
)

var _ json.Marshaler = &Duration{}
var _ json.Unmarshaler = &Duration{}

type Duration struct {
	time.Duration
}

type durationWireFormat struct {
	Micros  int64 `json:"micros" msgpack:"micros"`
	Nanos   int64 `json:"nanos" msgpack:"nanos"`
	Seconds int64 `json:"seconds" msgpack:"seconds"`
}

func (d *Duration) toWireFormat() *durationWireFormat {
	return &durationWireFormat{
		Micros:  d.Duration.Microseconds(),
		Nanos:   d.Duration.Nanoseconds(),
		Seconds: int64(d.Duration.Seconds()),
	}
}

func (d Duration) MarshalJSON() ([]byte, error) {
	return json.Marshal(d.toWireFormat())
}

func (d *Duration) UnmarshalJSON(js []byte) (err error) {
	var wire durationWireFormat
	err = json.Unmarshal(js, &wire)
	if err != nil {
		return
	}

	d.Duration = time.Duration(wire.Micros) * time.Microsecond
	return nil
}

func (d Duration) EncodeMsgpack(encoder *msgpack.Encoder) error {
	return encoder.Encode(d.toWireFormat())
}

func (d *Duration) DecodeMsgpack(decoder *msgpack.Decoder) (err error) {
	var wire durationWireFormat
	err = decoder.Decode(&wire)
	if err != nil {
		return
	}

	d.Duration = time.Duration(wire.Micros) * time.Microsecond
	return nil
}
