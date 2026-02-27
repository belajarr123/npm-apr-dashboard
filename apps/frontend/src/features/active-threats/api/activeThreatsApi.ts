import { apiClient } from '../../../lib/apiClient';
import { ActiveThreatsData, ThreatFilters } from '../types';

export const activeThreatsApi = {
  getActiveThreats: async (filters?: ThreatFilters): Promise<ActiveThreatsData> => {
    const params = new URLSearchParams();

    if (filters?.severity && filters.severity !== 'all') {
      params.append('severity', filters.severity);
    }

    const queryString = params.toString();
    //const url = `/api/active-threats${queryString ? `?${queryString}` : ''}`;
    const url = `/active-threats${queryString ? `?${queryString}` : ''}`;
    const response = await apiClient.get<ActiveThreatsData>(url);
    return response.data;
  },
};