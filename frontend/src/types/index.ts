// Core data types based on the space-themed crew management system

export interface CrewMember {
  id: string;
  name: string;
  comm_id: string;
  rank: string;
  ship: string;
  sector: string;
  enlisted: string; // ISO date string
  updated: string; // ISO date string
}

export interface CreateCrewRequest {
  name: string;
  comm_id: string;
  rank: string;
  ship: string;
  sector: string;
}

export interface UpdateCrewRequest {
  name: string;
  comm_id: string;
  rank: string;
  ship: string;
  sector: string;
}

// API Response types
export interface ApiResponse<T = any> {
  data?: T;
  message?: string;
  status?: string;
}

export interface CrewListResponse extends ApiResponse<CrewMember[]> {
  count: number;
  data: CrewMember[];
  status: string;
}

export interface CrewMemberResponse extends ApiResponse<CrewMember> {
  data: CrewMember;
}

export interface ErrorResponse {
  error: string;
  message: string;
}

// Component prop types
export interface CrewFormProps {
  crewMember?: CrewMember | null;
  onSave?: () => void;
  onCancel: () => void;
}

export interface CrewListProps {
  onCrewSelect: (crewMember: CrewMember) => void;
  onCrewCreate: () => void;
  onCrewDelete?: () => void;
  refreshTrigger?: number;
}

// Form data types
export interface CrewFormData {
  name: string;
  comm_id: string;
  rank: string;
  ship: string;
  sector: string;
}

// Available options for dropdowns
export type Rank =
  | 'Cadet'
  | 'Ensign'
  | 'Lieutenant'
  | 'Junior Officer'
  | 'Navigation Officer'
  | 'Communications Officer'
  | 'Security Officer'
  | 'Tactical Specialist'
  | 'Engineer'
  | 'Systems Engineer'
  | 'Chief Engineer'
  | 'Science Officer'
  | 'Chief Science Officer'
  | 'Research Specialist'
  | 'Medical Officer'
  | 'Chief Medical Officer'
  | 'Pilot'
  | 'Trainee Pilot'
  | 'Flight Commander'
  | 'Operations Chief'
  | 'Communications Chief'
  | 'Commander'
  | 'Captain';

export type Ship =
  | 'USS Discovery'
  | 'USS Enterprise'
  | 'USS Voyager'
  | 'USS Atlantis'
  | 'USS Columbia'
  | 'USS Challenger'
  | 'USS Endeavour'
  | 'USS Defiant'
  | 'USS Intrepid'
  | 'USS Excelsior'
  | 'USS Constitution'
  | 'USS Reliant';

export type Sector =
  | 'Alpha-1' | 'Alpha-2' | 'Alpha-3' | 'Alpha-4' | 'Alpha-5' | 'Alpha-6' | 'Alpha-7'
  | 'Beta-1' | 'Beta-2' | 'Beta-3' | 'Beta-4' | 'Beta-5'
  | 'Gamma-1' | 'Gamma-2' | 'Gamma-3' | 'Gamma-4'
  | 'Delta-1' | 'Delta-2' | 'Delta-3' | 'Delta-4' | 'Delta-5'
  | 'Epsilon-1' | 'Epsilon-2' | 'Epsilon-3'
  | 'Zeta-1' | 'Zeta-2' | 'Zeta-3' | 'Zeta-4';