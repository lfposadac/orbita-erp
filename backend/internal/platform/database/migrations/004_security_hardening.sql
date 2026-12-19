-- Endurecimiento de seguridad (ISO/IEC 27002:2022 5.17, 8.5, 8.15; SOC 2 CC6.1, CC7.2).

-- Verificación en dos pasos (TOTP). Los secretos van cifrados con AES-256-GCM
-- desde la aplicación (platform/secretbox); la base nunca ve el secreto en claro.
ALTER TABLE users
    ADD COLUMN mfa_enabled          boolean     NOT NULL DEFAULT false,
    ADD COLUMN mfa_secret           bytea,
    ADD COLUMN mfa_pending_secret   bytea,
    ADD COLUMN mfa_last_step        bigint      NOT NULL DEFAULT 0,
    ADD COLUMN password_changed_at  timestamptz NOT NULL DEFAULT now();

ALTER TABLE users ADD CONSTRAINT users_mfa_secret_chk CHECK (NOT mfa_enabled OR mfa_secret IS NOT NULL);

-- Códigos de recuperación de un solo uso: solo su hash SHA-256.
CREATE TABLE mfa_recovery_codes (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    code_hash  bytea NOT NULL,
    used_at    timestamptz,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX mfa_recovery_codes_user_idx ON mfa_recovery_codes (user_id);

-- Política de la empresa: exigir MFA a dueños y administradores.
ALTER TABLE tenants ADD COLUMN require_mfa_admins boolean NOT NULL DEFAULT false;

-- Origen de cada evento de auditoría.
ALTER TABLE audit_log
    ADD COLUMN ip         inet,
    ADD COLUMN user_agent text CHECK (length(user_agent) <= 300);

-- Bitácora de solo inserción (protección de los registros, ISO 27002 8.15):
-- nadie puede editar ni borrar un evento, ni siquiera la aplicación. Dos
-- excepciones controladas:
--   * ON DELETE SET NULL de users solo puede anular user_id, nada más.
--   * Purga explícita (retención o baja de una empresa) con
--     SET LOCAL orbita.audit_purge = 'on' dentro de la misma transacción.
CREATE FUNCTION audit_log_guard() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF TG_OP = 'DELETE' OR TG_OP = 'TRUNCATE' THEN
        IF current_setting('orbita.audit_purge', true) = 'on' THEN
            RETURN OLD;
        END IF;
        RAISE EXCEPTION 'audit_log es de solo inserción' USING ERRCODE = 'insufficient_privilege';
    END IF;
    IF NEW.user_id IS NULL AND OLD.user_id IS NOT NULL
       AND NEW.id = OLD.id AND NEW.tenant_id = OLD.tenant_id
       AND NEW.action = OLD.action AND NEW.entity = OLD.entity
       AND NEW.entity_id IS NOT DISTINCT FROM OLD.entity_id
       AND NEW.data = OLD.data AND NEW.created_at = OLD.created_at
       AND NEW.ip IS NOT DISTINCT FROM OLD.ip
       AND NEW.user_agent IS NOT DISTINCT FROM OLD.user_agent THEN
        RETURN NEW;
    END IF;
    RAISE EXCEPTION 'audit_log es de solo inserción' USING ERRCODE = 'insufficient_privilege';
END $$;

CREATE TRIGGER audit_log_append_only
    BEFORE UPDATE OR DELETE ON audit_log
    FOR EACH ROW EXECUTE FUNCTION audit_log_guard();

CREATE TRIGGER audit_log_no_truncate
    BEFORE TRUNCATE ON audit_log
    FOR EACH STATEMENT EXECUTE FUNCTION audit_log_guard();
