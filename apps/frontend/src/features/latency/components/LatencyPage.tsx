import React, { useState } from 'react';
import { LatencyDashboard } from './LatencyDashboard';

export const LatencyPage: React.FC = () => {
  const [timeRange, setTimeRange] = useState<string>('1h');

  return (
    <div className="latency-page">
      <LatencyDashboard 
        timeRange={timeRange}
        onTimeRangeChange={setTimeRange}
      />
    </div>
  );
};
