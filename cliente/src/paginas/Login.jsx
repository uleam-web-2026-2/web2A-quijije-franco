import React from 'react'
import { useState } from 'react'
import { iniciarSesion } from '../servicios/api'

export default function Login({ alIngresar, abrirRegistro }) {
  const [correo, setCorreo] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')
  const [cargando, setCargando] = useState(false)

  async function ingresar(e) {
    e.preventDefault()
    setError('')
    setCargando(true)

    try {
      const sesion = await iniciarSesion(correo, password)

      if (!sesion.token) {
        throw new Error('No se recibio un token valido')
      }

      alIngresar(sesion)
    } catch (err) {
      setError(
        err.status === 429
          ? 'Demasiados intentos. Espera un momento.'
          : err.status === 401
          ? 'Correo o contrasena incorrectos.'
          : err.message
      )
    } finally {
      setCargando(false)
    }
  }

  return (
    <main className="login-layout">
      <section className="login-banner">
        <span className="marca">SportMatch</span>
        <div>
          <span className="etiqueta">TU PROXIMO PARTIDO</span>
          <h1>El deporte comienza aqui.</h1>
          <p>Gestiona tus reservas, organiza tus partidos y descubre recomendaciones deportivas.</p>
        </div>
        <small>Reservas deportivas inteligentes</small>
      </section>

      <section className="login-panel">
        <form className="login-form" onSubmit={ingresar}>
          <span className="etiqueta">BIENVENIDO</span>
          <h2>Iniciar sesion</h2>
          <p>Ingresa a tu cuenta para continuar.</p>

          <label htmlFor="correo">Correo electronico</label>
          <input
            id="correo"
            type="email"
            autoComplete="username"
            placeholder="correo@ejemplo.com"
            value={correo}
            onChange={e => setCorreo(e.target.value)}
            required
          />

          <label htmlFor="password">Contrasena</label>
          <input
            id="password"
            type="password"
            autoComplete="current-password"
            placeholder="Tu contrasena"
            value={password}
            onChange={e => setPassword(e.target.value)}
            required
          />

          {error && <div className="error" role="alert">{error}</div>}

          <button disabled={cargando}>
            {cargando ? 'Ingresando...' : 'Iniciar sesion'}
          </button>
                  <button type="button" className="secundario" onClick={abrirRegistro}>
            Crear una cuenta
          </button>
        </form>
      </section>
    </main>
  )
}
