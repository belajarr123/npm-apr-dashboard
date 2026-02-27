// api/threatsDetailApi.ts
import { apiClient } from '@/lib/apiClient';
import type { ThreatDetailRequest, ThreatDetailResponse } from '../types';

export async function getThreatsDetail(req: ThreatDetailRequest): Promise<ThreatDetailResponse> {
  const params = new URLSearchParams();

  if (req.time_range) params.set('time_range', req.time_range);
  if (req.search)     params.set('search',     req.search);
  if (req.severity)   params.set('severity',   req.severity);
  if (req.category)   params.set('category',   req.category);
  if (req.action)     params.set('action',     req.action);
  if (req.page)       params.set('page',       String(req.page));
  if (req.page_size)  params.set('page_size',  String(req.page_size));

  const response = await apiClient.get(`/threats-detail?${params.toString()}`);
  return response.data;
}
