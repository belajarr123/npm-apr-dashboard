import { useQuery } from '@tanstack/react-query';
import { threatTimelineApi } from '../api/threatTimelineApi';
import { ThreatTimelineFilters } from '../types';

export const useThreatTimeline = (filters?: ThreatTimelineFilters) => {
  return useQuery({
    queryKey: ['threatTimeline', filters],
    queryFn: () => threatTimelineApi.getThreatTimeline(filters),
    refetchInterval: 30000,
  });
};
