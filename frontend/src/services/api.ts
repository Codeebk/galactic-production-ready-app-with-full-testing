import type {
  CrewListResponse,
  CrewMemberResponse,
  CreateCrewRequest,
  UpdateCrewRequest,
  ApiResponse
} from '@/types';

const API_BASE_URL = '/api';

interface RequestOptions extends RequestInit {
  body?: any;
}

class ApiService {
  private async request<T = any>(endpoint: string, options: RequestOptions = {}): Promise<T> {
    const url = `${API_BASE_URL}${endpoint}`;
    const config: RequestInit = {
      headers: {
        'Content-Type': 'application/json',
      },
      ...options,
    };

    if (config.body && typeof config.body === 'object') {
      config.body = JSON.stringify(config.body);
    }

    try {
      const response = await fetch(url, config);
      const data = await response.json();

      if (!response.ok) {
        throw new Error(data.message || 'An error occurred');
      }

      return data;
    } catch (error) {
      console.error('API request failed:', error);
      throw error;
    }
  }

  async getCrew(): Promise<CrewListResponse> {
    return this.request<CrewListResponse>('/crew');
  }

  async getCrewMember(id: string): Promise<CrewMemberResponse> {
    return this.request<CrewMemberResponse>(`/crew/${id}`);
  }

  async createCrewMember(crewData: CreateCrewRequest): Promise<CrewMemberResponse> {
    return this.request<CrewMemberResponse>('/crew', {
      method: 'POST',
      body: crewData,
    });
  }

  async updateCrewMember(id: string, crewData: UpdateCrewRequest): Promise<CrewMemberResponse> {
    return this.request<CrewMemberResponse>(`/crew/${id}`, {
      method: 'PUT',
      body: crewData,
    });
  }

  async deleteCrewMember(id: string): Promise<ApiResponse> {
    return this.request<ApiResponse>(`/crew/${id}`, {
      method: 'DELETE',
    });
  }

  async checkStarshipSystems(): Promise<ApiResponse> {
    return this.request<ApiResponse>('/health');
  }
}

export const apiService = new ApiService();