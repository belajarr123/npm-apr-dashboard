import React from 'react';
import { QualityMetrics } from '../types';

interface QualityMetricsGridProps {
  metrics: QualityMetrics;
}

export const QualityMetricsGrid: React.FC<QualityMetricsGridProps> = ({ metrics }) => {
  const getQualityStatus = (value: number): { label: string; color: string } => {
    if (value >= 99.5) return { label: 'Excellent', color: 'text-green-400' };
    if (value >= 95) return { label: 'Good', color: 'text-cyan-400' };
    return { label: 'Fair', color: 'text-yellow-400' };
  };

  const getProgressColor = (value: number): string => {
    if (value >= 99.5) return 'bg-green-500';
    if (value >= 95) return 'bg-cyan-500';
    return 'bg-yellow-500';
  };

  const qualityMetrics = [
    {
      icon: '📦',
      title: 'Packet Delivery',
      value: metrics.packetDelivery ?? 0,
      barWidth: metrics.packetDelivery ?? 0,
    },
    {
      icon: '🔄',
      title: 'Retransmission Rate',
      value: metrics.retransmissionRate ?? 0,
      barWidth: Math.min((metrics.retransmissionRate ?? 0) * 10, 100),
      inverted: true, // Lower is better
    },
    {
      icon: '⏱️',
      title: 'In-Order Delivery',
      value: metrics.inOrderDelivery ?? 0,
      barWidth: metrics.inOrderDelivery ?? 0,
    },
    {
      icon: '✅',
      title: 'Overall Reliability',
      value: metrics.overallReliability ?? 0,
      barWidth: metrics.overallReliability ?? 0,
    },
  ];

  return (
    <div className="bg-gray-800/50 backdrop-blur-sm rounded-xl p-6 border border-gray-700/50">
      <h3 className="text-lg font-semibold text-white mb-6 flex items-center gap-2">
        <span className="text-blue-500">📊</span>
        Network Quality Metrics
      </h3>

      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6">
        {qualityMetrics.map((metric, index) => {
          const status = getQualityStatus(metric.value);
          
          return (
            <div
              key={index}
              className="bg-gray-900/50 rounded-lg p-4 border border-gray-700/50 hover:border-gray-600 transition-all"
            >
              {/* Header */}
              <div className="flex items-center gap-3 mb-4">
                <div className="w-10 h-10 bg-gray-800 rounded-lg flex items-center justify-center text-2xl">
                  {metric.icon}
                </div>
                <div className="flex-1">
                  <div className="text-sm text-gray-400">
                    {metric.title}
                  </div>
                </div>
              </div>

              {/* Value */}
              <div className="text-3xl font-bold text-white mb-3">
                {(metric.value ?? 0).toFixed(2)}%
              </div>

              {/* Progress Bar */}
              <div className="mb-3">
                <div className="h-2 bg-gray-700 rounded-full overflow-hidden">
                  <div
                    className={`h-full ${getProgressColor(metric.inverted ? 100 - metric.value : metric.value)} transition-all`}
                    style={{ width: `${metric.barWidth}%` }}
                  />
                </div>
              </div>

              {/* Status */}
              <div className={`text-sm font-medium ${status.color}`}>
                {status.label}
              </div>
            </div>
          );
        })}
      </div>
    </div>
  );
};