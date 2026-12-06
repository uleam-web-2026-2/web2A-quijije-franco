import { useState } from 'react'
import Login from './paginas/Login'
import Panel from './paginas/Panel'

export default function App() {
  const [sesion, setSesion] = useState(null)

  function salir() {
    setSesion(null)
  }

  if (!sesion) {
    return <Login alIngresar={setSesion} />
  }

  return <Panel sesion={sesion} salir={salir} />
}
