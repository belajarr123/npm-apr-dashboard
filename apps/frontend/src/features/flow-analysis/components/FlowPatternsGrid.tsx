import React from 'react';
import { FlowPattern } from '../flow-types';

interface FlowPatternsGridProps {
  patterns: FlowPattern[];
}

// Map network.transport (ECS) → display config
// Backend return: "UDP", "TCP", "ICMP", "GRE", "SCTP", dll
const getPatternConfig = (patternType: string) => {
  const type = patternType.toUpperCase();

  switch (type) {
    // ── Network transport protocols (dari network.transport ECS field) ──
    case 'TCP':
      return { icon: '🔗', title: 'TCP Traffic', className: 'normal', color: '#00ffff' };
    case 'UDP':
      return { icon: '📡', title: 'UDP Traffic', className: 'normal', color: '#00d4aa' };
    case 'ICMP':
      return { icon: '📶', title: 'ICMP Traffic', className: 'suspicious', color: '#f39c12' };
    case 'ICMP6':
    case 'IPV6-ICMP':
      return { icon: '📶', title: 'ICMPv6 Traffic', className: 'suspicious', color: '#f39c12' };
    case 'GRE':
      return { icon: '🔒', title: 'GRE Tunnel', className: 'suspicious', color: '#e67e22' };
    case 'SCTP':
      return { icon: '🔀', title: 'SCTP Traffic', className: 'normal', color: '#3498db' };
    case 'ESP':
    case 'AH':
      return { icon: '🛡️', title: 'IPsec Traffic', className: 'normal', color: '#9b59b6' };
    case 'DNS':
      return { icon: '🌐', title: 'DNS Traffic', className: 'normal', color: '#27ae60' };

    // ── Legacy pattern types (jika masih dipakai) ──
    case 'NORMAL':
      return { icon: '✅', title: 'Normal Traffic', className: 'normal', color: '#00ffcc' };
    case 'SUSPICIOUS':
      return { icon: '⚠️', title: 'Unusual Patterns', className: 'suspicious', color: '#f39c12' };
    case 'ANOMALOUS':
      return { icon: '🚨', title: 'Anomalous Flows', className: 'anomaly', color: '#e74c3c' };
    case 'BLOCKED':
      return { icon: '🛑', title: 'Blocked/Dropped', className: 'blocked', color: '#c0392b' };

    // ── Fallback dengan nama asli dari backend ──
    default:
      return {
        icon: '📊',
        title: patternType.charAt(0).toUpperCase() + patternType.slice(1).toLowerCase() + ' Traffic',
        className: 'normal',
        color: '#8891a3',
      };
  }
};

export const FlowPatternsGrid: React.FC<FlowPatternsGridProps> = ({ patterns = [] }) => {
  if (!patterns || patterns.length === 0) {
    return (
      <div className="table-card">
        <h3>📄 Flow Patterns & Anomalies</h3>
        <div style={{ padding: '20px', textAlign: 'center', color: '#8891a3' }}>
          No flow patterns detected in this time range.
        </div>
      </div>
    );
  }

  return (
    <div className="table-card">
      <h3>📄 Flow Patterns & Anomalies</h3>
      <div className="patterns-grid">
        {patterns.map((pattern, idx) => {
          const config = getPatternConfig(pattern.patternType);
          return (
            <div
              key={`${pattern.patternType}-${idx}`}
              className={`pattern-card ${config.className}`}
              style={{ borderColor: config.color }}
            >
              <div className="pattern-icon">{config.icon}</div>
              <div className="pattern-title" style={{ color: config.color }}>
                {config.title}
              </div>
              <div className="pattern-count">
                {pattern.flowCount.toLocaleString()} flows
              </div>
              <div className="pattern-percent">
                <div className="progress-bar-bg">
                  <div
                    className="progress-bar-fill"
                    style={{ width: `${pattern.percentage}%`, backgroundColor: config.color }}
                  />
                </div>
                <span>{pattern.percentage}%</span>
              </div>
            </div>
          );
        })}
      </div>
    </div>
  );
};