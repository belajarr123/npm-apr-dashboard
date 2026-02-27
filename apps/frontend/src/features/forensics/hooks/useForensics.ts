import { useState, useEffect } from 'react';
import { forensicsApi } from '../api/forensicsApi';
import { ForensicsData, ForensicsFilters } from '../forensics-types';

export const useForensics = (filters?: ForensicsFilters) => {
  const [data, setData] = useState<ForensicsData | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<Error | null>(null);

  useEffect(() => {
    const fetchData = async () => {
      try {
        setLoading(true);
        const result = await forensicsApi.getForensicsData(filters);
        setData(result);
        setError(null);
      } catch (err) {
        setError(err instanceof Error ? err : new Error('Unknown error'));
      } finally {
        setLoading(false);
      }
    };

    fetchData();
    
    // Refresh every 30 seconds
    const interval = setInterval(fetchData, 30000);
    
    return () => clearInterval(interval);
  }, [filters?.timeRange, filters?.caseId, filters?.evidenceId]);

  return { data, loading, error };
};
