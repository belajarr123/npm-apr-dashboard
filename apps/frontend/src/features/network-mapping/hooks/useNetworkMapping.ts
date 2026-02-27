import { useState, useEffect, useCallback } from 'react';
import { networkMappingApi } from '../api/networkMappingApi';
import { NetworkMappingData, NetworkFilters } from '../types';

export const useNetworkMapping = (filters?: NetworkFilters) => {
  const [data, setData] = useState<NetworkMappingData | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const fetchData = useCallback(async () => {
    try {
      setLoading(true);
      setError(null);
      const result = await networkMappingApi.getNetworkMapping(filters);
      setData(result);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'An error occurred');
      console.error('Error fetching network mapping data:', err);
    } finally {
      setLoading(false);
    }
  }, [filters]);

  useEffect(() => {
    fetchData();
    // Auto-refresh every 30 seconds
    const interval = setInterval(fetchData, 30000);
    return () => clearInterval(interval);
  }, [fetchData]);

  return { data, loading, error, refetch: fetchData };
};
