# Inteligencia artificial - Hito 3

## Objetivo

Recomendar actividades deportivas considerando el deporte,
presupuesto y cantidad de participantes.

## Endpoint

POST /ia/recomendar

Requiere JWT y rol cliente.

## Arquitectura

La interfaz Modelo permite intercambiar proveedores sin
modificar la logica de negocio.

Proveedores implementados:

- Google Gemini: gemini-flash-lite-latest.
- Groq: openai/gpt-oss-20b.

La variable IA_PROVEEDOR selecciona el proveedor activo.

## Variables de entorno

- IA_PROVEEDOR
- GEMINI_API_KEY
- GEMINI_MODELO
- GROQ_API_KEY
- GROQ_MODELO

Las claves privadas permanecen en el servidor.

## Seguridad y disponibilidad

- Autenticacion JWT.
- Acceso exclusivo para clientes.
- Validacion de solicitudes.
- Limite de 20 solicitudes por usuario por hora.
- HTTP 429 al superar el limite.
- Tiempo de espera de 10 segundos.
- Respuesta alternativa ante fallos.

El limitador funciona en memoria y se reinicia con el servidor.

## Privacidad

El deporte, presupuesto y cantidad de participantes se
envian al proveedor externo seleccionado.

No se envian nombres, correos, contrasenas, tokens JWT,
datos bancarios ni identificadores personales.

Los proveedores gratuitos pueden utilizar los datos
enviados para mejorar sus servicios, segun sus condiciones.

Las recomendaciones no garantizan precios, disponibilidad
de canchas ni reservas confirmadas.

## Evidencias

- capturas/13-ia-pruebas.txt
- capturas/14-ia-gemini.txt
- capturas/15-ia-groq.txt
- capturas/16-ia-seguridad.txt
