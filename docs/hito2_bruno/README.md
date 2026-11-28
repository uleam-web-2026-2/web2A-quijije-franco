# Colección Hito 2

La petición `0` inicia sesión como administrador y cliente, crea una reserva y guarda los tokens y el ID como variables temporales de ejecución. No se escriben JWT en el entorno `local`.

Ejecuta la API desde la raíz del repositorio y, en otra terminal, corre la colección desde esta carpeta:

```powershell
npx @usebruno/cli run -r --env local --reporter-skip-all-headers --reporter-skip-request-body --reporter-skip-response-body
```

La petición `0` prepara los datos. Las peticiones `1`–`6` comprueban los seis códigos HTTP de la hoja de demostración en orden.
