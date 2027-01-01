-- Notas débito: cobran sobre una factura lo que no se facturó (intereses,
-- gastos por cobrar, un mayor valor) sin modificarla. La nota es su propia
-- cuenta por cobrar: recibe pagos como una factura. Electrónicamente es un
-- DebitNote UBL 2.1 con CUDE (anexo técnico 6.3); ver docs/einvoicing.md.
ALTER TABLE documents DROP CONSTRAINT documents_kind_check;
ALTER TABLE documents ADD CONSTRAINT documents_kind_check
    CHECK (kind IN ('quote', 'order', 'invoice', 'credit_note', 'debit_note'));

ALTER TABLE einvoice_profiles
    ADD COLUMN debit_note_prefix text NOT NULL DEFAULT 'ND' CHECK (debit_note_prefix ~ '^[A-Z0-9]{0,4}$'),
    ADD COLUMN debit_note_next   bigint NOT NULL DEFAULT 1 CHECK (debit_note_next > 0);

ALTER TABLE einvoices DROP CONSTRAINT einvoices_doc_type_check;
ALTER TABLE einvoices DROP CONSTRAINT einvoices_doc_type_refs;
ALTER TABLE einvoices
    ADD CONSTRAINT einvoices_doc_type_check CHECK (doc_type IN ('invoice', 'credit_note', 'debit_note')),
    ADD CONSTRAINT einvoices_doc_type_refs CHECK (
        (doc_type = 'invoice' AND resolution_id IS NOT NULL AND reference_id IS NULL AND discrepancy_code IS NULL)
        OR (doc_type = 'credit_note' AND resolution_id IS NULL AND reference_id IS NOT NULL AND discrepancy_code BETWEEN 1 AND 5)
        OR (doc_type = 'debit_note' AND resolution_id IS NULL AND reference_id IS NOT NULL AND discrepancy_code BETWEEN 1 AND 4)
    );
