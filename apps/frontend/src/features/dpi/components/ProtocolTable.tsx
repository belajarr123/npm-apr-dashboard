// components/ProtocolTable.tsx

import React from 'react';
import type { ProtocolAnalysis, ProtocolStatus } from '../types';

interface ProtocolTableProps {
  protocols: ProtocolAnalysis[];
}

const getStatusClass = (status: ProtocolStatus): string => {
  const classes: Record<ProtocolStatus, string> = {
    normal: 'proto-normal',
    suspicious: 'proto-suspicious',
    malicious: 'proto-malicious',
    blocked: 'proto-blocked',
  };
  return classes[status] || 'proto-normal';
};

const getStatusLabel = (status: ProtocolStatus): string => {
  return status.charAt(0).toUpperCase() + status.slice(1);
};

const getProtocolBadgeClass = (protocol: string): string => {
  const protocolLower = protocol.toLowerCase();
  if (protocolLower.includes('http')) return 'protocol-badge http';
  if (protocolLower.includes('dns')) return 'protocol-badge dns';
  if (protocolLower.includes('ssh')) return 'protocol-badge ssh';
  if (protocolLower.includes('tcp')) return 'protocol-badge tcp';
  if (protocolLower.includes('udp')) return 'protocol-badge udp';
  return 'protocol-badge default';
};

export const ProtocolTable: React.FC<ProtocolTableProps> = ({ protocols }) => {
  const formatNumber = (num: number): string => {
    return num.toLocaleString();
  };

  return (
    <div className="table-card">
      <h3>📊 Protocol Analysis</h3>
      <div className="table-container">
        <table>
          <thead>
            <tr>
              <th>Protocol</th>
              <th>Packets</th>
              <th>Bytes</th>
              <th>% Traffic</th>
              <th>Avg Size</th>
              <th>Flows</th>
              <th>Status</th>
              <th>Action</th>
            </tr>
          </thead>
          <tbody>
            {protocols.slice(0, 15).map((proto) => (
              <tr key={proto.protocol}>
                <td>
                  <span className={getProtocolBadgeClass(proto.protocol)}>
                    {proto.protocol}
                  </span>
                </td>
                <td>{formatNumber(proto.packetCount)}</td>
                <td>{proto.bytesHuman}</td>
                <td>{proto.trafficPercent.toFixed(1)}%</td>
                <td>{formatNumber(proto.avgPacketSize)} bytes</td>
                <td>{formatNumber(proto.uniqueFlows)}</td>
                <td>
                  <span className={getStatusClass(proto.status)}>
                    {getStatusLabel(proto.status)}
                  </span>
                </td>
                <td>
                  <button className="action-btn">
                    {proto.status === 'suspicious' || proto.status === 'malicious'
                      ? 'Investigate'
                      : 'Details'}
                  </button>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
};
