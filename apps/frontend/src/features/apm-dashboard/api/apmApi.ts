import { APMDashboard } from '../apm-types';

const API_BASE = '/api';

export const apmApi = {
  getDashboard: async (): Promise<APMDashboard> => {
    const response = await fetch(`${API_BASE}/apm-dashboard`);
    if (!response.ok) throw new Error('Failed to fetch APM dashboard');
    return response.json();
  },
};
