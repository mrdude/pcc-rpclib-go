package apirt

import "testing"

func TestAcceptHeader(t *testing.T) {
	cl := &Client{}
	cl.consumeAcceptHeader("application/json;q=0.75,dummy/mime-that-isnt-a-serializer,application/msgpack")
	ser := cl.serializer.Load()
	if ser != msgpackSerializer {
		t.Fatalf("expected msgpack serializer, got %s", ser.mime)
	}
}
