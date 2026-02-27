import React, { useState } from 'react';
import { useAssetInventory } from '../hooks/useAssetInventory';
import { AssetStatsGrid } from './AssetStatsGrid';
import { AssetTable } from './AssetTable';
import { AssetCharts } from './AssetCharts';
import { TopCommunicatorsTable } from './TopCommunicatorsTable';
import { RecentActivityTable } from './RecentActivityTable';
import { SkeletonLoader } from '@/shared/ui/SkeletonLoader';
import type { AssetFilters } from '../types';

export const AssetInventoryDashboard: React.FC = () => {
  const [filters, setFilters] = useState<AssetFilters>({
    assetType: 'all',
    criticality: 'all',
    status: 'all',
    search: '',
  });

  const { data, loading, error } = useAssetInventory(filters);

  const formatLastUpdate = (dateString: string): string => {
    const date = new Date(dateString);
    return date.toLocaleString('id-ID', {
      day: '2-digit',
      month: 'short',
      year: 'numeric',
      hour: '2-digit',
      minute: '2-digit',
      second: '2-digit',
    });
  };

  if (loading && !data) {
    return (
      <div className="dashboard-container">
        <SkeletonLoader type="dashboard" />
      </div>
    );
  }

  if (error) {
    return (
      <div className="dashboard-container">
        <div
          style={{
            padding: '40px',
            textAlign: 'center',
            background: 'var(--bg-secondary)',
            borderRadius: '12px',
            border: '1px solid var(--border-color)',
          }}
        >
          <span style={{ fontSize: '48px' }}>⚠️</span>
          <h3 style={{ marginTop: '16px', color: 'var(--text-primary)' }}>
            Error Loading Data
          </h3>
          <p style={{ color: 'var(--text-secondary)', marginTop: '8px' }}>
            {error.message}
          </p>
        </div>
      </div>
    );
  }

  if (!data) {
    return null;
  }

  return (
    <div className="dashboard-container">
      {/* Header */}
      <div style={{ marginBottom: '24px' }}>
        <h2
          style={{
            fontFamily: "'Rajdhani', sans-serif",
            fontSize: '2.5rem',
            marginBottom: '10px',
            background: 'linear-gradient(135deg, #aa00ff, #ff00aa)',
            WebkitBackgroundClip: 'text',
            WebkitTextFillColor: 'transparent',
          }}
        >
          Asset Inventory Management
        </h2>
        <p
          style={{
            color: 'var(--text-secondary)',
            marginBottom: '10px',
            fontSize: '1.1rem',
          }}
        >
          Complete inventory of all network assets and devices
        </p>
        <span className="last-update">
          ⏱️ Last Update: {formatLastUpdate(data.lastUpdate)} WIB
        </span>
      </div>

      {/* Filters */}
      <div
        style={{
          marginBottom: '24px',
          padding: '16px',
          background: 'var(--bg-secondary)',
          borderRadius: '12px',
          border: '1px solid var(--border-color)',
          display: 'flex',
          gap: '12px',
          flexWrap: 'wrap',
        }}
      >
        <div style={{ flex: '1 1 200px' }}>
          <label
            style={{
              display: 'block',
              marginBottom: '6px',
              fontSize: '0.9rem',
              color: 'var(--text-secondary)',
            }}
          >
            Asset Type
          </label>
          <select
            value={filters.assetType}
            onChange={(e) => setFilters({ ...filters, assetType: e.target.value })}
            style={{
              width: '100%',
              padding: '8px 12px',
              background: 'var(--bg-tertiary)',
              border: '1px solid var(--border-color)',
              borderRadius: '6px',
              color: 'var(--text-primary)',
            }}
          >
            <option value="all">All Types</option>
            <option value="server">Server</option>
            <option value="workstation">Workstation</option>
            <option value="router">Router</option>
            <option value="switch">Switch</option>
            <option value="firewall">Firewall</option>
            <option value="iot">IoT Device</option>
            <option value="printer">Printer</option>
            <option value="mobile">Mobile</option>
            <option value="other">Other</option>
          </select>
        </div>

        <div style={{ flex: '1 1 200px' }}>
          <label
            style={{
              display: 'block',
              marginBottom: '6px',
              fontSize: '0.9rem',
              color: 'var(--text-secondary)',
            }}
          >
            Criticality
          </label>
          <select
            value={filters.criticality}
            onChange={(e) => setFilters({ ...filters, criticality: e.target.value })}
            style={{
              width: '100%',
              padding: '8px 12px',
              background: 'var(--bg-tertiary)',
              border: '1px solid var(--border-color)',
              borderRadius: '6px',
              color: 'var(--text-primary)',
            }}
          >
            <option value="all">All Criticality</option>
            <option value="high">High</option>
            <option value="medium">Medium</option>
            <option value="low">Low</option>
          </select>
        </div>

        <div style={{ flex: '1 1 200px' }}>
          <label
            style={{
              display: 'block',
              marginBottom: '6px',
              fontSize: '0.9rem',
              color: 'var(--text-secondary)',
            }}
          >
            Status
          </label>
          <select
            value={filters.status}
            onChange={(e) => setFilters({ ...filters, status: e.target.value })}
            style={{
              width: '100%',
              padding: '8px 12px',
              background: 'var(--bg-tertiary)',
              border: '1px solid var(--border-color)',
              borderRadius: '6px',
              color: 'var(--text-primary)',
            }}
          >
            <option value="all">All Status</option>
            <option value="online">Online</option>
            <option value="offline">Offline</option>
            <option value="unknown">Unknown</option>
          </select>
        </div>
      </div>

      {/* Stats Grid */}
      <AssetStatsGrid stats={data.stats} />

      {/* Asset Table */}
      <AssetTable assets={data.assets} />

      {/* Charts */}
      <AssetCharts
        assetsByType={data.assetsByType}
        assetsByCriticality={data.assetsByCriticality}
      />

      {/* Top Communicators */}
      <TopCommunicatorsTable topCommunicators={data.topCommunicators} />

      {/* Recent Activity */}
      <RecentActivityTable recentActivity={data.recentActivity} />
    </div>
  );
};
