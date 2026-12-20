// Package lookalike declares types and fields named like the configured
// ones, in a package that is not configured.
package lookalike

type Amount int64

type Transfer struct {
	Amount float64
	Fee    int64
}
