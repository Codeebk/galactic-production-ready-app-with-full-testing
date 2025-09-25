import { useState, useEffect } from 'react';
import { apiService } from '@/services/api';
import type { CrewListProps, CrewMember } from '@/types';

function CrewList({ onCrewSelect, onCrewCreate, onCrewDelete, refreshTrigger }: CrewListProps) {
  const [crew, setCrew] = useState<CrewMember[]>([]);
  const [loading, setLoading] = useState<boolean>(true);
  const [error, setError] = useState<string | null>(null);

  const fetchCrew = async (): Promise<void> => {
    try {
      setLoading(true);
      setError(null);
      const response = await apiService.getCrew();
      setCrew(response.data || []);
    } catch (err) {
      setError('🚨 Failed to access starfleet database');
      console.error('Error fetching crew:', err);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchCrew();
  }, [refreshTrigger]);

  const handleDelete = async (crewId: string, crewName: string): Promise<void> => {
    if (window.confirm(`⚠️ Confirm discharge of ${crewName} from active duty?`)) {
      try {
        await apiService.deleteCrewMember(crewId);
        onCrewDelete?.();
        fetchCrew();
      } catch (err) {
        alert('❌ Failed to process discharge');
        console.error('Error discharging crew member:', err);
      }
    }
  };

  const getRankBadge = (rank: string): string => {
    const badges: Record<string, string> = {
      'Captain': '👨‍✈️',
      'Commander': '👩‍✈️',
      'Engineer': '🔧',
      'Chief Engineer': '⚙️',
      'Flight Commander': '✈️',
      'Science Officer': '🔬',
      'Chief Science Officer': '🧪',
      'Medical Officer': '⚕️',
      'Chief Medical Officer': '🏥',
      'Navigation Officer': '🧭',
      'Communications Officer': '📡',
      'Communications Chief': '📻',
      'Security Officer': '🛡️',
      'Tactical Specialist': '⚔️',
      'Systems Engineer': '💻',
      'Operations Chief': '⚡',
      'Junior Officer': '🎖️',
      'Research Specialist': '🔍',
      'Trainee Pilot': '🚀',
      'Pilot': '🛸',
      'Ensign': '⭐',
      'Lieutenant': '✨',
      'Cadet': '👨‍🎓'
    };
    return badges[rank] || '👤';
  };

  if (loading) {
    return (
      <div className="loading">
        <div className="scanning-animation"></div>
        <p>🔍 Scanning starfleet database...</p>
      </div>
    );
  }

  if (error) {
    return (
      <div className="error">
        <p>{error}</p>
        <button onClick={fetchCrew} className="btn btn-primary">
          🔄 Retry Connection
        </button>
      </div>
    );
  }

  return (
    <div className="crew-list">
      <div className="crew-list-header">
        <h2>Active Crew Members ({crew.length})</h2>
        <button onClick={onCrewCreate} className="btn btn-primary">
          ➕ Recruit New Crew Member
        </button>
      </div>

      {crew.length === 0 ? (
        <div className="empty-state">
          <p>🌌 No active crew members found</p>
          <button onClick={onCrewCreate} className="btn btn-primary">
            🚀 Begin Recruitment
          </button>
        </div>
      ) : (
        <div className="crew-grid">
          {crew.map((crewMember) => (
            <div key={crewMember.id} className="crew-card">
              <div className="crew-header">
                <span className="rank-badge">{getRankBadge(crewMember.rank)}</span>
                <span className="status-indicator active">●</span>
              </div>
              <div className="crew-info">
                <h3>{crewMember.name}</h3>
                <p className="crew-rank">{crewMember.rank}</p>
                <p className="crew-comm">📡 {crewMember.comm_id}</p>
                <p className="crew-ship">🚢 {crewMember.ship}</p>
                <p className="crew-sector">📍 Sector {crewMember.sector}</p>
                <p className="crew-date">
                  Enlisted: {new Date(crewMember.enlisted).toLocaleDateString()}
                </p>
              </div>
              <div className="crew-actions">
                <button
                  onClick={() => onCrewSelect(crewMember)}
                  className="btn btn-secondary"
                >
                  📝 Update File
                </button>
                <button
                  onClick={() => handleDelete(crewMember.id, crewMember.name)}
                  className="btn btn-danger"
                >
                  ⚠️ Discharge
                </button>
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}

export default CrewList;