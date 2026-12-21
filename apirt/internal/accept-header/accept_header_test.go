package accepthdr

import (
	"testing"

	"github.com/go-test/deep"
)

func TestHeaderParsing(t *testing.T) {
	type TestCase struct {
		Header   string
		Expected []*Directive
	}

	cases := []*TestCase{
		{
			Header: "text/html;q=0.5, application/xhtml+xml",
			Expected: []*Directive{
				{
					Mime:    "text/html",
					Quality: 0.5,
				},
				{
					Mime:    "application/xhtml+xml",
					Quality: 1,
				},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.Header, func(t *testing.T) {
			actual, err := Parse(tc.Header)
			if err != nil {
				t.Fatal(err)
			}

			diff := deep.Equal(actual, tc.Expected)
			if len(diff) > 0 {
				t.Log("expected output doesn't match; diffs:")
				for _, d := range diff {
					t.Log(d)
				}
				t.Fatal("actual does not match expected")
			}
		})
	}
}
