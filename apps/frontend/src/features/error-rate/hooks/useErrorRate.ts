import { useState, useEffect } from 'react';
import { errorRateApi } from '../api/errorRateApi';
import { ErrorRateData } from '../error-rate-types';

export const useErrorRate = (timeRange: string) => {
  const [data, setData] = useState<ErrorRateData | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    const fetchData = async () => {
      try {
        setLoading(true);
        const result = await errorRateApi.getErrorRate(timeRange);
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
