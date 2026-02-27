// components/PacketCaptureTable.tsx

import React from 'react';
import type { PacketCapture, ProtocolStatus } from '../types';

interface PacketCaptureTableProps {
  captures: PacketCapture[];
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

export const PacketCaptureTable: React.FC<PacketCaptureTableProps> = ({ captures }) => {
  const formatTimestamp = (timestamp: string): string => {
    const date = new Date(timestamp);
    const ms = date.getMilliseconds().toString().padStart(3, '0');
    return date.toLocaleTimeString('en-US', {
      hour12: false,
      hour: '2-digit',
      minute: '2-digit',
      second: '2-digit',
    }) + '.' + ms;
  };

  const formatBytes = (bytes: number): string => {
    if (bytes >= 1024 * 1024) {
      return `${(bytes / (1024 * 1024)).toFixed(2)} MB`;
    }
    if (bytes >= 1024) {
      return `${(bytes / 1024).toFixed(2)} KB`;
    }
    return `${bytes} bytes`;
  };

  return (
    <div className="table-card">
      <h3>🔍 Packet Capture Analysis</h3>
      <div style={{ marginBottom: '15px' }}>
        <button className="filter-btn primary">🔥 New Capture</button>
        <button className="filter-btn">📤 Export PCAP</button>
      </div>
      <div className="table-container">
        <table>
          <thead>
            <tr>
              <th>Timestamp</th>
              <th>Source</th>
              <th>Destination</th>
              <th>Protocol</th>
              <th>App Protocol</th>
              <th>Size</th>
              <th>Flags</th>
              <th>Status</th>
              <th>Action</th>
            </tr>
          </thead>
          <tbody>
            {captures.slice(0, 50).map((capture) => (
              <tr key={capture.id}>
                <td className="timestamp-cell">{formatTimestamp(capture.timestamp)}</td>
                <td>
                  <code className="ip-address">
                    {capture.sourceIp}:{capture.sourcePort}
                  </code>
                </td>
                <td>
                  <code className="ip-address">
                    {capture.destIp}:{capture.destPort}
                  </code>
                </td>
                <td>
                  <span className="protocol-badge small">{capture.protocol}</span>
                </td>
                <td>{capture.appProtocol || '-'}</td>
                <td>{formatBytes(capture.size)}</td>
                <td className="flags-cell">{capture.flagsString}</td>
                <td>
                  <span className={getStatusClass(capture.status)}>●</span>
                </td>
                <td>
                  <button className="action-btn">Inspect</button>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
};
