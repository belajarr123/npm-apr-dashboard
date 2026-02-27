import React from 'react';
import { SLACompliance } from '../active-incidents-types';

interface SLAComplianceGridProps {
  slaData: SLACompliance[];
}

export const SLAComplianceGrid: React.FC<SLAComplianceGridProps> = ({ slaData }) => {
  if (!slaData || slaData.length === 0) {
    return (
      <div className="table-card">
        <h3>⏱️ SLA Compliance Overview</h3>
        <p style={{ textAlign: 'center', padding: '20px', color: '#8891a3' }}>
          No SLA compliance data available
        </p>
      </div>
    );
  }

  const getSLAColor = (severityLevel: string): string => {
    const colors: Record<string, string> = {
      'Critical': '#ff0066',
      'High': '#ffaa00',
      'Medium': '#00ffff',
      'Overall': 'linear-gradient(90deg, #00ff88, #00ffff)',
    };
    return colors[severityLevel] || '#00ff88';
  };

  return (
    <div className="table-card">
      <h3>⏱️ SLA Compliance Overview</h3>
      <div className="sla-grid">
        {slaData.map((sla, index) => (
          <div key={index} className="sla-card">
            <div className="sla-header">
              <span className="sla-title">{sla.severityLevel}</span>
              <span className="sla-target">Target: {sla.target}</span>
            </div>
            <div className="sla-progress">
              <div className="sla-bar">
                <div
                  className="sla-fill"
                  style={{
                    width: `${sla.compliance}%`,
                    background: getSLAColor(sla.severityLevel),
                  }}
                ></div>
              </div>
              <span className="sla-percentage">{sla.compliance.toFixed(0)}% Compliance</span>
            </div>
            <div className="sla-stats">
              <span>Avg Response: {sla.avgResponse}</span>
              <span>
                {sla.withinSla} of {sla.totalIncidents} within SLA
              </span>
            </div>
          </div>
        ))}
      </div>
    </div>
  );
};
