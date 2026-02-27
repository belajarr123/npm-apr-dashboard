// api/responseTimeApi.ts
import { apiClient } from '@/lib/apiClient';
import type { ResponseTimeRequest, ResponseTimeResponse } from '../types';

export async function getResponseTime(req: ResponseTimeRequest): Promise<ResponseTimeResponse> {
  const params = new URLSearchParams();

  if (req.time_range)  params.set('time_range',  req.time_range);
  if (req.search)      params.set('search',       req.search);
  if (req.method)      params.set('method',       req.method);
  if (req.status_code) params.set('status_code',  req.status_code);
  if (req.service)     params.set('service',      req.service);
  if (req.latency)     params.set('latency',      req.latency);
  if (req.page)        params.set('page',         String(req.page));
  if (req.page_size)   params.set('page_size',    String(req.page_size));

  const response = await apiClient.get(`/response-time?${params.toString()}`);
  return response.data;
}
