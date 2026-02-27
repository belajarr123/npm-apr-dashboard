import React, { createContext, useContext, useState, ReactNode } from 'react';

export type TimeRangeValue = '1h' | '6h' | '24h' | '7d' | '30d' | 'custom';

export interface CustomRange {
  start: Date;
  end: Date;
}

export interface TimeRangeContextType {
  timeRange: TimeRangeValue;
  customRange: CustomRange | null;
  setTimeRange: (range: TimeRangeValue) => void;
  setCustomRange: (range: CustomRange | null) => void;
  getApiTimeRange: () => { start: string; end: string } | { range: TimeRangeValue };
}

const TimeRangeContext = createContext<TimeRangeContextType | undefined>(undefined);

export const TimeRangeProvider: React.FC<{ children: ReactNode }> = ({ children }) => {
  const [timeRange, setTimeRange] = useState<TimeRangeValue>('24h');
  const [customRange, setCustomRange] = useState<CustomRange | null>(null);

  const getApiTimeRange = () => {
    if (timeRange === 'custom' && customRange) {
      return {
        start: customRange.start.toISOString(),
        end: customRange.end.toISOString(),
      };
    }
    return { range: timeRange };
  };

  return (
    <TimeRangeContext.Provider
      value={{
        timeRange,
        customRange,
        setTimeRange,
        setCustomRange,
        getApiTimeRange,
      }}
    >
      {children}
    </TimeRangeContext.Provider>
  );
};

export const useTimeRange = () => {
  const context = useContext(TimeRangeContext);
  if (!context) {
    throw new Error('useTimeRange must be used within TimeRangeProvider');
  }
  return context;
};
