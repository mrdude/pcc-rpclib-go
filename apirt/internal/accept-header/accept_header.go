package accepthdr

import (
	"fmt"
	"strconv"
	"strings"
)

type Directive struct {
	Mime    string
	Quality float64
}

func Parse(val string) (directives []*Directive, err error) {
	for idx, str := range strings.Split(val, ",") {
		str = strings.TrimSpace(str)
		sp := strings.SplitN(str, ";", 2)

		for i := range sp {
			sp[i] = strings.TrimSpace(sp[i])
		}

		var d = Directive{Mime: sp[0]}
		if len(sp) > 1 {
			var found bool
			sp[1], found = strings.CutPrefix(sp[1], "q=")

			if !found {
				return nil, fmt.Errorf("invalid quality statement in directive #%d", idx)
			}

			d.Quality, err = strconv.ParseFloat(sp[1], 64)
			if err != nil {
				err = fmt.Errorf("failed to parse quality value in directive #%d: %w", idx, err)
				return
			}
		} else {
			// default quality value is 1
			d.Quality = 1
		}

		directives = append(directives, &d)
	}

	return
}
