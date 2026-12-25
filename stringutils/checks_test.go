package stringutils

import "testing"

func TestIsEmpty_StringIsEmpty_ReturnTrue(t *testing.T) {
	if !IsEmpty(Empty) {
		t.Error("expected an empty string to be empty")
	}
}

func TestIsEmpty_StringIsNotEmpty_ReturnFalse(t *testing.T) {
	if IsEmpty("hello") {
		t.Error("expected a non-empty string not to be empty")
	}
}

func TestIsNotEmpty_StringIsEmpty_ReturnFalse(t *testing.T) {
	if IsNotEmpty(Empty) {
		t.Error("expected an empty string not to be non-empty")
	}
}

func TestIsNotEmpty_StringIsNotEmpty_ReturnTrue(t *testing.T) {
	if !IsNotEmpty("hello") {
		t.Error("expected a non-empty string to be non-empty")
	}
}

func TestIsBlank_StringIsEmpty_ReturnTrue(t *testing.T) {
	if !IsBlank(Empty) {
		t.Error("expected an empty string to be blank")
	}
}

func TestIsBlank_StringContainsOnlyWhitespace_ReturnTrue(t *testing.T) {
	if !IsBlank(" \t\n\r") {
		t.Error("expected a whitespace-only string to be blank")
	}
}

func TestIsBlank_StringContainsNonWhitespace_ReturnFalse(t *testing.T) {
	if IsBlank(" hello ") {
		t.Error("expected a string containing non-whitespace characters not to be blank")
	}
}

func TestIsNotBlank_StringIsEmpty_ReturnFalse(t *testing.T) {
	if IsNotBlank(Empty) {
		t.Error("expected an empty string not to be non-blank")
	}
}

func TestIsNotBlank_StringContainsOnlyWhitespace_ReturnFalse(t *testing.T) {
	if IsNotBlank(" \t\n\r") {
		t.Error("expected a whitespace-only string not to be non-blank")
	}
}

func TestIsNotBlank_StringContainsNonWhitespace_ReturnTrue(t *testing.T) {
	if !IsNotBlank(" hello ") {
		t.Error("expected a string containing non-whitespace characters to be non-blank")
	}
}
