import { apiClient } from '../../../lib/apiClient';
import { ThreatTimelineData, ThreatTimelineFilters } from '../types';

export const threatTimelineApi = {
  getThreatTimeline: async (filters?: ThreatTimelineFilters): Promise<ThreatTimelineData> => {
    const params = new URLSearchParams();

    if (filters?.timeRange) {
      params.append('timeRange', filters.timeRange);
    }

    const queryString = params.toString();
    const url = `/threat-timeline${queryString ? `?${queryString}` : ''}`;

    const response = await apiClient.get<ThreatTimelineData>(url);
    return response.data;
  },
};