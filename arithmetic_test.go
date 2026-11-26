package money_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/alxflam/money"
)

func TestArithmetic(t *testing.T) {
	atMaxScale := "0." + strings.Repeat("0", 254) + "1"
	for _, tc := range []struct {
		left, op, right, want string
	}{
		{"0.1", "+", "0.2", "0.3"},
		{"1.20", "+", "-1.20", "0.00"},
		{"922337203685477580.7", "+", "-922337203685477580.4", "0.3"},
		{"9007199254740993", "-", "9007199254740992", "1"},
		{"-1.20", "-", "-0.05", "-1.15"},
		{"922337203685477580.7", "-", "922337203685477580.4", "0.3"},
		{"2.00", "*", "-0.50", "-1.00"},
		{"0.00", "*", "0.10", "0.00"},
		{"0.49", "*", "0.01", "0.00"},
		{"0.50", "*", "0.01", "0.01"},
		{"-0.50", "*", "0.01", "-0.01"},
		{"0.51", "*", "0.01", "0.01"},
		{"92233720368547758.07", "*", "1.00", "92233720368547758.07"},
		{atMaxScale, "*", atMaxScale, "0." + strings.Repeat("0", 255)},
		{"1.00", "/", "8.00", "0.13"},
		{"1.00", "/", "-8.00", "-0.13"},
		{"-1.00", "/", "-8.00", "0.13"},
		{"-1", "/", "-40", "0"},
		{"1.00", "/", "3.00", "0.33"},
		{"1.00", "/", "6.00", "0.17"},
		{"12.34", "/", "0.01", "1234.00"},
		{"10000000000000000.00", "/", "10000000000000000.00", "1.00"},
		{"0.00", "/", "-3.00", "0.00"},
		{"645636042579834306.5", "/", "0.7", "922337203685477580.7"},
		{"-9223372036854775808", "/", "1", "-9223372036854775808"},
	} {
		t.Run(tc.left+tc.op+tc.right, func(t *testing.T) {
			left, right := parse(t, tc.left, "EUR"), parse(t, tc.right, "EUR")
			beforeLeft, beforeRight := left, right
			got, err := operation(tc.op)(left, right)
			if err != nil || got.DecimalString() != tc.want || got.Currency() != "EUR" {
				t.Fatalf("got %s %s, %v, want %s EUR", got.DecimalString(), got.Currency(), err, tc.want)
			}
			if left != beforeLeft || right != beforeRight {
				t.Fatal("arithmetic changed an operand")
			}
		})
	}
}

