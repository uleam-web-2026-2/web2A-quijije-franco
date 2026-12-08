BEGIN;

ALTER TABLE public.solicitudes_pago
    ADD COLUMN IF NOT EXISTS comprobante TEXT NOT NULL DEFAULT '';

ALTER TABLE public.solicitudes_pago
    DROP CONSTRAINT IF EXISTS solicitudes_pago_metodo_check,
    DROP CONSTRAINT IF EXISTS solicitudes_pago_comprobante_check;

ALTER TABLE public.solicitudes_pago
    ADD CONSTRAINT solicitudes_pago_metodo_check
    CHECK (metodo IN ('tarjeta', 'efectivo', 'deuna'));

ALTER TABLE public.solicitudes_pago
    ADD CONSTRAINT solicitudes_pago_comprobante_check
    CHECK (
        metodo <> 'deuna'
        OR estado <> 'aprobado'
        OR length(trim(comprobante)) > 0
    );

CREATE INDEX IF NOT EXISTS idx_deuna_vencimiento
    ON public.solicitudes_pago (vence_en)
    WHERE estado = 'pendiente'
      AND metodo = 'deuna';

COMMIT;