// components/CountryTable.tsx

import React from 'react';
import type { CountryTraffic, RiskLevel } from '../types';

interface CountryTableProps {
  countries: CountryTraffic[];
}

const getRiskBadgeClass = (risk: RiskLevel): string => {
  const classes: Record<RiskLevel, string> = {
    low: 'risk-low',
    medium: 'risk-medium',
    high: 'risk-high',
    critical: 'risk-critical',
  };
  return classes[risk] || 'risk-low';
};

const getRiskLabel = (risk: RiskLevel): string => {
  return risk.charAt(0).toUpperCase() + risk.slice(1);
};

const getRankBadgeClass = (rank: number): string => {
  if (rank === 1) return 'rank-badge rank-1';
  if (rank === 2) return 'rank-badge rank-2';
  if (rank === 3) return 'rank-badge rank-3';
  return '';
};

const getCountryFlag = (countryCode: string): string => {
  const flagMap: Record<string, string> = {
    'US': '🇺🇸',
    'SG': '🇸🇬',
    'GB': '🇬🇧',
    'RU': '🇷🇺',
    'CN': '🇨🇳',
    'DE': '🇩🇪',
    'FR': '🇫🇷',
    'JP': '🇯🇵',
    'KR': '🇰🇷',
    'IN': '🇮🇳',
    'ID': '🇮🇩',
    'AU': '🇦🇺',
    'BR': '🇧🇷',
    'CA': '🇨🇦',
    'NL': '🇳🇱',
  };
  return flagMap[countryCode] || '🏳️';
};

export const CountryTable: React.FC<CountryTableProps> = ({ countries }) => {
  const formatNumber = (num: number): string => {
    return num.toLocaleString();
  };

  return (
    <div className="table-card">
      <h3>🌍 Top Countries by Traffic</h3>
      <div className="table-container">
        <table>
          <thead>
            <tr>
              <th>Rank</th>
              <th>Country</th>
              <th>Connections</th>
              <th>Traffic</th>
              <th>Unique IPs</th>
              <th>Risk Level</th>
              <th>Action</th>
            </tr>
          </thead>
          <tbody>
            {countries.slice(0, 20).map((country) => (
              <tr key={country.countryCode}>
                <td>
                  {country.rank <= 3 ? (
                    <span className={getRankBadgeClass(country.rank)}>
                      {country.rank}
                    </span>
                  ) : (
                    <span>{country.rank}</span>
                  )}
                </td>
                <td>
                  <span className="country-cell">
                    {getCountryFlag(country.countryCode)} {country.country}
                  </span>
                </td>
                <td>{formatNumber(country.connections)}</td>
                <td>{country.trafficHuman}</td>
                <td>{formatNumber(country.uniqueIps)}</td>
                <td>
                  <span className={getRiskBadgeClass(country.riskLevel)}>
                    {getRiskLabel(country.riskLevel)}
                  </span>
                </td>
                <td>
                  <button className="action-btn">Details</button>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
};
