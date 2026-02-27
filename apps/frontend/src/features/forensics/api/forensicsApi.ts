import { ForensicsData, ForensicsFilters } from '../forensics-types';

export const forensicsApi = {
  getForensicsData: async (filters?: ForensicsFilters): Promise<ForensicsData> => {
    const params = new URLSearchParams();
    
    if (filters?.timeRange) {
      params.append('timeRange', filters.timeRange);
    }
    
    if (filters?.caseId) {
      params.append('caseId', filters.caseId);
    }
    
    if (filters?.evidenceId) {
      params.append('evidenceId', filters.evidenceId);
    }

    const response = await fetch(`/api/forensics?${params.toString()}`);
    
    if (!response.ok) {
      throw new Error(`HTTP error! status: ${response.status}`);
    }
    
    return response.json();
  },
};
