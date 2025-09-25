import { useState } from 'react'
import './App.css'
import CrewList from './components/CrewList'
import CrewForm from './components/CrewForm'
import type { CrewMember } from '@/types'

function App() {
  const [selectedCrew, setSelectedCrew] = useState<CrewMember | null>(null)
  const [showForm, setShowForm] = useState<boolean>(false)
  const [refreshTrigger, setRefreshTrigger] = useState<number>(0)

  const handleCrewSelect = (crewMember: CrewMember): void => {
    setSelectedCrew(crewMember)
    setShowForm(true)
  }

  const handleCrewCreate = (): void => {
    setSelectedCrew(null)
    setShowForm(true)
  }

  const handleFormSave = (): void => {
    setShowForm(false)
    setSelectedCrew(null)
    setRefreshTrigger(prev => prev + 1)
  }

  const handleFormCancel = (): void => {
    setShowForm(false)
    setSelectedCrew(null)
  }

  const handleCrewDelete = (): void => {
    setRefreshTrigger(prev => prev + 1)
  }

  return (
    <div className="app">
      <div className="starfield"></div>
      <header className="app-header">
        <h1>🚀 Galactic Crew Management System</h1>
        <p>Starfleet Personnel Database - Sector Alpha-7</p>
        <div className="status-indicators">
          <span className="status-light active"></span>
          <span className="system-status">Systems Online</span>
        </div>
      </header>

      <main className="app-main">
        <CrewList
          onCrewSelect={handleCrewSelect}
          onCrewCreate={handleCrewCreate}
          onCrewDelete={handleCrewDelete}
          refreshTrigger={refreshTrigger}
        />

        {showForm && (
          <CrewForm
            crewMember={selectedCrew}
            onSave={handleFormSave}
            onCancel={handleFormCancel}
          />
        )}
      </main>
    </div>
  )
}

export default App
