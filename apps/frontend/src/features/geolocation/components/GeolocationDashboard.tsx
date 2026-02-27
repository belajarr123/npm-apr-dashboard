// components/GeolocationDashboard.tsx

import React from 'react';
import type { GeolocationData } from '../types';
import { GeoStatsGrid } from './GeoStatsGrid';
import { CountryTable } from './CountryTable';
import { RiskCountriesTable } from './RiskCountriesTable';
import { GeoCharts } from './GeoCharts';

interface GeolocationDashboardProps {
  data: GeolocationData;
}

export const GeolocationDashboard: React.FC<GeolocationDashboardProps> = ({ data }) => {
  const formatLastUpdate = (timestamp: string): string => {
    const date = new Date(timestamp);
    return date.toLocaleString('en-US', {
      day: '2-digit',
      month: 'short',
      year: 'numeric',
      hour: '2-digit',
      minute: '2-digit',
      second: '2-digit',
      hour12: false,
    });
  };

  return (
    <div className="geolocation-dashboard">
      <div className="dashboard-header">
        <div>
          <h2 style={{
            fontFamily: "'Rajdhani', sans-serif",
            fontSize: '2.5rem',
            marginBottom: '10px',
            background: 'linear-gradient(135deg, #00ffff, #ff00aa)',
            WebkitBackgroundClip: 'text',
            WebkitTextFillColor: 'transparent',
          }}>
            IP Geolocation Analysis
          </h2>
          <p style={{
            color: 'var(--text-secondary)',
            marginBottom: '10px',
            fontSize: '1.1rem',
          }}>
            Geographic location tracking of network connections
          </p>
          <span className="last-update">
            ⏱️ Last Update: {formatLastUpdate(data.lastUpdate)}
          </span>
        </div>
      </div>

      <GeoStatsGrid stats={data.stats} />

      <div className="table-card">
        <h3>🗺️ Geographic Heat Map</h3>
        <div className="geo-map-container">
          <div className="geo-map-placeholder">
            <div style={{ textAlign: 'center', padding: '80px', color: '#8891a3' }}>
              <div style={{ fontSize: '3rem', marginBottom: '20px' }}>🌍</div>
              <div style={{ fontSize: '1.2rem' }}>Interactive World Map</div>
              <div style={{ fontSize: '0.9rem', marginTop: '10px' }}>
                Showing connection distribution across {data.stats.uniqueCountries} countries
              </div>
            </div>
          </div>
        </div>
      </div>

      <CountryTable countries={data.countryTraffic} />

      {data.riskCountries.length > 0 && (
        <RiskCountriesTable riskCountries={data.riskCountries} />
      )}

      <GeoCharts
        regionDist={data.regionDist}
        timeline={data.timeline}
        connectionTypes={data.connectionTypes}
      />
    </div>
  );
};
