import { useState, useEffect } from 'react';
import { cpuUsageApi } from '../api/cpuUsageApi';
import { CPUUsageData } from '../cpu-usage-types';

export const useCPUUsage = (timeRange: string) => {
  const [data, setData] = useState<CPUUsageData | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    const fetchData = async () => {
      try {
        setLoading(true);
        const result = await cpuUsageApi.getCPUUsage(timeRange);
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
