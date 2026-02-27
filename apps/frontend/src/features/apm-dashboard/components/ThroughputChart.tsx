import React, { useEffect, useRef } from 'react';
import { ThroughputData } from '../apm-types';

interface ThroughputChartProps {
  data: ThroughputData[];
}

export const ThroughputChart: React.FC<ThroughputChartProps> = ({ data }) => {
  const canvasRef = useRef<HTMLCanvasElement>(null);

  useEffect(() => {
    if (!canvasRef.current || !data || data.length === 0) return;

    const canvas  = canvasRef.current;
    const ctx     = canvas.getContext('2d');
    if (!ctx) return;

    const width   = canvas.width;
    const height  = canvas.height;
    const padding = 60;

    // FIX: guard terhadap maxValue = 0 (semua nilai nol)
    const maxValue = Math.max(...data.map(d => d.requests_per_sec), 1);
    const barWidth = (width - padding * 2) / Math.max(data.length, 1);

    ctx.clearRect(0, 0, width, height);

    // Draw bars
    data.forEach((point, index) => {
      const barHeight = (point.requests_per_sec / maxValue) * (height - padding * 2);
      const x = padding + index * barWidth;
      const y = height - padding - barHeight;

      const gradient = ctx.createLinearGradient(x, y, x, height - padding);
      gradient.addColorStop(0, 'rgba(0, 255, 136, 0.8)');
      gradient.addColorStop(1, 'rgba(0, 255, 255, 0.3)');

      ctx.fillStyle = gradient;
      ctx.fillRect(x + 1, y, barWidth - 2, barHeight);

      ctx.strokeStyle = 'rgba(0, 255, 255, 0.4)';
      ctx.lineWidth   = 1;
      ctx.strokeRect(x + 1, y, barWidth - 2, barHeight);
    });

    // Axes
    ctx.strokeStyle = 'rgba(136, 145, 163, 0.3)';
    ctx.lineWidth   = 2;
    ctx.beginPath();
    ctx.moveTo(padding, padding);
    ctx.lineTo(padding, height - padding);
    ctx.lineTo(width - padding, height - padding);
    ctx.stroke();

    // Y-axis labels
    ctx.fillStyle  = '#8891a3';
    ctx.font       = '11px JetBrains Mono';
    ctx.textAlign  = 'right';
    for (let i = 0; i <= 4; i++) {
      const value = Math.round(maxValue * (4 - i) / 4);
      const y     = padding + (height - padding * 2) * i / 4;
      ctx.fillText(`${value}`, padding - 8, y + 4);
    }

    // X-axis time labels (5 titik)
    if (data.length > 1) {
      ctx.fillStyle = '#8891a3';
      ctx.font      = '10px JetBrains Mono';
      ctx.textAlign = 'center';
      const steps   = Math.min(5, data.length);
      for (let i = 0; i < steps; i++) {
        const idx   = Math.floor(i * (data.length - 1) / (steps - 1));
        const x     = padding + (idx + 0.5) * barWidth;
        const ts    = new Date(data[idx].timestamp);
        const label = `${ts.getHours().toString().padStart(2, '0')}:${ts.getMinutes().toString().padStart(2, '0')}`;
        ctx.fillText(label, x, height - padding + 15);
      }
    }

    // Y-axis title
    ctx.save();
    ctx.fillStyle   = '#8891a3';
    ctx.font        = '11px Inter';
    ctx.textAlign   = 'center';
    ctx.translate(14, height / 2);
    ctx.rotate(-Math.PI / 2);
    ctx.fillText('req/s', 0, 0);
    ctx.restore();

  }, [data]);

  if (!data || data.length === 0) {
    return (
      <div className="chart-card">
        <h3>📈 Application Throughput (req/s)</h3>
        <div style={{ padding: '32px', textAlign: 'center', color: '#8891a3' }}>
          No throughput data available
        </div>
      </div>
    );
  }

  return (
    <div className="chart-card">
      <h3>📈 Application Throughput (req/s)</h3>
      <div className="chart-container-inner" style={{ overflowX: 'auto' }}>
        <canvas ref={canvasRef} width={400} height={300} style={{ maxWidth: '100%' }} />
      </div>
    </div>
  );
};