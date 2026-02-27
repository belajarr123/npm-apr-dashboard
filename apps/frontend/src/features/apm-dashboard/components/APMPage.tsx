import React from 'react';
import { APMDashboard } from './APMDashboard';

export const APMPage: React.FC = () => {
  const formatLastUpdate = (): string => {
    const now = new Date();
    return now.toLocaleString('id-ID', {
      day: '2-digit',
      month: 'short',
      year: 'numeric',
      hour: '2-digit',
      minute: '2-digit',
      second: '2-digit',
      timeZone: 'Asia/Jakarta'
    }) + ' WIB';
  };

  return (
    <div className="apm-page">
      <div className="page-header">
        <h2 style={{
          fontFamily: "'Rajdhani', sans-serif",
          fontSize: '2.5rem',
          marginBottom: '10px',
          background: 'linear-gradient(135deg, #00ff88, #00ffff)',
          WebkitBackgroundClip: 'text',
          WebkitTextFillColor: 'transparent'
        }}>
          Application Performance Monitoring
        </h2>
        <p style={{
          color: 'var(--text-secondary)',
          marginBottom: '10px',
          fontSize: '1.1rem'
        }}>
          Real-time application health, performance metrics, and user experience monitoring
        </p>
        <span className="last-update">⏱️ Last Update: {formatLastUpdate()}</span>
      </div>

      <APMDashboard />
    </div>
  );
};
