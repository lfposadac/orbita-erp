-- Notas crédito: corrigen una factura (devolución, descuento posterior o
-- error) sin borrarla. Cada línea de la nota apunta a la línea de la factura
-- que acredita, así no se acredita más de lo facturado.
ALTER TABLE documents DROP CONSTRAINT documents_kind_check;
ALTER TABLE documents ADD CONSTRAINT documents_kind_check
    CHECK (kind IN ('quote', 'order', 'invoice', 'credit_note'));

-- Suma de las notas crédito de una factura; la recalcula la base al emitir una nota.
ALTER TABLE documents ADD COLUMN credited_total numeric(14,2) NOT NULL DEFAULT 0
    CHECK (credited_total >= 0);

ALTER TABLE document_lines ADD COLUMN source_line_id uuid REFERENCES document_lines(id) ON DELETE SET NULL;
CREATE INDEX lines_source_idx ON document_lines (source_line_id) WHERE source_line_id IS NOT NULL;
