-- Conteo anónimo de uso de la demo pública. Vive fuera de las empresas: no se
-- borra cuando la demo se reinicia. Solo cifras por día; la huella de cada
-- visitante (HMAC de la IP con clave del servidor, irreversible) se guarda
-- únicamente durante el día en curso para no contar dos veces a la misma persona.
CREATE TABLE demo_visits (
    day      date PRIMARY KEY,
    logins   integer NOT NULL DEFAULT 0 CHECK (logins >= 0),
    visitors integer NOT NULL DEFAULT 0 CHECK (visitors >= 0)
);

CREATE TABLE demo_visitors (
    day     date  NOT NULL,
    visitor bytea NOT NULL CHECK (length(visitor) = 32),
    PRIMARY KEY (day, visitor)
);
