# Validación del taller 13

## Colección Bruno de Hito 2

- Resuelto: se actualizaron las solicitudes al formato de bloques que acepta Bruno CLI 4.4.0.
- Verificado desde `docs/hito2_bruno`: 7 solicitudes completadas y 7 pruebas aprobadas (preparación HTTP 201 y seis respuestas 401, 200, 200, 403, 200 y 422).
- Los JWT y el ID de reserva se guardan como variables de ejecución; el archivo `environments/local.bru` contiene solo `baseUrl`.
- La salida sin credenciales está en [prueba_bruno.txt](./prueba_bruno.txt).

## Evidencia del navegador

- Se usaron dos páginas independientes del navegador: Ana conectada en una y Eva conectada en otra.
- Se crearon y cancelaron dos reservas como Ana. Ana recibió ambos `estado_cambiado`; Eva no recibió avisos.
- Capturas: [avisos_ana_ventana.png](./avisos_ana_ventana.png) y [avisos_eva_ventana.png](./avisos_eva_ventana.png).
