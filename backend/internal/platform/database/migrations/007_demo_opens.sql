-- La demo también cuenta cuántas veces se abre (no solo cuántas se entra),
-- con el mismo método anónimo: totales por día y huellas que se borran al
-- cambiar de día. Así se ve cuánta gente llega al enlace y se va sin entrar.
ALTER TABLE demo_visits
    ADD COLUMN opens         integer NOT NULL DEFAULT 0 CHECK (opens >= 0),
    ADD COLUMN open_visitors integer NOT NULL DEFAULT 0 CHECK (open_visitors >= 0);

ALTER TABLE demo_visitors
    ADD COLUMN kind text NOT NULL DEFAULT 'login' CHECK (kind IN ('login', 'open'));
ALTER TABLE demo_visitors DROP CONSTRAINT demo_visitors_pkey;
ALTER TABLE demo_visitors ADD PRIMARY KEY (day, kind, visitor);
