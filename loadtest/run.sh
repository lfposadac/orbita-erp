#!/usr/bin/env bash
# Prueba de carga reproducible de Órbita. Requiere `hey`
# (go install github.com/rakyll/hey@latest), una API corriendo y, para datos
# realistas, la demo inflada con loadtest/bulk.sql.
#
#   API=http://localhost:8080 ./loadtest/run.sh
#
# Arranca la API con ACCESS_TOKEN_TTL=2h para que el token no venza a mitad.
set -euo pipefail
API=${API:-http://localhost:8080}
DUR=${DUR:-12s}

TOKEN=$(curl -fsS -X POST "$API/api/auth/login" -H 'Content-Type: application/json' \
  -d '{"email":"demo@orbita.dev","password":"demo-orbita-2026"}' | sed -E 's/.*"access_token":"([^"]+)".*/\1/')
AUTH="Authorization: Bearer $TOKEN"
CONTACT=$(curl -fsS "$API/api/contacts?limit=1" -H "$AUTH" | sed -E 's/^\[\{"id":"([^"]+)".*/\1/')

run() { # concurrencia, método, ruta, [cuerpo]
  local args=(-z "$DUR" -c "$1" -m "$2" -H "$AUTH")
  [[ -n "${4:-}" ]] && args+=(-T application/json -d "$4")
  local out; out=$(hey "${args[@]}" "$API$3")
  printf '%-4s %-6s %-40s %10s req/s  p50 %ss  p99 %ss  %s\n' "$1" "$2" "$3" \
    "$(awk '/Requests\/sec/{print int($2)}' <<<"$out")" \
    "$(awk '/ 50%/{print $3}' <<<"$out")" "$(awk '/ 99%/{print $3}' <<<"$out")" \
    "$(grep -E '^\s+\[[0-9]+\]' <<<"$out" | tr -s ' ' | tr '\n' ' ')"
}

echo "c    método ruta                                     rendimiento"
for c in 10 100; do run "$c" GET "/api/documents?kind=invoice&limit=50"; done
run 100 GET "/api/contacts?q=medell&limit=50"
for c in 10 100 300; do run "$c" GET "/api/dashboard"; done
run 50 POST "/api/activities" "{\"kind\":\"note\",\"subject\":\"carga\",\"contact_id\":\"$CONTACT\"}"
