package money

import (
	"cmp"
	"errors"
	"math/big"
)

var (
	// ErrCurrencyMismatch: the operands use different currencies
	ErrCurrencyMismatch = errors.New("money: currency mismatch")
	// ErrScaleMismatch: the operands use different scales
	ErrScaleMismatch = errors.New("money: scale mismatch")
	// ErrDivisionByZero: the divisor has a zero coefficient
	ErrDivisionByZero = errors.New("money: division by zero")
	// ErrInexactRescale: the amount cannot be represented exactly at the requested scale
	ErrInexactRescale = errors.New("money: inexact rescale")
)

// Rescale returns the same amount and currency at the requested scale.
// It returns ErrInexactRescale if the change would discard nonzero digits or
// ErrOverflow if the new coefficient does not fit in int64.
func (m Money) Rescale(scale uint8) (Money, error) {
	if !m.isValid() {
		return Money{}, ErrInvalidCurrency
	}
	delta := int(scale) - int(m.scale)
	coefficient := big.NewInt(m.coefficient)
	switch {
	case delta > 0:
		coefficient.Mul(coefficient, powerOfTen(delta))
	case delta < 0:
		var remainder big.Int
		coefficient.QuoRem(coefficient, powerOfTen(-delta), &remainder)
		if remainder.Sign() != 0 {
			return Money{}, ErrInexactRescale
		}
	}
	return result(coefficient, scale, m.currency)
}

// Add returns a new Money with the exact sum of the operands.
// Currency and scale of the operands need to match.
func (m Money) Add(other Money) (Money, error) {
	if err := m.checkOperands(other); err != nil {
		return Money{}, err
	}
	var sum big.Int
	sum.Add(big.NewInt(m.coefficient), big.NewInt(other.coefficient))
	return result(&sum, m.scale, m.currency)
}

// Sub returns a new Money with the exact difference of the operands.
// Currency and scale of the operands need to match.
func (m Money) Sub(other Money) (Money, error) {
	if err := m.checkOperands(other); err != nil {
		return Money{}, err
	}
	var difference big.Int
	difference.Sub(big.NewInt(m.coefficient), big.NewInt(other.coefficient))
	return result(&difference, m.scale, m.currency)
}

// Multiplies the value of m with the value of other.
// Currency and scale of the operands need to match.
// The result keeps both and uses DIN 1333 round-to-nearest
// (kaufmännisches Runden), with ties away from zero.
func (m Money) Mul(other Money) (Money, error) {
	if err := m.checkOperands(other); err != nil {
		return Money{}, err
	}
	var product big.Int
	product.Mul(big.NewInt(m.coefficient), big.NewInt(other.coefficient))
	coefficient := roundedQuotient(&product, powerOfTen(int(m.scale)))
	return result(coefficient, m.scale, m.currency)
}

// Divides the value of m with the value of other.
// Currency and scale of the operands need to match.
// The result keeps both and uses DIN 1333 round-to-nearest
// (kaufmännisches Runden), with ties away from zero.
func (m Money) Div(other Money) (Money, error) {
	if err := m.checkOperands(other); err != nil {
		return Money{}, err
	}
	if other.coefficient == 0 {
		return Money{}, ErrDivisionByZero
	}

	numerator := powerOfTen(int(m.scale))
	numerator.Mul(numerator, big.NewInt(m.coefficient))
	coefficient := roundedQuotient(numerator, big.NewInt(other.coefficient))
	return result(coefficient, m.scale, m.currency)
}

// Cmp returns -1, 0, or 1 according to the order of the monetary values.
// Currency and scale of the operands need to match.
func (m Money) Cmp(other Money) (int, error) {
	if err := m.checkOperands(other); err != nil {
		return 0, err
	}
	return cmp.Compare(m.coefficient, other.coefficient), nil
}

// Returns whether the monetary values of m and other are equal.
// Currency and scale of the operands need to match.
func (m Money) Equal(other Money) (bool, error) {
	order, err := m.Cmp(other)
	return err == nil && order == 0, err
}

// Returns whether the monetary value of m is smaller than other.
// Currency and scale of the operands need to match.
func (m Money) Less(other Money) (bool, error) {
	order, err := m.Cmp(other)
	return err == nil && order < 0, err
}

// Returns whether the monetary value of m is larger than other.
// Currency and scale of the operands need to match.
func (m Money) Greater(other Money) (bool, error) {
	order, err := m.Cmp(other)
	return err == nil && order > 0, err
}

// Returns whether the monetary value of m is smaller than or equal to other.
// Currency and scale of the operands need to match.
func (m Money) LessOrEqual(other Money) (bool, error) {
	order, err := m.Cmp(other)
	return err == nil && order <= 0, err
}

// Returns whether the monetary value of m is larger than or equal to other.
// Currency and scale of the operands need to match.
func (m Money) GreaterOrEqual(other Money) (bool, error) {
	order, err := m.Cmp(other)
	return err == nil && order >= 0, err
}

// Returns whether the monetary value of m and other are different.
// Currency and scale of the operands need to match.
func (m Money) NotEqual(other Money) (bool, error) {
	order, err := m.Cmp(other)
	return err == nil && order != 0, err
}

func (m Money) checkOperands(other Money) error {
	switch {
	case !m.isValid() || !other.isValid():
		return ErrInvalidCurrency
	case m.currency != other.currency:
		return ErrCurrencyMismatch
	case m.scale != other.scale:
		return ErrScaleMismatch
	default:
		return nil
	}
}

func powerOfTen(scale int) *big.Int {
	return new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(scale)), nil)
}

// roundedQuotient rounds the quotient to an integer, with ties away from zero.
func roundedQuotient(numerator, denominator *big.Int) *big.Int {
	quotient := new(big.Int)
	var remainder big.Int
	quotient.QuoRem(numerator, denominator, &remainder)
	remainder.Lsh(&remainder, 1)
	if remainder.CmpAbs(denominator) >= 0 {
		direction := numerator.Sign() * denominator.Sign()
		quotient.Add(quotient, big.NewInt(int64(direction)))
	}
	return quotient
}

func result(coefficient *big.Int, scale uint8, currency string) (Money, error) {
	if !coefficient.IsInt64() {
		return Money{}, ErrOverflow
	}
	return New(coefficient.Int64(), scale, currency)
}
