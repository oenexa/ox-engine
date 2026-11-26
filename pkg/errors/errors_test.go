package errors

import (
	"errors"
	"net/http"
	"testing"
)

func TestAppErrors(t *testing.T) {
	cause := errors.New("db connection refused")
	internal := Internal("database failure", cause)
	if internal.HTTPStatus != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", internal.HTTPStatus)
	}
	if !errors.Is(internal, cause) {
		t.Fatalf("expected unwrap to match cause")
	}
	if internal.Error() == "" {
		t.Fatalf("expected non-empty error string")
	}

	cases := []*AppError{
		InvalidInput("bad field"),
		Unauthorized("missing token"),
		Forbidden("access denied"),
		NotFound("missing record"),
		Conflict("already exists"),
		PolicyViolation("law 7 exceeded"),
	}
	for _, c := range cases {
		if c.Error() == "" || c.HTTPStatus < 400 {
			t.Fatalf("invalid app error: %+v", c)
		}
	}
}
