package models

import (
	"testing"
	"time"
)

func TestUsageDaysMoreThan100(t *testing.T) {
	item := Item{
		PurchaseDate: time.Now().AddDate(0, 0, -120),
	}

	if item.UsageDays() <= 100 {
		t.Error("expected usage days > 100")
	}
}

func TestItemPricePositive(t *testing.T) {
	item := Item{
		Price: 10000000,
	}

	if item.Price <= 0 {
		t.Error("price must be positive")
	}
}
