// api/criticalIncidentsDetailApi.ts
import { apiClient } from '@/lib/apiClient';
import type { CriticalIncidentRequest, CriticalIncidentResponse } from '../types';

export async function getCriticalIncidentsDetail(req: CriticalIncidentRequest): Promise<CriticalIncidentResponse> {
  const params = new URLSearchParams();

  if (req.time_range) params.set('time_range', req.time_range);
  if (req.search)     params.set('search',     req.search);
  if (req.severity)   params.set('severity',   req.severity);
  if (req.status)     params.set('status',     req.status);
  if (req.assigned)   params.set('assigned',   req.assigned);
  if (req.page)       params.set('page',       String(req.page));
  if (req.page_size)  params.set('page_size',  String(req.page_size));

  const response = await apiClient.get(`/critical-incidents-detail?${params.toString()}`);
  return response.data;
}
