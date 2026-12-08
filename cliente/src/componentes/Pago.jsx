import React from 'react'
import { useEffect, useState } from 'react'
import {
  pagarReserva,
  consultarPago,
  confirmarPago
} from '../servicios/api'

const nombres = {
  tarjeta: 'Tarjeta',
  efectivo: 'Efectivo',
  deuna: 'DeUna'
}

export default function Pago({
  reserva,
  token,
  actualizar,
  rol = 'cliente'
}) {
  const [metodo, setMetodo] = useState('tarjeta')
  const [tarjeta, setTarjeta] = useState('4242424242424242')
  const [cupon, setCupon] = useState('')
  const [comprobante, setComprobante] = useState('')
  const [pago, setPago] = useState(null)
  const [mensaje, setMensaje] = useState('')
  const [error, setError] = useState('')
  const [ocupado, setOcupado] = useState(false)

  const id = reserva.reserva_id
  const activo = ['pendiente', 'aprobado'].includes(pago?.estado)

  useEffect(() => {
    let vigente = true

    async function cargar() {
      try {
        const resultado = await consultarPago(token, id)
        if (vigente) setPago(resultado)
      } catch (err) {
        if (!vigente) return
        if (err.status === 404) setPago(null)
        else setError(err.message)
      }
    }

    cargar()

    return () => {
      vigente = false
    }
  }, [token, id, reserva.estado])

  async function pagar(e) {
    e.preventDefault()
    setOcupado(true)
    setError('')
    setMensaje('')

    try {
      const resultado = await pagarReserva(
        token,
        id,
        metodo === 'tarjeta' ? tarjeta : '',
        metodo === 'tarjeta' ? cupon : '',
        metodo
      )

      setPago(resultado)
      setMensaje('Solicitud de pago creada correctamente.')
    } catch (err) {
      setError(err.message)
    } finally {
      setOcupado(false)
    }
  }

  async function consultar() {
    setOcupado(true)
    setError('')

    try {
      const resultado = await consultarPago(token, id)
      setPago(resultado)
      setMensaje('Estado del pago: ' + resultado.estado)

      if (resultado.estado === 'aprobado') actualizar()
    } catch (err) {
      if (err.status === 404) setPago(null)
      setError(err.message)
    } finally {
      setOcupado(false)
    }
  }

  async function confirmar(e) {
    e.preventDefault()
    setOcupado(true)
    setError('')

    try {
      const resultado = await confirmarPago(
        token,
        id,
        pago.clave,
        pago.metodo,
        comprobante
      )

      setPago(resultado)
      setComprobante('')
      setMensaje('Pago confirmado correctamente.')
      actualizar()
    } catch (err) {
      setError(err.message)
    } finally {
      setOcupado(false)
    }
  }

  return (
    <div className="modulo-pago">
      <h3>Pago de reserva</h3>
      <small>Simulador: no realiza cobros reales.</small>

      {pago && (
        <div>
          <p>
            Metodo: <strong>{nombres[pago.metodo] || pago.metodo}</strong>
          </p>

          <p>
            Estado: <strong>{pago.estado}</strong>
          </p>

          {pago.metodo === 'deuna' && (
            <p>
              Referencia: <strong>{pago.referencia || pago.clave}</strong>
            </p>
          )}

          {pago.vence_en && (
            <p>
              Vencimiento: {new Date(pago.vence_en).toLocaleString('es-EC')}
            </p>
          )}

          {pago.comprobante && (
            <p>Comprobante: {pago.comprobante}</p>
          )}

          {pago.estado === 'vencido' && (
            <p>El pago vencio. Puedes elegir otro metodo.</p>
          )}

          {pago.estado === 'anulado' && (
            <p>El pago fue anulado.</p>
          )}
        </div>
      )}

      {rol === 'cliente' &&
        reserva.estado === 'confirmada' &&
        !activo && (
          <form className="formulario" onSubmit={pagar}>
            <label>Metodo de pago</label>

            <select
              value={metodo}
              onChange={e => setMetodo(e.target.value)}
            >
              <option value="tarjeta">Tarjeta de prueba</option>
              <option value="efectivo">Efectivo</option>
              <option value="deuna">DeUna</option>
            </select>

            {metodo === 'tarjeta' && (
              <>
                <label>Tarjeta de prueba</label>

                <select
                  value={tarjeta}
                  onChange={e => setTarjeta(e.target.value)}
                >
                  <option value="4242424242424242">
                    Pago aprobado
                  </option>
                  <option value="4000000000000002">
                    Pago rechazado
                  </option>
                </select>

                <label>Cupon de descuento</label>

                <input
                  value={cupon}
                  onChange={e => setCupon(e.target.value)}
                  placeholder="Cupon opcional"
                />
              </>
            )}

            {metodo === 'efectivo' && (
              <p>Pago manual con vencimiento de 2 horas.</p>
            )}

            {metodo === 'deuna' && (
              <p>
                Se generara una referencia unica con
                vencimiento de 24 horas.
              </p>
            )}

            <button disabled={ocupado}>
              {ocupado ? 'Procesando...' : 'Solicitar pago'}
            </button>
          </form>
        )}

      {rol === 'admin' &&
        reserva.estado === 'confirmada' &&
        pago?.estado === 'pendiente' &&
        ['efectivo', 'deuna'].includes(pago.metodo) && (
          <form className="formulario" onSubmit={confirmar}>
            {pago.metodo === 'deuna' && (
              <>
                <label>Numero de comprobante</label>

                <input
                  required
                  maxLength={100}
                  value={comprobante}
                  onChange={e => setComprobante(e.target.value)}
                  placeholder="Comprobante DeUna"
                />
              </>
            )}

            <button disabled={ocupado}>
              Confirmar pago {nombres[pago.metodo]}
            </button>
          </form>
        )}

      <button
        className="secundario"
        disabled={ocupado}
        onClick={consultar}
      >
        Consultar pago
      </button>

      {reserva.estado === 'pagada'
        ? <p role="status">Pago aprobado correctamente.</p>
        : mensaje && <p role="status">{mensaje}</p>}

      {error && (
        <div className="error" role="alert">{error}</div>
      )}
    </div>
  )
}