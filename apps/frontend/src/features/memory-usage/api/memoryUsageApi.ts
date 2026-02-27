import { MemoryUsageData } from '../memory-usage-types';

const API_BASE = '/api';

export const memoryUsageApi = {
  getMemoryUsage: async (timeRange: string = '1h'): Promise<MemoryUsageData> => {
    const params = new URLSearchParams();
    params.append('timeRange', timeRange);

    const response = await fetch(`${API_BASE}/memory-usage?${params}`);
    if (!response.ok) throw new Error('Failed to fetch memory usage data');
    return response.json();
  },
};
