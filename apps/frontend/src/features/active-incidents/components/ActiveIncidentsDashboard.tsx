import React from 'react';
import { useActiveIncidents } from '../hooks/useActiveIncidents';
import { IncidentStatsGrid } from './IncidentStatsGrid';
import { IncidentTimelineChart } from './IncidentTimelineChart';
import { ActiveIncidentsTable } from './ActiveIncidentsTable';
import { IncidentCategoriesChart } from './IncidentCategoriesChart';
import { TeamPerformanceTable } from './TeamPerformanceTable';
import { SLAComplianceGrid } from './SLAComplianceGrid';

export const ActiveIncidentsDashboard: React.FC = () => {
  const {
    stats,
    timeline,
    incidents,
    categories,
    team,
    slaCompliance,
    loading,
    error,
    filterBySeverity,
    filterByStatus,
    searchIncidents,
    currentFilter,
  } = useActiveIncidents();

  const handleFilterChange = (filter: string, value: string) => {
    if (filter === 'all') {
      filterBySeverity('all');
      filterByStatus('all');
    } else if (filter === 'severity') {
      filterBySeverity(value);
    } else if (filter === 'status') {
      filterByStatus(value);
    }
  };

  if (loading && !stats) {
    return (
      <div style={{ textAlign: 'center', padding: '40px', color: '#00ffff' }}>
        <div style={{ fontSize: '1.5rem', marginBottom: '10px' }}>🚨</div>
        <div>Loading active incidents dashboard...</div>
      </div>
    );
  }

  if (error) {
    return (
      <div
        style={{
          textAlign: 'center',
          padding: '40px',
          color: '#ff0066',
          background: 'rgba(255, 0, 102, 0.1)',
          borderRadius: '12px',
          margin: '20px',
          border: '1px solid #ff0066',
        }}
      >
        <div style={{ fontSize: '1.5rem', marginBottom: '10px' }}>❌</div>
        <div>Error: {error}</div>
        <div style={{ fontSize: '0.9rem', marginTop: '10px', color: '#8891a3' }}>
          Please check your API connection and ensure the backend is running
        </div>
      </div>
    );
  }

  return (
    <div className="incidents-dashboard">
      <IncidentStatsGrid stats={stats} />

      <IncidentTimelineChart data={timeline} />

      <ActiveIncidentsTable
        incidents={incidents}
        onFilterChange={handleFilterChange}
        onSearch={searchIncidents}
        currentFilter={currentFilter}
      />

      <div className="chart-grid">
        <IncidentCategoriesChart data={categories} />
        <TeamPerformanceTable team={team} />
      </div>

      <SLAComplianceGrid slaData={slaCompliance} />
    </div>
  );
};
