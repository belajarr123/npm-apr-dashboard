import React from 'react';
import type { MLModelMetrics } from '../types';

interface MLMetricsProps {
  metrics: MLModelMetrics;
}

export const MLMetrics: React.FC<MLMetricsProps> = ({ metrics }) => {
  const formatLastUpdate = (timestamp: string): string => {
    const date = new Date(timestamp);
    const now = new Date();
    const diffMs = now.getTime() - date.getTime();
    const diffHours = Math.floor(diffMs / (1000 * 60 * 60));
    
    if (diffHours < 1) return 'Updated less than 1h ago';
    if (diffHours === 1) return 'Updated 1h ago';
    return `Updated ${diffHours}h ago`;
  };

  return (
    <div className="table-card">
      <h3>🤖 ML Model Performance</h3>
      <p className="ml-update-time">{formatLastUpdate(metrics.lastModelUpdate)}</p>
      <div className="ml-metrics">
        <div className="ml-metric">
          <div className="metric-icon">🎯</div>
          <div className="metric-label">Detection Accuracy</div>
          <div className="metric-value">{metrics.detectionAccuracy.toFixed(1)}%</div>
          <div className="metric-bar">
            <div className="metric-fill" style={{ width: `${metrics.detectionAccuracy}%` }}></div>
          </div>
          <div className="metric-details">
            {metrics.totalPredictions.toLocaleString()} predictions
          </div>
        </div>

        <div className="ml-metric">
          <div className="metric-icon">✅</div>
          <div className="metric-label">True Positive Rate (Recall)</div>
          <div className="metric-value">{metrics.truePositiveRate.toFixed(1)}%</div>
          <div className="metric-bar">
            <div className="metric-fill" style={{ width: `${metrics.truePositiveRate}%` }}></div>
          </div>
          <div className="metric-details">
            {metrics.truePositives.toLocaleString()} / {(metrics.truePositives + metrics.falseNegatives).toLocaleString()} anomalies detected
          </div>
        </div>

        <div className="ml-metric">
          <div className="metric-icon">❌</div>
          <div className="metric-label">False Positive Rate</div>
          <div className="metric-value">{metrics.falsePositiveRate.toFixed(1)}%</div>
          <div className="metric-bar">
            <div className="metric-fill-bad" style={{ width: `${metrics.falsePositiveRate}%` }}></div>
          </div>
          <div className="metric-details">
            {metrics.falsePositives.toLocaleString()} false alarms
          </div>
        </div>

        <div className="ml-metric">
          <div className="metric-icon">📊</div>
          <div className="metric-label">Precision</div>
          <div className="metric-value">{metrics.precision.toFixed(1)}%</div>
          <div className="metric-bar">
            <div className="metric-fill" style={{ width: `${metrics.precision}%` }}></div>
          </div>
          <div className="metric-details">
            {metrics.truePositives.toLocaleString()} / {(metrics.truePositives + metrics.falsePositives).toLocaleString()} flagged correctly
          </div>
        </div>

        <div className="ml-metric">
          <div className="metric-icon">🎪</div>
          <div className="metric-label">F1 Score</div>
          <div className="metric-value">{metrics.f1Score.toFixed(1)}%</div>
          <div className="metric-bar">
            <div className="metric-fill" style={{ width: `${metrics.f1Score}%` }}></div>
          </div>
          <div className="metric-details">
            Harmonic mean of precision & recall
          </div>
        </div>

        <div className="ml-metric">
          <div className="metric-icon">📈</div>
          <div className="metric-label">Model Statistics</div>
          <div className="metric-stats-grid">
            <div className="stat-item">
              <span className="stat-label">TP:</span>
              <span className="stat-value success">{metrics.truePositives.toLocaleString()}</span>
            </div>
            <div className="stat-item">
              <span className="stat-label">FP:</span>
              <span className="stat-value warning">{metrics.falsePositives.toLocaleString()}</span>
            </div>
            <div className="stat-item">
              <span className="stat-label">TN:</span>
              <span className="stat-value info">{metrics.trueNegatives.toLocaleString()}</span>
            </div>
            <div className="stat-item">
              <span className="stat-label">FN:</span>
              <span className="stat-value danger">{metrics.falseNegatives.toLocaleString()}</span>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
};
