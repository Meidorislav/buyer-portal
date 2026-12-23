import { useState } from 'react'
import { Monitor, Moon, Sun } from 'lucide-react'

const modes = {
  system: { name: 'Системная', icon: Monitor },
  light: { name: 'Светлая', icon: Sun },
  dark: { name: 'Тёмная', icon: Moon },
}

type Mode = keyof typeof modes

function savedMode(): Mode {
  const value = localStorage.getItem('appearance')
  return value === 'light' || value === 'dark' ? value : 'system'
}

export function useAppearance() {
  const [mode, setMode] = useState(savedMode)
  function changeMode(value: Mode) {
    setMode(value)
    localStorage.setItem('appearance', value)
  }
  return { mode, changeMode }
}

export function Appearance({ mode, changeMode }: ReturnType<typeof useAppearance>) {
  const { icon: Icon, name } = modes[mode]
  return (
    <label className="appearance" title={`Тема · ${name}`}>
      <Icon aria-hidden size={17} />
      <select aria-label="Тема оформления" value={mode} onChange={(e) => changeMode(e.target.value as Mode)}>
        {Object.entries(modes).map(([key, { name }]) => <option key={key} value={key}>{name}</option>)}
      </select>
    </label>
  )
}
