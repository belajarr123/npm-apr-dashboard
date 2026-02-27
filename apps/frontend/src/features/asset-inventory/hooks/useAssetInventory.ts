import { useState, useEffect } from 'react';
import { assetInventoryApi } from '../api/assetInventoryApi';
import type { AssetInventoryData, AssetFilters } from '../types';

export const useAssetInventory = (filters?: AssetFilters) => {
  const [data, setData] = useState<AssetInventoryData | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<Error | null>(null);

  useEffect(() => {
    const fetchData = async () => {
      try {
        setLoading(true);
        setError(null);
        const result = await assetInventoryApi.getAssetInventory(filters);
        setData(result);
      } catch (err) {
        setError(err as Error);
      } finally {
        setLoading(false);
      }
    };

    fetchData();

    // Auto-refresh every 30 seconds
    const interval = setInterval(fetchData, 30000);

    return () => clearInterval(interval);
  }, [filters?.assetType, filters?.criticality, filters?.status, filters?.search]);

  return { data, loading, error };
};
