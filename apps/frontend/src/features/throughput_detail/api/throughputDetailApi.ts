// api/throughputDetailApi.ts
import { apiClient } from '@/lib/apiClient';
import type { ThroughputDetailRequest, ThroughputDetailResponse } from '../types';

export async function getThroughputDetail(req: ThroughputDetailRequest): Promise<ThroughputDetailResponse> {
  const params = new URLSearchParams();

  if (req.time_range)                    params.set('time_range',     req.time_range);
  if (req.search)                        params.set('search',          req.search);
  if (req.interface)                     params.set('interface',       req.interface);
  if (req.protocol)                      params.set('protocol',        req.protocol);
  if (req.direction)                     params.set('direction',       req.direction);
  if (req.threshold_mbps && req.threshold_mbps > 0)
                                         params.set('threshold_mbps',  String(req.threshold_mbps));
  if (req.page)                          params.set('page',            String(req.page));
  if (req.page_size)                     params.set('page_size',       String(req.page_size));

  const response = await apiClient.get(`/throughput-detail?${params.toString()}`);
  return response.data;
}
