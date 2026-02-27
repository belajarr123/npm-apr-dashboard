import React, { useEffect, useRef } from 'react';
import { Chart, registerables, TooltipItem } from 'chart.js';
import type { CorrelationRule, AttackPattern, SeverityBreakdown, ConfidenceDistribution } from '../types';

Chart.register(...registerables);

interface CorrelationChartsProps {
  topRules: CorrelationRule[];
  attackPatterns: AttackPattern[];
  severityBreakdown: SeverityBreakdown[];
  confidenceDistribution: ConfidenceDistribution[];
}

const CorrelationCharts: React.FC<CorrelationChartsProps> = ({
  attackPatterns,
  severityBreakdown,
  confidenceDistribution
}) => {
  const attackPatternsChartRef = useRef<HTMLCanvasElement>(null);
  const severityChartRef = useRef<HTMLCanvasElement>(null);
  const confidenceChartRef = useRef<HTMLCanvasElement>(null);

  const attackPatternsChartInstance = useRef<Chart | null>(null);
  const severityChartInstance = useRef<Chart | null>(null);
  const confidenceChartInstance = useRef<Chart | null>(null);

  useEffect(() => {
    // Attack Patterns Chart
    if (attackPatternsChartRef.current) {
      if (attackPatternsChartInstance.current) {
        attackPatternsChartInstance.current.destroy();
      }

      const ctx = attackPatternsChartRef.current.getContext('2d');
      if (ctx) {
        attackPatternsChartInstance.current = new Chart(ctx, {
          type: 'bar',
          data: {
            labels: attackPatterns.map(p => p.pattern),
            datasets: [{
              label: 'Count',
              data: attackPatterns.map(p => p.count),
              backgroundColor: attackPatterns.map(p => {
                switch (p.severity) {
                  case 'critical': return 'rgba(239, 68, 68, 0.6)';
                  case 'high': return 'rgba(249, 115, 22, 0.6)';
                  case 'medium': return 'rgba(251, 191, 36, 0.6)';
                  default: return 'rgba(34, 197, 94, 0.6)';
                }
              }),
              borderColor: attackPatterns.map(p => {
                switch (p.severity) {
                  case 'critical': return '#ef4444';
                  case 'high': return '#f97316';
                  case 'medium': return '#fbbf24';
                  default: return '#22c55e';
                }
              }),
              borderWidth: 1
            }]
          },
          options: {
            responsive: true,
            maintainAspectRatio: false,
            indexAxis: 'y',
            plugins: {
              legend: {
                display: false
              },
              tooltip: {
                backgroundColor: 'rgba(20, 30, 60, 0.9)',
                titleColor: '#00ffff',
                bodyColor: '#e8edf4',
                borderColor: '#00ffff',
                borderWidth: 1
              }
            },
            scales: {
              x: {
                beginAtZero: true,
                grid: {
                  color: 'rgba(0, 255, 255, 0.1)'
                },
                ticks: {
                  color: '#8891a3'
                }
              },
              y: {
                grid: {
                  display: false
                },
                ticks: {
                  color: '#8891a3',
                  font: {
                    size: 11
                  }
                }
              }
            }
          }
        });
      }
    }

    // Severity Breakdown Chart
    if (severityChartRef.current) {
      if (severityChartInstance.current) {
        severityChartInstance.current.destroy();
      }

      const ctx = severityChartRef.current.getContext('2d');
      if (ctx) {
        severityChartInstance.current = new Chart(ctx, {
          type: 'doughnut',
          data: {
            labels: severityBreakdown.map(s => s.severity.charAt(0).toUpperCase() + s.severity.slice(1)),
            datasets: [{
              data: severityBreakdown.map(s => s.count),
              backgroundColor: [
                'rgba(239, 68, 68, 0.8)',
                'rgba(249, 115, 22, 0.8)',
                'rgba(251, 191, 36, 0.8)',
                'rgba(34, 197, 94, 0.8)'
              ],
              borderColor: [
                '#ef4444',
                '#f97316',
                '#fbbf24',
                '#22c55e'
              ],
              borderWidth: 2
            }]
          },
          options: {
            responsive: true,
            maintainAspectRatio: false,
            plugins: {
              legend: {
                position: 'bottom',
                labels: {
                  color: '#e8edf4',
                  padding: 15,
                  font: {
                    size: 12
                  }
                }
              },
              tooltip: {
                backgroundColor: 'rgba(20, 30, 60, 0.9)',
                titleColor: '#00ffff',
                bodyColor: '#e8edf4',
                borderColor: '#00ffff',
                borderWidth: 1,
                callbacks: {
                  label: function(context: TooltipItem<'doughnut'>) {
                    const label = context.label || '';
                    const value = context.parsed || 0;
                    const total = severityBreakdown.reduce((sum, s) => sum + s.count, 0);
                    const percentage = ((value / total) * 100).toFixed(1);
                    return `${label}: ${value} (${percentage}%)`;
                  }
                }
              }
            }
          }
        });
      }
    }

    // Confidence Distribution Chart
    if (confidenceChartRef.current) {
      if (confidenceChartInstance.current) {
        confidenceChartInstance.current.destroy();
      }

      const ctx = confidenceChartRef.current.getContext('2d');
      if (ctx) {
        confidenceChartInstance.current = new Chart(ctx, {
          type: 'bar',
          data: {
            labels: confidenceDistribution.map(c => c.range),
            datasets: [{
              label: 'Incidents',
              data: confidenceDistribution.map(c => c.count),
              backgroundColor: 'rgba(170, 0, 255, 0.6)',
              borderColor: '#aa00ff',
              borderWidth: 1
            }]
          },
          options: {
            responsive: true,
            maintainAspectRatio: false,
            plugins: {
              legend: {
                display: false
              },
              tooltip: {
                backgroundColor: 'rgba(20, 30, 60, 0.9)',
                titleColor: '#aa00ff',
                bodyColor: '#e8edf4',
                borderColor: '#aa00ff',
                borderWidth: 1,
                callbacks: {
                  label: function(context: TooltipItem<'bar'>) {
                    const value = context.parsed.y;
                    const idx = context.dataIndex;
                    const percentage = confidenceDistribution[idx].percentage;
                    return `${value} incidents (${percentage.toFixed(1)}%)`;
                  }
                }
              }
            },
            scales: {
              y: {
                beginAtZero: true,
                grid: {
                  color: 'rgba(170, 0, 255, 0.1)'
                },
                ticks: {
                  color: '#8891a3'
                }
              },
              x: {
                grid: {
                  display: false
                },
                ticks: {
                  color: '#8891a3'
                }
              }
            }
          }
        });
      }
    }

    return () => {
      attackPatternsChartInstance.current?.destroy();
      severityChartInstance.current?.destroy();
      confidenceChartInstance.current?.destroy();
    };
  }, [attackPatterns, severityBreakdown, confidenceDistribution]);

  return (
    <div className="chart-grid" style={{
      display: 'grid',
      gridTemplateColumns: 'repeat(auto-fit, minmax(400px, 1fr))',
      gap: '20px',
      marginBottom: '30px'
    }}>
      <div className="chart-card" style={{
        background: 'rgba(20, 30, 60, 0.6)',
        border: '1px solid rgba(0, 255, 255, 0.2)',
        borderRadius: '12px',
        padding: '20px'
      }}>
        <h3 style={{ fontSize: '1.1rem', fontWeight: '600', marginBottom: '15px', color: '#e8edf4' }}>
          🔍 Most Common Attack Patterns
        </h3>
        <div style={{ height: '300px' }}>
          <canvas ref={attackPatternsChartRef}></canvas>
        </div>
      </div>

      <div className="chart-card" style={{
        background: 'rgba(20, 30, 60, 0.6)',
        border: '1px solid rgba(0, 255, 255, 0.2)',
        borderRadius: '12px',
        padding: '20px'
      }}>
        <h3 style={{ fontSize: '1.1rem', fontWeight: '600', marginBottom: '15px', color: '#e8edf4' }}>
          📊 Correlation by Severity
        </h3>
        <div style={{ height: '300px' }}>
          <canvas ref={severityChartRef}></canvas>
        </div>
      </div>

      <div className="chart-card" style={{
        background: 'rgba(20, 30, 60, 0.6)',
        border: '1px solid rgba(0, 255, 255, 0.2)',
        borderRadius: '12px',
        padding: '20px'
      }}>
        <h3 style={{ fontSize: '1.1rem', fontWeight: '600', marginBottom: '15px', color: '#e8edf4' }}>
          🎯 Correlation Confidence Distribution
        </h3>
        <div style={{ height: '300px' }}>
          <canvas ref={confidenceChartRef}></canvas>
        </div>
      </div>
    </div>
  );
};

export default CorrelationCharts;
