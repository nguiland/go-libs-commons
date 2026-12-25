package strconvutils

import (
	"math"
	"testing"
)

type intervalTestUserID int64

func TestParseNumberInClosedInterval_InputIsInInterval_ReturnValue(t *testing.T) {
	assertPublicIntervalParse(t, ParseNumberInClosedInterval[int], "5", 1, 10, 5)
}

func TestParseNumberInOpenInterval_InputIsInInterval_ReturnValue(t *testing.T) {
	assertPublicIntervalParse(t, ParseNumberInOpenInterval[int], "5", 1, 10, 5)
}

func TestParseNumberInLeftOpenInterval_InputIsInInterval_ReturnValue(t *testing.T) {
	assertPublicIntervalParse(t, ParseNumberInLeftOpenInterval[int], "5", 1, 10, 5)
}

func TestParseNumberInRightOpenInterval_InputIsInInterval_ReturnValue(t *testing.T) {
	assertPublicIntervalParse(t, ParseNumberInRightOpenInterval[int], "5", 1, 10, 5)
}

func TestParseNumberInInterval_KindIsClosed_ReturnValue(t *testing.T) {
	assertIntervalParse(t, parseNumberInInterval[int], "5", 1, 10, closed, 5)
	assertIntervalParse(t, parseNumberInInterval[int], "1", 1, 10, closed, 1)
	assertIntervalParse(t, parseNumberInInterval[int], "10", 1, 10, closed, 10)
}

func TestParseNumberInInterval_KindIsOpen_ReturnValue(t *testing.T) {
	assertIntervalParse(t, parseNumberInInterval[int], "5", 1, 10, open, 5)
}

func TestParseNumberInInterval_KindIsLeftOpen_ReturnValue(t *testing.T) {
	assertIntervalParse(t, parseNumberInInterval[int], "5", 1, 10, leftOpen, 5)
	assertIntervalParse(t, parseNumberInInterval[int], "10", 1, 10, leftOpen, 10)
}

func TestParseNumberInInterval_KindIsRightOpen_ReturnValue(t *testing.T) {
	assertIntervalParse(t, parseNumberInInterval[int], "5", 1, 10, rightOpen, 5)
	assertIntervalParse(t, parseNumberInInterval[int], "1", 1, 10, rightOpen, 1)
}

func TestParseNumberInInterval_InputIsNotInInterval_ReturnError(t *testing.T) {
	assertIntervalError(t, parseNumberInInterval[int], "0", 1, 10, closed)
	assertIntervalError(t, parseNumberInInterval[int], "11", 1, 10, closed)
	assertIntervalError(t, parseNumberInInterval[int], "0", 1, 10, open)
	assertIntervalError(t, parseNumberInInterval[int], "11", 1, 10, open)
	assertIntervalError(t, parseNumberInInterval[int], "0", 1, 10, leftOpen)
	assertIntervalError(t, parseNumberInInterval[int], "11", 1, 10, leftOpen)
	assertIntervalError(t, parseNumberInInterval[int], "0", 1, 10, rightOpen)
	assertIntervalError(t, parseNumberInInterval[int], "11", 1, 10, rightOpen)
}

func TestParseNumberInInterval_InputIsAtExcludedBoundary_ReturnError(t *testing.T) {
	assertIntervalError(t, parseNumberInInterval[int], "1", 1, 10, open)
	assertIntervalError(t, parseNumberInInterval[int], "10", 1, 10, open)
	assertIntervalError(t, parseNumberInInterval[int], "1", 1, 10, leftOpen)
	assertIntervalError(t, parseNumberInInterval[int], "10", 1, 10, rightOpen)
}

func TestParseNumberInInterval_BoundariesAreEqualAndKindIsClosed_ReturnValue(t *testing.T) {
	assertIntervalParse(t, parseNumberInInterval[int], "5", 5, 5, closed, 5)
}

func TestParseNumberInInterval_BoundariesAreEqualAndKindIsNotClosed_ReturnError(t *testing.T) {
	assertIntervalError(t, parseNumberInInterval[int], "5", 5, 5, open)
	assertIntervalError(t, parseNumberInInterval[int], "5", 5, 5, leftOpen)
	assertIntervalError(t, parseNumberInInterval[int], "5", 5, 5, rightOpen)
}

func TestParseNumberInInterval_InputContainsWhitespace_ReturnValue(t *testing.T) {
	assertIntervalParse(t, parseNumberInInterval[int], "  5  ", 1, 10, closed, 5)
}

