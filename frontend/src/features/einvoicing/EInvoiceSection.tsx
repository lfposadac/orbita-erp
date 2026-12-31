import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api } from '../../lib/api'
import { useAuth } from '../../lib/auth'
import { date, dateTime } from '../../lib/format'
import type { EInvoice, SalesDocument } from '../../lib/types'
import { ErrorBox, useToast } from '../../components/ui'
import { t } from '../../i18n'
import { QrCode } from './QrCode'
import { EInvoiceBadge } from './status'

const emittable = (d: SalesDocument) => d.kind === 'invoice' && ['issued', 'partial', 'paid'].includes(d.status)

/** Conceptos de corrección de una nota crédito (anexo técnico de la DIAN, tabla 13.2.4). */
const CONCEPTS = [1, 2, 3, 4, 5]
function conceptLabel(n: number): string {
  switch (n) {
    case 1: return t('Devolución parcial')
    case 2: return t('Anulación de la factura')
    case 3: return t('Rebaja o descuento')
    case 4: return t('Ajuste de precio')
    default: return t('Otros')
  }
}

/** Botón para emitir el documento electrónico de una factura o una nota crédito que todavía no lo tiene. */
export function EmitEInvoiceButton({ doc }: { doc: SalesDocument }) {
  const { can } = useAuth()
  const qc = useQueryClient()
  const toast = useToast()
  const note = doc.kind === 'credit_note'
  // La nota se vuelve electrónica solo si su factura ya lo es.
  const { data: source } = useQuery({
    queryKey: ['documents', 'one', doc.source_id],
    queryFn: () => api.get<SalesDocument>(`/documents/${doc.source_id}`),
    enabled: note && !doc.einvoice && !!doc.source_id,
  })
  const [concept, setConcept] = useState<number | null>(null)
  const suggested = source && Math.abs(doc.total - source.total) < 0.005 ? 2 : 1
  const emit = useMutation({
    mutationFn: () => api.post<EInvoice>(`/documents/${doc.id}/einvoice`, note ? { concept: concept ?? suggested } : undefined),
    onSuccess: (e) => {
      qc.invalidateQueries({ queryKey: ['documents'] })
      qc.invalidateQueries({ queryKey: ['einvoice', doc.id] })
      toast(note ? t('Nota crédito electrónica {number} generada', { number: e.number }) : t('Factura electrónica {number} generada', { number: e.number }))
    },
    onError: (e) => toast(e.message, 'error'),
  })
  if (!can.write || doc.einvoice) return null
  if (note) {
    if (doc.status !== 'issued' || !source?.einvoice) return null
    return (
      <span className="row" style={{ gap: 6, flexWrap: 'nowrap' }}>
        <select className="input" style={{ width: 'auto' }} aria-label={t('Concepto de corrección')} value={concept ?? suggested}
          onChange={(e) => setConcept(Number(e.target.value))}>
          {CONCEPTS.map((k) => <option key={k} value={k}>{conceptLabel(k)}</option>)}
        </select>
        <button className="btn" disabled={emit.isPending} onClick={() => emit.mutate()}>
          {emit.isPending ? t('Generando…') : t('Emitir nota crédito electrónica')}
        </button>
      </span>
    )
  }
  if (!emittable(doc)) return null
  return (
    <button className="btn" disabled={emit.isPending} onClick={() => emit.mutate()}>
      {emit.isPending ? t('Generando…') : t('Emitir factura electrónica')}
    </button>
  )
}

function download(filename: string, content: string) {
  const url = URL.createObjectURL(new Blob([content], { type: 'application/xml' }))
  const a = document.createElement('a')
  a.href = url
  a.download = filename
  a.click()
  URL.revokeObjectURL(url)
}

/**
 * Datos de la factura electrónica dentro de la hoja del documento: son los que
 * exige la representación gráfica (número, CUFE, QR, resolución y emisor), así
 * que salen también al imprimir o guardar como PDF.
 */
