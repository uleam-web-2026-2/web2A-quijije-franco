# Prediccion del cambio del cliente

## Alcance

Criterios 8 y 9 exclusivamente.

SportMatch conservara el pago con tarjeta existente.
Se incorporara efectivo en la API principal, sin modificar
el microservicio pagos/.

## Archivos predichos

| Archivo | Motivo |
|---|---|
| internal/reservas/pagos.go | Nuevos estados y datos del pago manual |
| internal/reservas/pagar.go | Reglas de negocio para efectivo |
| internal/reservas/pagos_sql.go | Compatibilidad con tarjeta y control de pagos activos |
| internal/reservas/pagos_manual_sql.go | Creacion, confirmacion y vencimiento de efectivo |
| internal/reservas/estado_sql.go | Anulacion transaccional al cancelar reservas |
| internal/httpapi/pagos.go | Integracion de operaciones HTTP |
| internal/db/migrations/004_pagos_manuales.sql | Metodo, vencimiento y estados adicionales |
| internal/db/postgres.go | Registro de la nueva migracion |
| docker/init/01-inicializar.sh | Migracion en instalaciones Docker |
| main.go | Registro de rutas y vencimientos |
| criterios_8_9_test.go | Pruebas automatizadas de ambos criterios |
| .github/workflows/pruebas-hito3.yml | PostgreSQL para pruebas de integracion |
| docs/openapi.yaml | Actualizacion del contrato HTTP |

## Criterio 8

- Pago simulado en efectivo.
- Confirmacion exclusiva del administrador.
- Sin numero de comprobante.
- Vencimiento en dos horas.
- Reintento despues del vencimiento.
- Prevencion de pagos duplicados.
- Pruebas TestCriterio8.

## Criterio 9

- Cancelacion y anulacion atomicas.
- Una confirmacion tardia no reactiva la reserva.
- Confirmacion de pago anulado responde HTTP 409.
- Pruebas TestCriterio9.

## Restricciones

- No modificar pagos/.
- No modificar ni eliminar pruebas existentes.
- No publicar cambios en main.
- Mantener la compatibilidad del pago con tarjeta.
- Implementar DeUna despues del marcador listos-8-9.
- Mantener la integracion continua en verde.

## Referencias

Base de referencia del domingo a las 08:00: 47ac6b4.
Entrega final del domingo: 1e67e61.
