CREATE TABLE IF NOT EXISTS medicos (
    id bigint PRIMARY KEY GENERATED ALWAYS AS IDENTITY,
    created_at timestamp(0) with time zone NOT NULL DEFAULT NOW(),
    updated_at timestamp(0) with time zone NOT NULL DEFAULT NOW(),
    nombre text NOT NULL,
    email text NOT NULL,
    telefono text NOT NULL,
    documento text NOT NULL,
    especialidad text NOT NULL,
    activo boolean NOT NULL DEFAULT true
);
