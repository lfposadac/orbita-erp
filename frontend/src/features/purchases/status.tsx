import { t } from '../../i18n'
import type { PurchaseStatus } from '../../lib/types'

export const purchaseStatusLabel = (): Record<PurchaseStatus, string> => ({
  draft: t('Borrador'),
  sent: t('Enviada'),
  partial: t('Recibida parcial'),
  received: t('Recibida'),
  cancelled: t('Anulada'),
})

const tone: Record<PurchaseStatus, string> = { draft: '', sent: 'brand', partial: 'amber', received: 'green', cancelled: 'red' }

export function PurchaseStatusBadge({ status }: { status: PurchaseStatus }) {
  return <span className={`badge ${tone[status]}`}>{purchaseStatusLabel()[status]}</span>
}
