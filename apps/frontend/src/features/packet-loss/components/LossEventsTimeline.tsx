import React from 'react';
import { LossEvent } from '../types';

interface LossEventsTimelineProps {
  events: LossEvent[];
}

export const LossEventsTimeline: React.FC<LossEventsTimelineProps> = ({ events }) => {
  const formatNumber = (num: number): string => {
    if (num >= 1000000) return `${(num / 1000000).toFixed(1)}M`;
    if (num >= 1000) return `${(num / 1000).toFixed(1)}K`;
    return num.toLocaleString();
  };

  const getImpactBadge = (impact: string) => {
    const impactStyles: Record<string, string> = {
      'Low': 'bg-green-500/20 text-green-400 border-green-500/30',
      'Medium': 'bg-yellow-500/20 text-yellow-400 border-yellow-500/30',
      'High': 'bg-orange-500/20 text-orange-400 border-orange-500/30',
      'Critical': 'bg-red-500/20 text-red-400 border-red-500/30',
    };

    return (
      <span className={`px-3 py-1 rounded-full text-xs font-medium border ${impactStyles[impact] || impactStyles['Low']}`}>
        {impact}
      </span>
    );
  };

  const getStatusBadge = (status: string) => {
    const statusStyles: Record<string, string> = {
      'Resolved': 'bg-green-500/20 text-green-400 border-green-500/30',
      'Active': 'bg-red-500/20 text-red-400 border-red-500/30',
      'Monitoring': 'bg-blue-500/20 text-blue-400 border-blue-500/30',
    };

    return (
      <span className={`px-3 py-1 rounded-full text-xs font-medium border ${statusStyles[status] || statusStyles['Resolved']}`}>
        {status}
      </span>
    );
  };

  return (
    <div className="bg-gray-800/50 backdrop-blur-sm rounded-xl border border-gray-700/50 overflow-hidden">
      {/* Header */}
      <div className="p-4 border-b border-gray-700">
        <h3 className="text-lg font-semibold text-white flex items-center gap-2">
          <span className="text-yellow-500">⚠️</span>
          Recent Packet Loss Events
        </h3>
      </div>

      {/* Table */}
      <div className="overflow-x-auto">
        <table className="w-full">
          <thead className="bg-gray-900/50">
            <tr>
              <th className="px-4 py-3 text-left text-xs font-medium text-gray-400 uppercase tracking-wider">
                Timestamp
              </th>
              <th className="px-4 py-3 text-left text-xs font-medium text-gray-400 uppercase tracking-wider">
                Interface
              </th>
              <th className="px-4 py-3 text-right text-xs font-medium text-gray-400 uppercase tracking-wider">
                Duration
              </th>
              <th className="px-4 py-3 text-right text-xs font-medium text-gray-400 uppercase tracking-wider">
                Packets Lost
              </th>
              <th className="px-4 py-3 text-right text-xs font-medium text-gray-400 uppercase tracking-wider">
                Loss Rate
              </th>
              <th className="px-4 py-3 text-center text-xs font-medium text-gray-400 uppercase tracking-wider">
                Impact
              </th>
              <th className="px-4 py-3 text-center text-xs font-medium text-gray-400 uppercase tracking-wider">
                Status
              </th>
            </tr>
          </thead>
          <tbody className="divide-y divide-gray-700">
            {events.length === 0 ? (
              <tr>
                <td colSpan={7} className="px-4 py-8 text-center text-gray-500">
                  No recent events
                </td>
              </tr>
            ) : (
              events.map((event, idx) => (
                <tr key={idx} className="hover:bg-gray-700/30 transition-colors">
                  <td className="px-4 py-3 text-sm text-gray-300">
                    {event.timestamp}
                  </td>
                  <td className="px-4 py-3 text-sm text-white font-medium">
                    {event.interface}
                  </td>
                  <td className="px-4 py-3 text-right text-sm text-gray-300">
                    {event.duration}s
                  </td>
                  <td className="px-4 py-3 text-right text-sm text-gray-300">
                    {formatNumber(event.packetsLost)}
                  </td>
                  <td className="px-4 py-3 text-right text-sm text-cyan-400 font-semibold">
                    {event.lossRate}%
                  </td>
                  <td className="px-4 py-3 text-center">
                    {getImpactBadge(event.impact)}
                  </td>
                  <td className="px-4 py-3 text-center">
                    {getStatusBadge(event.status)}
                  </td>
                </tr>
              ))
            )}
          </tbody>
        </table>
      </div>
    </div>
  );
};