import React from 'react'
import { useState } from 'react'
import { graphql } from '../servicios/api'
import consultaReservas from '../../consultas/resumen-reservas.graphql?raw'
import consultaFinanciera from '../../consultas/resumen-financiero.graphql?raw'

export default function Reportes({ token }) {
  const [reservas, setReservas] = useState(null)
  const [finanzas, setFinanzas] = useState(null)
  const [pagosPorMetodo, setPagosPorMetodo] = useState(null)
  const [error, setError] = useState('')
  const [cargando, setCargando] = useState(false)

  async function cargar() {
    setCargando(true)
    setError('')

    try {
      const [a, b, c] = await Promise.all([
        graphql(token, consultaReservas),
        graphql(token, consultaFinanciera),
        graphql(token, '{ resumenPagosPorMetodo { tarjeta efectivo deuna } }')
      ])

      if (a.errors?.length || b.errors?.length || c.errors?.length) {
        throw new Error('No fue posible obtener los reportes')
      }

      setReservas(a.data.resumenReservas)
      setFinanzas(b.data.resumenFinanciero)
      setPagosPorMetodo(c.data.resumenPagosPorMetodo)
    } catch (err) {
      setError(err.message)
    } finally {
      setCargando(false)
    }
  }

  const moneda = n => Number(n).toLocaleString('es-EC', {
    style: 'currency',
    currency: 'USD'
  })

  return (
    <section className="modulo">
      <span className="etiqueta">ADMINISTRACION</span>
      <h2>Reportes GraphQL</h2>
      <button onClick={cargar} disabled={cargando}>
        {cargando ? 'Consultando...' : 'Generar reportes'}
      </button>

      {error && <div className="error" role="alert">{error}</div>}

      {reservas && (
        <div className="estadisticas">
          <article><span>Total</span><strong>{reservas.total}</strong></article>
          <article><span>Pendientes</span><strong>{reservas.pendientes}</strong></article>
          <article><span>Confirmadas</span><strong>{reservas.confirmadas}</strong></article>
          <article><span>Pagadas</span><strong>{reservas.pagadas}</strong></article>
          <article><span>Canceladas</span><strong>{reservas.canceladas}</strong></article>
          <article><span>Completadas</span><strong>{reservas.completadas}</strong></article>
        </div>
      )}

      {finanzas && (
        <div className="estadisticas">
          <article><span>Monto acordado</span><strong>{moneda(finanzas.montoAcordado)}</strong></article>
          <article><span>Comision acordada</span><strong>{moneda(finanzas.comisionAcordada)}</strong></article>
          <article><span>Monto proveedor</span><strong>{moneda(finanzas.montoProveedorAcordado)}</strong></article>
        </div>
      )}

      {pagosPorMetodo && (
        <>
          <h3>Pagos por metodo</h3>
          <div className="estadisticas">
            <article>
              <span>Tarjeta</span>
              <strong>{pagosPorMetodo.tarjeta}</strong>
            </article>
            <article>
              <span>Efectivo</span>
              <strong>{pagosPorMetodo.efectivo}</strong>
            </article>
            <article>
              <span>DeUna</span>
              <strong>{pagosPorMetodo.deuna}</strong>
            </article>
          </div>
        </>
      )}

      <small>Los valores financieros corresponden a montos acordados, no necesariamente al dinero cobrado despues de descuentos.</small>
    </section>
  )
}
