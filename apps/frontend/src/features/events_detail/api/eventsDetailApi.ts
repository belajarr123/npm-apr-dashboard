// api/eventsDetailApi.ts
import { apiClient } from '@/lib/apiClient';
import type { EventsDetailRequest, EventsDetailResponse } from '../types';

export async function getEventsDetail(req: EventsDetailRequest): Promise<EventsDetailResponse> {
  const params = new URLSearchParams();

  if (req.time_range) params.set('time_range', req.time_range);
  if (req.search)     params.set('search',     req.search);
  if (req.severity)   params.set('severity',   req.severity);
  if (req.source)     params.set('source',     req.source);
  if (req.page)       params.set('page',       String(req.page));
  if (req.page_size)  params.set('page_size',  String(req.page_size));

  const response = await apiClient.get(`/events-detail?${params.toString()}`);
  return response.data;
}
