#!/usr/bin/env bash
# Corre cada prueba de fuzzing de Go durante FUZZTIME (20 s por omisión).
# Go solo admite una prueba de fuzzing por ejecución, por eso el ciclo.
# Si alguna falla, el caso que la rompió queda en testdata/fuzz/ de su paquete:
# se agrega al repositorio para que `go test` lo repita siempre.
set -euo pipefail
cd "$(dirname "$0")/../backend"
FUZZTIME="${FUZZTIME:-20s}"

status=0
while IFS= read -r line; do
  file="${line%%:*}"
  name="$(sed -E 's/^.*func (Fuzz[A-Za-z0-9_]+).*/\1/' <<<"$line")"
  pkg="./$(dirname "$file")"
  echo "::group::$name ($pkg)"
  if ! go test -run '^$' -fuzz "^${name}\$" -fuzztime "$FUZZTIME" "$pkg"; then
    status=1
    echo "::error::$name encontró un caso que falla (ver testdata/fuzz en $pkg)"
  fi
  echo "::endgroup::"
done < <(grep -rn --include='*_test.go' -E '^func Fuzz[A-Za-z0-9_]+\(f \*testing\.F\)' internal)
exit $status
