import { FlowAnalysisData, FlowAnalysisFilters } from '../flow-types';

const API_BASE = '/api';

export const flowAnalysisApi = {
  getFlowAnalysis: async (filters: FlowAnalysisFilters): Promise<FlowAnalysisData> => {
    const params = new URLSearchParams();
    if (filters.timeRange) params.append('timeRange', filters.timeRange);
    if (filters.flowFilter) params.append('filter', filters.flowFilter);
    
    const response = await fetch(`${API_BASE}/flow-analysis?${params}`);
    if (!response.ok) throw new Error('Failed to fetch flow analysis data');
    return response.json();
  },
};
