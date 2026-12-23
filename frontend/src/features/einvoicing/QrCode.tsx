import { useMemo } from 'react'
import QRCode from 'qrcode'

/**
 * Código QR dibujado como SVG con rectángulos (sin innerHTML). Nivel de
 * corrección M y zona tranquila de 4 módulos, como piden los lectores.
 */
export function QrCode({ value, size = 132, label }: { value: string; size?: number; label: string }) {
  const { n, path } = useMemo(() => {
    const m = QRCode.create(value, { errorCorrectionLevel: 'M' }).modules
    let d = ''
    for (let r = 0; r < m.size; r++) {
      for (let c = 0; c < m.size; c++) if (m.get(r, c)) d += `M${c + 4} ${r + 4}h1v1h-1z`
    }
    return { n: m.size + 8, path: d }
  }, [value])
  return (
    <svg width={size} height={size} viewBox={`0 0 ${n} ${n}`} role="img" aria-label={label} shapeRendering="crispEdges">
      <rect width={n} height={n} fill="#fff" />
      <path d={path} fill="#000" />
    </svg>
  )
}
