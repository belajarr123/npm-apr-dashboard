import { apiClient } from '@/lib/apiClient';
import type { OverviewResponse } from '../types';

export async function getOverviewData(): Promise<OverviewResponse> {
  const response = await apiClient.get('/overview-data'); // baseURL sudah /api → request ke /api/overview-data
  return response.data;
}