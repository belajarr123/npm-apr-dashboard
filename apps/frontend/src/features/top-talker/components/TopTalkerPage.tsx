import React, { useState } from 'react';
import { TopTalkerDashboard } from './TopTalkerDashboard';
import { TimeRange } from '../top-talker-types';
import '../styles/top-talker.css';

export const TopTalkerPage: React.FC = () => {
  const [timeRange, setTimeRange] = useState<TimeRange>('1h');

  return (
    <div className="top-talker-page">
      <TopTalkerDashboard 
        timeRange={timeRange}
        onTimeRangeChange={setTimeRange}
      />
    </div>
  );
};
