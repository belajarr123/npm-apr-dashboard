import { useState, useEffect } from 'react';
import { responseTimeApi } from '../api/responseTimeApi';
import { ResponseTimeData } from '../response-time-types';

export const useResponseTime = (timeRange: string) => {
  const [data, setData] = useState<ResponseTimeData | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    const fetchData = async () => {
      try {
        setLoading(true);
        const result = await responseTimeApi.getResponseTime(timeRange);
        setData(result);
        setError(null);
      } catch (err) {
        setError(err instanceof Error ? err.message : 'Unknown error');
      } finally {
        setLoading(false);
      }
    };

    fetchData();
    const interval = setInterval(fetchData, 30000);
    return () => clearInterval(interval);
  }, [timeRange]);

  return { data, loading, error };
};
