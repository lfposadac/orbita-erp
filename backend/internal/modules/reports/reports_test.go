package reports

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestMonthBounds(t *testing.T) {
	d := func(y int, m time.Month, day int) time.Time { return time.Date(y, m, day, 0, 0, 0, 0, time.UTC) }
	cases := []struct {
		name       string
		in         time.Time
		start, end time.Time
	}{
		{"mitad de mes", time.Date(2026, 12, 22, 15, 4, 5, 0, time.UTC), d(2026, 12, 1), d(2026, 12, 31)},
		{"primer día", d(2026, 3, 1), d(2026, 3, 1), d(2026, 3, 31)},
		{"febrero bisiesto", d(2028, 2, 10), d(2028, 2, 1), d(2028, 2, 29)},
		{"febrero normal", d(2027, 2, 28), d(2027, 2, 1), d(2027, 2, 28)},
		{"mes de 30 días", d(2026, 11, 30), d(2026, 11, 1), d(2026, 11, 30)},
		{"otra zona horaria conserva el mes local", time.Date(2026, 1, 31, 22, 0, 0, 0, time.FixedZone("COT", -5*3600)), d(2026, 1, 1), d(2026, 1, 31)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			start, end := monthBounds(tc.in)
			assert.Equal(t, tc.start, start)
			assert.Equal(t, tc.end, end)
		})
	}
}
