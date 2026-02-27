import { RiskAssessmentData, RiskStats, Risk } from '../risk-assessment-types';

const API_BASE_URL = 'http://localhost:8080/api/risk-assessment';

export const riskAssessmentApi = {
  getAllData: async (): Promise<RiskAssessmentData> => {
    const response = await fetch(API_BASE_URL);
    if (!response.ok) throw new Error('Failed to fetch risk assessment data');
    return response.json();
  },

  getStats: async (): Promise<RiskStats> => {
    const response = await fetch(`${API_BASE_URL}/stats`);
    if (!response.ok) throw new Error('Failed to fetch stats');
    return response.json();
  },

  getTopRisks: async (limit: number = 20, severity?: string, category?: string): Promise<Risk[]> => {
    const params = new URLSearchParams();
    params.append('limit', limit.toString());
    if (severity) params.append('severity', severity);
    if (category) params.append('category', category);
    
    const response = await fetch(`${API_BASE_URL}/top-risks?${params}`);
    if (!response.ok) throw new Error('Failed to fetch risks');
    return response.json();
  },

  searchRisks: async (query: string, limit: number = 50): Promise<Risk[]> => {
    const response = await fetch(`${API_BASE_URL}/search?q=${encodeURIComponent(query)}&limit=${limit}`);
    if (!response.ok) throw new Error('Failed to search risks');
    return response.json();
  },
};
