import { useQuery } from '@tanstack/react-query';
import { eventCorrelationApi } from '../api/eventCorrelationApi';
import { CorrelationFilters } from '../types';

export const useEventCorrelation = (filters?: CorrelationFilters) => {
  return useQuery({
    queryKey: ['eventCorrelation', filters],
    queryFn: () => eventCorrelationApi.getEventCorrelation(filters),
    refetchInterval: 30000, // Refresh every 30 seconds
  });
};
