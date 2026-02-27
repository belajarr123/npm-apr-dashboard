import React, { useState } from 'react';
import { ResponseTimeDashboard } from './ResponseTimeDashboard';

export const ResponseTimePage: React.FC = () => {
  const [timeRange, setTimeRange] = useState<string>('1h');

  return (
    <div className="response-time-page">
      <ResponseTimeDashboard 
        timeRange={timeRange}
        onTimeRangeChange={setTimeRange}
      />
    </div>
  );
};
