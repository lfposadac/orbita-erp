-- Infla la empresa demo a un volumen de pyme grande (~20k contactos, ~265k
-- documentos, ~620k líneas) para medir la API con datos realistas.
-- Uso: psql "$DATABASE_URL" -f loadtest/bulk.sql   (después de cargar la demo)


DO $$
DECLARE t uuid := (SELECT id FROM tenants WHERE name='Andina Tech Supply' LIMIT 1);
BEGIN
  INSERT INTO contacts (tenant_id, kind, name, email, city, owner_id)
  SELECT t, CASE WHEN g % 3 = 0 THEN 'person' ELSE 'company' END, 'Cliente sintético ' || g, 'c' || g || '@ejemplo.com',
         (ARRAY['Medellín','Bogotá','Cali','Barranquilla','Pereira'])[1 + g % 5],
         (SELECT id FROM users WHERE tenant_id = t ORDER BY created_at LIMIT 1)
  FROM generate_series(1, 20000) g;

  INSERT INTO documents (tenant_id, kind, number, status, contact_id, issue_date, due_date, subtotal, tax_total, total, paid_total, owner_id)
  SELECT d.tenant_id, d.kind, d.number || '-S' || g, d.status, d.contact_id,
         d.issue_date - (g % 540), d.due_date - (g % 540), d.subtotal, d.tax_total, d.total, d.paid_total, d.owner_id
  FROM documents d, generate_series(1, 1400) g
  WHERE d.tenant_id = t AND d.number NOT LIKE '%-S%';
END $$;

INSERT INTO document_lines (document_id, position, product_id, description, qty, unit_price, discount_pct, tax_rate)
SELECT nd.id, l.position, l.product_id, l.description, l.qty, l.unit_price, l.discount_pct, l.tax_rate
FROM documents nd
JOIN documents od ON od.tenant_id = nd.tenant_id AND od.kind = nd.kind AND nd.number LIKE od.number || '-S%' AND od.number NOT LIKE '%-S%'
JOIN document_lines l ON l.document_id = od.id;

ANALYZE;
SELECT (SELECT count(*) FROM contacts) contactos, (SELECT count(*) FROM documents) documentos, (SELECT count(*) FROM document_lines) lineas, pg_size_pretty(pg_database_size(current_database())) tamano;
