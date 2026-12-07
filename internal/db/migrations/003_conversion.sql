ALTER TABLE public.clientes
ALTER COLUMN cedula DROP NOT NULL;

ALTER TABLE public.clientes
ALTER COLUMN telefono DROP NOT NULL;

CREATE TABLE IF NOT EXISTS public.eventos_conversion (
    usuario_id BIGINT PRIMARY KEY REFERENCES public.usuarios(usuario_id),
    origen TEXT NOT NULL,
    llegada_en TIMESTAMPTZ NOT NULL,
    registro_en TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completado_en TIMESTAMPTZ,
    cupon TEXT
);
