import { apiClient } from '../../../lib/apiClient';
import { EventAnalysisData, EventFilters } from '../types';

export const eventAnalysisApi = {
  getEventAnalysis: async (filters?: EventFilters): Promise<EventAnalysisData> => {
    const params = new URLSearchParams();
    
    if (filters?.severity && filters.severity !== 'all') {
      params.append('severity', filters.severity);
    }
    if (filters?.source && filters.source !== 'all') {
      params.append('source', filters.source);
    }
    if (filters?.search) {
      params.append('search', filters.search);
    }
    if (filters?.timeRange) {
      params.append('timeRange', filters.timeRange);
    }

    const queryString = params.toString();
    const url = `/event-analysis${queryString ? `?${queryString}` : ''}`;
    
    const response = await apiClient.get<EventAnalysisData>(url);
    return response.data;
  },
};