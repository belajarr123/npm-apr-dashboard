import { TopTalkerData, TopTalkerFilters } from '../top-talker-types';

const API_BASE = '/api';

export const topTalkerApi = {
  getTopTalker: async (filters: TopTalkerFilters): Promise<TopTalkerData> => {
    const params = new URLSearchParams();
    if (filters.timeRange) params.append('timeRange', filters.timeRange);
    
    const response = await fetch(`${API_BASE}/top-talker?${params}`);
    if (!response.ok) throw new Error('Failed to fetch top talker data');
    return response.json();
  },
};
