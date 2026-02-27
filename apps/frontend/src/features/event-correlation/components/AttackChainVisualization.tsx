import React from 'react';
import type { AttackChainStep } from '../types';

interface AttackChainVisualizationProps {
  correlationId: string;
  attackChain: AttackChainStep[];
}

const AttackChainVisualization: React.FC<AttackChainVisualizationProps> = ({ correlationId, attackChain }) => {
  const getStepColor = (stepNumber: number) => {
    const colors = ['#00ff88', '#00ffff', '#ffaa00', '#ff6600', '#ff0066', '#aa00ff'];
    return colors[(stepNumber - 1) % colors.length];
  };

  return (
    <div className="table-card" style={{
      background: 'rgba(20, 30, 60, 0.6)',
      border: '1px solid rgba(0, 255, 255, 0.2)',
      borderRadius: '12px',
      padding: '20px',
      marginBottom: '30px'
    }}>
      <h3 style={{
        fontSize: '1.1rem',
        fontWeight: '600',
        marginBottom: '15px',
        color: '#e8edf4'
      }}>
        ⛓️ Attack Chain Visualization - {correlationId}
      </h3>
      
      <div className="attack-chain" style={{
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'space-between',
        padding: '30px 20px',
        overflowX: 'auto',
        background: 'rgba(0, 0, 0, 0.3)',
        borderRadius: '8px',
        marginTop: '15px'
      }}>
        {attackChain.map((step, index) => (
          <React.Fragment key={step.stepNumber}>
            <div
              className="chain-step"
              style={{
                background: 'linear-gradient(135deg, rgba(0, 240, 255, 0.2), rgba(157, 78, 221, 0.2))',
                border: `2px solid ${getStepColor(step.stepNumber)}`,
                borderRadius: '12px',
                padding: '20px',
                minWidth: '140px',
                textAlign: 'center',
                transition: 'all 0.3s ease',
                position: 'relative',
                cursor: 'pointer'
              }}
              onMouseEnter={(e) => {
                e.currentTarget.style.transform = 'translateY(-10px)';
                e.currentTarget.style.boxShadow = `0 10px 30px ${getStepColor(step.stepNumber)}66`;
              }}
              onMouseLeave={(e) => {
                e.currentTarget.style.transform = 'translateY(0)';
                e.currentTarget.style.boxShadow = 'none';
              }}
            >
              <div style={{
                width: '40px',
                height: '40px',
                background: getStepColor(step.stepNumber),
                color: '#0a0e1a',
                borderRadius: '50%',
                display: 'flex',
                alignItems: 'center',
                justifyContent: 'center',
                fontWeight: '700',
                fontSize: '1.2rem',
                margin: '0 auto 10px'
              }}>
                {step.stepNumber}
              </div>
              <div style={{
                fontSize: '0.95rem',
                fontWeight: '600',
                color: getStepColor(step.stepNumber),
                marginBottom: '8px',
                textTransform: 'uppercase',
                letterSpacing: '0.5px'
              }}>
                {step.technique}
              </div>
              <div style={{
                fontSize: '0.85rem',
                color: '#e8edf4',
                marginBottom: '8px'
              }}>
                {step.description}
              </div>
              <div style={{
                fontSize: '0.75rem',
                color: '#8891a3',
                fontFamily: "'JetBrains Mono', monospace"
              }}>
                {step.relativeTime}
              </div>
              {step.mitreId && (
                <div style={{
                  fontSize: '0.7rem',
                  color: '#00ffff',
                  marginTop: '5px',
                  padding: '2px 6px',
                  background: 'rgba(0, 255, 255, 0.1)',
                  borderRadius: '4px',
                  display: 'inline-block'
                }}>
                  {step.mitreId}
                </div>
              )}
            </div>
            
            {index < attackChain.length - 1 && (
              <div style={{
                fontSize: '2rem',
                color: '#00ffff',
                fontWeight: '700',
                margin: '0 10px',
                animation: 'pulse 2s infinite'
              }}>
                →
              </div>
            )}
          </React.Fragment>
        ))}
      </div>

      <style>{`
        @keyframes pulse {
          0%, 100% { opacity: 1; }
          50% { opacity: 0.5; }
        }
        
        @media (max-width: 1200px) {
          .attack-chain {
            flex-wrap: wrap;
            justify-content: center;
          }
          
          .attack-chain > div:not(.chain-step) {
            display: none;
          }
          
          .chain-step {
            margin: 10px;
          }
        }
      `}</style>
    </div>
  );
};

export default AttackChainVisualization;
