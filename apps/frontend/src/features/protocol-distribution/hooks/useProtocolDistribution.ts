import { useState, useEffect } from 'react';
import { protocolDistributionApi } from '../api/protocolDistributionApi';
import { ProtocolDistributionData, ProtocolDistributionFilters } from '../protocol-distribution-types';

export const useProtocolDistribution = (filters: ProtocolDistributionFilters) => {
  const [data, setData] = useState<ProtocolDistributionData | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    const fetchData = async () => {
      try {
        setLoading(true);
        const result = await protocolDistributionApi.getProtocolDistribution(filters);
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
