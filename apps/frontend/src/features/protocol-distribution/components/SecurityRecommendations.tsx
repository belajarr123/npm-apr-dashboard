import React from 'react';
import { SecurityRecommendation } from '../protocol-distribution-types';

interface SecurityRecommendationsProps {
  recommendations: SecurityRecommendation[];
}

export const SecurityRecommendations: React.FC<SecurityRecommendationsProps> = ({ recommendations }) => {
  const getIcon = (type: string): string => {
    switch (type) {
      case 'warning': return '⚠️';
      case 'info': return 'ℹ️';
      case 'success': return '✅';
      default: return 'ℹ️';
    }
  };

  return (
    <div className="table-card">
      <h3>⚠️ Security Recommendations</h3>
      <div className="recommendations">
        {recommendations.map((rec, idx) => (
          <div key={idx} className={`recommendation-item ${rec.type}`}>
            <div className="rec-icon">{getIcon(rec.type)}</div>
            <div className="rec-content">
              <div className="rec-title">{rec.title}</div>
              <div className="rec-desc">{rec.description}</div>
            </div>
          </div>
        ))}
      </div>
    </div>
  );
};
