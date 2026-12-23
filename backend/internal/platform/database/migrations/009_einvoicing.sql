-- Facturación electrónica DIAN (anexo técnico 1.9), la parte que le toca a
-- Órbita: datos fiscales del emisor, resoluciones de numeración, CUFE y XML.
-- La firma y el envío a la DIAN los hace un proveedor tecnológico autorizado
-- (ver docs/einvoicing.md y el ADR 0014).

-- Datos fiscales del emisor. Una fila por empresa; sin fila, la empresa no
-- puede emitir.
CREATE TABLE einvoice_profiles (
    tenant_id        uuid PRIMARY KEY REFERENCES tenants(id) ON DELETE CASCADE,
    nit              text NOT NULL CHECK (nit ~ '^[0-9]{5,15}$'),
    dv               text NOT NULL CHECK (dv ~ '^[0-9]$'),
    legal_name       text NOT NULL,
    person_type      smallint NOT NULL DEFAULT 1 CHECK (person_type IN (1, 2)), -- 1 jurídica, 2 natural
    tax_level_codes  text NOT NULL DEFAULT 'R-99-PN',                          -- responsabilidades fiscales del RUT
    tax_scheme       text NOT NULL DEFAULT '01' CHECK (tax_scheme IN ('01', 'ZZ')), -- 01 IVA, ZZ no aplica
    address          text NOT NULL,
    city             text NOT NULL,
    city_code        text NOT NULL CHECK (city_code ~ '^[0-9]{5}$'),         -- código DANE del municipio
    department       text NOT NULL,
    department_code  text NOT NULL CHECK (department_code ~ '^[0-9]{2}$'),
    postal_code      text NOT NULL DEFAULT '',
    phone            text NOT NULL DEFAULT '',
    email            text NOT NULL,
    environment      text NOT NULL DEFAULT 'test' CHECK (environment IN ('test', 'production')),
    updated_at       timestamptz NOT NULL DEFAULT now()
);

-- Resoluciones de numeración que autoriza la DIAN. La clave técnica va cifrada
-- (AES-256-GCM con DATA_ENCRYPTION_KEY, igual que los secretos MFA) y nunca
-- sale por la API. Una sola resolución activa por empresa.
CREATE TABLE billing_resolutions (
    id                uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id         uuid NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    resolution_number text NOT NULL,
    prefix            text NOT NULL DEFAULT '' CHECK (prefix ~ '^[A-Z0-9]{0,4}$'),
    from_number       bigint NOT NULL CHECK (from_number > 0),
    to_number         bigint NOT NULL,
    next_number       bigint NOT NULL,
    valid_from        date NOT NULL,
    valid_to          date NOT NULL,
    technical_key     bytea NOT NULL,
    active            boolean NOT NULL DEFAULT true,
    created_at        timestamptz NOT NULL DEFAULT now(),
    CHECK (to_number >= from_number),
    CHECK (next_number BETWEEN from_number AND to_number + 1),
    CHECK (valid_to >= valid_from)
);
CREATE INDEX billing_resolutions_tenant_idx ON billing_resolutions (tenant_id, created_at DESC);
CREATE UNIQUE INDEX billing_resolutions_one_active ON billing_resolutions (tenant_id) WHERE active;

-- Factura electrónica de cada factura de venta. El número y el CUFE se fijan
-- una sola vez: reintentar el envío nunca crea otro documento ante la DIAN.
-- ON DELETE CASCADE en las referencias: la API no borra facturas ni
-- resoluciones; solo desaparecen al eliminar la empresa (ver 008).
CREATE TABLE einvoices (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id     uuid NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    document_id   uuid NOT NULL UNIQUE REFERENCES documents(id) ON DELETE CASCADE,
    resolution_id uuid NOT NULL REFERENCES billing_resolutions(id) ON DELETE CASCADE,
    number        text NOT NULL,
    cufe          text NOT NULL CHECK (cufe ~ '^[0-9a-f]{96}$'),
    environment   text NOT NULL CHECK (environment IN ('test', 'production')),
    issued_at     timestamptz NOT NULL,
    status        text NOT NULL DEFAULT 'generated'
                  CHECK (status IN ('generated', 'sent', 'accepted', 'rejected')),
    provider      text NOT NULL DEFAULT 'none',
    provider_ref  text NOT NULL DEFAULT '',
    message       text NOT NULL DEFAULT '',
    xml           text NOT NULL,
    created_at    timestamptz NOT NULL DEFAULT now(),
    updated_at    timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, number)
);
CREATE INDEX einvoices_tenant_idx ON einvoices (tenant_id, issued_at DESC);
