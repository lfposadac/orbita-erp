-- Nota crédito electrónica (anexo técnico de la DIAN, CreditNote UBL 2.1 con
-- CUDE). Corrige una factura electrónica sin anularla; ver docs/einvoicing.md.

-- El CUDE de las notas usa el PIN del software (no la clave técnica de una
-- resolución): va cifrado como la clave técnica y nunca sale por la API. Las
-- notas no necesitan resolución de numeración: la empresa define su prefijo.
ALTER TABLE einvoice_profiles
    ADD COLUMN software_pin       bytea,
    ADD COLUMN credit_note_prefix text NOT NULL DEFAULT 'NC' CHECK (credit_note_prefix ~ '^[A-Z0-9]{0,4}$'),
    ADD COLUMN credit_note_next   bigint NOT NULL DEFAULT 1 CHECK (credit_note_next > 0);

-- La misma tabla guarda facturas y notas: el número es único por empresa entre
-- todos los documentos electrónicos. En una nota, `cufe` es su CUDE y
-- `reference_id` la factura electrónica que corrige.
ALTER TABLE einvoices
    ADD COLUMN doc_type         text NOT NULL DEFAULT 'invoice' CHECK (doc_type IN ('invoice', 'credit_note')),
    ADD COLUMN reference_id     uuid REFERENCES einvoices(id) ON DELETE CASCADE,
    ADD COLUMN discrepancy_code smallint CHECK (discrepancy_code BETWEEN 1 AND 5),
    ALTER COLUMN resolution_id DROP NOT NULL,
    ADD CONSTRAINT einvoices_doc_type_refs CHECK (
        (doc_type = 'invoice' AND resolution_id IS NOT NULL AND reference_id IS NULL AND discrepancy_code IS NULL)
        OR (doc_type = 'credit_note' AND resolution_id IS NULL AND reference_id IS NOT NULL AND discrepancy_code IS NOT NULL)
    );
CREATE INDEX einvoices_reference_idx ON einvoices (reference_id) WHERE reference_id IS NOT NULL;
