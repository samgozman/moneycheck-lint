package minorunits

import (
	"fmt"
	"go/ast"
	"go/types"

	"github.com/samgozman/moneycheck-lint/moneycheck/internal/moneysrc"
	"github.com/samgozman/moneycheck-lint/moneycheck/internal/truncation"
)

// name is the analyzer's name, and the tag that ends its diagnostics.
const name = "minorunits"

// finding is one unrounded conversion of a scaled money value.
type finding struct {
	conversion string // the integer conversion as written at the reported position
}

func (f finding) message() string {
	return fmt.Sprintf("%s truncates: a money value just below a whole minor unit loses one; wrap it in math.Round", f.conversion)
}

// find reports whether n converts a scaled money value to an integer type.
// The message quotes the conversion as written, int64(c) when the scaling
// reaches it through a local c, so it matches the reported line.
func find(info *types.Info, t *moneysrc.Tracer, n ast.Node) (finding, bool) {
	call, _, ok := truncation.Find(info, t, n)
	if !ok {
		return finding{}, false
	}
	return finding{conversion: types.ExprString(call)}, true
}
