// components/DPIDashboard.tsx

import React from 'react';
import type { DPIData } from '../types';
import { DPIStatsGrid } from './DPIStatsGrid';
import { ProtocolTable } from './ProtocolTable';
import { PacketCaptureTable } from './PacketCaptureTable';
import { DPICharts } from './DPICharts';

interface DPIDashboardProps {
  data: DPIData;
}

export const DPIDashboard: React.FC<DPIDashboardProps> = ({ data }) => {
  const formatLastUpdate = (timestamp: string): string => {
    const date = new Date(timestamp);
    return date.toLocaleString('en-US', {
      day: '2-digit',
      month: 'short',
      year: 'numeric',
      hour: '2-digit',
      minute: '2-digit',
      second: '2-digit',
      hour12: false,
    });
  };

  return (
    <div className="dpi-dashboard">
      <div className="dashboard-header">
        <div>
          <h2 style={{
            fontFamily: "'Rajdhani', sans-serif",
            fontSize: '2.5rem',
            marginBottom: '10px',
            background: 'linear-gradient(135deg, #00ffff, #aa00ff)',
            WebkitBackgroundClip: 'text',
            WebkitTextFillColor: 'transparent',
          }}>
            Deep Packet Inspection (DPI)
          </h2>
          <p style={{
            color: 'var(--text-secondary)',
            marginBottom: '10px',
            fontSize: '1.1rem',
          }}>
            Advanced packet-level analysis and protocol inspection
          </p>
          <span className="last-update">
            ⏱️ Last Update: {formatLastUpdate(data.lastUpdate)}
          </span>
        </div>
      </div>

      <DPIStatsGrid stats={data.stats} />

      <ProtocolTable protocols={data.protocolAnalysis} />

      <DPICharts timeline={data.timeline} protocols={data.protocolAnalysis} />

      <PacketCaptureTable captures={data.packetCaptures} />
    </div>
  );
};
