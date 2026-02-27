import { apiClient } from '@/lib/apiClient';
import type { AnomalyData, AnomalyFilters } from '../types';

export class AnomalyApiError extends Error {
  constructor(message: string, public status?: number, public details?: string) {
    super(message);
    this.name = 'AnomalyApiError';
  }
}

export const anomalyApi = {
  async getAnomalyData(filters?: AnomalyFilters): Promise<AnomalyData> {
    const params = new URLSearchParams();
    if (filters) {
      if (filters.timeRange) params.append('time_range', filters.timeRange);
      if (filters.type && filters.type !== 'all') params.append('type', filters.type);
      if (filters.severity && filters.severity !== 'all') params.append('severity', filters.severity);
      if (filters.status && filters.status !== 'all') params.append('status', filters.status);
      if (filters.host) params.append('host', filters.host);
    }
    const queryString = params.toString();
    const url = `/anomaly${queryString ? `?${queryString}` : ''}`;
    const response = await apiClient.get<AnomalyData>(url);
    return response.data;
  },

  async invalidateCache(): Promise<void> {
    await apiClient.post('/anomaly/cache/invalidate');
  },
};