package domain

import (
	"context"
	"errors"
	"testing"
)

func TestPublic(t *testing.T) {
	for _, s := range []string{"\x1b]4", "\u202e", "\u0085", "\u2029", "\xff"} {
		if Text(s) {
			t.Fatal("unsafe text")
		}
	}
	if !Text("東京 12") || Public(nil) != nil || Public(errors.New("secret")).Code != Policy || Public(context.DeadlineExceeded).Code != Timeout || Public(context.Canceled).Code != Connection || Public(Fail(Invalid, "safe")).Error() != "safe" {
		t.Fatal("bad error contract")
	}
}

func TestNames(t *testing.T) {
	if !Name("Network A") || Name(" ") || Name("https://example.invalid") || Name("hidden\u202e") {
		t.Fatal("unsafe name handling")
	}
}
