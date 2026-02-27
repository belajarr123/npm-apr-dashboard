import { apiClient } from '../../../lib/apiClient';
import { IPReputationData, IPReputationFilters } from '../types';

export const ipReputationApi = {
  getIPReputation: async (filters?: IPReputationFilters): Promise<IPReputationData> => {
    const params = new URLSearchParams();

    if (filters?.reputationScore && filters.reputationScore !== 'all') {
      params.append('reputation_score', filters.reputationScore);
    }

    if (filters?.threatCategory && filters.threatCategory !== 'all') {
      params.append('threat_category', filters.threatCategory);
    }

    if (filters?.country) {
      params.append('country', filters.country);
    }

    if (filters?.minRiskLevel) {
      params.append('min_risk_level', filters.minRiskLevel.toString());
    }

    const queryString = params.toString();
    const url = `/ip-reputation${queryString ? `?${queryString}` : ''}`;
    const response = await apiClient.get<IPReputationData>(url);
    return response.data;
  },
};
