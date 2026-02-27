// hooks/useDPI.ts

import { useState, useEffect, useCallback } from 'react';
import { dpiApi, DPIApiError } from '../api/dpiApi';
import type { DPIData, DPIFilters } from '../types';

interface UseDPIResult {
  data: DPIData | null;
  loading: boolean;
  error: string | null;
  refetch: () => Promise<void>;
  invalidateCache: () => Promise<void>;
  setFilters: (filters: DPIFilters) => void;
}

export function useDPI(autoRefresh: number = 0): UseDPIResult {
  const [data, setData] = useState<DPIData | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [filters, setFilters] = useState<DPIFilters>({});

  const fetchData = useCallback(async () => {
    try {
      setLoading(true);
      setError(null);
      const result = await dpiApi.getDPIData(filters);
      setData(result);
    } catch (err) {
      if (err instanceof DPIApiError) {
        setError(err.details || err.message);
      } else {
        setError('An unexpected error occurred');
      }
      console.error('Error fetching DPI data:', err);
    } finally {
      setLoading(false);
    }
  }, [filters]);

  const invalidateCache = useCallback(async () => {
    try {
      await dpiApi.invalidateCache();
      await fetchData();
    } catch (err) {
      if (err instanceof DPIApiError) {
        setError(err.details || err.message);
      } else {
        setError('Failed to invalidate cache');
      }
      console.error('Error invalidating cache:', err);
    }
  }, [fetchData]);

  useEffect(() => {
    fetchData();
  }, [fetchData]);

  useEffect(() => {
    if (autoRefresh > 0) {
      const interval = setInterval(fetchData, autoRefresh);
      return () => clearInterval(interval);
    }
  }, [autoRefresh, fetchData]);

  return {
    data,
    loading,
    error,
    refetch: fetchData,
    invalidateCache,
    setFilters,
  };
}
