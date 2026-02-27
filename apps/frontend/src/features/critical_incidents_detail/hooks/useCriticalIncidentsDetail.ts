// hooks/useCriticalIncidentsDetail.ts
import { useQuery, keepPreviousData } from '@tanstack/react-query';
import { getCriticalIncidentsDetail } from '../api/criticalIncidentsDetailApi';
import type {
  CriticalIncidentRequest,
  CriticalIncidentResponse,
  CriticalIncident,
  SeverityLabel,
  IncidentStatus,
} from '../types';

export const criticalIncidentsDetailKeys = {
  all:  ['critical-incidents-detail'] as const,
  list: (req: CriticalIncidentRequest) => ['critical-incidents-detail', 'list', req] as const,
};

export function useCriticalIncidentsDetail(req: CriticalIncidentRequest) {
  return useQuery<CriticalIncidentResponse, Error>({
    queryKey:  criticalIncidentsDetailKeys.list(req),
    queryFn:   () => getCriticalIncidentsDetail(req),
    placeholderData: keepPreviousData,
    select: (raw): CriticalIncidentResponse => {
      const incidents: CriticalIncident[] = (raw.incidents ?? []).map((inc: CriticalIncident) => ({
        ...inc,
        severity_label: (inc.severity_label || 'p4') as SeverityLabel,
        status:         (inc.status          || 'new') as IncidentStatus,
        severity_title: inc.severity_title   || 'P4 Low',
        assignee_name:  inc.assignee_name    || '— Unassigned —',
        open_since:     inc.open_since       || '—',
        title:          inc.title            || '—',
        incident_id:    inc.incident_id      || inc.id,
      }));
      return { ...raw, incidents };
    },
    staleTime:       10_000,   // 10s — incident sering berubah status
    refetchInterval: 20_000,   // auto-refresh tiap 20s
  });
}
