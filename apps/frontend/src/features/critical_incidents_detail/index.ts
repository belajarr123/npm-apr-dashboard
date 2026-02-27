// index.ts — barrel export untuk module critical-incidents-detail
export { default as CriticalIncidentsDetailPage } from './components/CriticalIncidentsDetailPage';
export { useCriticalIncidentsDetail } from './hooks/useCriticalIncidentsDetail';
export { getCriticalIncidentsDetail } from './api/criticalIncidentsDetailApi';
export type {
  CriticalIncident,
  CriticalIncidentResponse,
  CriticalIncidentRequest,
  SeverityLabel,
  IncidentStatus,
} from './types';
