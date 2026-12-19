-- Privacidad: prueba de la autorización de tratamiento de datos (Ley 1581 de
-- 2012, art. 9; Decreto 1074 de 2015, art. 2.2.2.25.2.5) y de la aceptación de
-- los términos. Cada fila es inmutable: una nueva versión es una fila nueva.
CREATE TABLE consents (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id   uuid NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    user_id     uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    kind        text NOT NULL CHECK (kind IN ('terms','privacy')),
    version     text NOT NULL CHECK (length(version) <= 20),
    accepted_at timestamptz NOT NULL DEFAULT now(),
    ip          inet,
    user_agent  text CHECK (length(user_agent) <= 300)
);
CREATE UNIQUE INDEX consents_user_kind_version_uq ON consents (user_id, kind, version);
