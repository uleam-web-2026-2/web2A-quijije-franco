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

export function pagarReserva(token, id, tarjeta, cupon, metodo = "tarjeta") {
  return peticion(`/reservas/${id}/pago`, {
    token,
    method: 'POST',
    body: JSON.stringify({ tarjeta, cupon, metodo })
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

export function conectarWebSocket(token, recibir, estado) {
  let socket
  let temporizador
  let cerrado = false

  function conectar() {
    if (cerrado) return

    const url = new URL(`${BASE_URL}/ws`)
    url.protocol = url.protocol === 'https:' ? 'wss:' : 'ws:'

    socket = new WebSocket(url.toString(), ['sportmatch', token])

    socket.onopen = () => estado(true)

    socket.onmessage = mensaje => {
      try {
        recibir(JSON.parse(mensaje.data))
      } catch {
        console.warn('Evento WebSocket invalido')
      }
    }

    socket.onclose = () => {
      estado(false)
      if (!cerrado) {
        temporizador = setTimeout(conectar, 5000)
      }
    }

    socket.onerror = () => estado(false)
  }

  conectar()

  return () => {
    cerrado = true
    clearTimeout(temporizador)
    if (socket) socket.close()
  }
}

export function confirmarPago(token, id, clave, metodo, comprobante = '') {
  if (!['efectivo', 'deuna'].includes(metodo)) {
    throw new Error('Metodo no confirmable')
  }

  const accion = metodo === 'deuna'
    ? 'confirmar-deuna'
    : 'confirmar'

  return peticion(`/reservas/${id}/pago/${encodeURIComponent(clave)}/${accion}`, {
    token,
    method: 'POST',
    body: JSON.stringify(
      metodo === 'deuna' ? { comprobante } : {}
    )
  })
}