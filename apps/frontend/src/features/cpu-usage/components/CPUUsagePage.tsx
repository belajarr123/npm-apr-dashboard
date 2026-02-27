import React, { useState } from 'react';
import { CPUUsageDashboard } from './CPUUsageDashboard';
import { TimeRange } from '../cpu-usage-types';
import '../styles/cpu-usage.css';

export const CPUUsagePage: React.FC = () => {
  const [timeRange, setTimeRange] = useState<TimeRange>('1h');

  return (
    <div className="cpu-usage-page">
      <CPUUsageDashboard
        timeRange={timeRange}
        onTimeRangeChange={setTimeRange}
      />
    </div>
  );
};
