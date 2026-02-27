// hooks/useEventCorrelationDetail.ts
import { useQuery } from '@tanstack/react-query';
import { getEventCorrelationDetail } from '../api/eventCorrelationDetailApi';
import type { CorrelationDetailResponse, CorrelationEvent, Severity, CorrelationStatus } from '../types';

export const eventCorrelationDetailKeys = {
  all:    ['event-correlation-detail'] as const,
  detail: (id: string) => ['event-correlation-detail', id] as const,
};

export function useEventCorrelationDetail(correlationID: string) {
  return useQuery<CorrelationDetailResponse, Error>({
    queryKey: eventCorrelationDetailKeys.detail(correlationID),
    queryFn:  () => getEventCorrelationDetail(correlationID),
    enabled:  !!correlationID,
    select: (raw): CorrelationDetailResponse => {
      const c: CorrelationEvent = {
        ...raw.correlation,
        severity:         (raw.correlation.severity || 'high') as Severity,
        status:           (raw.correlation.status   || 'active') as CorrelationStatus,
        status_label:     raw.correlation.status_label     || 'Active',
        confidence_label: raw.correlation.confidence_label || 'Medium',
        attack_chain:     raw.correlation.attack_chain     || [],
        timeline:         raw.correlation.timeline         || [],
        hosts:            raw.correlation.hosts            || [],
        events:           raw.correlation.events           || [],
        mitre_techniques: raw.correlation.mitre_techniques || [],
        score_breakdown:  raw.correlation.score_breakdown  || [],
        recommended_actions: raw.correlation.recommended_actions || [],
        network_context: raw.correlation.network_context ?? {
          src_country: '', src_country_flag: '🌐', src_asn: '', src_org: '',
          dest_segment: '', protocol: '', ports_involved: [],
          total_bytes_in: 0, total_bytes_out: 0,
          bytes_in_label: '—', bytes_out_label: '—',
          flow_count: 0, is_tor_exit: false, is_known_malicious: false,
        },
      };
      return { ...raw, correlation: c };
    },
    staleTime:       30_000,   // 30s
    refetchInterval: 60_000,   // poll setiap 1 menit — status bisa berubah
  });
}
