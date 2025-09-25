import { useState } from 'react';
import { apiService } from '@/services/api';
import type { CrewFormProps, CrewFormData, Rank, Ship, Sector } from '@/types';

function CrewForm({ crewMember, onSave, onCancel }: CrewFormProps) {
  const [formData, setFormData] = useState<CrewFormData>({
    name: crewMember?.name || '',
    comm_id: crewMember?.comm_id || '',
    rank: (crewMember?.rank as Rank) || 'Cadet',
    ship: (crewMember?.ship as Ship) || 'USS Discovery',
    sector: (crewMember?.sector as Sector) || 'Alpha-1',
  });
  const [loading, setLoading] = useState<boolean>(false);
  const [error, setError] = useState<string | null>(null);

  const handleChange = (e: React.ChangeEvent<HTMLInputElement | HTMLSelectElement>): void => {
    const { name, value } = e.target;
    setFormData(prev => ({
      ...prev,
      [name]: value
    }));
  };

  const handleSubmit = async (e: React.FormEvent<HTMLFormElement>): Promise<void> => {
    e.preventDefault();
    setLoading(true);
    setError(null);

    try {
      if (crewMember) {
        await apiService.updateCrewMember(crewMember.id, formData);
      } else {
        await apiService.createCrewMember(formData);
      }
      onSave?.();
    } catch (err) {
      const error = err as Error;
      setError(error.message || '❌ Failed to process crew member data');
    } finally {
      setLoading(false);
    }
  };

  const ranks = [
    'Cadet', 'Ensign', 'Lieutenant', 'Junior Officer',
    'Navigation Officer', 'Communications Officer', 'Security Officer',
    'Tactical Specialist', 'Engineer', 'Systems Engineer', 'Chief Engineer',
    'Science Officer', 'Chief Science Officer', 'Research Specialist',
    'Medical Officer', 'Chief Medical Officer', 'Pilot', 'Trainee Pilot',
    'Flight Commander', 'Operations Chief', 'Communications Chief',
    'Commander', 'Captain'
  ];

  const ships = [
    'USS Discovery', 'USS Enterprise', 'USS Voyager', 'USS Atlantis',
    'USS Columbia', 'USS Challenger', 'USS Endeavour', 'USS Defiant',
    'USS Intrepid', 'USS Excelsior', 'USS Constitution', 'USS Reliant'
  ];

  const sectors = [
    'Alpha-1', 'Alpha-2', 'Alpha-3', 'Alpha-4', 'Alpha-5', 'Alpha-6', 'Alpha-7',
    'Beta-1', 'Beta-2', 'Beta-3', 'Beta-4', 'Beta-5',
    'Gamma-1', 'Gamma-2', 'Gamma-3', 'Gamma-4',
    'Delta-1', 'Delta-2', 'Delta-3', 'Delta-4', 'Delta-5',
    'Epsilon-1', 'Epsilon-2', 'Epsilon-3',
    'Zeta-1', 'Zeta-2', 'Zeta-3', 'Zeta-4'
  ];

  return (
    <div className="modal-overlay">
      <div className="modal command-terminal">
        <div className="modal-header">
          <h3>
            {crewMember ? '📝 Update Personnel File' : '🚀 Recruit New Crew Member'}
          </h3>
          <button onClick={onCancel} className="close-btn">✕</button>
        </div>

        <form onSubmit={handleSubmit} className="crew-form">
          {error && (
            <div className="error-message">
              {error}
            </div>
          )}

          <div className="form-group">
            <label htmlFor="name">🧑‍🚀 Officer Name:</label>
            <input
              type="text"
              id="name"
              name="name"
              value={formData.name}
              onChange={handleChange}
              required
              disabled={loading}
              placeholder="Enter full name"
            />
          </div>

          <div className="form-group">
            <label htmlFor="comm_id">📡 Comm ID:</label>
            <input
              type="email"
              id="comm_id"
              name="comm_id"
              value={formData.comm_id}
              onChange={handleChange}
              required
              disabled={loading}
              placeholder="officer@starfleet.space"
            />
          </div>

          <div className="form-group">
            <label htmlFor="rank">⭐ Rank:</label>
            <select
              id="rank"
              name="rank"
              value={formData.rank}
              onChange={handleChange}
              required
              disabled={loading}
            >
              {ranks.map(rank => (
                <option key={rank} value={rank}>{rank}</option>
              ))}
            </select>
          </div>

          <div className="form-group">
            <label htmlFor="ship">🚢 Assigned Ship:</label>
            <select
              id="ship"
              name="ship"
              value={formData.ship}
              onChange={handleChange}
              required
              disabled={loading}
            >
              {ships.map(ship => (
                <option key={ship} value={ship}>{ship}</option>
              ))}
            </select>
          </div>

          <div className="form-group">
            <label htmlFor="sector">📍 Current Sector:</label>
            <select
              id="sector"
              name="sector"
              value={formData.sector}
              onChange={handleChange}
              required
              disabled={loading}
            >
              {sectors.map(sector => (
                <option key={sector} value={sector}>Sector {sector}</option>
              ))}
            </select>
          </div>

          <div className="form-actions">
            <button
              type="button"
              onClick={onCancel}
              className="btn btn-secondary"
              disabled={loading}
            >
              🚫 Cancel
            </button>
            <button
              type="submit"
              className="btn btn-primary"
              disabled={loading}
            >
              {loading ? '⏳ Processing...' : crewMember ? '✅ Update File' : '🚀 Recruit'}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}

export default CrewForm;