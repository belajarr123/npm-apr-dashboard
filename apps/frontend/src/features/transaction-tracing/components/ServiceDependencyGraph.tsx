import React from 'react';
import { ServiceDependency } from '../transaction-tracing-types';

interface ServiceDependencyGraphProps {
  dependencies: ServiceDependency[];
}

export const ServiceDependencyGraph: React.FC<ServiceDependencyGraphProps> = ({ dependencies }) => {
  if (!dependencies || dependencies.length === 0) return null;

  const formatNumber = (num: number): string => {
    if (num >= 1000) {
      return `${(num / 1000).toFixed(1)}K`;
    }
    return num.toString();
  };

  const getServiceClass = (service: string): string => {
    const s = service.toLowerCase();
    if (s.includes('gateway')) return 'gateway';
    if (s.includes('user')) return 'user';
    if (s.includes('order')) return 'order';
    if (s.includes('payment')) return 'payment';
    if (s.includes('auth')) return 'auth';
    return 'default';
  };

  // Perbaikan: Menggunakan requestRate alih-alih request_count
  const sortedDeps = [...dependencies]
    .sort((a, b) => b.requestRate - a.requestRate)
    .slice(0, 4);

  return (
    <div className="table-card">
      <h3 style={{ marginBottom: '15px', fontSize: '1rem' }}>🔗 Service Dependencies</h3>
      <div className="dependency-graph" style={{ 
        display: 'flex', 
        flexDirection: 'column', 
        gap: '15px',
        padding: '10px 0'
      }}>
        {sortedDeps.map((dep, index) => (
          <React.Fragment key={`${dep.fromService}-${dep.toService}`}>
            <div className={`service-node ${getServiceClass(dep.toService)}`} style={{
              background: 'rgba(20, 30, 60, 0.6)',
              border: '1px solid rgba(0, 255, 255, 0.2)',
              borderRadius: '8px',
              padding: '12px',
              position: 'relative'
            }}>
              <div className="node-info" style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                <div>
                  <div className="node-name" style={{ fontWeight: 600, color: '#e0e6ed', fontSize: '0.9rem' }}>
                    {dep.toService}
                  </div>
                  <div style={{ fontSize: '0.75rem', color: '#8891a3' }}>
                    from: {dep.fromService}
                  </div>
                </div>
                <div className="node-stats" style={{ 
                  color: '#00ffff', 
                  fontSize: '0.85rem', 
                  fontWeight: 'bold',
                  textAlign: 'right'
                }}>
                  {formatNumber(dep.requestRate)}
                  <span style={{ display: 'block', fontSize: '0.7rem', opacity: 0.7 }}>req/min</span>
                </div>
              </div>
            </div>

            {/* Visual Arrow antar baris (Opsional) */}
            {index < sortedDeps.length - 1 && (
              <div className="dependency-arrow" style={{ 
                textAlign: 'center', 
                color: 'rgba(0, 255, 255, 0.3)',
                fontSize: '0.8rem',
                margin: '-5px 0'
              }}>
                ▼
              </div>
            )}
          </React.Fragment>
        ))}
      </div>
    </div>
  );
};