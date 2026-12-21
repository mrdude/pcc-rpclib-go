package apirt

import (
	"encoding/json"
	"time"
)

var _ json.Marshaler = &Duration{}
var _ json.Unmarshaler = &Duration{}

type Duration struct {
	time.Duration
}

type durationWireFormat struct {
	Micros  int64 `json:"micros"`
	Nanos   int64 `json:"nanos"`
	Seconds int64 `json:"seconds"`
}

func (d Duration) MarshalJSON() ([]byte, error) {
	return json.Marshal(&durationWireFormat{
		Micros:  d.Duration.Microseconds(),
		Nanos:   d.Duration.Nanoseconds(),
		Seconds: int64(d.Duration.Seconds()),
	})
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
