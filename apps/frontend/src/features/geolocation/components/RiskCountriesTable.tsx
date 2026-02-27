// components/RiskCountriesTable.tsx

import React from 'react';
import type { RiskCountry, RiskLevel } from '../types';

interface RiskCountriesTableProps {
  riskCountries: RiskCountry[];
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
    'IR': '🇮🇷',
    'KP': '🇰🇵',
    'VN': '🇻🇳',
    'UA': '🇺🇦',
  };
  return flagMap[countryCode] || '🏳️';
};

const getRiskScoreColor = (score: number): string => {
  if (score >= 80) return '#ff0066';
  if (score >= 60) return '#ffaa00';
  if (score >= 40) return '#ffcc00';
  return '#00ff88';
};

export const RiskCountriesTable: React.FC<RiskCountriesTableProps> = ({ riskCountries }) => {
  const formatNumber = (num: number): string => {
    return num.toLocaleString();
  };

  return (
    <div className="table-card">
      <h3>⚠️ High-Risk Countries</h3>
      <div className="table-container">
        <table>
          <thead>
            <tr>
              <th>Country</th>
              <th>Risk Score</th>
              <th>Risk Level</th>
              <th>Threat Events</th>
              <th>Blocked Events</th>
              <th>Reason</th>
            </tr>
          </thead>
          <tbody>
            {riskCountries.slice(0, 15).map((country) => (
              <tr key={country.countryCode}>
                <td>
                  <span className="country-cell">
                    {getCountryFlag(country.countryCode)} {country.country}
                  </span>
                </td>
                <td>
                  <div className="risk-score-container">
                    <div className="risk-score-bar">
                      <div
                        className="risk-score-fill"
                        style={{
                          width: `${country.riskScore}%`,
                          backgroundColor: getRiskScoreColor(country.riskScore),
                        }}
                      ></div>
                    </div>
                    <span className="risk-score-text">{country.riskScore}</span>
                  </div>
                </td>
                <td>
                  <span className={getRiskBadgeClass(country.riskLevel)}>
                    {getRiskLabel(country.riskLevel)}
                  </span>
                </td>
                <td>{formatNumber(country.threatEvents)}</td>
                <td>{formatNumber(country.blockedEvents)}</td>
                <td className="reason-cell">{country.reason}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
};
