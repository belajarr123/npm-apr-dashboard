import { apiClient } from '@/lib/apiClient';
import type { SessionAnalysisData, SessionFilters } from '../types';

export const sessionAnalysisApi = {
  getSessionAnalysis: async (filters?: SessionFilters): Promise<SessionAnalysisData> => {
    const params = new URLSearchParams();
    if (filters?.protocol && filters.protocol !== 'all') params.append('protocol', filters.protocol);
    if (filters?.state && filters.state !== 'all') params.append('state', filters.state);
    if (filters?.search) params.append('search', filters.search);

    const url = `/session-analysis${params.toString() ? `?${params}` : ''}`;
    const response = await apiClient.get<SessionAnalysisData>(url);
    return response.data;
  },
};