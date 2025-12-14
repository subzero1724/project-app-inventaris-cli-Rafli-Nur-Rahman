package models

import "testing"

func TestCategoryNameNotEmpty(t *testing.T) {
	c := Category{
		Name: "Elektronik",
	}

	if c.Name == "" {
		t.Error("category name should not be empty")
	}
}
