package money_test

import (
	"encoding/json/v2"
	"errors"
	"testing"

	"github.com/alxflam/money"
)

func TestJSONPreservesDecimalScale(t *testing.T) {
	const want = `{"currency":"EUR","value":"-316.520"}`
	original := parse(t, "-316.520", "EUR")
	data, err := json.Marshal(original)
	if err != nil || string(data) != want {
		t.Fatalf("got %s, %v, want %s", data, err, want)
	}
	var decoded money.Money
	if err := json.Unmarshal(data, &decoded); err != nil || decoded != original {
		t.Fatalf("got %v, %v, want %v", decoded, err, original)
	}
}

func TestUnmarshalJSONHasV2SemanticsCausingErrorForDuplicateFields(t *testing.T) {
	for _, tc := range []struct {
		data, value, currency string
	}{
		{`{"currency":"EUR","value":"1.00","value":"2.00"}`, "2.00", "EUR"},
		{`{"currency":"EUR","currency":"CHF","value":"2.00"}`, "2.00", "CHF"},
		{`{"currency":"EUR","value":"2.00","value":null}`, "2.00", "EUR"},
		{`{"currency":"EUR","value":"2.00","extra":1,"extra":[{"x":1,"x":2}]}`, "2.00", "EUR"},
	} {
		var got money.Money
		if err := json.Unmarshal([]byte(tc.data), &got); err == nil {
			t.Errorf("received no error for %s got parsed result %v", tc.data, got)
		}
	}
}

func TestInvalidJSONDoesNotReplaceAmount(t *testing.T) {
	original := parse(t, "1.00", "EUR")
	for _, tc := range []struct {
		data string
		want error
	}{
		{`null`, money.ErrInvalidAmount},
		{`{}`, money.ErrInvalidAmount},
		{`{"currency":"EUR"}`, money.ErrInvalidAmount},
		{`{"currency":"CHF","value":null}`, money.ErrInvalidAmount},
		{`{"value":"1.00"}`, money.ErrInvalidCurrency},
		{`{"currency":"123","value":"1.00"}`, money.ErrInvalidCurrency},
		{`{"currency":"EUR","value":"1e2"}`, money.ErrInvalidAmount},
		{`{"currency":"EUR","value":"420.123,12"}`, money.ErrInvalidAmount},
		{`{"currency":"EUR","value":"420,123.12"}`, money.ErrInvalidAmount},
		{`{"currency":"USD","value":"9223372036854775808"}`, money.ErrOverflow},
	} {
		got := original
		err := json.Unmarshal([]byte(tc.data), &got)
		if !errors.Is(err, tc.want) || got != original {
			t.Errorf("decode %s got amount %v and error %v, want original amount and %v", tc.data, got, err, tc.want)
		}
	}

	t.Run("numeric value", func(t *testing.T) {
		got := original
		err := json.Unmarshal([]byte(`{"currency":"EUR","value":1.00}`), &got)
		var typeErr *json.SemanticError
		if !errors.As(err, &typeErr) || got != original {
			t.Errorf("decode numeric value got amount %v and error %v, want original amount and *json.SemanticError", got, err)
		}
	})
}

func TestInvalidZeroValueCannotBeMarshaled(t *testing.T) {
	if _, err := json.Marshal(money.Money{}); !errors.Is(err, money.ErrInvalidCurrency) {
		t.Fatalf("got %v, want invalid currency error", err)
	}
}
