import { apiClient } from '@/lib/apiClient';
import type { AssetInventoryData, AssetFilters } from '../types';

export const assetInventoryApi = {
  getAssetInventory: async (filters?: AssetFilters): Promise<AssetInventoryData> => {
    const params = new URLSearchParams();
    
    if (filters?.assetType && filters.assetType !== 'all') {
      params.append('assetType', filters.assetType);
    }
    if (filters?.criticality && filters.criticality !== 'all') {
      params.append('criticality', filters.criticality);
    }
    if (filters?.status && filters.status !== 'all') {
      params.append('status', filters.status);
    }
    if (filters?.search) {
      params.append('search', filters.search);
    }

    const queryString = params.toString();
    const url = `/asset-inventory${queryString ? `?${queryString}` : ''}`;
    
    const response = await apiClient.get<AssetInventoryData>(url);
    return response.data;
  },
};