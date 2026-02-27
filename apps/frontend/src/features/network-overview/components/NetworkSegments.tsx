import React from 'react';
import { NetworkSegment } from '../types';

interface NetworkSegmentsProps {
  segments: NetworkSegment[];
}

/**
 * Map backend status values to CSS class names.
 * Backend returns: "active" | "inactive" | "degraded"
 * CSS expects:     "online" | "offline"  | "warning"
 */
const getSegStatusClass = (status: string): string => {
  switch (status.toLowerCase()) {
    case 'active':
    case 'online':
      return 'online';
    case 'degraded':
    case 'warning':
      return 'warning';
    case 'inactive':
    case 'offline':
      return 'offline';
    default:
      return 'online';
  }
};

const getSegStatusLabel = (status: string): string => {
  switch (status.toLowerCase()) {
    case 'active':
    case 'online':
      return 'Active';
    case 'degraded':
    case 'warning':
      return 'Degraded';
    case 'inactive':
    case 'offline':
      return 'Inactive';
    default:
      return 'Active';
  }
};

/**
 * Color-code usage percentage bar
 */
const getUsageColor = (pct: number): string => {
  if (pct >= 90) return '#ff4444';
  if (pct >= 75) return '#ffaa00';
  return '#00ff88';
};

export const NetworkSegments: React.FC<NetworkSegmentsProps> = ({ segments }) => {
  return (
    <div className="table-card">
      <h3>🌐 Network Segments</h3>
      <div className="segments-grid">
        {segments.map((segment) => (
          <div key={segment.name} className="segment-card">
            <div className="seg-header">
              <span className="seg-icon">{segment.icon}</span>
              <span className="seg-name">{segment.name}</span>
            </div>

            <div className="seg-info">
              <div className="seg-stat">
                <span className="seg-label">Subnet:</span>
                <span className="seg-value">{segment.subnet}</span>
              </div>
              <div className="seg-stat">
                <span className="seg-label">Devices:</span>
                <span className="seg-value">
                  {segment.devices > 0
                    ? segment.devices.toLocaleString()
                    : <span style={{ color: '#8891a3' }}>—</span>}
                </span>
              </div>
              <div className="seg-stat">
                <span className="seg-label">Usage:</span>
                <span className="seg-value" style={{ color: getUsageColor(segment.usagePercent) }}>
                  {segment.usagePercent}%
                </span>
              </div>
            </div>

            {/* Usage bar */}
            <div style={{
              height: '4px',
              background: 'rgba(255,255,255,0.1)',
              borderRadius: '2px',
              margin: '8px 0',
              overflow: 'hidden',
            }}>
              <div style={{
                height: '100%',
                width: `${Math.min(segment.usagePercent, 100)}%`,
                background: getUsageColor(segment.usagePercent),
                borderRadius: '2px',
                transition: 'width 0.5s ease',
              }} />
            </div>

            {/* Fix: map backend "active" → CSS class "online" */}
            <div className={`seg-status ${getSegStatusClass(segment.status)}`}>
              {getSegStatusLabel(segment.status)}
            </div>
          </div>
        ))}
      </div>
    </div>
  );
};
