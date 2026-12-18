-- Órbita ERP/CRM — esquema inicial
-- Multi-tenant: toda tabla de negocio lleva tenant_id y toda consulta filtra por él.

CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE tenants (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name        text NOT NULL,
    currency    text NOT NULL DEFAULT 'COP',
    tax_rate    numeric(5,2) NOT NULL DEFAULT 19,
    created_at  timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE users (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id      uuid NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    name           text NOT NULL,
    email          text NOT NULL,
    password_hash  text NOT NULL,
    role           text NOT NULL CHECK (role IN ('owner','admin','sales','viewer')),
    active         boolean NOT NULL DEFAULT true,
    created_at     timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX users_email_uq ON users (lower(email));
CREATE INDEX users_tenant_idx ON users (tenant_id);

CREATE TABLE contacts (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id   uuid NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    kind        text NOT NULL CHECK (kind IN ('company','person')),
    name        text NOT NULL,
    email       text NOT NULL DEFAULT '',
    phone       text NOT NULL DEFAULT '',
    tax_id      text NOT NULL DEFAULT '',
    company_id  uuid REFERENCES contacts(id) ON DELETE SET NULL,
    city        text NOT NULL DEFAULT '',
    address     text NOT NULL DEFAULT '',
    source      text NOT NULL DEFAULT '',
    tags        text[] NOT NULL DEFAULT '{}',
    notes       text NOT NULL DEFAULT '',
    owner_id    uuid REFERENCES users(id) ON DELETE SET NULL,
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX contacts_tenant_idx ON contacts (tenant_id, name);

CREATE TABLE pipeline_stages (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id    uuid NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    name         text NOT NULL,
    position     int  NOT NULL,
    probability  int  NOT NULL DEFAULT 0 CHECK (probability BETWEEN 0 AND 100),
    is_won       boolean NOT NULL DEFAULT false,
    is_lost      boolean NOT NULL DEFAULT false
);
CREATE INDEX stages_tenant_idx ON pipeline_stages (tenant_id, position);

CREATE TABLE deals (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       uuid NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    title           text NOT NULL,
    contact_id      uuid REFERENCES contacts(id) ON DELETE SET NULL,
    stage_id        uuid NOT NULL REFERENCES pipeline_stages(id),
    value           numeric(14,2) NOT NULL DEFAULT 0 CHECK (value >= 0),
    expected_close  date,
    owner_id        uuid REFERENCES users(id) ON DELETE SET NULL,
    closed_at       timestamptz,
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX deals_tenant_idx ON deals (tenant_id, stage_id);

CREATE TABLE activities (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id   uuid NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    kind        text NOT NULL CHECK (kind IN ('call','meeting','task','note','email')),
    subject     text NOT NULL,
    body        text NOT NULL DEFAULT '',
    due_at      timestamptz,
    done        boolean NOT NULL DEFAULT false,
    contact_id  uuid REFERENCES contacts(id) ON DELETE CASCADE,
    deal_id     uuid REFERENCES deals(id) ON DELETE CASCADE,
    owner_id    uuid REFERENCES users(id) ON DELETE SET NULL,
    created_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX activities_tenant_idx ON activities (tenant_id, done, due_at);

CREATE TABLE products (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id    uuid NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    sku          text NOT NULL,
    name         text NOT NULL,
    description  text NOT NULL DEFAULT '',
    unit_price   numeric(14,2) NOT NULL DEFAULT 0 CHECK (unit_price >= 0),
    cost         numeric(14,2) NOT NULL DEFAULT 0 CHECK (cost >= 0),
    tax_rate     numeric(5,2)  NOT NULL DEFAULT 19 CHECK (tax_rate >= 0),
    track_stock  boolean NOT NULL DEFAULT true,
    stock        numeric(14,2) NOT NULL DEFAULT 0,
    min_stock    numeric(14,2) NOT NULL DEFAULT 0,
    active       boolean NOT NULL DEFAULT true,
    created_at   timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, sku)
);

CREATE TABLE documents (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id   uuid NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    kind        text NOT NULL CHECK (kind IN ('quote','order','invoice')),
    number      text NOT NULL,
    status      text NOT NULL,
    contact_id  uuid NOT NULL REFERENCES contacts(id),
    source_id   uuid REFERENCES documents(id) ON DELETE SET NULL,
    issue_date  date NOT NULL DEFAULT current_date,
    due_date    date,
    notes       text NOT NULL DEFAULT '',
    subtotal    numeric(14,2) NOT NULL DEFAULT 0,
    tax_total   numeric(14,2) NOT NULL DEFAULT 0,
    total       numeric(14,2) NOT NULL DEFAULT 0,
    paid_total  numeric(14,2) NOT NULL DEFAULT 0,
    owner_id    uuid REFERENCES users(id) ON DELETE SET NULL,
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, kind, number)
);
CREATE INDEX documents_tenant_idx ON documents (tenant_id, kind, issue_date DESC);

-- Los importes de cada línea los calcula PostgreSQL con aritmética decimal exacta.
CREATE TABLE document_lines (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    document_id   uuid NOT NULL REFERENCES documents(id) ON DELETE CASCADE,
    position      int NOT NULL,
    product_id    uuid REFERENCES products(id) ON DELETE SET NULL,
    description   text NOT NULL,
    qty           numeric(14,2) NOT NULL CHECK (qty > 0),
    unit_price    numeric(14,2) NOT NULL CHECK (unit_price >= 0),
    discount_pct  numeric(5,2)  NOT NULL DEFAULT 0 CHECK (discount_pct BETWEEN 0 AND 100),
    tax_rate      numeric(5,2)  NOT NULL DEFAULT 0 CHECK (tax_rate >= 0),
    line_subtotal numeric(14,2) GENERATED ALWAYS AS
        (round(qty * unit_price * (1 - discount_pct / 100), 2)) STORED,
    line_tax      numeric(14,2) GENERATED ALWAYS AS
        (round(round(qty * unit_price * (1 - discount_pct / 100), 2) * tax_rate / 100, 2)) STORED
);
CREATE INDEX lines_doc_idx ON document_lines (document_id, position);

CREATE TABLE payments (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id   uuid NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    invoice_id  uuid NOT NULL REFERENCES documents(id) ON DELETE CASCADE,
    amount      numeric(14,2) NOT NULL CHECK (amount > 0),
    method      text NOT NULL DEFAULT 'transfer',
    reference   text NOT NULL DEFAULT '',
    paid_at     date NOT NULL DEFAULT current_date,
    created_at  timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE stock_movements (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id    uuid NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    product_id   uuid NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    qty          numeric(14,2) NOT NULL,
    reason       text NOT NULL,
    document_id  uuid REFERENCES documents(id) ON DELETE SET NULL,
    user_id      uuid REFERENCES users(id) ON DELETE SET NULL,
    created_at   timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX stock_mov_idx ON stock_movements (tenant_id, product_id, created_at DESC);

CREATE TABLE doc_sequences (
    tenant_id  uuid NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    kind       text NOT NULL,
    next       int  NOT NULL DEFAULT 1,
    PRIMARY KEY (tenant_id, kind)
);

CREATE TABLE audit_log (
    id          bigserial PRIMARY KEY,
    tenant_id   uuid NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    user_id     uuid REFERENCES users(id) ON DELETE SET NULL,
    action      text NOT NULL,
    entity      text NOT NULL,
    entity_id   uuid,
    data        jsonb NOT NULL DEFAULT '{}',
    created_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX audit_tenant_idx ON audit_log (tenant_id, created_at DESC);
