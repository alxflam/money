package money_test

import (
	"fmt"
	"testing"

	"github.com/alxflam/money"
)

func TestExample(t *testing.T) {
	price, err := money.ParseLocalized("1.234,50", "EUR", "de-DE")
	if err != nil {
		panic(err)
	}
	shipping, err := money.Parse("5", "EUR")
	if err != nil {
		panic(err)
	}
	shipping, err = shipping.Rescale(2)
	if err != nil {
		panic(err)
	}
	total, err := price.Add(shipping)
	if err != nil {
		panic(err)
	}

	fmt.Println(total.DecimalString(), total.Currency())

	// expected result: 1239.50 €
	want, _ := money.New(123950, 2, "EUR")
	if total != want {
		t.Fatalf("got %v, want %v", total, want)
	}

}
