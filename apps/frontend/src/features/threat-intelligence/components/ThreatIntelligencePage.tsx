import React from 'react';
import { ThreatIntelligenceDashboard } from './ThreatIntelligenceDashboard';
import '../styles/threat-intelligence.css';

export const ThreatIntelligencePage: React.FC = () => {
  return (
    <div className="threat-intelligence-page">
      <ThreatIntelligenceDashboard />
    </div>
  );
};
