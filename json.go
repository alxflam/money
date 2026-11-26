package money

import (
	"encoding/json/v2"
)

// Private helper struct used for JSON serialization as the value should be provided as a string
// and not a JSON decimal number as the JSON RFC 8259 / ECMA-404 standard does not declare a certain decimal number format precision,
// but lets parsers and target programming languages deal with which type to choose and thus deal with overflows and precision loss.
// As we deal with monetary values, precision loss by serialization and deserialization should definitely be avoided and thus
// the value is encoded as a string, and consumer platforms need to take care to parse it without loss of precision
// aka to not parse into a floating point number but a dedicated monetary value model backed by ints.
type jsonAmount struct {
	Currency string `json:"currency"`
	Value    string `json:"value"`
}

// MarshalJSON emits the currency and a stringified decimal.
func (m Money) MarshalJSON() ([]byte, error) {
	if !m.isValid() {
		return nil, ErrInvalidCurrency
	}
	return json.Marshal(jsonAmount{Currency: m.currency, Value: m.DecimalString()})
}

// UnmarshalJSON parses a JSON representation into a Money struct and thus requires currency and value attributes.
func (m *Money) UnmarshalJSON(data []byte) error {
	var wire jsonAmount
	if err := json.Unmarshal(data, &wire); err != nil {
		return err
	}
	decoded, err := Parse(wire.Value, wire.Currency)
	if err != nil {
		return err
	}
	*m = decoded
	return nil
}
