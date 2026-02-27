// hooks/useThreatsDetail.ts
import { useQuery, keepPreviousData } from '@tanstack/react-query';
import { getThreatsDetail } from '../api/threatsDetailApi';
import type { ThreatDetailRequest, ThreatDetailResponse, ThreatDetail, SeverityLabel, ActionLabel } from '../types';

export const threatsDetailKeys = {
  all:  ['threats-detail'] as const,
  list: (req: ThreatDetailRequest) => ['threats-detail', 'list', req] as const,
};

export function useThreatsDetail(req: ThreatDetailRequest) {
  return useQuery<ThreatDetailResponse, Error>({
    queryKey:  threatsDetailKeys.list(req),
    queryFn:   () => getThreatsDetail(req),
    placeholderData: keepPreviousData,
    select: (raw): ThreatDetailResponse => {
      const threats: ThreatDetail[] = (raw.threats ?? []).map((t: ThreatDetail) => ({
        ...t,
        threat_type:     t.threat_type    || 'Unknown',
        severity_label:  (t.severity_label || 'info') as SeverityLabel,
        action:          (t.action         || 'monitored') as ActionLabel,
        src_ip:          t.src_ip   || '',
        dest_ip:         t.dest_ip  || '',
        protocol:        t.protocol || '',
        description:     t.description || t.alert_signature || '',
      }));
      return { ...raw, threats };
    },
    staleTime:       15_000,
    refetchInterval: 30_000,
  });
}
