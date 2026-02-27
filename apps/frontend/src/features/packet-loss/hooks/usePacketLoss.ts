import { useState, useEffect } from 'react';
import { packetLossApi } from '../api/packetLossApi';
import { PacketLossData, PacketLossFilters } from '../types';

export const usePacketLoss = (filters: PacketLossFilters) => {
  const [data, setData] = useState<PacketLossData | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    const fetchData = async () => {
      try {
        setLoading(true);
        const result = await packetLossApi.getPacketLoss(filters);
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
