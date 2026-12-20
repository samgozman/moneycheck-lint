// analysistest fixture module. The replace points the decimal library import
// at a local stub, so fixtures resolve offline and in IDEs. The Go tool
// ignores testdata/, so this never affects the root module.
module moneytypesfixtures

go 1.23.0

require github.com/shopspring/decimal v0.0.0

replace github.com/shopspring/decimal => ../../internal/decimalstub
