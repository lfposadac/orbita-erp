// Tipos que reflejan las respuestas JSON de la API Go (backend/internal/modules/*).

export type Role = 'owner' | 'admin' | 'sales' | 'viewer'

export interface Me {
  id: string
  name: string
  email: string
  role: Role
  tenant_id: string
  company: string
  currency: string
  tax_rate: number
  mfa_enabled: boolean
  require_mfa_admins: boolean
  /** La política de la empresa le exige MFA y aún no la activa. */
  mfa_setup_required: boolean
  /** Documentos legales cuya versión vigente falta aceptar. */
  pending_consents: ('terms' | 'privacy')[]
}

export interface User {
  id: string
  name: string
  email: string
  role: Role
  active: boolean
  created_at: string
}

export interface Contact {
  id: string
  kind: 'company' | 'person'
  name: string
  email: string
  phone: string
  tax_id: string
  company_id: string | null
  company_name: string
  city: string
  address: string
  source: string
  tags: string[]
  notes: string
  owner_id: string | null
  owner_name: string
  created_at: string
}

export interface Stage {
  id: string
  name: string
  position: number
  probability: number
  is_won: boolean
  is_lost: boolean
}

export interface Deal {
  id: string
  title: string
  contact_id: string | null
  contact_name: string
  stage_id: string
  value: number
  expected_close: string | null
  owner_id: string | null
  owner_name: string
  closed_at: string | null
  created_at: string
}

export type ActivityKind = 'call' | 'meeting' | 'task' | 'note' | 'email'

export interface Activity {
  id: string
  kind: ActivityKind
  subject: string
  body: string
  due_at: string | null
  done: boolean
  contact_id: string | null
  contact_name: string
  deal_id: string | null
  deal_title: string
  owner_name: string
  created_at: string
}

export interface Product {
  id: string
  sku: string
  name: string
  description: string
  unit_price: number
  cost: number
  tax_rate: number
  track_stock: boolean
  stock: number
  min_stock: number
  active: boolean
  low_stock: boolean
  created_at: string
}

export interface StockMovement {
  id: string
  qty: number
  reason: string
  document: string
  user: string
  created_at: string
}

export type DocKind = 'quote' | 'order' | 'invoice'

export interface DocLine {
  id: string
  product_id: string | null
  sku: string
  description: string
  qty: number
  unit_price: number
  discount_pct: number
  tax_rate: number
  subtotal: number
  tax: number
  total: number
}

export interface Payment {
  id: string
  amount: number
  method: string
  reference: string
  paid_at: string
}

export interface DocRef {
  id: string
  kind: DocKind
  number: string
  status: string
}

export interface SalesDocument {
  id: string
  kind: DocKind
  number: string
  status: string
  contact_id: string
  contact_name: string
  contact_tax_id: string
  source_id: string | null
  issue_date: string
  due_date: string | null
  notes: string
  subtotal: number
  tax_total: number
  total: number
  paid_total: number
  balance: number
  overdue: boolean
  owner_name: string
  created_at: string
  lines?: DocLine[]
  payments?: Payment[]
  related?: DocRef[]
}

export interface MonthSales {
  month: string
  total: number
}

export interface StageSummary {
  stage_id: string
  stage: string
  deals: number
  value: number
  weighted: number
  is_won: boolean
  is_lost: boolean
}

export interface Dashboard {
  kpis: {
    sales_month: number
    sales_prev_month: number
    invoices_month: number
    receivable: number
    overdue_amount: number
    overdue_count: number
    open_pipeline: number
    weighted_pipeline: number
    won_month: number
    win_rate: number
    customers: number
  }
  sales_by_month: MonthSales[]
  pipeline: StageSummary[]
  top_products: { sku: string; name: string; qty: number; revenue: number; margin: number }[]
  low_stock: { id: string; sku: string; name: string; stock: number; min_stock: number }[]
  overdue: { id: string; number: string; customer: string; due_date: string; days_late: number; balance: number }[]
  upcoming_activities: Activity[]
}

export interface AuditEntry {
  id: number
  action: string
  entity: string
  entity_id: string
  data: Record<string, unknown>
  created_at: string
  user: string
  ip?: string | null
}
