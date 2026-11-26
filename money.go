// Package money provides integer-based, currency-aware monetary values.
package money

import (
	"errors"
	"strconv"
	"strings"
)

var (
	// ErrInvalidCurrency means a currency code is not three uppercase ASCII letters.
	ErrInvalidCurrency = errors.New("money: invalid currency")
	// ErrInvalidAmount means a decimal or serialized amount is malformed.
	ErrInvalidAmount = errors.New("money: invalid amount")
	// ErrUnsupportedLocale means ParseLocalized does not support the locale.
	ErrUnsupportedLocale = errors.New("money: unsupported locale")
	// ErrOverflow means the coefficient or scale cannot represent the result.
	ErrOverflow = errors.New("money: overflow")
)

const maxScale = 255

// Money is an immutable monetary value. Its zero value has no currency and is
// invalid. Use New or Parse to construct a valid amount.
type Money struct {
	coefficient int64
	scale       uint8
	currency    string
}

// New constructs a value equal to coefficient times ten to the negative
// scale. Callers should supply an ISO 4217 currency code. New accepts any
// three uppercase ASCII letters.
func New(coefficient int64, scale uint8, currency string) (Money, error) {
	if len(currency) != 3 || strings.Trim(currency, "ABCDEFGHIJKLMNOPQRSTUVWXYZ") != "" {
		return Money{}, ErrInvalidCurrency
	}
	return Money{coefficient: coefficient, scale: scale, currency: currency}, nil
}

// Checked construction reserves the empty currency for the invalid zero value.
func (m Money) isValid() bool {
	return m.currency != ""
}

// Parse constructs a value from plain decimal text with an optional leading
// sign. A decimal point must have digits on both sides, and grouping separators
// are invalid. Fractional zeros count towards the scale. Currency follows the
// same rules as in New.
func Parse(value, currency string) (Money, error) {
	return parseDecimal(value, currency, ".", "")
}

// ParseDefault constructs an amount using en-US number formatting.
func ParseDefault(value, currency string) (Money, error) {
	return ParseLocalized(value, currency, "en-US")
}

// ParseLocalized constructs an amount using the separators for en-US or de-DE.
// The integer part may be grouped in thousands. As in Parse, a leading sign
// is optional, and fractional zeros count towards the scale.
func ParseLocalized(value, currency, locale string) (Money, error) {
	switch locale {
	case "en-US":
		return parseDecimal(value, currency, ".", ",")
	case "de-DE":
		return parseDecimal(value, currency, ",", ".")
	default:
		return Money{}, ErrUnsupportedLocale
	}
}

func parseDecimal(value, currency, decimalSeparator, groupingSeparator string) (Money, error) {
	sign, digits := "", value
	if strings.HasPrefix(digits, "-") || strings.HasPrefix(digits, "+") {
		sign, digits = digits[:1], digits[1:]
	}

	whole, fraction, hasPoint := strings.Cut(digits, decimalSeparator)
	if hasPoint && !decimalDigits(fraction) {
		return Money{}, ErrInvalidAmount
	}
	if groupingSeparator != "" && strings.Contains(whole, groupingSeparator) {
		groups := strings.Split(whole, groupingSeparator)
		for i, group := range groups {
			if len(group) > 3 || (i > 0 && len(group) != 3) || !decimalDigits(group) {
				return Money{}, ErrInvalidAmount
			}
		}
		whole = strings.Join(groups, "")
	} else if !decimalDigits(whole) {
		return Money{}, ErrInvalidAmount
	}
	// Reject oversized fractions before joining the coefficient digits.
	if len(fraction) > maxScale {
		return Money{}, ErrOverflow
	}
	coefficient, err := strconv.ParseInt(sign+whole+fraction, 10, 64)
	if err != nil {
		return Money{}, ErrOverflow
	}
	return New(coefficient, uint8(len(fraction)), currency)
}

func decimalDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// Currency returns the currency code. The invalid zero value returns "".
func (m Money) Currency() string {
	return m.currency
}

// DecimalString returns the amount in plain decimal notation with its scale.
// The system locale is not considered, dot is used as the decimal separator.
// The invalid zero value returns an empty string.
func (m Money) DecimalString() string {
	if !m.isValid() {
		return ""
	}
	text := strconv.FormatInt(m.coefficient, 10)
	if m.scale == 0 {
		return text
	}

	digits, negative := strings.CutPrefix(text, "-")
	scale := int(m.scale)
	if len(digits) <= scale {
		digits = strings.Repeat("0", scale-len(digits)+1) + digits
	}
	point := len(digits) - scale
	text = digits[:point] + "." + digits[point:]
	if negative {
		return "-" + text
	}
	return text
}
