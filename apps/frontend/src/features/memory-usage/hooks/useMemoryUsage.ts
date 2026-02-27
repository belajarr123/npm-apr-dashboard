import { useState, useEffect } from 'react';
import { memoryUsageApi } from '../api/memoryUsageApi';
import { MemoryUsageData } from '../memory-usage-types';

export const useMemoryUsage = (timeRange: string) => {
  const [data, setData] = useState<MemoryUsageData | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    const fetchData = async () => {
      try {
        setLoading(true);
        const result = await memoryUsageApi.getMemoryUsage(timeRange);
        setData(result);
        setError(null);
      } catch (err) {
        setError(err instanceof Error ? err.message : 'Unknown error');
      } finally {
        setLoading(false);
      }
    };

    fetchData();
    const interval = setInterval(fetchData, 5000); // Refresh every 5s
    return () => clearInterval(interval);
  }, [timeRange]);

  return { data, loading, error };
};
