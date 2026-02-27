import { apiClient } from '@/lib/apiClient';
import { NetworkOverviewData } from '../types';

export const networkOverviewApi = {
  getNetworkOverview: async (): Promise<NetworkOverviewData> => {
    const response = await apiClient.get<NetworkOverviewData>('/network-overview');
    return response.data;
  },
};