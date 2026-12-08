import React from 'react'
import { useState } from 'react'
import { cambiarEstado } from '../servicios/api'

export default function AdministrarReserva({ reserva, token, actualizar }) {
  const [ocupado, setOcupado] = useState(false)
  const [error, setError] = useState('')

  async function cambiar(estado) {
    if (!window.confirm(`Cambiar reserva a ${estado}?`)) return

    setOcupado(true)
    setError('')

    try {
      await cambiarEstado(token, reserva.reserva_id, estado)
      await actualizar()
    } catch (err) {
      setError(err.message === 'transicion de estado no permitida' ? 'No se puede cambiar el estado de esta reserva. Puede tener un pago verificado, pendiente o una restriccion de horario.' : err.message)
    } finally {
      setOcupado(false)
    }
  }

  if (!['pendiente', 'confirmada'].includes(reserva.estado)) {
    return null
  }

  return (
    <div className="acciones-admin">
      <h4>Gestionar reserva</h4>

      {reserva.estado === 'pendiente' && (
        <button disabled={ocupado} onClick={() => cambiar('confirmada')}>
          Confirmar reserva
        </button>
      )}

      <button className="secundario" disabled={ocupado}
        onClick={() => cambiar('cancelada')}>
        Cancelar reserva
      </button>

      {error && <div className="error" role="alert">{error}</div>}
    </div>
  )
}
