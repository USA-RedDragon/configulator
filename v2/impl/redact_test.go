package impl

import (
	"errors"
	"strconv"
	"strings"
	"testing"
)

func TestRedactHidesValue(t *testing.T) {
	t.Parallel()
	for _, raw := range []string{"hunter2", `hun"ter2`, "a\tb", "x\\y", "ünï"} {
		_, cause := strconv.ParseUint(raw, 10, 16)
		err := Redact(cause, raw)
		for e := err; e != nil; e = errors.Unwrap(e) {
			msg := e.Error()
			if strings.Contains(msg, raw) || strings.Contains(msg, strconv.Quote(raw)[1:len(strconv.Quote(raw))-1]) {
				t.Errorf("Redact(%q): %q holds the value", raw, msg)
			}
		}
		var num *strconv.NumError
		if errors.As(err, &num) {
			t.Errorf("Redact(%q): the parser's error, with Num %q, is reachable", raw, num.Num)
		}
	}
	if Redact(nil, "x") != nil {
		t.Error("Redact(nil) is not nil")
	}
}
