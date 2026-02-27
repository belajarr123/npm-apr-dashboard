import { useQuery } from '@tanstack/react-query';
import { networkOverviewApi } from '../api/networkOverviewApi';

export const useNetworkOverview = () => {
  return useQuery({
    queryKey: ['networkOverview'],
    queryFn: networkOverviewApi.getNetworkOverview,
    refetchInterval: 30000, // Refetch every 30 seconds
    staleTime: 10000, // Consider data stale after 10 seconds
  });
};
