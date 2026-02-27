// hooks/useThroughputDetail.ts
import { useQuery, keepPreviousData } from '@tanstack/react-query';
import { getThroughputDetail } from '../api/throughputDetailApi';
import type {
  ThroughputDetailRequest,
  ThroughputDetailResponse,
  ThroughputFlow,
  TrafficLevel,
} from '../types';

export const throughputDetailKeys = {
  all:  ['throughput-detail'] as const,
  list: (req: ThroughputDetailRequest) => ['throughput-detail', 'list', req] as const,
};

export function useThroughputDetail(req: ThroughputDetailRequest) {
  return useQuery<ThroughputDetailResponse, Error>({
    queryKey:  throughputDetailKeys.list(req),
    queryFn:   () => getThroughputDetail(req),
    placeholderData: keepPreviousData,
    select: (raw): ThroughputDetailResponse => {
      const flows: ThroughputFlow[] = (raw.flows ?? []).map((f: ThroughputFlow) => ({
        ...f,
        traffic_level:   (f.traffic_level || 'normal') as TrafficLevel,
        interface:        f.interface      || f.interface_raw || '—',
        src_ip:           f.src_ip         || '—',
        dest_ip:          f.dest_ip        || '—',
        protocol:         f.protocol       || '—',
        flow_state:       f.flow_state     || 'unknown',
        mbps_in:          f.mbps_in        ?? 0,
        mbps_out:         f.mbps_out       ?? 0,
        bytes_in:         f.bytes_in       ?? 0,
        bytes_out:        f.bytes_out      ?? 0,
      }));
      return { ...raw, flows };
    },
    staleTime:       10_000,   // 10s
    refetchInterval: 15_000,   // auto-refresh tiap 15s — flow data real-time
  });
}
