#!/usr/bin/env bash
# Resume los reportes JSON de OWASP ZAP en el resumen del job de GitHub Actions.
#   scripts/zap-summary.sh zap/zap-web.json zap/zap-api.json
set -euo pipefail
{
  echo "## OWASP ZAP"
  echo
  echo "| Escaneo | Alto | Medio | Bajo | Informativo |"
  echo "| --- | ---: | ---: | ---: | ---: |"
  for f in "$@"; do
    [ -f "$f" ] || { echo "| $(basename "$f") | sin reporte | | | |"; continue; }
    jq -r --arg n "$(basename "$f" .json)" '
      [.site[]?.alerts[]?.riskcode] as $r
      | "| \($n) | \([$r[]|select(.=="3")]|length) | \([$r[]|select(.=="2")]|length) | \([$r[]|select(.=="1")]|length) | \([$r[]|select(.=="0")]|length) |"' "$f"
  done
  echo
  echo "Alertas por regla:"
  echo
  for f in "$@"; do
    [ -f "$f" ] && jq -r '.site[]?.alerts[]? | "- [\(.riskdesc)] \(.alert) (\(.pluginid)), \(.count) instancias"' "$f"
  done
} >> "${GITHUB_STEP_SUMMARY:-/dev/stdout}"
