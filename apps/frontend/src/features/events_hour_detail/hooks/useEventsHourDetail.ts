// hooks/useEventsHourDetail.ts
import { useQuery, keepPreviousData } from '@tanstack/react-query';
import { getEventsHourDetail } from '../api/eventsHourDetailApi';
import type {
  EventsHourRequest,
  EventsHourResponse,
  EventsHourRecord,
  PipelineStatus,
} from '../types';

export const eventsHourDetailKeys = {
  all:  ['events-hour-detail'] as const,
  list: (req: EventsHourRequest) => ['events-hour-detail', 'list', req] as const,
};

export function useEventsHourDetail(req: EventsHourRequest) {
  return useQuery<EventsHourResponse, Error>({
    queryKey:  eventsHourDetailKeys.list(req),
    queryFn:   () => getEventsHourDetail(req),
    placeholderData: keepPreviousData,
    select: (raw): EventsHourResponse => {
      const records: EventsHourRecord[] = (raw.records ?? []).map((r: EventsHourRecord) => ({
        ...r,
        status:         (r.status       || 'normal')  as PipelineStatus,
        status_label:   r.status_label  || 'Normal',
        pipeline_label: r.pipeline_label || r.pipeline,
        event_count:    r.event_count   ?? 0,
        rate_per_sec:   r.rate_per_sec  ?? 0,
        high_sev_count: r.high_sev_count ?? 0,
        dropped_count:  r.dropped_count  ?? 0,
      }));
      return { ...raw, records };
    },
    staleTime:       20_000,   // 20s
    refetchInterval: 30_000,   // refresh tiap 30s — data per-jam berubah terus
  });
}
