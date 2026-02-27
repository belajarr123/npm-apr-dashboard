import React from 'react';
import { LayerDistribution } from '../protocol-distribution-types';

interface LayerBreakdownProps {
  layers: LayerDistribution[];
}

export const LayerBreakdown: React.FC<LayerBreakdownProps> = ({ layers }) => {
  const formatBytes = (bytes: number): string => {
    if (bytes >= 1000000000) return `${(bytes / 1000000000).toFixed(0)} GB`;
    if (bytes >= 1000000) return `${(bytes / 1000000).toFixed(0)} MB`;
    return `${bytes} B`;
  };

  return (
    <div className="table-card">
      <h3>📋 Layer-wise Traffic Breakdown</h3>
      <div className="layer-breakdown">
        {layers.map((layer, idx) => (
          <div key={idx} className={`layer-item ${layer.layer}`}>
            <div className="layer-header">
              <span className="layer-number">{layer.layerNumber}</span>
              <span className="layer-name">{layer.layerName}</span>
            </div>
            <div className="layer-protocols">{layer.protocols}</div>
            <div className="layer-traffic">
              {formatBytes(layer.trafficVolume)} ({layer.trafficPercent}%)
            </div>
            <div className="layer-bar">
              <div className="layer-fill" style={{ width: `${layer.trafficPercent}%` }}></div>
            </div>
          </div>
        ))}
      </div>
    </div>
  );
};
