package apirt

import (
	"testing"

	"github.com/go-test/deep"
)

func TestParseCallKey(t *testing.T) {
	// TODO add more test cases

	key, err := parseCallKey("/api/com.github.testapi/TestCall", "/api")
	if err != nil {
		t.Fatal(err)
	}

	expected := CallKey{
		Namespace:     "com.github",
		ApiName:       "testapi",
		OperationName: "TestCall",
	}

	diff := deep.Equal(key, expected)
	if len(diff) > 0 {
		t.Log("Diff:")
		for _, d := range diff {
			t.Log(d)
		}
		t.Fatal("actual did not match expected")
	}
}
