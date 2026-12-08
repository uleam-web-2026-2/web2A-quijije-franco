import React from 'react'
import { useEffect, useState } from 'react'
import { listarCanchas, crearReservaDirecta } from '../servicios/api'

export default function NuevaReserva({ token, actualizar }) {
  const [canchas, setCanchas] = useState([])
  const [cancha, setCancha] = useState('')
  const [inicio, setInicio] = useState('')
  const [duracion, setDuracion] = useState(60)
  const [personas, setPersonas] = useState(10)
  const [error, setError] = useState('')
  const [mensaje, setMensaje] = useState('')
  const [ocupado, setOcupado] = useState(false)

  useEffect(() => {
    listarCanchas(token)
      .then(lista => {
        setCanchas(lista)
        if (lista.length) setCancha(String(lista[0].cancha_id))
      })
      .catch(err => setError(err.message))
  }, [token])

  const seleccion = canchas.find(c => String(c.cancha_id) === cancha)
  const total = Number(seleccion?.precio || 0) * duracion / 60
  const porPersona = personas > 0 ? total / personas : 0

  async function reservar(e) {
    e.preventDefault()
    setError('')
    setMensaje('')

    if (!seleccion) {
      setError('Selecciona una cancha deportiva.')
      return
    }

    if (!inicio || new Date(inicio).getTime() <= Date.now()) {
      setError('Selecciona una fecha y hora futura.')
      return
    }

    if (!Number.isInteger(personas) || personas < 1 || personas > seleccion.capacidad) {
      setError('Revisa la cantidad de participantes permitidos.')
      return
    }

    setOcupado(true)

    try {
      const resultado = await crearReservaDirecta(token, {
        cancha_id: Number(cancha),
        inicio: new Date(inicio).toISOString(),
        duracion: Number(duracion),
        personas: Number(personas)
      })

      setMensaje(`Reserva #${resultado.reserva_id} creada correctamente. Espera la confirmación del administrador.`)
      setInicio('')
      actualizar?.()
    } catch (err) {
      setError(err.message)
    } finally {
      setOcupado(false)
    }
  }

  return (
    <section className="nueva-reserva">
      <div className="reserva-banner">
        <span className="etiqueta">TU PRÓXIMO PARTIDO</span>
        <h2>Reserva tu cancha</h2>
        <p>Organiza tu partido en cuatro sencillos pasos.</p>
      </div>

      <form onSubmit={reservar}>
        <div className="campos-reserva">
          <label>
            <strong>1. Elige tu cancha</strong>
            <select value={cancha} onChange={e => setCancha(e.target.value)} required>
              <option value="">Seleccionar cancha</option>
              {canchas.map(c => (
                <option key={c.cancha_id} value={c.cancha_id}>
                  {c.nombre} - {c.tipo} (${Number(c.precio).toFixed(2)}/h)
                </option>
              ))}
            </select>
            <small>Capacidad: {seleccion?.capacidad || '-'} personas</small>
          </label>

          <label>
            <strong>2. Fecha y hora</strong>
            <input type="datetime-local" value={inicio}
              onChange={e => setInicio(e.target.value)} required />
            <small>Selecciona cuándo deseas jugar.</small>
          </label>

          <label>
            <strong>3. Duración</strong>
            <select value={duracion} onChange={e => setDuracion(Number(e.target.value))}>
              <option value={60}>1 hora</option>
              <option value={120}>2 horas</option>
              <option value={180}>3 horas</option>
            </select>
            <small>Tiempo total de uso de la cancha.</small>
          </label>

          <label>
            <strong>4. Participantes</strong>
            <input type="number" min="1" max={seleccion?.capacidad || 100}
              value={personas} onChange={e => setPersonas(Number(e.target.value))} required />
            <small>Incluye a todos los jugadores.</small>
          </label>
        </div>

        <div className="resumen-precio" aria-live="polite">
          <div>
            <span>Precio por hora</span>
            <strong>${Number(seleccion?.precio || 0).toFixed(2)}</strong>
          </div>
          <div>
            <span>Estimado por persona</span>
            <strong>${porPersona.toFixed(2)}</strong>
          </div>
          <div className="total-reserva">
            <span>Total estimado</span>
            <strong>${total.toFixed(2)}</strong>
          </div>
        </div>

        <p className="aviso-reserva">
          Tu reserva quedará pendiente hasta que el administrador la confirme.
        </p>

        <button className="boton-reservar" disabled={ocupado || !cancha}>
          {ocupado ? 'Reservando...' : 'Crear mi reserva'}
        </button>
      </form>

      {error && <p className="error" role="alert">{error}</p>}
      {mensaje && <p className="reserva-exito" role="status">{mensaje}</p>}
    </section>
  )
}
