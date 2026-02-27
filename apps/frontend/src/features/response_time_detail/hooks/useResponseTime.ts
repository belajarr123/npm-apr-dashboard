// hooks/useResponseTime.ts
import { useQuery, keepPreviousData } from '@tanstack/react-query';
import { getResponseTime } from '../api/responseTimeApi';
import type { ResponseTimeRequest, ResponseTimeResponse, ResponseTimeItem, LatencyLabel, HttpMethod, StatusClass } from '../types';

export const responseTimeKeys = {
  all:  ['response-time'] as const,
  list: (req: ResponseTimeRequest) => ['response-time', 'list', req] as const,
};

export function useResponseTime(req: ResponseTimeRequest) {
  return useQuery<ResponseTimeResponse, Error>({
    queryKey:        responseTimeKeys.list(req),
    queryFn:         () => getResponseTime(req),
    placeholderData: keepPreviousData,
    select: (raw): ResponseTimeResponse => {
      const requests: ResponseTimeItem[] = (raw.requests ?? []).map((r: ResponseTimeItem) => ({
        ...r,
        endpoint:      r.endpoint      || '/',
        method:        (r.method       || 'GET')      as HttpMethod,
        status_code:   r.status_code   || 0,
        status_class:  (r.status_class || 'unknown')  as StatusClass,
        latency_ms:    r.latency_ms    || 0,
        latency_label: (r.latency_label || 'fast')    as LatencyLabel,
        service:       r.service       || 'Unknown',
        client_ip:     r.client_ip     || '',
      }));
      return { ...raw, requests };
    },
    staleTime:       15_000,
    refetchInterval: 30_000,
  });
}
