-- Refresh tokens con rotación (patrón access token + refresh token).
-- Solo se guarda el hash SHA-256 del token: una fuga de la base no permite
-- usarlos. Todos los tokens de un mismo inicio de sesión comparten family_id;
-- si uno ya usado vuelve a presentarse (robo), se revoca la familia completa.

CREATE TABLE refresh_tokens (
    id                 uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    family_id          uuid NOT NULL,
    tenant_id          uuid NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    user_id            uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash         bytea NOT NULL UNIQUE,
    expires_at         timestamptz NOT NULL,
    family_expires_at  timestamptz NOT NULL,
    used_at            timestamptz,
    revoked_at         timestamptz,
    created_at         timestamptz NOT NULL DEFAULT now(),
    CHECK (expires_at <= family_expires_at)
);
CREATE INDEX refresh_tokens_family_idx ON refresh_tokens (family_id);
CREATE INDEX refresh_tokens_user_idx ON refresh_tokens (user_id);
CREATE INDEX refresh_tokens_expiry_idx ON refresh_tokens (family_expires_at);
