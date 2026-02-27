import { apiClient } from '../../../lib/apiClient';
import { EventCorrelationData, CorrelationFilters } from '../types';

export const eventCorrelationApi = {
  getEventCorrelation: async (filters?: CorrelationFilters): Promise<EventCorrelationData> => {
    const params = new URLSearchParams();
    
    if (filters?.severity && filters.severity !== 'all') {
      params.append('severity', filters.severity);
    }
    if (filters?.status && filters.status !== 'all') {
      params.append('status', filters.status);
    }
    if (filters?.minConfidence) {
      params.append('minConfidence', filters.minConfidence.toString());
    }
    if (filters?.timeRange) {
      params.append('timeRange', filters.timeRange);
    }

    const queryString = params.toString();
    const url = `/event-correlation${queryString ? `?${queryString}` : ''}`;
    
    const response = await apiClient.get<EventCorrelationData>(url);
    return response.data;
  },
};