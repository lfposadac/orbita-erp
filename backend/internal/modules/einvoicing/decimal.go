package einvoicing

import (
	"fmt"
	"strconv"
	"strings"
)

// decimal es un importe en centavos. Los importes llegan de PostgreSQL con dos
// decimales exactos; sumarlos como enteros evita los errores de float64 en el XML.
type decimal int64

func parseDecimal(s string) decimal {
	m := money(s)
	neg := strings.HasPrefix(m, "-")
	m = strings.TrimPrefix(m, "-")
	whole, frac, _ := strings.Cut(m, ".")
	w, err1 := strconv.ParseInt(whole, 10, 64)
	f, err2 := strconv.ParseInt(frac, 10, 64)
	if err1 != nil || err2 != nil {
		return 0
	}
	d := decimal(w*100 + f)
	if neg {
		d = -d
	}
	return d
}

func (d decimal) add(o decimal) decimal { return d + o }
func (d decimal) sub(o decimal) decimal { return d - o }
func (d decimal) isZero() bool          { return d == 0 }

func (d decimal) String() string {
	sign := ""
	if d < 0 {
		sign, d = "-", -d
	}
	return fmt.Sprintf("%s%d.%02d", sign, d/100, d%100)
}
