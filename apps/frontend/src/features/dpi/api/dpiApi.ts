import { apiClient } from '@/lib/apiClient';
import type { DPIData, DPIFilters } from '../types';

export class DPIApiError extends Error {
  constructor(
    message: string,
    public status?: number,
    public details?: string
  ) {
    super(message);
    this.name = 'DPIApiError';
  }
}

export const dpiApi = {
  async getDPIData(filters?: DPIFilters): Promise<DPIData> {
    const params = new URLSearchParams();
    if (filters) {
      if (filters.timeRange) params.append('time_range', filters.timeRange);
      if (filters.protocol && filters.protocol !== 'all') params.append('protocol', filters.protocol);
      if (filters.status && filters.status !== 'all') params.append('status', filters.status);
      if (filters.sourceIp) params.append('source_ip', filters.sourceIp);
      if (filters.destIp) params.append('dest_ip', filters.destIp);
    }

    const queryString = params.toString();
    const url = `/dpi${queryString ? `?${queryString}` : ''}`;

    const response = await apiClient.get<DPIData>(url);
    return response.data;
  },

  async invalidateCache(): Promise<void> {
    await apiClient.post('/dpi/cache/invalidate');
  },
};