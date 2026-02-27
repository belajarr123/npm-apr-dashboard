import { LatencyData } from '../latency-types';

export const latencyApi = {
  getLatency: async (timeRange: string = '1h'): Promise<LatencyData> => {
    const response = await fetch(`/api/latency?timeRange=${timeRange}`);
    if (!response.ok) throw new Error('Failed to fetch latency data');
    return response.json();
  },
};
