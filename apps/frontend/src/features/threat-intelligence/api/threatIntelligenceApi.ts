import { ThreatIntelligenceData } from '../threat-intelligence-types';

const API_BASE = '/api';

export const threatIntelligenceApi = {
  getThreatIntelligence: async (): Promise<ThreatIntelligenceData> => {
    const response = await fetch(`${API_BASE}/threat-intelligence`);
    if (!response.ok) throw new Error('Failed to fetch threat intelligence data');
    return response.json();
  },
};
