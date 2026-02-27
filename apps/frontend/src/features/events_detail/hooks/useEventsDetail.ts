// hooks/useEventsDetail.ts
import { useQuery, keepPreviousData } from '@tanstack/react-query';
import { getEventsDetail } from '../api/eventsDetailApi';
import type { EventsDetailRequest, EventsDetailResponse, EventDetail } from '../types';

export const eventsDetailKeys = {
  all:  ['events-detail']                        as const,
  list: (req: EventsDetailRequest) => ['events-detail', 'list', req] as const,
};

export function useEventsDetail(req: EventsDetailRequest) {
  return useQuery<EventsDetailResponse, Error>({
    queryKey: eventsDetailKeys.list(req),
    queryFn:  () => getEventsDetail(req),
    // keepPreviousData → tabel tidak flicker saat ganti page
    placeholderData: keepPreviousData,
    select: (raw): EventsDetailResponse => {
      // Normalize: pastikan semua event field ada walau backend kirim null/undefined
      const events: EventDetail[] = (raw.events ?? []).map((e: EventDetail) => ({
        ...e,
        src_ip:         e.src_ip   || '',
        dest_ip:        e.dest_ip  || '',
        protocol:       e.protocol || '',
        event_type:     e.event_type || '',
        severity_label: e.severity_label || 'info',
        alert_action:   e.alert_action || 'detected',
        src_country:    e.src_country || '',
      }));
      return { ...raw, events };
    },
    staleTime:       15_000,  // 15 detik — sesuai cache TTL backend
    refetchInterval: 30_000,  // auto-refresh tiap 30 detik
  });
}
