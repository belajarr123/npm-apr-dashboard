import React from 'react';
import { IncidentResponseDashboard } from './IncidentResponseDashboard';
import '../styles/incident-response.css';

export const IncidentResponsePage: React.FC = () => {
  return (
    <div className="incident-response-page">
      <IncidentResponseDashboard />
    </div>
  );
};
