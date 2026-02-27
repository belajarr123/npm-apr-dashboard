import React from 'react';
import type { BandwidthStats } from '../bandwidth-analysis-types';

interface Props {
  stats: BandwidthStats;
}

const BandwidthGauge: React.FC<Props> = ({ stats }) => {
  const utilizationPct = Math.min(stats.utilizationPercent, 100);

  // colour the gauge bar based on utilization level
  const gaugeColor =
    utilizationPct >= 85 ? 'linear-gradient(90deg, #ff6600, #ff0066)' :
    utilizationPct >= 60 ? 'linear-gradient(90deg, #ffaa00, #00ffff)' :
                           'linear-gradient(90deg, #00ff88, #00ffff)';

  const cardStyle: React.CSSProperties = {
    background: 'rgba(20, 30, 60, 0.6)',
    border: '1px solid rgba(0, 255, 255, 0.2)',
    borderRadius: '12px',
    padding: '20px',
    marginBottom: '20px',
  };

  return (
    <div style={cardStyle}>
      <h3 style={{ fontSize: '1.1rem', fontWeight: 600, marginBottom: '20px', color: '#e8edf4' }}>
        📊 Real-time Bandwidth Usage
      </h3>

      <div style={{ display: 'grid', gridTemplateColumns: '2fr 1fr', gap: '30px', alignItems: 'start' }}>
        {/* Gauge */}
        <div>
          <div style={{
            height: '60px',
            background: 'rgba(0, 255, 255, 0.1)',
            borderRadius: '30px',
            overflow: 'hidden',
            border: '2px solid rgba(0, 255, 255, 0.3)',
          }}>
            <div style={{
              width: `${utilizationPct}%`,
              height: '100%',
              background: gaugeColor,
              borderRadius: '30px',
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'flex-end',
              paddingRight: '20px',
              transition: 'width 0.6s ease',
            }}>
              <span style={{
                fontSize: '1.5rem',
                fontWeight: 700,
                fontFamily: "'JetBrains Mono', monospace",
                color: '#0a0e1a',
                textShadow: '0 0 10px rgba(255,255,255,0.5)',
              }}>
                {stats.currentBandwidthMbps} Mbps
              </span>
            </div>
          </div>

          <div style={{ display: 'flex', justifyContent: 'space-between', marginTop: '10px', fontSize: '0.9rem', color: '#8891a3' }}>
            <span>0</span>
            <span style={{ color: '#00ffff', fontWeight: 600 }}>{stats.capacityMbps} Mbps Capacity</span>
            <span>{stats.capacityMbps}</span>
          </div>
        </div>

        {/* Upload / Download split */}
        <div style={{ display: 'flex', flexDirection: 'column', gap: '15px' }}>
          {/* Upload */}
          <div style={{
            background: 'rgba(20, 30, 60, 0.6)',
            border: '2px solid #ff6600',
            borderRadius: '12px',
            padding: '16px',
            textAlign: 'center',
          }}>
            <div style={{ fontSize: '1.6rem', marginBottom: '6px' }}>⬆️</div>
            <div style={{ fontSize: '0.85rem', color: '#8891a3', marginBottom: '6px' }}>Upload</div>
            <div style={{ fontSize: '1.6rem', fontWeight: 700, fontFamily: "'JetBrains Mono', monospace", color: '#ff6600' }}>
              {stats.uploadMbps} Mbps
            </div>
            <div style={{ fontSize: '0.85rem', color: '#00ff88', fontWeight: 600, marginTop: '4px' }}>
              {((stats.uploadMbps / (stats.uploadMbps + stats.downloadMbps)) * 100).toFixed(0)}%
            </div>
          </div>

          {/* Download */}
          <div style={{
            background: 'rgba(20, 30, 60, 0.6)',
            border: '2px solid #00ffff',
            borderRadius: '12px',
            padding: '16px',
            textAlign: 'center',
          }}>
            <div style={{ fontSize: '1.6rem', marginBottom: '6px' }}>⬇️</div>
            <div style={{ fontSize: '0.85rem', color: '#8891a3', marginBottom: '6px' }}>Download</div>
            <div style={{ fontSize: '1.6rem', fontWeight: 700, fontFamily: "'JetBrains Mono', monospace", color: '#00ffff' }}>
              {stats.downloadMbps} Mbps
            </div>
            <div style={{ fontSize: '0.85rem', color: '#00ff88', fontWeight: 600, marginTop: '4px' }}>
              {((stats.downloadMbps / (stats.uploadMbps + stats.downloadMbps)) * 100).toFixed(0)}%
            </div>
          </div>
        </div>
      </div>
    </div>
  );
};

export default BandwidthGauge;
