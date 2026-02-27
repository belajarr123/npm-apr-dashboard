import React from 'react';
import type { InterfaceStat } from '../bandwidth-analysis-types';

interface Props {
  interfaces: InterfaceStat[];
}

function formatBytes(bytes: number): string {
  if (bytes >= 1_073_741_824) return `${(bytes / 1_073_741_824).toFixed(1)} GB`;
  if (bytes >= 1_048_576)     return `${(bytes / 1_048_576).toFixed(1)} MB`;
  return `${(bytes / 1024).toFixed(1)} KB`;
}

const InterfaceTable: React.FC<Props> = ({ interfaces }) => {
  const cardStyle: React.CSSProperties = {
    background: 'rgba(20, 30, 60, 0.6)',
    border: '1px solid rgba(0, 255, 255, 0.2)',
    borderRadius: '12px',
    padding: '20px',
    marginBottom: '20px',
    overflowX: 'auto',
  };

  const thStyle: React.CSSProperties = {
    padding: '12px 16px',
    fontSize: '0.8rem',
    color: '#8891a3',
    background: 'rgba(0, 240, 255, 0.05)',
    fontWeight: 600,
    textAlign: 'left',
    borderBottom: '1px solid rgba(0, 255, 255, 0.15)',
    textTransform: 'uppercase',
    letterSpacing: '0.5px',
    whiteSpace: 'nowrap',
  };

  const tdStyle: React.CSSProperties = {
    padding: '14px 16px',
    fontSize: '0.9rem',
    color: '#e8edf4',
    borderBottom: '1px solid rgba(0, 255, 255, 0.07)',
    whiteSpace: 'nowrap',
  };

  const getBarColor = (pct: number) => {
    if (pct >= 80) return '#ff0066';
    if (pct >= 60) return '#ffaa00';
    return '#00ffff';
  };

  return (
    <div style={cardStyle}>
      <h3 style={{ fontSize: '1.1rem', fontWeight: 600, marginBottom: '18px', color: '#e8edf4' }}>
        🔌 Network Interface Statistics
      </h3>

      <table style={{ width: '100%', borderCollapse: 'collapse', minWidth: '780px' }}>
        <thead>
          <tr>
            <th style={thStyle}>Interface</th>
            <th style={thStyle}>Status</th>
            <th style={thStyle}>Current Usage</th>
            <th style={thStyle}>In Traffic</th>
            <th style={thStyle}>Out Traffic</th>
            <th style={thStyle}>Utilization</th>
            <th style={thStyle}>Errors</th>
          </tr>
        </thead>
        <tbody>
          {interfaces.map((iface) => (
            <tr key={iface.name} style={{ transition: 'background 0.2s' }}>
              {/* Interface name */}
              <td style={tdStyle}>
                <span style={{ fontWeight: 700, color: '#e8edf4', fontFamily: "'JetBrains Mono', monospace", fontSize: '0.85rem' }}>
                  {iface.name}
                </span>
                <span style={{ color: '#8891a3', fontSize: '0.8rem', marginLeft: '8px' }}>({iface.label})</span>
              </td>

              {/* Status */}
              <td style={tdStyle}>
                <span style={{
                  display: 'inline-flex',
                  alignItems: 'center',
                  gap: '6px',
                  padding: '4px 10px',
                  borderRadius: '20px',
                  fontSize: '0.8rem',
                  fontWeight: 600,
                  background: iface.status === 'up' ? 'rgba(34, 197, 94, 0.15)' : 'rgba(255, 0, 102, 0.15)',
                  color: iface.status === 'up' ? '#22c55e' : '#ff0066',
                  border: `1px solid ${iface.status === 'up' ? 'rgba(34,197,94,0.3)' : 'rgba(255,0,102,0.3)'}`,
                }}>
                  <span style={{
                    width: '6px', height: '6px', borderRadius: '50%',
                    background: iface.status === 'up' ? '#22c55e' : '#ff0066',
                    boxShadow: `0 0 4px ${iface.status === 'up' ? '#22c55e' : '#ff0066'}`,
                  }} />
                  {iface.status === 'up' ? 'Up' : 'Down'}
                </span>
              </td>

              {/* Current Mbps */}
              <td style={{ ...tdStyle, fontFamily: "'JetBrains Mono', monospace", fontSize: '0.85rem', color: '#00ffff' }}>
                {iface.currentMbps} Mbps
              </td>

              {/* In Traffic */}
              <td style={{ ...tdStyle, fontFamily: "'JetBrains Mono', monospace", fontSize: '0.85rem' }}>
                {formatBytes(iface.inTrafficBytes)}
              </td>

              {/* Out Traffic */}
              <td style={{ ...tdStyle, fontFamily: "'JetBrains Mono', monospace", fontSize: '0.85rem' }}>
                {formatBytes(iface.outTrafficBytes)}
              </td>

              {/* Utilization with mini progress bar */}
              <td style={tdStyle}>
                <div style={{ display: 'flex', alignItems: 'center', gap: '10px' }}>
                  <div style={{
                    width: '90px',
                    height: '6px',
                    background: 'rgba(255, 255, 255, 0.1)',
                    borderRadius: '3px',
                    overflow: 'hidden',
                  }}>
                    <div style={{
                      width: `${Math.min(iface.utilizationPct, 100)}%`,
                      height: '100%',
                      background: getBarColor(iface.utilizationPct),
                      borderRadius: '3px',
                      transition: 'width 0.5s ease',
                    }} />
                  </div>
                  <span style={{ fontSize: '0.85rem', color: '#e8edf4', fontFamily: "'JetBrains Mono', monospace" }}>
                    {iface.utilizationPct}%
                  </span>
                </div>
              </td>

              {/* Error Rate */}
              <td style={{
                ...tdStyle,
                fontFamily: "'JetBrains Mono', monospace",
                fontSize: '0.85rem',
                color: iface.status === 'down' ? '#8891a3' : (iface.errorRate > 0.1 ? '#ffaa00' : '#4ade80'),
              }}>
                {iface.status === 'down' ? 'N/A' : `${iface.errorRate}%`}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
};

export default InterfaceTable;
