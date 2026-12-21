package apirt

import (
	"encoding/json"
	"fmt"
	"time"
)

var _ json.Marshaler = &Time{}
var _ json.Unmarshaler = &Time{}

type Time struct {
	time.Time
}

var timestampFormats = []string{
	time.RFC3339Nano,
	time.RFC3339,
}

func (t *Time) MarshalJSON() ([]byte, error) {
	str := t.UTC().Format(timestampFormats[0])
	return []byte(fmt.Sprintf("\"%s\"", str)), nil
}

func (t *Time) UnmarshalJSON(js []byte) (err error) {
	var str string
	err = json.Unmarshal(js, &str)
	if err != nil {
		return
	}

	for _, layout := range timestampFormats {
		t.Time, err = time.Parse(layout, str)
		if err == nil {
			break
		}
	}
	return err
}
