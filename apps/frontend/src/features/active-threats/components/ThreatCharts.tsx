import React, { useEffect, useRef } from 'react';
import { Chart } from 'chart.js/auto';
import type {
  ThreatTypeDistribution,
  SourceTimelinePoint,
  SeverityDistribution,
} from '../types';

interface Props {
  threatTypes: ThreatTypeDistribution[];
  sourceTimeline: SourceTimelinePoint[];
  severityDist: SeverityDistribution[];
}

// ─── Colour palettes ─────────────────────────────────────────────────────────
const THREAT_TYPE_COLORS = [
  '#ff0066', '#ffaa00', '#00ffff', '#aa00ff',
  '#00ff88', '#ff6600', '#6699ff', '#ff3366',
];

const SEVERITY_COLORS: Record<string, string> = {
  critical: '#ff0066',
  high: '#ffaa00',
  medium: '#00ffff',
  low: '#00ff88',
};

// ─── Shared chart defaults ───────────────────────────────────────────────────
const CHART_DEFAULTS = {
  responsive: true,
  maintainAspectRatio: false,
  plugins: {
    legend: {
      labels: { color: '#a0a8c5', font: { family: "'Rajdhani', sans-serif", size: 13 } },
    },
  },
} as const;

const ThreatCharts: React.FC<Props> = ({ threatTypes, sourceTimeline, severityDist }) => {
  const canvasThreatTypes = useRef<HTMLCanvasElement>(null);
  const canvasTimeline = useRef<HTMLCanvasElement>(null);
  const canvasSeverity = useRef<HTMLCanvasElement>(null);

  const chartRefs = useRef<{ threatTypes?: Chart; timeline?: Chart; severity?: Chart }>({});

  // ── Threat Types Doughnut ─────────────────────────────────────────────────
  useEffect(() => {
    if (!canvasThreatTypes.current || !threatTypes.length) return;
    if (chartRefs.current.threatTypes) chartRefs.current.threatTypes.destroy();

    chartRefs.current.threatTypes = new Chart(canvasThreatTypes.current, {
      type: 'doughnut',
      data: {
        labels: threatTypes.map((t) => t.label),
        datasets: [{
          data: threatTypes.map((t) => t.value),
          backgroundColor: threatTypes.map((_, i) => THREAT_TYPE_COLORS[i % THREAT_TYPE_COLORS.length]),
          borderColor: '#0a0e27',
          borderWidth: 3,
        }],
      },
      options: {
        ...CHART_DEFAULTS,
        plugins: {
          ...CHART_DEFAULTS.plugins,
          legend: { ...CHART_DEFAULTS.plugins.legend, position: 'right' as const },
        },
      },
    });

    return () => { chartRefs.current.threatTypes?.destroy(); };
  }, [threatTypes]);

  // ── Source Timeline Area ──────────────────────────────────────────────────
  useEffect(() => {
    if (!canvasTimeline.current || !sourceTimeline.length) return;
    if (chartRefs.current.timeline) chartRefs.current.timeline.destroy();

    const labels = sourceTimeline.map((p) => {
      const d = new Date(p.timestamp);
      return `${d.getHours().toString().padStart(2, '0')}:00`;
    });

    chartRefs.current.timeline = new Chart(canvasTimeline.current, {
      type: 'line',
      data: {
        labels,
        datasets: [
          {
            label: 'Zeek',
            data: sourceTimeline.map((p) => p.zeek),
            borderColor: '#00ffff',
            backgroundColor: 'rgba(0, 255, 255, 0.08)',
            fill: true,
            tension: 0.4,
            pointRadius: 0,
            borderWidth: 2,
          },
          {
            label: 'Suricata',
            data: sourceTimeline.map((p) => p.suricata),
            borderColor: '#aa00ff',
            backgroundColor: 'rgba(170, 0, 255, 0.08)',
            fill: true,
            tension: 0.4,
            pointRadius: 0,
            borderWidth: 2,
          },
        ],
      },
      options: {
        ...CHART_DEFAULTS,
        scales: {
          x: {
            ticks: { color: '#6b7397', maxTicksLimit: 12, font: { size: 11 } },
            grid: { color: 'rgba(42, 49, 80, 0.5)' },
          },
          y: {
            ticks: { color: '#6b7397', font: { size: 11 } },
            grid: { color: 'rgba(42, 49, 80, 0.5)' },
            beginAtZero: true,
          },
        },
      },
    });

    return () => { chartRefs.current.timeline?.destroy(); };
  }, [sourceTimeline]);

  // ── Severity Doughnut ─────────────────────────────────────────────────────
  useEffect(() => {
    if (!canvasSeverity.current || !severityDist.length) return;
    if (chartRefs.current.severity) chartRefs.current.severity.destroy();

    chartRefs.current.severity = new Chart(canvasSeverity.current, {
      type: 'doughnut',
      data: {
        labels: severityDist.map((s) => s.severity.charAt(0).toUpperCase() + s.severity.slice(1)),
        datasets: [{
          data: severityDist.map((s) => s.count),
          backgroundColor: severityDist.map((s) => SEVERITY_COLORS[s.severity] || '#6b7397'),
          borderColor: '#0a0e27',
          borderWidth: 3,
        }],
      },
      options: {
        ...CHART_DEFAULTS,
        plugins: {
          ...CHART_DEFAULTS.plugins,
          legend: { ...CHART_DEFAULTS.plugins.legend, position: 'right' as const },
        },
      },
    });

    return () => { chartRefs.current.severity?.destroy(); };
  }, [severityDist]);

  // ─── Card wrapper style (shared) ──────────────────────────────────────────
  const cardStyle: React.CSSProperties = {
    background: 'rgba(20, 30, 60, 0.6)',
    border: '1px solid rgba(42, 49, 80, 0.8)',
    borderRadius: '12px',
    padding: '20px',
  };

  const titleStyle: React.CSSProperties = {
    fontFamily: "'Rajdhani', sans-serif",
    fontSize: '1.2rem',
    color: '#e4e7f2',
    marginBottom: '16px',
  };

  return (
    <div style={{
      display: 'grid',
      gridTemplateColumns: 'repeat(auto-fit, minmax(320px, 1fr))',
      gap: '20px',
      marginBottom: '30px',
    }}>
      {/* Threat Types */}
      <div style={cardStyle}>
        <h3 style={titleStyle}>📊 Threat Types</h3>
        <div style={{ height: '240px' }}>
          <canvas ref={canvasThreatTypes} />
        </div>
      </div>

      {/* Source Timeline */}
      <div style={cardStyle}>
        <h3 style={titleStyle}>📈 Threat Sources Timeline</h3>
        <div style={{ height: '240px' }}>
          <canvas ref={canvasTimeline} />
        </div>
      </div>

      {/* Severity Distribution */}
      <div style={cardStyle}>
        <h3 style={titleStyle}>🎯 Threat Severity Distribution</h3>
        <div style={{ height: '240px' }}>
          <canvas ref={canvasSeverity} />
        </div>
      </div>
    </div>
  );
};

export default ThreatCharts;
