import React from 'react'
import NuevaReserva from '../componentes/NuevaReserva'
import AdministrarReserva from '../componentes/AdministrarReserva'
import Pago from '../componentes/Pago'
import Inteligencia from '../componentes/Inteligencia'
import Reportes from '../componentes/Reportes'

import { useEffect, useState } from 'react'
import { listarReservas, conectarWebSocket } from '../servicios/api'

const moneda = valor => new Intl.NumberFormat('es-EC', {
  style: 'currency',
  currency: 'USD'
}).format(Number(valor || 0))

export default function Panel({ sesion, salir }) {
  const [reservas, setReservas] = useState([])
  const [conectado, setConectado] = useState(false)
  const [aviso, setAviso] = useState('')
  const [cargando, setCargando] = useState(true)
  const [error, setError] = useState('')

  async function cargar() {
    setCargando(true)
    setError('')

    try {
      const resultado = await listarReservas(sesion.token)
      const lista = Array.isArray(resultado)
        ? resultado
        : resultado?.reservas

      if (!Array.isArray(lista)) {
        throw new Error('Formato de reservas inesperado')
      }

      setReservas(lista)
    } catch (err) {
      setError(err.message)
      if (err.status === 401) salir()
    } finally {
      setCargando(false)
    }
  }

  useEffect(() => {
    cargar()
  }, [sesion.token])

  useEffect(() => {
    return conectarWebSocket(sesion.token, evento => {
      if (evento.reserva_id && evento.estado) {
        setAviso(`Reserva #${evento.reserva_id}: ${evento.estado}`)
        cargar()
      }
    }, setConectado)
  }, [sesion.token])

  return (
    <div className="dashboard">
      <header className="navbar">
        <strong className="marca">SportMatch</strong>
        <div className="usuario">
          <span>{sesion.rol}</span>
          <button className="secundario" onClick={salir}>
            Cerrar sesión
          </button>
        </div>
      </header>

      <main className="contenido">
        <span className="etiqueta">PANEL DE CONTROL</span>
        <p style={{color: conectado ? '#15803d' : '#64748b'}}>
          {conectado ? '● Conectado en tiempo real' : '○ Reconectando notificaciones'}
        </p>
        {aviso && <p role="status" style={{background:'#dcfce7',color:'#166534',padding:12,borderRadius:8}}>{aviso}</p>}
        <h1>{sesion.rol === 'admin' ? 'Administracion' : 'Mis reservas'}</h1>
        <p>Organiza tus partidos, consulta tus reservas y disfruta del deporte.</p>

        {sesion.rol === 'cliente' && (
  <NuevaReserva token={sesion.token} actualizar={cargar} />
)}

<section className="estadisticas">
          <article>
            <span>Total reservas</span>
            <strong>{reservas.length}</strong>
          </article>
          <article>
            <span>Confirmadas</span>
            <strong>{reservas.filter(r => r.estado === 'confirmada').length}</strong>
          </article>
          <article>
            <span>Pagadas</span>
            <strong>{reservas.filter(r => r.estado === 'pagada').length}</strong>
          </article>
        </section>

        <div className="encabezado-lista">
          <h2>Mis reservas deportivas</h2>
          <button className="secundario" onClick={cargar}>
            Actualizar
          </button>
        </div>

        {error && <div className="error" role="alert">{error}</div>}
        {cargando && <p>Cargando reservas...</p>}

        {!cargando && !error && reservas.length === 0 && (
          <p>No tienes reservas registradas.</p>
        )}

        <section className="reservas-grid">
          {reservas.map(r => (
            <article className="reserva" key={r.reserva_id}>
              <div className="encabezado-lista">
                <h3>Reserva #{r.reserva_id}</h3>
                <span className={`estado ${r.estado}`}>
                  {r.estado}
                </span>
              </div>
              <p>Inicio: {new Date(r.inicio).toLocaleString('es-EC')}</p>
              <p>Fin: {new Date(r.fin).toLocaleString('es-EC')}</p>
              <span className="precio-label">Monto acordado de la reserva</span><strong className="precio">
                {moneda(r.monto_acordado)}
              </strong>

              {sesion.rol === 'admin' && <AdministrarReserva reserva={r} token={sesion.token} actualizar={cargar} />}
              {['cliente', 'admin'].includes(sesion.rol) && ['confirmada', 'pagada', 'cancelada'].includes(r.estado) && (
                  <Pago
                    rol={sesion.rol}
                    reserva={r}
                    token={sesion.token}
                    actualizar={cargar}
                  />
              )}
            </article>
          ))}
        </section>
              {sesion.rol === 'cliente' && (
          <Inteligencia token={sesion.token} />
        )}

        {sesion.rol === 'admin' && (
          <Reportes token={sesion.token} />
        )}
      </main>
    </div>
  )
}




