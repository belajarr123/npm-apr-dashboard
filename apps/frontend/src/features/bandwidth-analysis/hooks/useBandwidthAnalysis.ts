import { useQuery } from '@tanstack/react-query';
import { bandwidthApi } from '../api/bandwidthAnalysisApi';
import type { TimeRange } from '../bandwidth-analysis-types';

export const useBandwidthAnalysis = (timeRange: TimeRange) => {
  const { data, isLoading, error } = useQuery({
    queryKey: ['bandwidth-analysis', timeRange],
    queryFn: () => bandwidthApi.getBandwidthAnalysis(timeRange),
    refetchInterval: 30000,
  });

  return {
    data: data || null,
    loading: isLoading,
    error: error?.message || null,
  };
};
