import { useState, useEffect } from 'react';
import { DatabasePerformanceData, TimeRange } from '../database-performance-types';
import { databasePerformanceApi } from '../api/databasePerformanceApi';

export function useDatabasePerformance(timeRange: TimeRange) {
  const [data, setData] = useState<DatabasePerformanceData | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let isMounted = true;

    async function fetchData() {
      try {
        setLoading(true);
        setError(null);
        const result = await databasePerformanceApi.getPerformanceData(timeRange);
        if (isMounted) {
          setData(result);
        }
      } catch (err) {
        if (isMounted) {
          setError(err instanceof Error ? err.message : 'Failed to fetch data');
        }
      } finally {
        if (isMounted) {
          setLoading(false);
        }
      }
    }

    fetchData();
    const interval = setInterval(fetchData, 30000);

    return () => {
      isMounted = false;
      clearInterval(interval);
    };
  }, [timeRange]);

  return { data, loading, error };
}
