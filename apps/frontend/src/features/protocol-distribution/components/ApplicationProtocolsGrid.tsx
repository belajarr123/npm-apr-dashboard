import React from 'react';
import { ApplicationProtocol } from '../protocol-distribution-types';

interface ApplicationProtocolsGridProps {
  protocols: ApplicationProtocol[];
}

export const ApplicationProtocolsGrid: React.FC<ApplicationProtocolsGridProps> = ({ protocols }) => {
  const formatBytes = (bytes: number): string => {
    if (bytes >= 1000000000) return `${(bytes / 1000000000).toFixed(0)} GB`;
    if (bytes >= 1000000) return `${(bytes / 1000000).toFixed(0)} MB`;
    return `${bytes} B`;
  };

  return (
    <div className="table-card">
      <h3>📱 Application Layer Protocols</h3>
      <div className="app-protocol-grid">
        {protocols.map((protocol, idx) => (
          <div key={idx} className="app-protocol-card">
            <div className="app-icon">{protocol.icon}</div>
            <div className="app-name">{protocol.name}</div>
            <div className="app-port">{protocol.port}</div>
            <div className="app-traffic">{formatBytes(protocol.trafficVolume)}</div>
            <div className="app-percent">{protocol.trafficPercent}%</div>
            <div className={`app-status ${protocol.encrypted ? 'encrypted' : 'plain'}`}>
              {protocol.encrypted ? 'Encrypted' : 'Plain Text'}
            </div>
          </div>
        ))}
      </div>
    </div>
  );
};
