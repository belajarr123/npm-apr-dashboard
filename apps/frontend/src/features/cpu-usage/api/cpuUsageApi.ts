import { CPUUsageData } from '../cpu-usage-types';

const API_BASE = '/api';

export const cpuUsageApi = {
  getCPUUsage: async (timeRange: string = '1h'): Promise<CPUUsageData> => {
    const params = new URLSearchParams();
    params.append('timeRange', timeRange);

    const response = await fetch(`${API_BASE}/cpu-usage?${params}`);
    if (!response.ok) throw new Error('Failed to fetch CPU usage data');
    return response.json();
  },
};
