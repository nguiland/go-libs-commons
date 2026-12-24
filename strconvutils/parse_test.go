package strconvutils

import (
	"math"
	"testing"
)

type testUserID int64
type testPort uint16
type testPercentage float32

func TestParseInt_InputIsValid_ReturnValue(t *testing.T) {
	assertParse(t, ParseInt[int], "123", int(123))
	assertParse(t, ParseInt[int8], "123", int8(123))
	assertParse(t, ParseInt[int16], "123", int16(123))
	assertParse(t, ParseInt[int32], "123", int32(123))
	assertParse(t, ParseInt[int64], "123", int64(123))
}

func TestParseInt_InputIsAtBoundary_ReturnValue(t *testing.T) {
	assertParse(t, ParseInt[int8], "127", 127)
	assertParse(t, ParseInt[int8], "-128", -128)
	assertParse(t, ParseInt[int16], "32767", 32767)
	assertParse(t, ParseInt[int16], "-32768", -32768)
	assertParse(t, ParseInt[int32], "2147483647", 2147483647)
	assertParse(t, ParseInt[int32], "-2147483648", -2147483648)
	assertParse(t, ParseInt[int64], "9223372036854775807", 9223372036854775807)
	assertParse(t, ParseInt[int64], "-9223372036854775808", -9223372036854775808)
}

func TestParseInt_InputIsInvalid_ReturnError(t *testing.T) {
	assertParseError(t, ParseInt[int], "abc")
	assertParseError(t, ParseInt[int8], "128")
	assertParseError(t, ParseInt[int8], "-129")
	assertParseError(t, ParseInt[int16], "32768")
	assertParseError(t, ParseInt[int16], "-32769")
	assertParseError(t, ParseInt[int32], "2147483648")
	assertParseError(t, ParseInt[int32], "-2147483649")
	assertParseError(t, ParseInt[int64], "9223372036854775808")
	assertParseError(t, ParseInt[int64], "-9223372036854775809")
}

func TestParseInt_InputIsNamedType_ReturnValue(t *testing.T) {
	assertParse(t, ParseInt[testUserID], "123", testUserID(123))
}

func TestParseUint_InputIsValid_ReturnValue(t *testing.T) {
	assertParse(t, ParseUint[uint], "123", uint(123))
	assertParse(t, ParseUint[uint8], "255", uint8(255))
	assertParse(t, ParseUint[uint16], "65535", uint16(65535))
	assertParse(t, ParseUint[uint32], "4294967295", uint32(4294967295))
	assertParse(t, ParseUint[uint64], "18446744073709551615", uint64(math.MaxUint64))
}

func TestParseUint_InputIsInvalid_ReturnError(t *testing.T) {
	assertParseError(t, ParseUint[uint], "abc")
	assertParseError(t, ParseUint[uint8], "256")
	assertParseError(t, ParseUint[uint16], "65536")
	assertParseError(t, ParseUint[uint32], "4294967296")
	assertParseError(t, ParseUint[uint64], "18446744073709551616")
}

func TestParseUint_InputIsNamedType_ReturnValue(t *testing.T) {
	assertParse(t, ParseUint[testPort], "443", testPort(443))
}

func TestParseFloat_InputIsValid_ReturnValue(t *testing.T) {
	assertParse(t, ParseFloat[float32], "3.14", float32(3.14))
	assertParse(t, ParseFloat[float64], "3.14", 3.14)
}

func TestParseFloat_InputIsInvalid_ReturnError(t *testing.T) {
	assertParseError(t, ParseFloat[float64], "abc")
	assertParseError(t, ParseFloat[float32], "1e100")
	assertParseError(t, ParseFloat[float64], "1e309")
}

func TestParseFloat_InputIsNamedType_ReturnValue(t *testing.T) {
	assertParse(t, ParseFloat[testPercentage], "12.5", testPercentage(12.5))
}

func TestParseFloat_InputIsNaN_ReturnNaN(t *testing.T) {
	got, err := ParseFloat[float64]("NaN")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !math.IsNaN(got) {
		t.Errorf("got %v, want NaN", got)
	}
}

func TestParseNumber_InputIsValid_ReturnValue(t *testing.T) {
	assertParse(t, ParseNumber[int], "123", 123)
	assertParse(t, ParseNumber[int8], "-123", int8(-123))
	assertParse(t, ParseNumber[int16], "-123", int16(-123))
	assertParse(t, ParseNumber[int64], "-123", int64(-123))
	assertParse(t, ParseNumber[uint16], "443", uint16(443))
	assertParse(t, ParseNumber[float32], "3.14", float32(3.14))
	assertParse(t, ParseNumber[float64], "3.14", 3.14)
}

func TestParseNumber_InputIsNamedType_ReturnValue(t *testing.T) {
	assertParse(t, ParseNumber[testUserID], "123", testUserID(123))
	assertParse(t, ParseNumber[testPort], "443", testPort(443))
	assertParse(t, ParseNumber[testPercentage], "12.5", testPercentage(12.5))
}

func TestParseNumber_InputIsInvalid_ReturnError(t *testing.T) {
	assertParseError(t, ParseNumber[int], "abc")
	assertParseError(t, ParseNumber[int8], "abc")
	assertParseError(t, ParseNumber[int16], "abc")
	assertParseError(t, ParseNumber[int64], "abc")
	assertParseError(t, ParseNumber[uint], "-1")
	assertParseError(t, ParseNumber[float32], "abc")
	assertParseError(t, ParseNumber[float64], "abc")
}

func assertParse[T comparable](
	t *testing.T,
	parse func(string) (T, error),
	input string,
	want T,
) {
	t.Helper()

	got, err := parse(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func assertParseError[T any](
	t *testing.T,
	parse func(string) (T, error),
	input string,
) {
	t.Helper()

	_, err := parse(input)
	if err == nil {
		t.Fatalf("parse(%q) expected an error", input)
	}
}
