import React from 'react';
import { ProtocolDetail } from '../protocol-distribution-types';

interface ProtocolDetailsTableProps {
  details: ProtocolDetail[];
}

export const ProtocolDetailsTable: React.FC<ProtocolDetailsTableProps> = ({ details }) => {
  const formatBytes = (bytes: number): string => {
    if (bytes >= 1000000000) return `${(bytes / 1000000000).toFixed(0)} GB`;
    if (bytes >= 1000000) return `${(bytes / 1000000).toFixed(0)} MB`;
    return `${bytes} B`;
  };

  const formatNumber = (num: number): string => {
    if (num >= 1000000) return `${(num / 1000000).toFixed(0)}M`;
    if (num >= 1000) return `${(num / 1000).toFixed(0)}K`;
    return num.toLocaleString();
  };

  return (
    <div className="table-card">
      <h3>🔍 Protocol Usage Details</h3>
      <table>
        <thead>
          <tr>
            <th>Protocol</th>
            <th>Layer</th>
            <th>Traffic Volume</th>
            <th>Packets</th>
            <th>Connections</th>
            <th>% of Total</th>
            <th>Avg Packet Size</th>
            <th>Status</th>
          </tr>
        </thead>
        <tbody>
          {details.map((detail, idx) => (
            <tr key={idx}>
              <td><strong>{detail.protocol}</strong></td>
              <td>{detail.layer}</td>
              <td>{formatBytes(detail.trafficVolume)}</td>
              <td>{formatNumber(detail.packets)}</td>
              <td>{detail.connections > 0 ? formatNumber(detail.connections) : 'N/A'}</td>
              <td>
                <div className="protocol-bar">
                  <div className="protocol-fill" style={{ width: `${detail.trafficPercent}%` }}></div>
                </div>
                <span>{detail.trafficPercent}%</span>
              </td>
              <td>{detail.avgPacketSize.toLocaleString()} bytes</td>
              <td>
                <span className={`status-${detail.status.toLowerCase()}`}>
                  {detail.status}
                </span>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
};
