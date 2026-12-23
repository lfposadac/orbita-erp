// Nombres cortos para los esquemas de docs/openapi.yaml. Los tipos salen del
// archivo generado (schema.ts): si la API cambia, se cambia la especificación,
// se regenera y TypeScript señala en la web y en la app lo que hay que ajustar.
import type { components, operations, paths } from './schema'

type S = components['schemas']

export type { components, operations, paths }

export type Role = S['Role']
export type ConsentKind = S['ConsentKind']
export type ContactKind = S['ContactKind']
export type ActivityKind = S['ActivityKind']
export type DocKind = S['DocKind']

export type Me = S['Me']
export type TokenPair = S['TokenPair']
export type AuthResponse = S['AuthResponse']
export type MfaChallenge = S['MfaChallenge']
export type SignupRequest = S['SignupRequest']
export type LoginRequest = S['LoginRequest']
export type MfaLoginRequest = S['MfaLoginRequest']
export type MfaSetup = S['MfaSetup']

export type User = S['User']
export type AuditEntry = S['AuditEntry']

export type Contact = S['Contact']
export type ContactRequest = S['ContactRequest']
export type Stage = S['Stage']
export type Deal = S['Deal']
export type DealRequest = S['DealRequest']
export type Activity = S['Activity']
export type ActivityRequest = S['ActivityRequest']

export type Product = S['Product']
export type ProductRequest = S['ProductRequest']
export type StockMovement = S['StockMovement']

export type DocLine = S['DocLine']
export type Payment = S['Payment']
export type DocRef = S['DocRef']
export type SalesDocument = S['SalesDocument']
export type LineRequest = S['LineRequest']
export type DocumentRequest = S['DocumentRequest']

export type PurchaseStatus = S['PurchaseStatus']
export type PurchaseOrder = S['PurchaseOrder']
export type PurchaseLine = S['PurchaseLine']
export type PurchaseOrderRequest = S['PurchaseOrderRequest']
export type PurchaseLineRequest = S['PurchaseLineRequest']
export type ReceiveRequest = S['ReceiveRequest']

export type EInvoiceStatus = S['EInvoiceStatus']
export type EInvoiceEnvironment = S['EInvoiceEnvironment']
export type EInvoiceProfile = S['EInvoiceProfile']
export type EInvoiceProfileOut = S['EInvoiceProfileOut']
export type ResolutionState = S['ResolutionState']
export type BillingResolution = S['BillingResolution']
export type BillingResolutionRequest = S['BillingResolutionRequest']
export type EInvoicingSettings = S['EInvoicingSettings']
export type EInvoiceRef = S['EInvoiceRef']
export type EInvoice = S['EInvoice']

export type MonthSales = S['MonthSales']
export type StageSummary = S['StageSummary']
export type Dashboard = S['Dashboard']

export type AiStatus = S['AiStatus']
export type AiMessage = S['AiMessage']
export type AiStep = S['AiStep']
export type AiChatRequest = S['AiChatRequest']
export type AiChatResponse = S['AiChatResponse']

export type DemoStats = S['DemoStats']
export type ApiErrorBody = S['Error']
