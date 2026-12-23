import { t } from '../../i18n'
import type { EInvoiceStatus } from '../../lib/types'

export const einvoiceStatusLabel = (): Record<EInvoiceStatus, string> => ({
  generated: t('Generada, sin transmitir'),
  sent: t('Enviada a la DIAN'),
  accepted: t('Validada por la DIAN'),
  rejected: t('Rechazada por la DIAN'),
})

const tone: Record<EInvoiceStatus, string> = { generated: 'amber', sent: 'brand', accepted: 'green', rejected: 'red' }

export function EInvoiceBadge({ status }: { status: EInvoiceStatus }) {
  return <span className={`badge ${tone[status]}`}>{einvoiceStatusLabel()[status]}</span>
}
