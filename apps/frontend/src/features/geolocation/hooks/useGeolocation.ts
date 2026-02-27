// hooks/useGeolocation.ts

import { useState, useEffect, useCallback } from 'react';
import { geolocationApi, GeolocationApiError } from '../api/geolocationApi';
import type { GeolocationData } from '../types';

interface UseGeolocationResult {
  data: GeolocationData | null;
  loading: boolean;
  error: string | null;
  refetch: () => Promise<void>;
  invalidateCache: () => Promise<void>;
}

export function useGeolocation(autoRefresh: number = 0): UseGeolocationResult {
  const [data, setData] = useState<GeolocationData | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const fetchData = useCallback(async () => {
    try {
      setLoading(true);
      setError(null);
      const result = await geolocationApi.getGeolocationData();
      setData(result);
    } catch (err) {
      if (err instanceof GeolocationApiError) {
        setError(err.details || err.message);
      } else {
        setError('An unexpected error occurred');
      }
      console.error('Error fetching geolocation data:', err);
    } finally {
      setLoading(false);
    }
  }, []);

  const invalidateCache = useCallback(async () => {
    try {
      await geolocationApi.invalidateCache();
      await fetchData();
    } catch (err) {
      if (err instanceof GeolocationApiError) {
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
  };
}
