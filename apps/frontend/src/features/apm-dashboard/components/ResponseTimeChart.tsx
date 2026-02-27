import React, { useEffect, useRef } from 'react';
import { ResponseTimeline } from '../apm-types';

interface ResponseTimeChartProps {
  data: ResponseTimeline[];
}

export const ResponseTimeChart: React.FC<ResponseTimeChartProps> = ({ data }) => {
  const canvasRef = useRef<HTMLCanvasElement>(null);

  useEffect(() => {
    if (!canvasRef.current || !data || data.length === 0) return;

    const canvas = canvasRef.current;
    const ctx = canvas.getContext('2d');
    if (!ctx) return;

    const width  = canvas.width;
    const height = canvas.height;
    const padding = 70;

    // FIX: filter out zero/null values sebelum menghitung max
    const validValues = data.flatMap(d => [d.avg_response, d.p95_response, d.p99_response]).filter(v => v > 0);
    if (validValues.length === 0) return;

    const maxValue = Math.max(...validValues) * 1.1; // tambah 10% padding atas
    const minValue = 0;

    ctx.clearRect(0, 0, width, height);

    // Background
    ctx.fillStyle = 'rgba(10, 14, 26, 0.3)';
    ctx.fillRect(0, 0, width, height);

    // Grid
    ctx.strokeStyle = 'rgba(136, 145, 163, 0.1)';
    ctx.lineWidth = 1;
    for (let i = 0; i <= 5; i++) {
      const y = padding + (height - padding * 2) * i / 5;
      ctx.beginPath();
      ctx.moveTo(padding, y);
      ctx.lineTo(width - padding, y);
      ctx.stroke();
    }

    // FIX: helper untuk format ms label di Y-axis
    const formatYLabel = (val: number): string => {
      if (val >= 1000) return `${(val / 1000).toFixed(1)}s`;
      return `${Math.round(val)}ms`;
    };

    // FIX: drawLine dengan variabel width yang tidak bentrok dengan canvas width
    const drawLine = (values: number[], color: string, lineWidth: number = 2) => {
      // filter data points yang valid
      const points = data.map((_, i) => ({
        x: padding + (width - padding * 2) * i / Math.max(data.length - 1, 1),
        y: height - padding - ((Math.max(values[i] || 0, 0) - minValue) / (maxValue - minValue || 1)) * (height - padding * 2),
        valid: values[i] > 0,
      }));

      ctx.strokeStyle = color;
      ctx.lineWidth   = lineWidth;
      ctx.beginPath();

      let started = false;
      points.forEach(pt => {
        if (!pt.valid) return;
        if (!started) {
          ctx.moveTo(pt.x, pt.y);
          started = true;
        } else {
          ctx.lineTo(pt.x, pt.y);
        }
      });
      if (started) ctx.stroke();
    };

    // Draw lines: P99 di bawah agar Avg tetap visible di atas
    drawLine(data.map(d => d.p99_response), 'rgba(255, 0, 102, 0.5)',  2);
    drawLine(data.map(d => d.p95_response), 'rgba(255, 170, 0, 0.8)',  2);
    drawLine(data.map(d => d.avg_response), 'rgba(0, 255, 255, 1)',    3);

    // Axes
    ctx.strokeStyle = 'rgba(136, 145, 163, 0.3)';
    ctx.lineWidth = 2;
    ctx.beginPath();
    ctx.moveTo(padding, padding);
    ctx.lineTo(padding, height - padding);
    ctx.lineTo(width - padding, height - padding);
    ctx.stroke();

    // Y-axis labels
    ctx.fillStyle   = '#8891a3';
    ctx.font        = '11px JetBrains Mono';
    ctx.textAlign   = 'right';
    for (let i = 0; i <= 5; i++) {
      const val = maxValue * (5 - i) / 5;
      const y   = padding + (height - padding * 2) * i / 5;
      ctx.fillText(formatYLabel(val), padding - 8, y + 4);
    }

    // X-axis time labels (tampilkan 5 titik)
    if (data.length > 0) {
      ctx.fillStyle  = '#8891a3';
      ctx.font       = '10px JetBrains Mono';
      ctx.textAlign  = 'center';
      const steps = Math.min(5, data.length);
      for (let i = 0; i < steps; i++) {
        const idx = Math.floor(i * (data.length - 1) / (steps - 1));
        const x = padding + (width - padding * 2) * idx / Math.max(data.length - 1, 1);
        const ts = new Date(data[idx].timestamp);
        const label = `${ts.getHours().toString().padStart(2,'0')}:${ts.getMinutes().toString().padStart(2,'0')}`;
        ctx.fillText(label, x, height - padding + 16);
      }
    }

    // Legend
    const legends = [
      { color: 'rgba(0, 255, 255, 1)',   label: 'Average', lineW: 3 },
      { color: 'rgba(255, 170, 0, 0.8)', label: 'P95',     lineW: 2 },
      { color: 'rgba(255, 0, 102, 0.5)', label: 'P99',     lineW: 2 },
    ];
    legends.forEach((leg, i) => {
      const lx = width - padding - 180 + i * 65;
      const ly = 20;
      ctx.strokeStyle = leg.color;
      ctx.lineWidth   = leg.lineW;
      ctx.beginPath();
      ctx.moveTo(lx, ly);
      ctx.lineTo(lx + 18, ly);
      ctx.stroke();
      ctx.fillStyle  = '#e8edf4';
      ctx.font       = '11px Inter';
      ctx.textAlign  = 'left';
      ctx.fillText(leg.label, lx + 22, ly + 4);
    });

  }, [data]);

  return (
    <div className="chart-card">
      <h3>⚡ Response Time Trends (Last Hour)</h3>
      <div style={{ overflowX: 'auto' }}>
        <canvas ref={canvasRef} width={800} height={300} style={{ maxWidth: '100%' }} />
      </div>
    </div>
  );
};