# Rutas planificadas no implementadas

  /solicitudes:
    get: {operationId: listarSolicitudes, summary: Listar solicitudes (plan), security: [{bearerAuth: []}], responses: {'200': {description: Plan}, '401': {description: Sin token}}}
    post: {operationId: crearSolicitud, summary: Crear solicitud (plan), security: [{bearerAuth: []}], responses: {'201': {description: Plan}, '401': {description: Sin token}, '403': {description: Rol no autorizado}, '422': {description: Datos inválidos}}}
  /solicitudes/{id}:
    get: {operationId: obtenerSolicitud, summary: Obtener solicitud (plan), security: [{bearerAuth: []}], parameters: [{$ref: '#/components/parameters/id'}], responses: {'200': {description: Plan}, '401': {description: Sin token}, '403': {description: Prohibido}, '404': {description: No encontrada}}}
    put: {operationId: editarSolicitud, summary: Editar solicitud (plan), security: [{bearerAuth: []}], parameters: [{$ref: '#/components/parameters/id'}], responses: {'200': {description: Plan}, '401': {description: Sin token}, '403': {description: Prohibido}, '409': {description: Conflicto}, '422': {description: Inválida}}}
    delete: {operationId: cancelarSolicitud, summary: Cancelar solicitud (plan), security: [{bearerAuth: []}], parameters: [{$ref: '#/components/parameters/id'}], responses: {'204': {description: Plan}, '401': {description: Sin token}, '403': {description: Prohibido}, '409': {description: Conflicto}}}
  /solicitudes/{id}/ofertas:
    post: {operationId: crearOferta, summary: Enviar oferta (plan), security: [{bearerAuth: []}], parameters: [{$ref: '#/components/parameters/id'}], responses: {'201': {description: Plan}, '401': {description: Sin token}, '403': {description: Prohibido}, '404': {description: No encontrada}, '422': {description: Inválida}}}
  /usuarios: {get: {operationId: listarUsuarios, summary: Usuarios (plan), security: [{bearerAuth: []}], responses: {'200': {description: Plan}, '401': {description: Sin token}}}}
  /clientes: {get: {operationId: listarClientes, summary: Clientes (plan), security: [{bearerAuth: []}], responses: {'200': {description: Plan}, '401': {description: Sin token}}}}
  /proveedores: {get: {operationId: listarProveedores, summary: Proveedores (plan), security: [{bearerAuth: []}], responses: {'200': {description: Plan}, '401': {description: Sin token}}}}
  /complejos: {get: {operationId: listarComplejos, summary: Complejos (plan), security: [{bearerAuth: []}], responses: {'200': {description: Plan}, '401': {description: Sin token}}}}
  /canchas: {get: {operationId: listarCanchas, summary: Canchas (plan), security: [{bearerAuth: []}], responses: {'200': {description: Plan}, '401': {description: Sin token}}}}
  /ofertas: {get: {operationId: listarOfertas, summary: Ofertas (plan), security: [{bearerAuth: []}], responses: {'200': {description: Plan}, '401': {description: Sin token}}}}
  /pagos: {get: {operationId: listarPagos, summary: Pagos (plan), security: [{bearerAuth: []}], responses: {'200': {description: Plan}, '401': {description: Sin token}}}}

