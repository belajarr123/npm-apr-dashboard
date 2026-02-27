import React, { useEffect, useRef } from 'react';
import { Chart, registerables, TooltipItem } from 'chart.js';
import type { EventVolumeDataPoint, EventSourceData, EventTypeData, ZeekEventData, SuricataEventData } from '../types';

Chart.register(...registerables);

interface EventChartsProps {
  eventVolume: EventVolumeDataPoint[];
  eventSources: EventSourceData[];
  eventTypes: EventTypeData[];
  zeekEvents: ZeekEventData[];
  suricataEvents: SuricataEventData[];
}

const EventCharts: React.FC<EventChartsProps> = ({
  eventVolume,
  eventSources,
  eventTypes,
  zeekEvents,
  suricataEvents
}) => {
  const volumeChartRef = useRef<HTMLCanvasElement>(null);
  const sourceChartRef = useRef<HTMLCanvasElement>(null);
  const typesChartRef = useRef<HTMLCanvasElement>(null);
  const zeekChartRef = useRef<HTMLCanvasElement>(null);
  const suricataChartRef = useRef<HTMLCanvasElement>(null);

  const volumeChartInstance = useRef<Chart | null>(null);
  const sourceChartInstance = useRef<Chart | null>(null);
  const typesChartInstance = useRef<Chart | null>(null);
  const zeekChartInstance = useRef<Chart | null>(null);
  const suricataChartInstance = useRef<Chart | null>(null);

  useEffect(() => {
    // Event Volume Timeline Chart
    if (volumeChartRef.current) {
      if (volumeChartInstance.current) {
        volumeChartInstance.current.destroy();
      }

      const ctx = volumeChartRef.current.getContext('2d');
      if (ctx) {
        volumeChartInstance.current = new Chart(ctx, {
          type: 'line',
          data: {
            labels: eventVolume.map(d => new Date(d.timestamp).toLocaleTimeString('id-ID', { hour: '2-digit', minute: '2-digit' })),
            datasets: [{
              label: 'Events',
              data: eventVolume.map(d => d.count),
              borderColor: '#00ffff',
              backgroundColor: 'rgba(0, 255, 255, 0.1)',
              fill: true,
              tension: 0.4,
              borderWidth: 2,
              pointRadius: 3,
              pointBackgroundColor: '#00ffff'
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
                titleColor: '#00ffff',
                bodyColor: '#e8edf4',
                borderColor: '#00ffff',
                borderWidth: 1
              }
            },
            scales: {
              y: {
                beginAtZero: true,
                grid: {
                  color: 'rgba(0, 255, 255, 0.1)'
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

    // Event Sources Distribution Chart
    if (sourceChartRef.current) {
      if (sourceChartInstance.current) {
        sourceChartInstance.current.destroy();
      }

      const ctx = sourceChartRef.current.getContext('2d');
      if (ctx) {
        sourceChartInstance.current = new Chart(ctx, {
          type: 'doughnut',
          data: {
            labels: eventSources.map(s => s.source),
            datasets: [{
              data: eventSources.map(s => s.count),
              backgroundColor: [
                'rgba(0, 255, 255, 0.8)',
                'rgba(34, 197, 94, 0.8)',
                'rgba(251, 191, 36, 0.8)',
                'rgba(239, 68, 68, 0.8)'
              ],
              borderColor: [
                '#00ffff',
                '#22c55e',
                '#fbbf24',
                '#ef4444'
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
                    const total = eventSources.reduce((sum, s) => sum + s.count, 0);
                    const percentage = ((value / total) * 100).toFixed(1);
                    return `${label}: ${value.toLocaleString()} (${percentage}%)`;
                  }
                }
              }
            }
          }
        });
      }
    }

    // Event Types Distribution Chart
    if (typesChartRef.current) {
      if (typesChartInstance.current) {
        typesChartInstance.current.destroy();
      }

      const ctx = typesChartRef.current.getContext('2d');
      if (ctx) {
        typesChartInstance.current = new Chart(ctx, {
          type: 'bar',
          data: {
            labels: eventTypes.map(t => t.eventType),
            datasets: [{
              label: 'Count',
              data: eventTypes.map(t => t.count),
              backgroundColor: 'rgba(0, 255, 255, 0.6)',
              borderColor: '#00ffff',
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
                  color: '#8891a3'
                }
              }
            }
          }
        });
      }
    }

    // Zeek Events Chart
    if (zeekChartRef.current) {
      if (zeekChartInstance.current) {
        zeekChartInstance.current.destroy();
      }

      const ctx = zeekChartRef.current.getContext('2d');
      if (ctx) {
        zeekChartInstance.current = new Chart(ctx, {
          type: 'polarArea',
          data: {
            labels: zeekEvents.map(e => e.eventType),
            datasets: [{
              data: zeekEvents.map(e => e.count),
              backgroundColor: [
                'rgba(0, 255, 255, 0.6)',
                'rgba(34, 197, 94, 0.6)',
                'rgba(251, 191, 36, 0.6)',
                'rgba(239, 68, 68, 0.6)',
                'rgba(147, 51, 234, 0.6)'
              ],
              borderColor: [
                '#00ffff',
                '#22c55e',
                '#fbbf24',
                '#ef4444',
                '#9333ea'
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
                  padding: 10,
                  font: {
                    size: 11
                  }
                }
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
              r: {
                ticks: {
                  color: '#8891a3',
                  backdropColor: 'transparent'
                },
                grid: {
                  color: 'rgba(0, 255, 255, 0.1)'
                }
              }
            }
          }
        });
      }
    }

    // Suricata Events Chart
    if (suricataChartRef.current) {
      if (suricataChartInstance.current) {
        suricataChartInstance.current.destroy();
      }

      const ctx = suricataChartRef.current.getContext('2d');
      if (ctx) {
        suricataChartInstance.current = new Chart(ctx, {
          type: 'radar',
          data: {
            labels: suricataEvents.map(e => e.category),
            datasets: [{
              label: 'Events',
              data: suricataEvents.map(e => e.count),
              backgroundColor: 'rgba(34, 197, 94, 0.2)',
              borderColor: '#22c55e',
              borderWidth: 2,
              pointBackgroundColor: '#22c55e',
              pointBorderColor: '#fff',
              pointHoverBackgroundColor: '#fff',
              pointHoverBorderColor: '#22c55e'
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
                titleColor: '#22c55e',
                bodyColor: '#e8edf4',
                borderColor: '#22c55e',
                borderWidth: 1
              }
            },
            scales: {
              r: {
                beginAtZero: true,
                ticks: {
                  color: '#8891a3',
                  backdropColor: 'transparent'
                },
                grid: {
                  color: 'rgba(34, 197, 94, 0.1)'
                },
                pointLabels: {
                  color: '#e8edf4',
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

    return () => {
      volumeChartInstance.current?.destroy();
      sourceChartInstance.current?.destroy();
      typesChartInstance.current?.destroy();
      zeekChartInstance.current?.destroy();
      suricataChartInstance.current?.destroy();
    };
  }, [eventVolume, eventSources, eventTypes, zeekEvents, suricataEvents]);

  return (
    <>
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
            📈 Event Volume Timeline (24h)
          </h3>
          <div style={{ height: '300px' }}>
            <canvas ref={volumeChartRef}></canvas>
          </div>
        </div>

        <div className="chart-card" style={{
          background: 'rgba(20, 30, 60, 0.6)',
          border: '1px solid rgba(0, 255, 255, 0.2)',
          borderRadius: '12px',
          padding: '20px'
        }}>
          <h3 style={{ fontSize: '1.1rem', fontWeight: '600', marginBottom: '15px', color: '#e8edf4' }}>
            📡 Event Sources Distribution
          </h3>
          <div style={{ height: '300px' }}>
            <canvas ref={sourceChartRef}></canvas>
          </div>
        </div>

        <div className="chart-card" style={{
          background: 'rgba(20, 30, 60, 0.6)',
          border: '1px solid rgba(0, 255, 255, 0.2)',
          borderRadius: '12px',
          padding: '20px'
        }}>
          <h3 style={{ fontSize: '1.1rem', fontWeight: '600', marginBottom: '15px', color: '#e8edf4' }}>
            🎯 Event Types Distribution
          </h3>
          <div style={{ height: '300px' }}>
            <canvas ref={typesChartRef}></canvas>
          </div>
        </div>
      </div>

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
            🔍 Zeek Event Types
          </h3>
          <div style={{ height: '300px' }}>
            <canvas ref={zeekChartRef}></canvas>
          </div>
        </div>

        <div className="chart-card" style={{
          background: 'rgba(20, 30, 60, 0.6)',
          border: '1px solid rgba(0, 255, 255, 0.2)',
          borderRadius: '12px',
          padding: '20px'
        }}>
          <h3 style={{ fontSize: '1.1rem', fontWeight: '600', marginBottom: '15px', color: '#e8edf4' }}>
            🛡️ Suricata Event Categories
          </h3>
          <div style={{ height: '300px' }}>
            <canvas ref={suricataChartRef}></canvas>
          </div>
        </div>
      </div>
    </>
  );
};

export default EventCharts;
