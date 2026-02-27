import React, { useState } from 'react';
import { PacketLossDashboard } from './PacketLossDashboard';
import { TimeRange } from '../types';

export const PacketLossPage: React.FC = () => {
  const [timeRange, setTimeRange] = useState<TimeRange>('1h');

  return (
    <div className="packet-loss-page">
      <PacketLossDashboard timeRange={timeRange} onTimeRangeChange={setTimeRange} />
    </div>
  );
};