func TestArithmeticFailures(t *testing.T) {
	for _, tc := range []struct {
		left, op, right string
		want            error
	}{
		{"9223372036854775807", "+", "1", money.ErrOverflow},
		{"-9223372036854775808", "-", "1", money.ErrOverflow},
		{"9223372036854775807", "*", "2", money.ErrOverflow},
		{"-9223372036854775808", "/", "-1", money.ErrOverflow},
		{"368934881474191032.3", "/", "0.4", money.ErrOverflow},
		{"1.00", "/", "0.00", money.ErrDivisionByZero},
	} {
		t.Run(tc.left+tc.op+tc.right, func(t *testing.T) {
			left, right := parse(t, tc.left, "EUR"), parse(t, tc.right, "EUR")
			if _, err := operation(tc.op)(left, right); !errors.Is(err, tc.want) {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
		})
	}
}

func TestBinaryOperationsRejectInvalidOrMismatchedCurrencies(t *testing.T) {
	valid, foreignZero := parse(t, "1", "EUR"), parse(t, "0.00", "AUD")
	var invalid money.Money
	for _, op := range []string{"+", "-", "*", "/"} {
		if _, err := operation(op)(valid, foreignZero); !errors.Is(err, money.ErrCurrencyMismatch) {
			t.Errorf("%s with another currency got %v", op, err)
		}
		if _, err := operation(op)(invalid, valid); !errors.Is(err, money.ErrInvalidCurrency) {
			t.Errorf("%s with an invalid left operand got %v", op, err)
		}
		if _, err := operation(op)(valid, invalid); !errors.Is(err, money.ErrInvalidCurrency) {
			t.Errorf("%s with an invalid right operand got %v", op, err)
		}
	}
}

func TestBinaryOperationsRejectMismatchedScales(t *testing.T) {
	left, right := parse(t, "1.2", "EUR"), parse(t, "1.20", "EUR")
	for _, op := range []string{"+", "-", "*", "/"} {
		if _, err := operation(op)(left, right); !errors.Is(err, money.ErrScaleMismatch) {
			t.Errorf("%s got %v, want %v", op, err, money.ErrScaleMismatch)
		}
	}
	if _, err := left.Cmp(right); !errors.Is(err, money.ErrScaleMismatch) {
		t.Errorf("Cmp got %v, want %v", err, money.ErrScaleMismatch)
	}
}

func TestRescale(t *testing.T) {
	for _, tc := range []struct {
		input string
		scale uint8
		want  string
	}{
		{"1.2", 2, "1.20"},
		{"-1.20", 1, "-1.2"},
		{"1.20", 2, "1.20"},
		{"0", 255, "0." + strings.Repeat("0", 255)},
	} {
		original := parse(t, tc.input, "EUR")
		got, err := original.Rescale(tc.scale)
		if err != nil || got.DecimalString() != tc.want || got.Currency() != "EUR" || original.DecimalString() != tc.input {
			t.Errorf("rescale %s to %d got %s %s, %v, want %s EUR with original unchanged", tc.input, tc.scale, got.DecimalString(), got.Currency(), err, tc.want)
		}
	}
}

func TestRescaleErrors(t *testing.T) {
	for _, tc := range []struct {
		amount money.Money
		scale  uint8
		want   error
	}{
		{money.Money{}, 0, money.ErrInvalidCurrency},
		{parse(t, "-1.23", "EUR"), 1, money.ErrInexactRescale},
		{parse(t, "9223372036854775807", "EUR"), 1, money.ErrOverflow},
	} {
		if _, err := tc.amount.Rescale(tc.scale); !errors.Is(err, tc.want) {
			t.Errorf("rescale %q to %d got %v, want %v", tc.amount.DecimalString(), tc.scale, err, tc.want)
		}
	}
}

func TestCompare(t *testing.T) {
	for _, tc := range []struct {
		left, right string
		want        int
	}{
		{"1.20", "1.20", 0},
		{"0.000", "0.000", 0},
		{"9007199254740993", "9007199254740992", 1},
		{"-1.010", "-1.001", -1},
		{"9223372036854775807", "-9223372036854775808", 1},
	} {
		left, right := parse(t, tc.left, "EUR"), parse(t, tc.right, "EUR")
		if got, err := left.Cmp(right); err != nil || got != tc.want {
			t.Errorf("compare %s and %s got %d, %v, want %d", tc.left, tc.right, got, err, tc.want)
		}
	}
	euro, franc := parse(t, "0", "EUR"), parse(t, "0", "CHF")
	if _, err := euro.Cmp(franc); !errors.Is(err, money.ErrCurrencyMismatch) {
		t.Errorf("different currencies compare with %v", err)
	}
	if _, err := euro.Cmp(money.Money{}); !errors.Is(err, money.ErrInvalidCurrency) {
		t.Errorf("invalid zero value compares with %v", err)
	}
}

func TestComparisonMethods(t *testing.T) {
	left := parse(t, "1.20", "EUR")
	rights := [3]money.Money{
		parse(t, "1.30", "EUR"),
		parse(t, "1.20", "EUR"),
		parse(t, "1.10", "EUR"),
	}
	incompatible := []struct {
		right money.Money
		want  error
	}{
		{money.Money{}, money.ErrInvalidCurrency},
		{parse(t, "1.20", "USD"), money.ErrCurrencyMismatch},
		{parse(t, "1.2", "EUR"), money.ErrScaleMismatch},
	}
	for _, tc := range []struct {
		name    string
		compare func(money.Money, money.Money) (bool, error)
		want    [3]bool
	}{
		{"Equal", money.Money.Equal, [3]bool{false, true, false}},
		{"Less", money.Money.Less, [3]bool{true, false, false}},
		{"Greater", money.Money.Greater, [3]bool{false, false, true}},
		{"LessOrEqual", money.Money.LessOrEqual, [3]bool{true, true, false}},
		{"GreaterOrEqual", money.Money.GreaterOrEqual, [3]bool{false, true, true}},
		{"NotEqual", money.Money.NotEqual, [3]bool{true, false, true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for i, right := range rights {
				if got, err := tc.compare(left, right); err != nil || got != tc.want[i] {
					t.Errorf("with %s got %t, %v, want %t", right.DecimalString(), got, err, tc.want[i])
				}
			}
			for _, invalid := range incompatible {
				if got, err := tc.compare(left, invalid.right); got || !errors.Is(err, invalid.want) {
					t.Errorf("with %v got %t, %v, want false and %v", invalid.right, got, err, invalid.want)
				}
			}
		})
	}
}

func operation(op string) func(money.Money, money.Money) (money.Money, error) {
	return map[string]func(money.Money, money.Money) (money.Money, error){
		"+": money.Money.Add, "-": money.Money.Sub, "*": money.Money.Mul, "/": money.Money.Div,
	}[op]
}
