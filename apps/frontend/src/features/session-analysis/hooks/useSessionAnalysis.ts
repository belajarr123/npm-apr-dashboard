import { useState, useEffect } from 'react';
import { sessionAnalysisApi } from '../api/sessionAnalysisApi';
import type { SessionAnalysisData, SessionFilters } from '../types';

export const useSessionAnalysis = (filters?: SessionFilters) => {
  const [data, setData] = useState<SessionAnalysisData | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<Error | null>(null);

  useEffect(() => {
    const fetchData = async () => {
      try {
        setLoading(true);
        setError(null);
        const result = await sessionAnalysisApi.getSessionAnalysis(filters);
        setData(result);
      } catch (err) {
        setError(err as Error);
      } finally {
        setLoading(false);
      }
    };

    fetchData();
    const interval = setInterval(fetchData, 30000);
    return () => clearInterval(interval);
  }, [filters?.protocol, filters?.state, filters?.search]);

  return { data, loading, error };
};
