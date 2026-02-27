import React, { useState } from 'react';
import { MemoryUsageDashboard } from './MemoryUsageDashboard';
import { TimeRange } from '../memory-usage-types';
import '../styles/memory-usage.css';

export const MemoryUsagePage: React.FC = () => {
  const [timeRange, setTimeRange] = useState<TimeRange>('1h');

  return (
    <div className="memory-usage-page">
      <MemoryUsageDashboard
        timeRange={timeRange}
        onTimeRangeChange={setTimeRange}
      />
    </div>
  );
};
