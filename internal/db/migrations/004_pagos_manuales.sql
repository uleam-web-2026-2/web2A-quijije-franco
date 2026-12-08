BEGIN;

ALTER TABLE public.solicitudes_pago
    ADD COLUMN IF NOT EXISTS metodo TEXT NOT NULL DEFAULT 'tarjeta',
    ADD COLUMN IF NOT EXISTS vence_en TIMESTAMPTZ;

ALTER TABLE public.solicitudes_pago
    DROP CONSTRAINT IF EXISTS solicitudes_pago_estado_check,
    DROP CONSTRAINT IF EXISTS solicitudes_pago_metodo_check,
    DROP CONSTRAINT IF EXISTS solicitudes_pago_vencimiento_check;

ALTER TABLE public.solicitudes_pago
    ADD CONSTRAINT solicitudes_pago_estado_check
    CHECK (estado IN (
        'pendiente',
        'aprobado',
        'rechazado',
        'vencido',
        'anulado'
    ));

ALTER TABLE public.solicitudes_pago
    ADD CONSTRAINT solicitudes_pago_metodo_check
    CHECK (metodo IN ('tarjeta','efectivo','deuna'));

ALTER TABLE public.solicitudes_pago
    ADD CONSTRAINT solicitudes_pago_vencimiento_check
    CHECK (
        metodo = 'tarjeta'
        OR vence_en IS NOT NULL
    );

CREATE INDEX IF NOT EXISTS idx_pago_manual_vencimiento
    ON public.solicitudes_pago (vence_en)
    WHERE estado = 'pendiente'
      AND metodo = 'efectivo';

COMMIT;