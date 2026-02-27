import { useState, useEffect } from 'react';
import { asnTrackingApi } from '../api/asnTrackingApi';
import type { ASNTrackingData, ASNFilters } from '../types';

export const useASNTracking = (filters?: ASNFilters) => {
  const [data, setData] = useState<ASNTrackingData | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<Error | null>(null);

  useEffect(() => {
    const fetchData = async () => {
      try {
        setLoading(true);
        setError(null);
        const result = await asnTrackingApi.getASNTracking(filters);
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
  }, [filters?.reputation, filters?.country, filters?.minTraffic, filters?.search]);

  return { data, loading, error };
};
