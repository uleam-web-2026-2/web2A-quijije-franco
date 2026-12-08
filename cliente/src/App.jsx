import React from 'react'
import { useState } from 'react'
import Login from './paginas/Login'
import Panel from './paginas/Panel'
import Registro from './paginas/Registro'

const ref = new URLSearchParams(window.location.search).get('ref')
const redes = ['instagram', 'facebook', 'tiktok', 'linkedin']

if (!sessionStorage.getItem('sportmatch_llegada')) {
  sessionStorage.setItem('sportmatch_llegada', new Date().toISOString())
  sessionStorage.setItem('sportmatch_origen', redes.includes(ref) ? ref : 'directo')
}

export default function App() {
  const [sesion, setSesion] = useState(null)
  const [registro, setRegistro] = useState(false)

  function salir() {
    setSesion(null)
    setRegistro(false)
  }

  if (sesion) {
    return <Panel sesion={sesion} salir={salir} />
  }

  if (registro) {
    return <Registro volver={() => setRegistro(false)} />
  }

  return <Login alIngresar={setSesion}
    abrirRegistro={() => setRegistro(true)} />
}

