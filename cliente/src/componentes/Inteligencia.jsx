import React from 'react'
import { useState } from 'react'
import { recomendar } from '../servicios/api'

export default function Inteligencia({ token }) {
  const [deporte, setDeporte] = useState('futbol')
  const [presupuesto, setPresupuesto] = useState(60)
  const [participantes, setParticipantes] = useState(10)
  const [resultado, setResultado] = useState(null)
  const [error, setError] = useState('')
  const [cargando, setCargando] = useState(false)

  async function enviar(e) {
    e.preventDefault()
    setCargando(true)
    setError('')
    setResultado(null)

    try {
      setResultado(await recomendar(token, deporte, presupuesto, participantes))
    } catch (err) {
      setError(err.status === 429
        ? 'Alcanzaste el limite de recomendaciones. Intenta mas tarde.'
        : err.message)
    } finally {
      setCargando(false)
    }
  }

  return (
    <section className="modulo">
      <span className="etiqueta">INTELIGENCIA ARTIFICIAL</span>
      <h2>Tu asistente deportivo</h2>
      <p>Encuentra recomendaciones segun tu presupuesto y participantes.</p>

      <form className="formulario" onSubmit={enviar}>
        <label>Deporte</label>
        <select value={deporte} onChange={e => setDeporte(e.target.value)}>
          <option value="futbol">Futbol</option>
          <option value="baloncesto">Baloncesto</option>
          <option value="voleibol">Voleibol</option>
          <option value="tenis">Tenis</option>
          <option value="padel">Padel</option>
        </select>

        <label>Presupuesto en dolares</label>
        <input type="number" min="1" max="10000" step="0.01"
          value={presupuesto}
          onChange={e => setPresupuesto(e.target.value)} required />

        <label>Numero de participantes</label>
        <input type="number" min="1" max="100"
          value={participantes}
          onChange={e => setParticipantes(e.target.value)} required />

        <small>
          Estos datos se envian al proveedor de IA.
          Los servicios gratuitos pueden utilizarlos para mejorar sus modelos.
          No se envia tu correo ni informacion bancaria.
        </small>

        <button disabled={cargando}>
          {cargando ? 'Generando recomendacion...' : 'Obtener recomendacion'}
        </button>
      </form>

      {error && <div className="error" role="alert">{error}</div>}

      {resultado && (
        <div className="resultado-ia" role="status">
          <strong>Proveedor: {resultado.proveedor}</strong>
          <p>{resultado.disponible ? 'Recomendacion generada' : 'Alternativa disponible'}</p>
          <p className="respuesta-ia">{resultado.recomendacion}</p>
          <small>Verifica precios y disponibilidad antes de reservar.</small>
        </div>
      )}
    </section>
  )
}
