import { apiClient } from '../../../lib/apiClient';
import { NetworkMappingData, NetworkFilters } from '../types';

export const networkMappingApi = {
  getNetworkMapping: async (filters?: NetworkFilters): Promise<NetworkMappingData> => {
    const params = new URLSearchParams();

    if (filters?.deviceType && filters.deviceType !== 'all') {
      params.append('device_type', filters.deviceType);
    }

    if (filters?.status && filters.status !== 'all') {
      params.append('status', filters.status);
    }

    if (filters?.subnet) {
      params.append('subnet', filters.subnet);
    }

    const queryString = params.toString();
    const url = `/network-mapping${queryString ? `?${queryString}` : ''}`;
    const response = await apiClient.get<NetworkMappingData>(url);
    return response.data;
  },
};
