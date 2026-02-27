import React, { useState } from 'react';
import { DatabasePerformanceDashboard } from './DatabasePerformanceDashboard';
import { TimeRange } from '../database-performance-types';

export const DatabasePerformancePage: React.FC = () => {
  const [timeRange, setTimeRange] = useState<TimeRange>('1h');

  return (
    <div className="min-h-screen bg-gray-900">
      <DatabasePerformanceDashboard timeRange={timeRange} onTimeRangeChange={setTimeRange} />
    </div>
  );
};
