import React, { useEffect, useRef } from 'react';
import { Chart, registerables } from 'chart.js';
import { TrafficTimelinePoint, ProtocolDistribution } from '../types';

Chart.register(...registerables);

interface TrafficChartsProps {
  trafficTimeline: TrafficTimelinePoint[];
  protocolDist: ProtocolDistribution[];
}

const formatBytes = (bytes: number): string => {
  if (bytes >= 1e12) return `${(bytes / 1e12).toFixed(1)} TB`;
  if (bytes >= 1e9)  return `${(bytes / 1e9).toFixed(1)} GB`;
  if (bytes >= 1e6)  return `${(bytes / 1e6).toFixed(1)} MB`;
  return `${(bytes / 1e3).toFixed(1)} KB`;
};

const CHART_COLORS = [
  '#00ffff', '#00ff88', '#ffaa00', '#ff00ff',
  '#ff0088', '#88ff00', '#0088ff', '#ff8800',
];

export const TrafficCharts: React.FC<TrafficChartsProps> = ({ trafficTimeline, protocolDist }) => {
  const trafficChartRef  = useRef<HTMLCanvasElement>(null);
  const protocolChartRef = useRef<HTMLCanvasElement>(null);
  const trafficInstance  = useRef<Chart | null>(null);
  const protocolInstance = useRef<Chart | null>(null);

  // ── Traffic timeline chart ──────────────────────────────────────────────────
  useEffect(() => {
    if (!trafficChartRef.current) return;
    if (trafficInstance.current) {
      trafficInstance.current.destroy();
      trafficInstance.current = null;
    }
    if (trafficTimeline.length === 0) return;

    const ctx = trafficChartRef.current.getContext('2d');
    if (!ctx) return;

    const labels = trafficTimeline.map(p => {
      const d = new Date(p.timestamp);
      return d.toLocaleTimeString('en-US', { hour: '2-digit', minute: '2-digit', hour12: false });
    });

    // Detect if any outbound data exists — if all zero, note direction not set
    const hasOutbound = trafficTimeline.some(p => p.outbound > 0);
    const hasInbound  = trafficTimeline.some(p => p.inbound > 0);

    const datasets = [
      {
        label: 'Inbound',
        data: trafficTimeline.map(p => parseFloat(p.inbound.toFixed(2))),
        borderColor: '#00ffff',
        backgroundColor: 'rgba(0, 255, 255, 0.1)',
        tension: 0.4,
        fill: true,
        pointRadius: 3,
        pointHoverRadius: 6,
      },
      {
        label: hasOutbound ? 'Outbound' : 'Outbound (no direction data)',
        data: trafficTimeline.map(p => parseFloat(p.outbound.toFixed(2))),
        borderColor: '#00ff88',
        backgroundColor: 'rgba(0, 255, 136, 0.1)',
        tension: 0.4,
        fill: true,
        pointRadius: 3,
        pointHoverRadius: 6,
        // Dim line if no real outbound data
        borderDash: hasOutbound ? [] : [5, 5],
        opacity: hasOutbound ? 1 : 0.4,
      },
    ];

    trafficInstance.current = new Chart(ctx, {
      type: 'line',
      data: { labels, datasets },
      options: {
        responsive: true,
        maintainAspectRatio: false,
        interaction: {
          mode: 'index',
          intersect: false,
        },
        plugins: {
          legend: {
            labels: { color: '#e8edf4' },
          },
          tooltip: {
            callbacks: {
              label: (ctx) => {
                const val = ctx.parsed.y ?? 0;
                const unit = val >= 1000 ? `${(val/1000).toFixed(2)} Gbps` : `${val.toFixed(2)} Mbps`;
                return `${ctx.dataset.label}: ${unit}`;
              },
            },
          },
          // Annotation when no outbound data
          ...(!hasOutbound && !hasInbound ? {
            // both zero — add subtitle note
          } : {}),
        },
        scales: {
          x: {
            ticks: { color: '#8891a3', maxTicksLimit: 12 },
            grid:  { color: 'rgba(136, 145, 163, 0.1)' },
          },
          y: {
            ticks: {
              color: '#8891a3',
              callback: (val) => `${val} Mbps`,
            },
            grid: { color: 'rgba(136, 145, 163, 0.1)' },
            title: {
              display: true,
              text: 'Mbps',
              color: '#8891a3',
            },
          },
        },
      },
    });

    return () => {
      trafficInstance.current?.destroy();
      trafficInstance.current = null;
    };
  }, [trafficTimeline]);

  // ── Protocol distribution chart ─────────────────────────────────────────────
  useEffect(() => {
    if (!protocolChartRef.current) return;
    if (protocolInstance.current) {
      protocolInstance.current.destroy();
      protocolInstance.current = null;
    }
    if (protocolDist.length === 0) return;

    const ctx = protocolChartRef.current.getContext('2d');
    if (!ctx) return;

    const totalCount = protocolDist.reduce((s, p) => s + p.count, 0);

    protocolInstance.current = new Chart(ctx, {
      type: 'doughnut',
      data: {
        labels: protocolDist.map(p => p.protocol.toUpperCase()),
        datasets: [{
          // Use count as primary metric (or percentage if available)
          data: protocolDist.map(p => p.count),
          backgroundColor: CHART_COLORS.slice(0, protocolDist.length),
          borderColor: '#0a0e27',
          borderWidth: 2,
        }],
      },
      options: {
        responsive: true,
        maintainAspectRatio: true,
        plugins: {
          legend: {
            position: 'right',
            labels: {
              color: '#e8edf4',
              padding: 15,
              font: { size: 12 },
              generateLabels: (chart) => {
                const data = chart.data;
                return (data.labels as string[]).map((label, i) => ({
                  text: `${label} (${((protocolDist[i].count / totalCount) * 100).toFixed(1)}%)`,
                  fillStyle: CHART_COLORS[i] ?? '#888',
                  strokeStyle: '#0a0e27',
                  lineWidth: 2,
                  index: i,
                }));
              },
            },
          },
          tooltip: {
            callbacks: {
              label: (ctx) => {
                const p = protocolDist[ctx.dataIndex];
                const pct = ((p.count / totalCount) * 100).toFixed(1);
                const lines = [
                  `${ctx.label}: ${p.count.toLocaleString()} flows (${pct}%)`,
                ];
                if (p.bytes > 0) {
                  lines.push(`  Traffic: ${formatBytes(p.bytes)}`);
                }
                return lines;
              },
            },
          },
        },
      },
    });

    return () => {
      protocolInstance.current?.destroy();
      protocolInstance.current = null;
    };
  }, [protocolDist]);

  // Check if data is all-zero for traffic
  const noTrafficData = trafficTimeline.length === 0 ||
    trafficTimeline.every(p => p.inbound === 0 && p.outbound === 0);

  return (
    <div className="chart-grid">

      {/* Traffic Timeline */}
      <div className="chart-card">
        <h3>📊 Network Traffic (Last 24h)</h3>
        <div style={{ height: '300px', position: 'relative' }}>
          {noTrafficData ? (
            <div style={{
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'center',
              height: '100%',
              color: '#8891a3',
              flexDirection: 'column',
              gap: '8px',
            }}>
              <span style={{ fontSize: '2rem' }}>📭</span>
              <span>No traffic data for the selected period</span>
              <span style={{ fontSize: '0.8rem' }}>
                Check if <code>network.bytes</code> is populated in ndr-zeek-*
              </span>
            </div>
          ) : (
            <canvas ref={trafficChartRef} />
          )}
        </div>
      </div>

      {/* Protocol Distribution */}
      <div className="chart-card">
        <h3>🎯 Traffic by Protocol</h3>
        <div className="chart-container-inner" style={{ position: 'relative', minHeight: '250px' }}>
          {protocolDist.length === 0 ? (
            <div style={{
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'center',
              height: '250px',
              color: '#8891a3',
              flexDirection: 'column',
              gap: '8px',
            }}>
              <span style={{ fontSize: '2rem' }}>📭</span>
              <span>No protocol data available</span>
              <span style={{ fontSize: '0.8rem' }}>
                Check <code>network.protocol</code> field in ndr-zeek-*
              </span>
            </div>
          ) : (
            <canvas ref={protocolChartRef} />
          )}
        </div>
      </div>

    </div>
  );
};
