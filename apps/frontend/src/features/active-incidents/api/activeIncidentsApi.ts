import {
  IncidentStats,
  IncidentTimeline,
  ActiveIncident,
  IncidentCategory,
  TeamMember,
  SLACompliance,
  ActiveIncidentData,
} from '../active-incidents-types';

const API_BASE_URL = 'http://localhost:8080/api/active-incidents';

const delay = (ms: number) => new Promise(resolve => setTimeout(resolve, ms));

async function fetchWithRetry<T>(
  url: string,
  retries = 3,
  delayMs = 1000
): Promise<T> {
  for (let i = 0; i <= retries; i++) {
    try {
      const response = await fetch(url);
      if (!response.ok) {
        throw new Error(`HTTP ${response.status}: ${response.statusText}`);
      }
      return await response.json();
    } catch (error) {
      if (i === retries) {
        throw new Error(`Failed to fetch ${url} after ${retries + 1} attempts: ${error}`);
      }
      await delay(delayMs * (i + 1));
    }
  }
  throw new Error('Unreachable');
}

export const activeIncidentsApi = {
  getAllData: async (filters?: Record<string, string>): Promise<ActiveIncidentData> => {
    const queryParams = new URLSearchParams(filters).toString();
    const url = queryParams ? `${API_BASE_URL}?${queryParams}` : API_BASE_URL;
    return await fetchWithRetry<ActiveIncidentData>(url);
  },

  getStats: async (): Promise<IncidentStats> => {
    return await fetchWithRetry<IncidentStats>(`${API_BASE_URL}/stats`);
  },

  getTimeline: async (hours: number = 24): Promise<IncidentTimeline[]> => {
    return await fetchWithRetry<IncidentTimeline[]>(`${API_BASE_URL}/timeline?hours=${hours}`);
  },

  getCategories: async (): Promise<IncidentCategory[]> => {
    return await fetchWithRetry<IncidentCategory[]>(`${API_BASE_URL}/categories`);
  },

  getTeamPerformance: async (): Promise<TeamMember[]> => {
    return await fetchWithRetry<TeamMember[]>(`${API_BASE_URL}/team-performance`);
  },

  getSLACompliance: async (): Promise<SLACompliance[]> => {
    return await fetchWithRetry<SLACompliance[]>(`${API_BASE_URL}/sla-compliance`);
  },

  getFilteredIncidents: async (filters: {
    severity?: string;
    status?: string;
    search?: string;
  }): Promise<ActiveIncident[]> => {
    const queryParams = new URLSearchParams(
      Object.entries(filters).filter(([_, v]) => v)
    ).toString();
    
    const url = queryParams ? `${API_BASE_URL}?${queryParams}` : API_BASE_URL;
    const data = await fetchWithRetry<ActiveIncidentData>(url);
    return data.activeIncidents;
  },

  invalidateCache: async (): Promise<void> => {
    const response = await fetch(`${API_BASE_URL}/cache/invalidate`, {
      method: 'POST',
    });
    if (!response.ok) {
      throw new Error('Failed to invalidate cache');
    }
  },

  getHealth: async (): Promise<any> => {
    return await fetchWithRetry<any>(`${API_BASE_URL}/health`);
  },

  getDetailedHealth: async (): Promise<any> => {
    return await fetchWithRetry<any>(`${API_BASE_URL}/health/detailed`);
  },
};