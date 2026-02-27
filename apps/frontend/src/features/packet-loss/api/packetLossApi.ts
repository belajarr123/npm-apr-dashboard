import { PacketLossData, PacketLossFilters } from '../types';

const API_BASE = '/api';

export const packetLossApi = {
  getPacketLoss: async (filters: PacketLossFilters): Promise<PacketLossData> => {
    const params = new URLSearchParams();
    if (filters.timeRange) params.append('timeRange', filters.timeRange);
    
    const response = await fetch(`${API_BASE}/packet-loss?${params}`);
    if (!response.ok) throw new Error('Failed to fetch packet loss data');
    return response.json();
  },
};
