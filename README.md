# money

Simplified Money library inspired by Martin Fowler's `Monetary Value` example in `Patterns of Enterprise Application Architecture` and the Java JSR 354 and its reference implementation `Moneta`.

The `Money` struct has an `int64` coefficient, a `uint8` scale, and a currency code. An ISO 4217 currency code should be provided for the currency code, but the package accepts any three uppercase ASCII letters and returns `ErrInvalidCurrency` for other strings.

## Background

Why yet another Money library? Simply because i need one for another library and do not want to rely on either no longer maintained or too complex libraries with many dependencies. Therefore, this library was created tailored to the simple needs of my fints-client library. An important design goal of this library is therefore simplicity, providing only the functionality actually needed and avoiding dependencies when sensible.

## Installation

Go 1.27 is the minimum required version of Go.

First install the library in the latest version:

```sh
go get github.com/alxflam/money@latest
```

Afterwards, you can import the package in your code:

```go
import "github.com/alxflam/money"
```

## Usage

```go
a, err := money.Parse("20.10", "EUR")
if err != nil {
    return err
}
b, err := money.Parse("22.32", "EUR")
if err != nil {
    return err
}
sum, err := a.Add(b)
if err != nil {
    return err
}
fmt.Println(sum.DecimalString(), sum.Currency()) // 42.42 EUR
```

Parsing plain default decimal values like `"420123.12"` can be done using `Parse`. Dot is the expected decimal separator and no grouping separators are supported. JSON representation of a `Money` struct uses this format and preserves fractional precision, for example `{"currency":"EUR","value":"0.30"}`. Go 1.27 introduced the new `encoding/json/v2` package which is used by this library as it prevents some issues: duplicate fields result in an error and field names are handled case sensitively.

`ParseLocalized("420.123,12", "EUR", "de-DE")` can be used for parsing decimals with German decimal format. `ParseDefault("420,123.12", "EUR")` uses `en-US` and produces the same amount. Thousands grouping is validated - a dot which does not separate a group of three characters is considered an error. Malformed amounts return `ErrInvalidAmount`. `ParseLocalized` returns `ErrUnsupportedLocale` for any given locale other than `de-DE` and `en-US`.

Use `New` to construct an amount from a coefficient and scale. Run the [package example](example_test.go) with `go test -run TestExample -v`.

- Arithmetic and `Cmp` require matching currencies and scales. A scale mismatch returns `ErrScaleMismatch`.
- Use `Rescale` to set the scale explicitly. A change that would discard nonzero digits returns `ErrInexactRescale`.
- Use `Equal`, `NotEqual`, `Less`, `LessOrEqual`, `Greater`, or `GreaterOrEqual` for boolean comparisons.
- `Add` and `Sub` keep the shared operand scale.
- `Mul` and `Div` keep the shared currency and scale and use DIN 1333 commercial rounding (*kaufmännisches Runden*). If the first discarded digit is 0–4, keep the retained digits. If it is 5–9, increase the magnitude by one unit at the retained scale. For example, `1.00 / 8.00` gives `0.13`, and `-1.00 / 8.00` gives `-0.13`.
- `Mul` and `Div` use the right operand's numeric value as the multiplier or divisor.
- Operations return `ErrOverflow` if the result exceeds the coefficient or scale range. Use `errors.Is` to match package errors.
- The Go zero value has no currency and is invalid. Use a constructed zero to initialize a total.

## Development

This project follows [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/).

The make targets can be used to build, lint, format and run tests. The same targets are used by the CI workflow.

## License

Licensed under the MIT license
