package reports

import (
	"context"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"

	"orbita/internal/platform/httpx"
)

// BenchmarkBuildDashboard mide el tablero contra una base real con datos:
//
//	BENCH_DATABASE_URL=postgres://... BENCH_TENANT=<uuid> go test -bench BuildDashboard ./internal/modules/reports/
func BenchmarkBuildDashboard(b *testing.B) {
	url, tenant := os.Getenv("BENCH_DATABASE_URL"), os.Getenv("BENCH_TENANT")
	if url == "" || tenant == "" {
		b.Skip("define BENCH_DATABASE_URL y BENCH_TENANT")
	}
	pool, err := pgxpool.New(context.Background(), url)
	require.NoError(b, err)
	b.Cleanup(pool.Close)
	h := New(httpx.Base{DB: pool})
	for b.Loop() {
		_, err := h.buildDashboard(context.Background(), tenant)
		require.NoError(b, err)
	}
}
