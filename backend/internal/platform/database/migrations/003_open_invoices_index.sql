-- Índice parcial para cartera: las facturas abiertas son pocas frente al
-- histórico. El tablero (por cobrar, vencidas) y el asistente las consultan
-- sin recorrer todas las facturas de la empresa.
CREATE INDEX documents_open_invoices_idx ON documents (tenant_id, due_date)
    WHERE kind = 'invoice' AND status IN ('issued', 'partial');