export function EInvoiceBlock({ doc }: { doc: SalesDocument }) {
  const { can } = useAuth()
  const qc = useQueryClient()
  const toast = useToast()
  const { data: e, error } = useQuery({
    queryKey: ['einvoice', doc.id],
    queryFn: () => api.get<EInvoice>(`/documents/${doc.id}/einvoice`),
    enabled: !!doc.einvoice,
  })
  const xml = useMutation({
    mutationFn: () => api.get<{ filename: string; content: string }>(`/documents/${doc.id}/einvoice/xml`),
    onSuccess: (x) => download(x.filename, x.content),
    onError: (err) => toast(err.message, 'error'),
  })
  const send = useMutation({
    mutationFn: () => api.post<EInvoice>(`/documents/${doc.id}/einvoice/send`),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['einvoice', doc.id] })
      qc.invalidateQueries({ queryKey: ['documents'] })
    },
    onError: (err) => toast(err.message, 'error'),
  })
  if (!doc.einvoice) return null
  if (error) return <ErrorBox error={error} />
  if (!e) return null
  const r = e.resolution
  const c = e.correction
  const note = e.doc_type === 'credit_note'
  return (
    <section className="einvoice" aria-label={note ? t('Nota crédito electrónica') : t('Factura electrónica')}>
      <QrCode value={e.qr_url} label={note ? t('Código QR para consultar la nota en la DIAN') : t('Código QR para consultar la factura en la DIAN')} />
      <div className="einvoice-data">
        <div className="row" style={{ gap: 8 }}>
          <strong>{note ? t('Nota crédito electrónica') : t('Factura electrónica de venta')} {e.number}</strong>
          <span className="no-print"><EInvoiceBadge status={e.status} /></span>
          {e.environment === 'test' && <span className="badge amber">{t('Ambiente de pruebas: sin validez fiscal')}</span>}
        </div>
        <div className="small">
          <span className="muted">{note ? t('CUDE') : t('CUFE')}</span> <span className="mono cufe" translate="no">{e.cufe}</span>
        </div>
        <div className="small muted">
          {t('Generada el {date}', { date: dateTime(e.issued_at) })}
          {e.issuer && <> · {e.issuer.legal_name}, {t('NIT')} {e.issuer.nit}-{e.issuer.dv}</>}
        </div>
        {r && (
          <div className="small muted">
            {t('Autorización de numeración DIAN n.º {number} del {from}, vigente hasta el {to}. Rango {prefix}{start} a {prefix}{end}.', {
              number: r.number, from: date(r.valid_from), to: date(r.valid_to), prefix: r.prefix, start: r.from_number, end: r.to_number,
            })}
          </div>
        )}
        {c && (
          <div className="small muted">
            {t('Corrige la factura electrónica {number} ({concept}).', { number: c.invoice_number, concept: conceptLabel(c.concept) })}
            {' '}<span className="muted">{t('CUFE')}</span> <span className="mono cufe" translate="no">{c.invoice_cufe}</span>
          </div>
        )}
        {e.message && <div className={`small ${e.status === 'rejected' ? 'delta-down' : 'muted'}`}>{e.message}</div>}
        <div className="row no-print" style={{ gap: 8, marginTop: 4 }}>
          <button className="btn small" disabled={xml.isPending} onClick={() => xml.mutate()}>{t('Descargar XML')}</button>
          {can.write && (e.status === 'generated' || e.status === 'rejected') && e.provider !== 'none' && (
            <button className="btn small" disabled={send.isPending} onClick={() => send.mutate()}>{t('Reintentar envío')}</button>
          )}
        </div>
        {e.provider === 'none' && (
          <div className="small muted no-print">
            {t('Sin proveedor tecnológico configurado: el XML queda listo, pero falta firmarlo y transmitirlo a la DIAN.')}
          </div>
        )}
      </div>
    </section>
  )
}
