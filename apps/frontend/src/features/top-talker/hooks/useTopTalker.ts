import { useState, useEffect } from 'react';
import { topTalkerApi } from '../api/topTalkerApi';
import { TopTalkerData, TopTalkerFilters } from '../top-talker-types';

export const useTopTalker = (filters: TopTalkerFilters) => {
  const [data, setData] = useState<TopTalkerData | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    const fetchData = async () => {
      try {
        setLoading(true);
        const result = await topTalkerApi.getTopTalker(filters);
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
  }, [filters.timeRange]);

  return { data, loading, error };
};
