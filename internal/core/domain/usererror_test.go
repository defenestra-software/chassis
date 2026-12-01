package domain

import (
	"errors"
	"fmt"
	"testing"
)

func TestUserErrorRoundTrip(t *testing.T) {
	wrapped := fmt.Errorf("bind: %w", Userf("%s is in use by the display", "0000:01:00.0"))
	got, ok := DecodeUserError(EncodeUserError(wrapped))
	if !ok {
		t.Fatal("encoded UserError did not decode")
	}
	if got.Format != "%s is in use by the display" || len(got.Args) != 1 || got.Args[0] != "0000:01:00.0" {
		t.Errorf("got %+v", got)
	}
	if want := "0000:01:00.0 is in use by the display"; got.Error() != want {
		t.Errorf("got %q want %q", got.Error(), want)
	}
}

func TestPlainErrorPassesThrough(t *testing.T) {
	line := EncodeUserError(errors.New("exit status 1"))
	if line != "exit status 1" {
		t.Errorf("got %q", line)
	}
	if _, ok := DecodeUserError(line); ok {
		t.Error("plain text decoded as a UserError")
	}
}
