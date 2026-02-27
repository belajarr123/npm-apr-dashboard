// api/uniqueIPsDetailApi.ts
import { apiClient } from '@/lib/apiClient';
import type { UniqueIPRequest, UniqueIPResponse } from '../types';

export async function getUniqueIPsDetail(req: UniqueIPRequest): Promise<UniqueIPResponse> {
  const params = new URLSearchParams();

  if (req.time_range)     params.set('time_range',     req.time_range);
  if (req.search)         params.set('search',          req.search);
  if (req.classification) params.set('classification',  req.classification);
  if (req.direction)      params.set('direction',       req.direction);
  if (req.country)        params.set('country',         req.country);
  if (req.internal_only)  params.set('internal_only',  'true');
  if (req.external_only)  params.set('external_only',  'true');
  if (req.page)           params.set('page',            String(req.page));
  if (req.page_size)      params.set('page_size',       String(req.page_size));

  const response = await apiClient.get(`/unique-ips-detail?${params.toString()}`);
  return response.data;
}
