import { useState } from 'react'
import { pagarReserva, consultarPago } from '../servicios/api'

export default function Pago({ reserva, token, actualizar }) {
  const [tarjeta, setTarjeta] = useState('4242424242424242')
  const [cupon, setCupon] = useState('')
  const [mensaje, setMensaje] = useState('')
  const [error, setError] = useState('')
  const [ocupado, setOcupado] = useState(false)

  async function pagar(e) {
    e.preventDefault()
    setOcupado(true)
    setError('')
    setMensaje('')

    try {
      await pagarReserva(token, reserva.reserva_id, tarjeta, cupon)
      setMensaje('Solicitud enviada. Consulta el estado del pago.')
    } catch (err) {
      if (err.status === 404) {
        setError('No se encontro una solicitud de pago para esta reserva.')
      } else {
        setError(err.message)
      }
    } finally {
      setOcupado(false)
    }
  }

  async function consultar() {
    setOcupado(true)
    setError('')

    try {
      const resultado = await consultarPago(token, reserva.reserva_id)
      setMensaje('Estado del pago: ' + resultado.estado)
      if (resultado.estado === 'aprobado') actualizar()
    } catch (err) {
      if (err.status === 404) {
        setError('No se encontro una solicitud de pago para esta reserva.')
      } else {
        setError(err.message)
      }
    } finally {
      setOcupado(false)
    }
  }

  return (
    <div className="modulo-pago">
      <h3>Pago de reserva</h3>
      <small>Simulador: no realiza cobros reales.</small>

      {reserva.estado === 'confirmada' && (
        <form className="formulario" onSubmit={pagar}>
          <label>Tarjeta de prueba</label>
          <select value={tarjeta} onChange={e => setTarjeta(e.target.value)}>
            <option value="4242424242424242">Pago aprobado</option>
            <option value="4000000000000002">Pago rechazado</option>
          </select>

          <label>Cupon de descuento</label>
          <input
            placeholder="Cupon opcional"
            value={cupon}
            onChange={e => setCupon(e.target.value)}
          />

          <button disabled={ocupado}>
            {ocupado ? 'Procesando...' : 'Realizar pago de prueba'}
          </button>
        </form>
      )}

      <button className="secundario" disabled={ocupado} onClick={consultar}>
        Consultar pago
      </button>

      {reserva.estado === "pagada" ? <p role="status">Pago aprobado correctamente.</p> : mensaje && <p role="status">{mensaje}</p>}
      {error && <div className="error" role="alert">{error}</div>}
    </div>
  )
}
