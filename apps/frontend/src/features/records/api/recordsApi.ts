// frontend/records/api/recordsApi.ts

import { apiClient } from '@/lib/apiClient';
import type {
  RecordsRequest,
  RecordsResponse,
  AvailableFieldsResponse,
} from '../types';

/**
 * POST /api/records
 * Fetch paginated records from OpenSearch with filters + query
 */
export async function getRecords(req: RecordsRequest): Promise<RecordsResponse> {
  const response = await apiClient.post<RecordsResponse>('/records', req);
  return response.data;
}

/**
 * GET /api/records/fields
 * Fetch available fields for filter builder + column picker
 */
export async function getAvailableFields(): Promise<AvailableFieldsResponse> {
  const response = await apiClient.get<AvailableFieldsResponse>('/records/fields');
  return response.data;
}
