import React, { useState } from 'react';
import { ErrorRateDashboard } from './ErrorRateDashboard';

export const ErrorRatePage: React.FC = () => {
  const [timeRange, setTimeRange] = useState<string>('1h');

  return (
    <div className="error-rate-page">
      <ErrorRateDashboard 
        timeRange={timeRange}
        onTimeRangeChange={setTimeRange}
      />
    </div>
  );
};
