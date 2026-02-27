import { IncidentResponseData } from '../incident-response-types';

const API_BASE = '/api';

export const incidentResponseApi = {
  getIncidentResponse: async (): Promise<IncidentResponseData> => {
    const response = await fetch(`${API_BASE}/incident-response`);
    if (!response.ok) throw new Error('Failed to fetch incident response data');
    return response.json();
  },
};
