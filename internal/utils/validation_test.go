package utils

import "testing"

func TestIsEmpty_Empty(t *testing.T) {
	err := IsEmpty("")
	if err == nil {
		t.Error("expected error for empty string")
	}
}

func TestIsEmpty_NotEmpty(t *testing.T) {
	err := IsEmpty("Laptop")
	if err != nil {
		t.Error("did not expect error")
	}
}
