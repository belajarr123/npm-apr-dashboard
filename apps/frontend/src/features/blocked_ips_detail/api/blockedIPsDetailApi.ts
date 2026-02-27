// api/blockedIPsDetailApi.ts
import { apiClient } from '@/lib/apiClient';
import type { BlockedIPRequest, BlockedIPResponse } from '../types';

export async function getBlockedIPsDetail(req: BlockedIPRequest): Promise<BlockedIPResponse> {
  const params = new URLSearchParams();

  if (req.time_range)             params.set('time_range',  req.time_range);
  if (req.search)                 params.set('search',       req.search);
  if (req.source)                 params.set('source',       req.source);
  if (req.expires)                params.set('expires',      req.expires);
  if (req.score_min && req.score_min > 0)
                                  params.set('score_min',    String(req.score_min));
  if (req.country)                params.set('country',      req.country);
  if (req.page)                   params.set('page',         String(req.page));
  if (req.page_size)              params.set('page_size',    String(req.page_size));

  const response = await apiClient.get(`/blocked-ips-detail?${params.toString()}`);
  return response.data;
}
