import { useState, useEffect, useCallback } from 'react';
import { ipReputationApi } from '../api/ipReputationApi';
import { IPReputationData, IPReputationFilters } from '../types';

export const useIPReputation = (filters?: IPReputationFilters) => {
  const [data, setData] = useState<IPReputationData | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const fetchData = useCallback(async () => {
    try {
      setLoading(true);
      setError(null);
      const result = await ipReputationApi.getIPReputation(filters);
      setData(result);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'An error occurred');
      console.error('Error fetching IP reputation data:', err);
    } finally {
      setLoading(false);
    }
  }, [filters]);

  useEffect(() => {
    fetchData();
    const interval = setInterval(fetchData, 30000);
    return () => clearInterval(interval);
  }, [fetchData]);

  return { data, loading, error, refetch: fetchData };
};
