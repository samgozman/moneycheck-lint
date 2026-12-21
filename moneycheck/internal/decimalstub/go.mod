// Offline stand-in for github.com/shopspring/decimal, wired into each
// analyzer's testdata module with a replace directive so fixtures type-check
// without the network. It is its own module, so the root module's ./... never
// builds it. The conformance module checks these signatures against the real
// library.
module github.com/shopspring/decimal

go 1.23.0
