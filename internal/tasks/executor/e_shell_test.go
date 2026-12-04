package executor

import (
	"testing"
	"unicode/utf8"
)

func TestCappedBufferStringReplacesInvalidUTF8(t *testing.T) {
	t.Parallel()

	var output cappedBuffer
	if _, err := output.Write([]byte{'o', 'k', 0xff}); err != nil {
		t.Fatalf("write: %v", err)
	}
	got := output.String()
	if !utf8.ValidString(got) {
		t.Fatalf("output is not valid UTF-8: %q", got)
	}
	if got != "ok\uFFFD" {
		t.Fatalf("output = %q, want %q", got, "ok\uFFFD")
	}
}
