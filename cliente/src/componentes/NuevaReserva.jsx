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

  async function reservar(e) {
    e.preventDefault()
    setError('')
    setMensaje('')
    setOcupado(true)

    try {
      const resultado = await crearReservaDirecta(token, {
        cancha_id: Number(cancha),
        inicio: new Date(inicio).toISOString(),
        duracion: Number(duracion),
        personas: Number(personas)
      })

      setMensaje(`Reserva #${resultado.reserva_id} creada correctamente. Espera la confirmacion del administrador.`)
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
      <h2>Nueva reserva</h2>
      <p>Organiza tu siguiente partido.</p>

      <form onSubmit={reservar}>
        <div className="campos-reserva">
          <label>
            Cancha deportiva
            <select value={cancha} onChange={e => setCancha(e.target.value)} required>
              <option value="">Seleccionar cancha</option>
              {canchas.map(c => (
                <option key={c.cancha_id} value={c.cancha_id}>
                  {c.nombre} - {c.tipo}
                </option>
              ))}
            </select>
          </label>

          <label>
            Fecha y hora
            <input type="datetime-local" value={inicio}
              onChange={e => setInicio(e.target.value)} required />
          </label>

          <label>
            Duracion
            <select value={duracion} onChange={e => setDuracion(Number(e.target.value))}>
              <option value={60}>1 hora</option>
              <option value={120}>2 horas</option>
              <option value={180}>3 horas</option>
            </select>
          </label>

          <label>
            Participantes
            <input type="number" min="1" max={seleccion?.capacidad || 100}
              value={personas} onChange={e => setPersonas(Number(e.target.value))} required />
          </label>
        </div>

        <p>Total estimado: <strong>${total.toFixed(2)}</strong></p>

        <button disabled={ocupado || !cancha}>
          {ocupado ? 'Reservando...' : 'Crear reserva'}
        </button>
      </form>

      {error && <p role="alert" style={{color:'red'}}>{error}</p>}
      {mensaje && <p role="status" style={{color:'green'}}>{mensaje}</p>}
    </section>
  )
}
