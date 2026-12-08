import React from 'react'
import { useState } from 'react'
import { peticion } from '../servicios/api'

export default function Registro({ volver }) {
  const [datos, setDatos] = useState({
    nombre: '',
    correo: '',

    password: ''
  })

  const [error, setError] = useState('')
  const [mensaje, setMensaje] = useState('')
  const [ocupado, setOcupado] = useState(false)

  function cambiar(e) {
    setDatos(anterior => ({
      ...anterior,
      [e.target.name]: e.target.value
    }))
  }

  async function registrar(e) {
    e.preventDefault()
    setOcupado(true)
    setError('')
    setMensaje('')

    try {
      await peticion('/registro', {
        method: 'POST',
        body: JSON.stringify({ ...datos, origen: sessionStorage.getItem("sportmatch_origen") || "directo", llegada: sessionStorage.getItem("sportmatch_llegada") || new Date().toISOString() })
      })
      setMensaje('Cuenta creada correctamente. Ya puedes iniciar sesion.')
    } catch (err) {
      setError(err.message)
    } finally {
      setOcupado(false)
    }
  }

  return (
    <main className="login-layout">
      <section className="login-banner">
        <span className="marca">SportMatch</span>
        <div>
          <span className="etiqueta">UNETE A SPORTMATCH</span>
          <h1>Tu siguiente partido comienza aqui.</h1>
          <p>Crea tu cuenta y gestiona tus reservas deportivas.</p>
        </div>
      </section>

      <section className="login-panel">
        <form className="login-form" onSubmit={registrar}>
          <h2>Crear cuenta</h2><p>Solo necesitas tu nombre, correo y contraseña.</p><p><a href="/privacidad.html" target="_blank" rel="noopener noreferrer">Política de privacidad</a></p>

          <label htmlFor="nombre">Nombre completo</label>
          <input id="nombre" name="nombre" value={datos.nombre}
            onChange={cambiar} minLength={3} maxLength={100} required />

          <label htmlFor="correo">Correo electronico</label>
          <input id="correo" name="correo" type="email"
            value={datos.correo} onChange={cambiar} required />

          

          

          <label htmlFor="password">Contrasena</label>
          <input id="password" name="password" type="password"
            autoComplete="new-password" minLength={8} maxLength={72}
            value={datos.password} onChange={cambiar} required />

          {error && <div className="error" role="alert">{error}</div>}
          {mensaje && <p role="status">{mensaje}</p>}

          <button disabled={ocupado || Boolean(mensaje)}>
            {ocupado ? 'Registrando...' : 'Crear cuenta'}
          </button>

          <button type="button" className="secundario" onClick={volver}>
            Volver al inicio de sesion
          </button>
        </form>
      </section>
    </main>
  )
}

