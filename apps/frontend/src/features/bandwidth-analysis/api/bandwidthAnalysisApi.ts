import { apiClient } from '../../../lib/apiClient';
import type { BandwidthAnalysisData, TimeRange } from '../bandwidth-analysis-types';

export const bandwidthApi = {
  getBandwidthAnalysis: async (timeRange: TimeRange): Promise<BandwidthAnalysisData> => {
    const response = await apiClient.get<BandwidthAnalysisData>(
      `/bandwidth-analysis?timeRange=${timeRange}`
    );
    return response.data;
  },
};
