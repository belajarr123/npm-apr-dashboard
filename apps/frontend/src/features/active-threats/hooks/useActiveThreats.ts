import { useQuery } from '@tanstack/react-query';
import { activeThreatsApi } from '../api/activeThreatsApi';
import { ThreatFilters } from '../types';

export const useActiveThreats = (filters?: ThreatFilters) => {
  return useQuery({
    queryKey: ['activeThreats', filters],
    queryFn: () => activeThreatsApi.getActiveThreats(filters),
    refetchInterval: 30000,
  });
};