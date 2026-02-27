import { apiClient } from '@/lib/apiClient';
import type { ASNTrackingData, ASNFilters } from '../types';

export const asnTrackingApi = {
  getASNTracking: async (filters?: ASNFilters): Promise<ASNTrackingData> => {
    const params = new URLSearchParams();
    
    if (filters?.reputation && filters.reputation !== 'all') {
      params.append('reputation', filters.reputation);
    }
    if (filters?.country && filters.country !== 'all') {
      params.append('country', filters.country);
    }
    if (filters?.minTraffic) {
      params.append('minTraffic', filters.minTraffic.toString());
    }
    if (filters?.search) {
      params.append('search', filters.search);
    }

    const queryString = params.toString();
    const url = `/asn-tracking${queryString ? `?${queryString}` : ''}`;
    
    const response = await apiClient.get<ASNTrackingData>(url);
    return response.data;
  },
};