// api/eventsHourDetailApi.ts
import { apiClient } from '@/lib/apiClient';
import type { EventsHourRequest, EventsHourResponse } from '../types';

export async function getEventsHourDetail(req: EventsHourRequest): Promise<EventsHourResponse> {
  const params = new URLSearchParams();

  if (req.time_range) params.set('time_range', req.time_range);
  if (req.search)     params.set('search',     req.search);
  if (req.pipeline)   params.set('pipeline',   req.pipeline);
  if (req.status)     params.set('status',     req.status);
  if (req.hour_slot)  params.set('hour_slot',  req.hour_slot);
  if (req.page)       params.set('page',       String(req.page));
  if (req.page_size)  params.set('page_size',  String(req.page_size));

  const response = await apiClient.get(`/events-hour-detail?${params.toString()}`);
  return response.data;
}
