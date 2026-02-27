import React from 'react';
import { ActiveIncidentsDashboard } from './ActiveIncidentsDashboard';

export const ActiveIncidentsPage: React.FC = () => {
  const lastUpdate = new Date().toLocaleString('en-GB', {
    day: '2-digit',
    month: 'short',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
    timeZone: 'Asia/Jakarta',
  }) + ' WIB';

  return (
    <div className="incidents-page">
      <div className="page-header">
        <h2>Active Incidents Dashboard</h2>
        <p className="subtitle">
          Real-time monitoring and management of active security incidents
        </p>
        <span className="last-update">⏱️ Last Update: {lastUpdate}</span>
      </div>
      <ActiveIncidentsDashboard />
    </div>
  );
};
