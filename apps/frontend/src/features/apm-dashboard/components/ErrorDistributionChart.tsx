import React, { useEffect, useRef } from 'react';
import { ErrorDistribution } from '../apm-types';

interface ErrorDistributionChartProps {
  data: ErrorDistribution[];
}

export const ErrorDistributionChart: React.FC<ErrorDistributionChartProps> = ({ data }) => {
  const canvasRef = useRef<HTMLCanvasElement>(null);

  useEffect(() => {
    if (!canvasRef.current || !data || data.length === 0) return;

    const canvas = canvasRef.current;
    const ctx    = canvas.getContext('2d');
    if (!ctx) return;

    const width   = canvas.width;
    const height  = canvas.height;
    const centerX = width / 2;
    const centerY = height / 2;
    const radius  = Math.min(width, height) / 2 - 50;

    ctx.clearRect(0, 0, width, height);

    const total = data.reduce((sum, item) => sum + item.count, 0);
    if (total === 0) return;

    const colors = [
      'rgba(255, 0, 102, 0.85)',
      'rgba(255, 170, 0, 0.85)',
      'rgba(0, 255, 255, 0.85)',
      'rgba(170, 0, 255, 0.85)',
      'rgba(0, 255, 136, 0.85)',
      'rgba(255, 100, 0, 0.85)',
    ];

    let currentAngle = -Math.PI / 2;

    data.forEach((item, index) => {
      const sliceAngle = (item.count / total) * 2 * Math.PI;

      // Slice
      ctx.fillStyle = colors[index % colors.length];
      ctx.beginPath();
      ctx.moveTo(centerX, centerY);
      ctx.arc(centerX, centerY, radius, currentAngle, currentAngle + sliceAngle);
      ctx.closePath();
      ctx.fill();

      // Border
      ctx.strokeStyle = '#0a0e1a';
      ctx.lineWidth   = 2;
      ctx.stroke();

      // Label — hanya tampilkan jika slice cukup besar (> 5%)
      const pct = (item.count / total) * 100;
      if (pct > 5) {
        const labelAngle = currentAngle + sliceAngle / 2;
        const labelR     = radius + 25;
        const labelX     = centerX + Math.cos(labelAngle) * labelR;
        const labelY     = centerY + Math.sin(labelAngle) * labelR;

        // FIX: truncate label panjang
        const maxLen = 20;
        const label  = item.error_type.length > maxLen
          ? item.error_type.substring(0, maxLen) + '…'
          : item.error_type;

        ctx.fillStyle  = '#e8edf4';
        ctx.font       = '11px Inter';
        ctx.textAlign  = labelX > centerX ? 'left' : 'right';
        ctx.fillText(label, labelX, labelY);

        ctx.fillStyle  = '#8891a3';
        ctx.font       = '10px JetBrains Mono';
        ctx.fillText(`${pct.toFixed(1)}%`, labelX, labelY + 13);
      }

      currentAngle += sliceAngle;
    });

    // Donut hole
    ctx.fillStyle = '#0a0e1a';
    ctx.beginPath();
    ctx.arc(centerX, centerY, radius * 0.48, 0, 2 * Math.PI);
    ctx.fill();

    // Center text
    ctx.fillStyle  = '#00ffff';
    ctx.font       = 'bold 22px JetBrains Mono';
    ctx.textAlign  = 'center';
    ctx.fillText(total.toLocaleString(), centerX, centerY - 4);

    ctx.fillStyle  = '#8891a3';
    ctx.font       = '11px Inter';
    ctx.fillText('Total Alerts', centerX, centerY + 14);

  }, [data]);

  // FIX: tampilkan empty state jika tidak ada data
  if (!data || data.length === 0) {
    return (
      <div className="chart-card">
        <h3>🛑 Error Distribution</h3>
        <div style={{ padding: '32px', textAlign: 'center', color: '#8891a3' }}>
          <div style={{ fontSize: '32px' }}>✅</div>
          <div style={{ marginTop: '8px' }}>No errors in selected time range</div>
        </div>
      </div>
    );
  }

  return (
    <div className="chart-card">
      <h3>🛑 Error Distribution</h3>
      <div className="chart-container-inner">
        <canvas ref={canvasRef} width={400} height={300} style={{ maxWidth: '100%' }} />
      </div>
    </div>
  );
};