func TestParseNumberInInterval_InputIsInvalid_ReturnError(t *testing.T) {
	assertIntervalError(t, parseNumberInInterval[int], "abc", 1, 10, closed)
}

func TestParseNumberInInterval_InputIsEmpty_ReturnError(t *testing.T) {
	assertIntervalError(t, parseNumberInInterval[int], "   ", 1, 10, closed)
}

func TestParseNumberInInterval_LowerIsGreaterThanUpper_ReturnError(t *testing.T) {
	assertIntervalError(t, parseNumberInInterval[int], "5", 10, 1, closed)
}

func TestParseNumberInInterval_LowerIsNaN_ReturnError(t *testing.T) {
	assertIntervalError(t, parseNumberInInterval[float64], "5", math.NaN(), 10, closed)
}

func TestParseNumberInInterval_UpperIsNaN_ReturnError(t *testing.T) {
	assertIntervalError(t, parseNumberInInterval[float64], "5", 1, math.NaN(), closed)
}

func TestParseNumberInInterval_InputIsNaN_ReturnError(t *testing.T) {
	assertIntervalError(t, parseNumberInInterval[float64], "NaN", 1, 10, closed)
}

func TestParseNumberInInterval_InputIsValidNamedNumber_ReturnValue(t *testing.T) {
	assertIntervalParse(
		t,
		parseNumberInInterval[intervalTestUserID],
		"5",
		intervalTestUserID(1),
		intervalTestUserID(10),
		closed,
		intervalTestUserID(5),
	)
}

func TestParseNumberInInterval_KindIsUnsupported_ReturnError(t *testing.T) {
	_, err := parseNumberInInterval("5", 1, 10, "unsupported")
	if err == nil {
		t.Fatal("expected an error for unsupported interval kind")
	}

	want := `unsupported interval kind "unsupported"`
	if err.Error() != want {
		t.Errorf("got %q, want %q", err.Error(), want)
	}
}

func TestIntervalKindIsValid_KindIsSupported_ReturnTrue(t *testing.T) {
	if !intervalKindIsValid(closed) {
		t.Error("closed interval kind should be valid")
	}

	if !intervalKindIsValid(open) {
		t.Error("open interval kind should be valid")
	}

	if !intervalKindIsValid(leftOpen) {
		t.Error("left-open interval kind should be valid")
	}

	if !intervalKindIsValid(rightOpen) {
		t.Error("right-open interval kind should be valid")
	}
}

func TestIntervalKindIsValid_KindIsUnsupported_ReturnFalse(t *testing.T) {
	if intervalKindIsValid("unsupported") {
		t.Error("unsupported interval kind should be invalid")
	}
}

func TestNumberInInterval_KindIsUnsupported_ReturnFalse(t *testing.T) {
	if numberInInterval(5, 1, 10, "unsupported") {
		t.Error("unsupported interval kind should not contain a value")
	}
}

func TestIntervalBoundsLabel_KindIsSupported_ReturnLabel(t *testing.T) {
	tests := []struct {
		kind intervalKind
		want string
	}{
		{kind: closed, want: "[1, 10]"},
		{kind: open, want: "(1, 10)"},
		{kind: leftOpen, want: "(1, 10]"},
		{kind: rightOpen, want: "[1, 10)"},
	}

	for _, test := range tests {
		got := intervalBoundsLabel(1, 10, test.kind)
		if got != test.want {
			t.Errorf("intervalBoundsLabel(%q) = %q, want %q", test.kind, got, test.want)
		}
	}
}

func assertPublicIntervalParse[T comparable](
	t *testing.T,
	parse func(string, T, T) (T, error),
	input string,
	lower, upper T,
	want T,
) {
	t.Helper()

	got, err := parse(input, lower, upper)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func assertIntervalParse[T comparable](
	t *testing.T,
	parse func(string, T, T, intervalKind) (T, error),
	input string,
	lower, upper T,
	kind intervalKind,
	want T,
) {
	t.Helper()

	got, err := parse(input, lower, upper, kind)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func assertIntervalError[T Number](
	t *testing.T,
	parse func(string, T, T, intervalKind) (T, error),
	input string,
	lower, upper T,
	kind intervalKind,
) {
	t.Helper()

	_, err := parse(input, lower, upper, kind)
	if err == nil {
		t.Fatalf("parse(%q, %v, %v, %q) expected an error", input, lower, upper, kind)
	}
}
