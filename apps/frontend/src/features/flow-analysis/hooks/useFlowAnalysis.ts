import { useState, useEffect } from 'react';
import { flowAnalysisApi } from '../api/flowAnalysisApi';
import { FlowAnalysisData, FlowAnalysisFilters } from '../flow-types';

export const useFlowAnalysis = (filters: FlowAnalysisFilters) => {
  const [data, setData] = useState<FlowAnalysisData | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    const fetchData = async () => {
      try {
        setLoading(true);
        const result = await flowAnalysisApi.getFlowAnalysis(filters);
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
  }, [filters.timeRange, filters.flowFilter]);

  return { data, loading, error };
};
