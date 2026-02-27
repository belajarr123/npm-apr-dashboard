import { ProtocolDistributionData, ProtocolDistributionFilters } from '../protocol-distribution-types';

const API_BASE = '/api';

export const protocolDistributionApi = {
  getProtocolDistribution: async (filters: ProtocolDistributionFilters): Promise<ProtocolDistributionData> => {
    const params = new URLSearchParams();
    if (filters.timeRange) params.append('timeRange', filters.timeRange);
    
    const response = await fetch(`${API_BASE}/protocol-distribution?${params}`);
    if (!response.ok) throw new Error('Failed to fetch protocol distribution data');
    return response.json();
  },
};
