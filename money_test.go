package money_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/alxflam/money"
)

func parse(t *testing.T, value, currency string) money.Money {
	t.Helper()
	m, err := money.Parse(value, currency)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestParseAndFormat(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{"0", "0"}, {"-0.00", "0.00"}, {"+001.20", "1.20"}, {"-0.023", "-0.023"},
		{"9223372036854775807", "9223372036854775807"},
		{"-9223372036854775808", "-9223372036854775808"},
		{"-9223372036854775.808", "-9223372036854775.808"},
		{"0." + strings.Repeat("0", 254) + "1", "0." + strings.Repeat("0", 254) + "1"},
	} {
		t.Run(tc.input, func(t *testing.T) {
			got := parse(t, tc.input, "EUR")
			if got.DecimalString() != tc.want || got.Currency() != "EUR" {
				t.Fatalf("got %s %s, want %s EUR", got.DecimalString(), got.Currency(), tc.want)
			}
		})
	}
}

func TestInvalidDecimalAndCurrency(t *testing.T) {
	for _, tc := range []struct {
		text, currency string
		want           error
	}{
		{"", "EUR", money.ErrInvalidAmount}, {"-", "EUR", money.ErrInvalidAmount},
		{"1,23", "EUR", money.ErrInvalidAmount}, {"1e2", "EUR", money.ErrInvalidAmount},
		{" 1", "EUR", money.ErrInvalidAmount}, {"1 ", "EUR", money.ErrInvalidAmount},
		{".5", "EUR", money.ErrInvalidAmount}, {"1.", "EUR", money.ErrInvalidAmount},
		{"1.2.3", "EUR", money.ErrInvalidAmount}, {"١", "EUR", money.ErrInvalidAmount},
		{"1", "", money.ErrInvalidCurrency}, {"1", "eur", money.ErrInvalidCurrency},
		{"1", "EÜR", money.ErrInvalidCurrency}, {"1", "EU1", money.ErrInvalidCurrency},
		{"1", "EURO", money.ErrInvalidCurrency},
		{"9223372036854775808", "EUR", money.ErrOverflow},
		{"-9223372036854775809", "EUR", money.ErrOverflow},
		{"0." + strings.Repeat("0", 256), "EUR", money.ErrOverflow},
	} {
		if _, err := money.Parse(tc.text, tc.currency); !errors.Is(err, tc.want) {
			t.Errorf("parse (%q, %q) got %v, want %v", tc.text, tc.currency, err, tc.want)
		}
	}
}

func TestZeroValueDecimalString(t *testing.T) {
	var zero money.Money
	if got := zero.DecimalString(); got != "" {
		t.Errorf("zero value decimal string got %q, want empty string", got)
	}
}

func TestNew(t *testing.T) {
	m, err := money.New(0, 3, "CHF")
	if err != nil || m.DecimalString() != "0.000" || m.Currency() != "CHF" {
		t.Fatalf("got %v, %v", m, err)
	}
	for _, currency := range []string{"", "EU", "EURO", "123"} {
		if _, err := money.New(1, 0, currency); !errors.Is(err, money.ErrInvalidCurrency) {
			t.Errorf("New with currency %q got %v, want %v", currency, err, money.ErrInvalidCurrency)
		}
	}

	m, err = money.New(1, 0, "ZZZ")
	if err != nil || m.Currency() != "ZZZ" {
		t.Fatalf("New with currency ZZZ got %q, %v", m.Currency(), err)
	}
}

func TestParseLocalized(t *testing.T) {
	for _, tc := range []struct {
		value, locale, want string
	}{
		{"420.123,12", "de-DE", "420123.12"},
		{"420.123", "de-DE", "420123"},
		{"1.234.567", "de-DE", "1234567"},
		{"-420123,120", "de-DE", "-420123.120"},
		{"+420,123.120", "en-US", "420123.120"},
		{"420.123", "en-US", "420.123"},
	} {
		got, err := money.ParseLocalized(tc.value, "EUR", tc.locale)
		if err != nil || got.DecimalString() != tc.want || got.Currency() != "EUR" {
			t.Errorf("ParseLocalized(%q, EUR, %s) got %q %s, %v; want %s EUR", tc.value, tc.locale, got.DecimalString(), got.Currency(), err, tc.want)
		}
	}
}

func TestParseLocalizedErrors(t *testing.T) {
	for _, tc := range []struct {
		value, currency, locale string
		want                    error
	}{
		{"1.2.3", "EUR", "de-DE", money.ErrInvalidAmount},
		{"1234.567,89", "EUR", "de-DE", money.ErrInvalidAmount},
		{"1..234,56", "EUR", "de-DE", money.ErrInvalidAmount},
		{"1,23,45", "EUR", "de-DE", money.ErrInvalidAmount},
		{"1,23.45", "EUR", "en-US", money.ErrInvalidAmount},
		{"1.2.3", "EUR", "en-US", money.ErrInvalidAmount},
		{"1.23,456", "EUR", "en-US", money.ErrInvalidAmount},
		{"1.234,", "EUR", "de-DE", money.ErrInvalidAmount},
		{"1,00", "123", "de-DE", money.ErrInvalidCurrency},
		{"9.223.372.036.854.775.808", "EUR", "de-DE", money.ErrOverflow},
		{"1,00", "EUR", "fr-FR", money.ErrUnsupportedLocale},
	} {
		if _, err := money.ParseLocalized(tc.value, tc.currency, tc.locale); !errors.Is(err, tc.want) {
			t.Errorf("ParseLocalized(%q, %s, %s) got %v; want %v", tc.value, tc.currency, tc.locale, err, tc.want)
		}
	}
}

func TestParseDefault(t *testing.T) {
	got, err := money.ParseDefault("420,123.120", "EUR")
	if err != nil || got.DecimalString() != "420123.120" || got.Currency() != "EUR" {
		t.Fatalf("ParseDefault got %q %s, %v; want 420123.120 EUR", got.DecimalString(), got.Currency(), err)
	}
	if _, err := money.ParseDefault("420.123,12", "EUR"); !errors.Is(err, money.ErrInvalidAmount) {
		t.Errorf("ParseDefault got %v for German input; want %v", err, money.ErrInvalidAmount)
	}
}

func FuzzDecimalRoundTrip(f *testing.F) {
	f.Add(int64(0), uint8(0))
	f.Add(int64(-1), uint8(255))
	f.Add(int64(9223372036854775807), uint8(2))
	f.Add(int64(-9223372036854775808), uint8(1))
	f.Fuzz(func(t *testing.T, coefficient int64, scale uint8) {
		original, err := money.New(coefficient, scale, "EUR")
		if err != nil {
			t.Fatal(err)
		}
		if decoded := parse(t, original.DecimalString(), "EUR"); decoded != original {
			t.Fatalf("round-trip changed %v to %v", original, decoded)
		}
	})
}
