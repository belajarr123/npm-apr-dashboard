import React from 'react';
import type { CorrelationRule } from '../types';

interface TopCorrelationRulesProps {
  topRules: CorrelationRule[];
}

const TopCorrelationRules: React.FC<TopCorrelationRulesProps> = ({ topRules }) => {
  const getStatusColor = (status: CorrelationRule['status']) => {
    switch (status) {
      case 'active': return '#22c55e';
      case 'disabled': return '#64748b';
      case 'testing': return '#fbbf24';
      default: return '#64748b';
    }
  };

  const getSuccessRateColor = (rate: number) => {
    if (rate >= 95) return '#00ff88';
    if (rate >= 90) return '#00ffff';
    if (rate >= 85) return '#ffaa00';
    return '#ff6600';
  };

  return (
    <div className="table-card" style={{
      background: 'rgba(20, 30, 60, 0.6)',
      border: '1px solid rgba(0, 255, 255, 0.2)',
      borderRadius: '12px',
      padding: '20px'
    }}>
      <h3 style={{
        fontSize: '1.1rem',
        fontWeight: '600',
        marginBottom: '15px',
        color: '#e8edf4'
      }}>
        📜 Top Triggered Correlation Rules
      </h3>
      
      <div style={{ overflowX: 'auto' }}>
        <table style={{ width: '100%', borderCollapse: 'collapse' }}>
          <thead>
            <tr style={{ borderBottom: '1px solid rgba(0, 255, 255, 0.2)' }}>
              <th style={{ padding: '12px', textAlign: 'left', color: '#8891a3', fontWeight: '600', fontSize: '0.85rem' }}>Rule Name</th>
              <th style={{ padding: '12px', textAlign: 'left', color: '#8891a3', fontWeight: '600', fontSize: '0.85rem' }}>Triggers (24h)</th>
              <th style={{ padding: '12px', textAlign: 'left', color: '#8891a3', fontWeight: '600', fontSize: '0.85rem' }}>Success Rate</th>
              <th style={{ padding: '12px', textAlign: 'left', color: '#8891a3', fontWeight: '600', fontSize: '0.85rem' }}>Status</th>
            </tr>
          </thead>
          <tbody>
            {topRules.map((rule) => (
              <tr key={rule.ruleId} style={{ borderBottom: '1px solid rgba(0, 255, 255, 0.1)' }}>
                <td style={{ padding: '12px' }}>
                  <strong style={{ color: '#e8edf4', fontSize: '0.85rem' }}>{rule.ruleName}</strong>
                  {rule.description && (
                    <div style={{ fontSize: '0.75rem', color: '#8891a3', marginTop: '2px' }}>
                      {rule.description}
                    </div>
                  )}
                </td>
                <td style={{ 
                  padding: '12px', 
                  color: '#00ffff', 
                  fontSize: '0.85rem', 
                  fontWeight: '600',
                  fontFamily: "'JetBrains Mono', monospace"
                }}>
                  {rule.triggers24h}
                </td>
                <td style={{ padding: '12px' }}>
                  <span style={{
                    color: getSuccessRateColor(rule.successRate),
                    fontWeight: '600',
                    fontFamily: "'JetBrains Mono', monospace",
                    fontSize: '0.85rem'
                  }}>
                    {rule.successRate.toFixed(1)}%
                  </span>
                </td>
                <td style={{ padding: '12px' }}>
                  <span style={{
                    padding: '4px 12px',
                    borderRadius: '12px',
                    fontSize: '0.75rem',
                    fontWeight: '600',
                    textTransform: 'capitalize',
                    background: `${getStatusColor(rule.status)}33`,
                    color: getStatusColor(rule.status)
                  }}>
                    {rule.status}
                  </span>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
};

export default TopCorrelationRules;
