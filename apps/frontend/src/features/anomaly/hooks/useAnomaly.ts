import { useState, useEffect, useCallback } from 'react';
import { anomalyApi, AnomalyApiError } from '../api/anomalyApi';
import type { AnomalyData, AnomalyFilters } from '../types';

interface UseAnomalyResult {
  data: AnomalyData | null;
  loading: boolean;
  error: string | null;
  refetch: () => Promise<void>;
  invalidateCache: () => Promise<void>;
  setFilters: (filters: AnomalyFilters) => void;
}

export function useAnomaly(autoRefresh: number = 0): UseAnomalyResult {
  const [data, setData] = useState<AnomalyData | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [filters, setFilters] = useState<AnomalyFilters>({});

  const fetchData = useCallback(async () => {
    try {
      setLoading(true);
      setError(null);
      const result = await anomalyApi.getAnomalyData(filters);
      setData(result);
    } catch (err) {
      setError(err instanceof AnomalyApiError ? (err.details || err.message) : 'An unexpected error occurred');
      console.error('Error fetching anomaly data:', err);
    } finally {
      setLoading(false);
    }
  }, [filters]);

  const invalidateCache = useCallback(async () => {
    try {
      await anomalyApi.invalidateCache();
      await fetchData();
    } catch (err) {
      setError(err instanceof AnomalyApiError ? (err.details || err.message) : 'Failed to invalidate cache');
    }
  }, [fetchData]);

  useEffect(() => { fetchData(); }, [fetchData]);
  useEffect(() => {
    if (autoRefresh > 0) {
      const interval = setInterval(fetchData, autoRefresh);
      return () => clearInterval(interval);
    }
  }, [autoRefresh, fetchData]);

  return { data, loading, error, refetch: fetchData, invalidateCache, setFilters };
}
