import React, { useEffect, useRef } from 'react';
import { DurationBucket } from '../transaction-tracing-types';

interface DurationDistributionChartProps {
  distribution: DurationBucket[];
}

export const DurationDistributionChart: React.FC<DurationDistributionChartProps> = ({ distribution }) => {
  const canvasRef = useRef<HTMLCanvasElement>(null);

  useEffect(() => {
    if (!canvasRef.current || !distribution || distribution.length === 0) return;

    const canvas = canvasRef.current;
    const ctx = canvas.getContext('2d');
    if (!ctx) return;

    // Set internal resolution (DPI aware)
    const width = canvas.width;
    const height = canvas.height;
    const padding = 60;
    const chartHeight = height - padding * 2;
    const barWidth = (width - padding * 2) / distribution.length;
    const maxCount = Math.max(...distribution.map(d => d.count), 1);

    ctx.clearRect(0, 0, width, height);

    // Draw bars
    distribution.forEach((bucket, index) => {
      const barHeight = (bucket.count / maxCount) * chartHeight;
      const x = padding + index * barWidth;
      const y = height - padding - barHeight;

      // Create Gradient for bar
      const gradient = ctx.createLinearGradient(x, y, x, height - padding);
      gradient.addColorStop(0, 'rgba(0, 255, 255, 0.8)');
      gradient.addColorStop(1, 'rgba(170, 0, 255, 0.2)');

      ctx.fillStyle = gradient;
      ctx.fillRect(x + 5, y, barWidth - 10, barHeight);

      // Add border top to bar
      ctx.strokeStyle = '#00ffff';
      ctx.lineWidth = 2;
      ctx.beginPath();
      ctx.moveTo(x + 5, y);
      ctx.lineTo(x + barWidth - 5, y);
      ctx.stroke();

      // Labels Configuration
      ctx.fillStyle = '#e8edf4';
      ctx.font = '10px JetBrains Mono';
      ctx.textAlign = 'center';
      
      // PERBAIKAN: Membuat label range dari minMs dan maxMs
      const rangeLabel = `${bucket.minMs}-${bucket.maxMs}ms`;
      
      ctx.save();
      ctx.translate(x + barWidth / 2, height - padding + 15);
      ctx.rotate(-Math.PI / 4);
      ctx.fillText(rangeLabel, 0, 0);
      ctx.restore();

      // Count label (di atas bar)
      if (bucket.count > 0) {
        ctx.fillStyle = '#00ffff';
        ctx.fillText(bucket.count.toString(), x + barWidth / 2, y - 10);
      }
    });

    // Draw Axes
    ctx.strokeStyle = 'rgba(136, 145, 163, 0.3)';
    ctx.lineWidth = 1;

    // Y-axis
    ctx.beginPath();
    ctx.moveTo(padding, padding);
    ctx.lineTo(padding, height - padding);
    ctx.stroke();

    // X-axis
    ctx.beginPath();
    ctx.moveTo(padding, height - padding);
    ctx.lineTo(width - padding, height - padding);
    ctx.stroke();

    // Y-axis label
    ctx.fillStyle = '#8891a3';
    ctx.font = '12px Rajdhani';
    ctx.textAlign = 'center';
    ctx.save();
    ctx.translate(20, height / 2);
    ctx.rotate(-Math.PI / 2);
    ctx.fillText('TRACE COUNT', 0, 0);
    ctx.restore();

  }, [distribution]);

  return (
    <div className="table-card chart-container">
      <h3>⏱️ Duration Distribution</h3>
      <canvas 
        ref={canvasRef} 
        width={310} 
        height={220} 
        style={{ width: '100%', height: 'auto' }}
      />
    </div>
  );
};