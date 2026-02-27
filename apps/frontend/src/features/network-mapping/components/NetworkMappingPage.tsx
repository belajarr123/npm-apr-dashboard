import React, { useState } from 'react';
import { useNetworkMapping } from '../hooks/useNetworkMapping';
import { MappingStatsGrid } from './MappingStatsGrid';
import { NetworkVisualization } from './NetworkVisualization';
import { DevicesTable } from './DevicesTable';
import { DiscoveryScansTable } from './DiscoveryScansTable';
import { DeviceCharts } from './DeviceCharts';

export const NetworkMappingPage: React.FC = () => {
  const [deviceTypeFilter, _setDeviceTypeFilter] = useState<string>('all');
  const [statusFilter, _setStatusFilter] = useState<string>('all');
  
  const { data, loading, error } = useNetworkMapping({
    deviceType: deviceTypeFilter,
    status: statusFilter,
  });

  const formatLastUpdate = (timestamp: string): string => {
    const date = new Date(timestamp);
    const options: Intl.DateTimeFormatOptions = {
      day: '2-digit',
      month: 'short',
      year: 'numeric',
      hour: '2-digit',
      minute: '2-digit',
      second: '2-digit',
      timeZone: 'Asia/Jakarta',
      hour12: false,
    };
    return date.toLocaleString('en-GB', options).replace(',', ',');
  };

  if (loading && !data) {
    return (
      <div className="page-container">
        <div style={{ textAlign: 'center', padding: '50px' }}>
          <div className="loading-spinner"></div>
          <p style={{ color: 'var(--text-secondary)', marginTop: '20px' }}>Loading network mapping data...</p>
        </div>
      </div>
    );
  }

  if (error) {
    return (
      <div className="page-container">
        <div style={{ textAlign: 'center', padding: '50px' }}>
          <p style={{ color: '#ff0066', fontSize: '1.2rem' }}>❌ Error loading data</p>
          <p style={{ color: 'var(--text-secondary)' }}>{error}</p>
        </div>
      </div>
    );
  }

  if (!data) return null;

  return (
    <div className="page-container">
      {/* Header */}
      <div className="page-header">
        <div>
          <h2 style={{
            fontFamily: "'Rajdhani', sans-serif",
            fontSize: '2.5rem',
            marginBottom: '10px',
            background: 'linear-gradient(135deg, #00ff88, #00ffff)',
            WebkitBackgroundClip: 'text',
            WebkitTextFillColor: 'transparent',
          }}>
            Network Mapping & Visualization
          </h2>
          <p style={{ color: 'var(--text-secondary)', marginBottom: '10px', fontSize: '1.1rem' }}>
            Discover and map your complete network topology
          </p>
          <span className="last-update">
            ⏱️ Last Update: {formatLastUpdate(data.lastUpdate)} WIB
          </span>
        </div>
      </div>

      {/* Stats Grid */}
      <MappingStatsGrid stats={data.stats} />

      {/* Network Visualization */}
      <NetworkVisualization graph={data.networkGraph} />

      {/* Discovery Scans */}
      <DiscoveryScansTable scans={data.discoveryScans} />

      {/* Device Distribution Charts */}
      <DeviceCharts 
        devicesByType={data.devicesByType}
        devicesBySegment={data.devicesBySegment}
      />

      {/* Devices Table */}
      <DevicesTable devices={data.devices.slice(0, 10)} />
    </div>
  );
};
