package assistant

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Las herramientas aceptan fechas del modelo: se validan antes de consultar.
func TestDateRangeParse(t *testing.T) {
	now := time.Now()
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	day := func(s string) time.Time {
		v, err := time.Parse("2006-01-02", s)
		require.NoError(t, err)
		return v
	}
	cases := []struct {
		name     string
		in       dateRange
		from, to time.Time // cero = no se compara
		wantErr  string
	}{
		{name: "por defecto, el mes en curso", in: dateRange{}, from: monthStart},
		{name: "rango explícito", in: dateRange{From: "2026-01-01", To: "2026-03-31"}, from: day("2026-01-01"), to: day("2026-03-31")},
		{name: "un solo día", in: dateRange{From: "2026-05-05", To: "2026-05-05"}, from: day("2026-05-05"), to: day("2026-05-05")},
		{name: "solo desde", in: dateRange{From: "2020-01-01"}, from: day("2020-01-01")},
		{name: "desde inválido", in: dateRange{From: "enero"}, wantErr: "fecha 'desde' inválida, usa AAAA-MM-DD"},
		{name: "hasta inválido", in: dateRange{To: "2026-13-01"}, wantErr: "fecha 'hasta' inválida, usa AAAA-MM-DD"},
		{name: "rango invertido", in: dateRange{From: "2026-03-01", To: "2026-01-01"}, wantErr: "'hasta' es anterior a 'desde'"},
		{name: "inyección en la fecha", in: dateRange{From: "2026-01-01' OR 1=1 --"}, wantErr: "fecha 'desde' inválida, usa AAAA-MM-DD"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			from, to, err := tc.in.parse()
			if tc.wantErr != "" {
				require.EqualError(t, err, tc.wantErr)
				return
			}
			require.NoError(t, err)
			if !tc.from.IsZero() {
				assert.Equal(t, tc.from, from)
			}
			if !tc.to.IsZero() {
				assert.Equal(t, tc.to, to)
			}
			assert.False(t, to.Before(from))
		})
	}
}
