import React, { useState } from 'react';
import type { Asset } from '../types';

interface AssetTableProps {
  assets: Asset[];
}

export const AssetTable: React.FC<AssetTableProps> = ({ assets }) => {
  const [searchTerm, setSearchTerm] = useState('');

  const filteredAssets = assets.filter((asset) => {
    if (!searchTerm) return true;
    const search = searchTerm.toLowerCase();
    return (
      asset.ipAddress.toLowerCase().includes(search) ||
      asset.hostname.toLowerCase().includes(search) ||
      asset.macAddress.toLowerCase().includes(search)
    );
  });

  const formatBytes = (bytes: number): string => {
    if (bytes === 0) return '0 B';
    const k = 1024;
    const sizes = ['B', 'KB', 'MB', 'GB', 'TB'];
    const i = Math.floor(Math.log(bytes) / Math.log(k));
    return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i];
  };

  const formatDate = (dateString: string): string => {
    const date = new Date(dateString);
    return date.toLocaleString('id-ID', {
      day: '2-digit',
      month: 'short',
      year: 'numeric',
      hour: '2-digit',
      minute: '2-digit',
    });
  };

  const getAssetTypeStyle = (type: string): string => {
    const styles: { [key: string]: string } = {
      server: 'asset-type server',
      workstation: 'asset-type workstation',
      router: 'asset-type router',
      switch: 'asset-type switch',
      firewall: 'asset-type firewall',
      iot: 'asset-type iot',
      printer: 'asset-type printer',
      mobile: 'asset-type mobile',
      other: 'asset-type other',
    };
    return styles[type] || 'asset-type other';
  };

  const getCriticalityStyle = (criticality: string): string => {
    const styles: { [key: string]: string } = {
      high: 'crit-high',
      medium: 'crit-medium',
      low: 'crit-low',
    };
    return styles[criticality] || 'crit-low';
  };

  const getStatusStyle = (status: string): string => {
    const styles: { [key: string]: string } = {
      online: 'status-online',
      offline: 'status-offline',
      unknown: 'status-unknown',
    };
    return styles[status] || 'status-unknown';
  };

  return (
    <div className="table-card">
      <h3>📋 Asset Inventory</h3>
      <div style={{ marginBottom: '15px', display: 'flex', gap: '10px' }}>
        <input
          type="text"
          placeholder="Search assets by IP, hostname, or MAC..."
          value={searchTerm}
          onChange={(e) => setSearchTerm(e.target.value)}
          style={{
            flex: 1,
            padding: '8px 12px',
            background: 'var(--bg-tertiary)',
            border: '1px solid var(--border-color)',
            borderRadius: '6px',
            color: 'var(--text-primary)',
          }}
        />
      </div>
      <div style={{ overflowX: 'auto' }}>
        <table>
          <thead>
            <tr>
              <th>IP Address</th>
              <th>Hostname</th>
              <th>Type</th>
              <th>MAC Address</th>
              <th>Criticality</th>
              <th>Status</th>
              <th>Traffic</th>
              <th>Connections</th>
              <th>Last Seen</th>
            </tr>
          </thead>
          <tbody>
            {filteredAssets.length === 0 ? (
              <tr>
                <td colSpan={9} style={{ textAlign: 'center', padding: '20px' }}>
                  No assets found
                </td>
              </tr>
            ) : (
              filteredAssets.map((asset) => (
                <tr key={asset.id}>
                  <td>
                    <code>{asset.ipAddress}</code>
                  </td>
                  <td>
                    <strong>{asset.hostname}</strong>
                  </td>
                  <td>
                    <span className={getAssetTypeStyle(asset.assetType)}>
                      {asset.assetType}
                    </span>
                  </td>
                  <td>
                    <code style={{ fontSize: '0.85rem' }}>{asset.macAddress}</code>
                  </td>
                  <td>
                    <span className={getCriticalityStyle(asset.criticality)}>
                      {asset.criticality}
                    </span>
                  </td>
                  <td>
                    <span className={getStatusStyle(asset.status)}>
                      {asset.status}
                    </span>
                  </td>
                  <td>
                    <div style={{ fontSize: '0.85rem' }}>
                      <div>↑ {formatBytes(asset.bytesSent)}</div>
                      <div>↓ {formatBytes(asset.bytesReceived)}</div>
                    </div>
                  </td>
                  <td>{asset.connectionCount.toLocaleString()}</td>
                  <td style={{ fontSize: '0.85rem' }}>
                    {formatDate(asset.lastSeen)}
                  </td>
                </tr>
              ))
            )}
          </tbody>
        </table>
      </div>
    </div>
  );
};
