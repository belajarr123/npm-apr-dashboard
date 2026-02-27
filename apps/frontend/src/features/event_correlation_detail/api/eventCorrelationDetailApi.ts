// api/eventCorrelationDetailApi.ts
import { apiClient } from '@/lib/apiClient';
import type { CorrelationDetailResponse } from '../types';

export async function getEventCorrelationDetail(correlationID: string): Promise<CorrelationDetailResponse> {
  const response = await apiClient.get(`/event-correlation-detail/${encodeURIComponent(correlationID)}`);
  return response.data;
}
