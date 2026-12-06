const BASE_URL = (
  import.meta.env.VITE_API_URL ||
  'http://localhost:8081'
).replace(/\/$/, '')

export async function peticion(ruta, opciones = {}) {
  const { token, headers, ...config } = opciones

  const respuesta = await fetch(`${BASE_URL}${ruta}`, {
    ...config,
    headers: {
      'Content-Type': 'application/json',
      ...(token ? { Authorization: `Bearer ${token}` } : {}),
      ...headers
    }
  })

  const datos = await respuesta.json().catch(() => ({}))

  if (!respuesta.ok) {
    const error = new Error(
      typeof datos.error === 'string'
        ? datos.error
        : datos.errors?.[0]?.message || datos.error?.mensaje || `Error HTTP ${respuesta.status}`
    )
    error.status = respuesta.status
    throw error
  }

  return datos.datos ?? datos
}

export function iniciarSesion(correo, password) {
  return peticion('/login', {
    method: 'POST',
    body: JSON.stringify({ correo, password })
  })
}

export function listarReservas(token) {
  return peticion('/reservas', { token })
}

export function consultarReserva(token, id) {
  return peticion(`/reservas/${id}`, { token })
}

export function pagarReserva(token, id, tarjeta, cupon) {
  return peticion(`/reservas/${id}/pago`, {
    token,
    method: 'POST',
    body: JSON.stringify({ tarjeta, cupon })
  })
}

export function consultarPago(token, id) {
  return peticion(`/reservas/${id}/pago`, { token })
}

export function recomendar(token, deporte, presupuesto, participantes) {
  return peticion('/ia/recomendar', {
    token,
    method: 'POST',
    body: JSON.stringify({
      deporte,
      presupuesto: Number(presupuesto),
      participantes: Number(participantes)
    })
  })
}

export function graphql(token, query) {
  return peticion('/graphql', {
    token,
    method: 'POST',
    body: JSON.stringify({ query: query.replace(/^\uFEFF/, "").trim() })
  })
}

export function cambiarEstado(token, id, estado) {
  return peticion(`/reservas/${id}/estado`, {
    token,
    method: 'PATCH',
    body: JSON.stringify({ estado })
  })
}

export function listarCanchas(token) {
  return peticion('/canchas', { token })
}

export function crearReservaDirecta(token, datos) {
  return peticion('/reservas/directa', {
    token,
    method: 'POST',
    body: JSON.stringify(datos)
  })
}
