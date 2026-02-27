import { useState } from 'react';
import { useTimeRange, TimeRangeValue } from '../contexts/TimeRangeContext';
import { useTheme } from '../contexts/ThemeContext';

const TIME_RANGES = [
  { value: '1h', label: '1 Hour' },
  { value: '6h', label: '6 Hours' },
  { value: '24h', label: '24 Hours' },
  { value: '7d', label: '7 Days' },
  { value: '30d', label: '30 Days' },
  { value: 'custom', label: 'Custom' },
];

interface HeaderProps {
  onToggleSidebar?: () => void;
  isSidebarOpen?: boolean;
}

export default function Header({ onToggleSidebar, isSidebarOpen = true }: HeaderProps) {
  const [searchQuery, setSearchQuery] = useState('');
  const [showTimeDropdown, setShowTimeDropdown] = useState(false);
  const [showCustomModal, setShowCustomModal] = useState(false);
  const [customStart, setCustomStart] = useState('');
  const [customEnd, setCustomEnd] = useState('');

  const { timeRange, setTimeRange, setCustomRange } = useTimeRange();
  const { theme, toggleTheme } = useTheme();

  const handleTimeRangeChange = (value: TimeRangeValue) => {
    if (value === 'custom') {
      setShowCustomModal(true);
      setShowTimeDropdown(false);
    } else {
      setTimeRange(value);
      setCustomRange(null);
      setShowTimeDropdown(false);
    }
  };

  const handleCustomRangeApply = () => {
    if (customStart && customEnd) {
      setCustomRange({
        start: new Date(customStart),
        end: new Date(customEnd),
      });
      setTimeRange('custom');
      setShowCustomModal(false);
    }
  };

  const getCurrentLabel = () => {
    if (timeRange === 'custom') {
      return 'Custom Range';
    }
    return TIME_RANGES.find(r => r.value === timeRange)?.label || '24 Hours';
  };

  return (
    <>
      <header className="h-16 bg-cyber-dark border-b border-border-cyber px-6 flex items-center justify-between">
        {/* Sidebar Toggle Button */}
        {onToggleSidebar && (
          <button
            onClick={onToggleSidebar}
            className="mr-4 p-2 rounded-lg hover:bg-hover-cyan transition-all duration-300 group"
            title={isSidebarOpen ? 'Collapse Sidebar' : 'Expand Sidebar'}
          >
            <svg
              width="24"
              height="24"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              strokeWidth="2"
              strokeLinecap="round"
              strokeLinejoin="round"
              className={`text-accent-cyan transition-transform duration-300 ${
                isSidebarOpen ? '' : 'rotate-180'
              }`}
            >
              <line x1="3" y1="12" x2="21" y2="12" />
              <line x1="3" y1="6" x2="21" y2="6" />
              <line x1="3" y1="18" x2="21" y2="18" />
            </svg>
          </button>
        )}
        
        {/* Left Section - Breadcrumb */}
        <div className="flex items-center gap-2 text-sm">
          <span className="text-accent-cyan">Security</span>
          <span className="text-gray-500">/</span>
          <span className="text-gray-400">Overview</span>
        </div>

        {/* Center Section - Search */}
        <div className="flex-1 max-w-xl mx-8">
          <div className="relative">
            <input
              type="text"
              value={searchQuery}
              onChange={(e) => setSearchQuery(e.target.value)}
              placeholder="Search across all modules... (Ctrl+K)"
              className="input-cyber w-full pl-10"
            />
            <div className="absolute left-3 top-1/2 -translate-y-1/2 text-gray-500">
              🔍
            </div>
            {searchQuery && (
              <button
                onClick={() => setSearchQuery('')}
                className="absolute right-3 top-1/2 -translate-y-1/2 text-gray-500 hover:text-gray-300"
              >
                ✕
              </button>
            )}
          </div>
        </div>

        {/* Right Section - Time Filter & Actions */}
        <div className="flex items-center gap-4">
          {/* Time Range Filter */}
          <div className="relative">
            <button
              onClick={() => setShowTimeDropdown(!showTimeDropdown)}
              className="flex items-center gap-2 px-4 py-2 rounded-lg bg-cyber-bg border border-border-cyber hover:border-accent-cyan transition-colors"
            >
              <span className="text-sm">⏱️</span>
              <span className="text-sm text-gray-200">{getCurrentLabel()}</span>
              <span className="text-xs text-gray-500">{showTimeDropdown ? '▲' : '▼'}</span>
            </button>

            {showTimeDropdown && (
              <>
                <div 
                  className="fixed inset-0 z-40" 
                  onClick={() => setShowTimeDropdown(false)}
                />
                <div className="absolute right-0 mt-2 w-48 bg-cyber-dark border border-border-cyber rounded-lg shadow-xl z-50">
                  {TIME_RANGES.map((range) => (
                    <button
                      key={range.value}
                      onClick={() => handleTimeRangeChange(range.value as TimeRangeValue)}
                      className={`w-full text-left px-4 py-2 text-sm hover:bg-hover-cyan transition-colors first:rounded-t-lg last:rounded-b-lg ${
                        timeRange === range.value ? 'text-accent-cyan bg-hover-cyan' : 'text-gray-300'
                      }`}
                    >
                      {range.label}
                    </button>
                  ))}
                </div>
              </>
            )}
          </div>

          {/* Divider */}
          <div className="w-px h-8 bg-border-cyber" />

          {/* Notifications */}
          <button className="relative p-2 rounded-lg hover:bg-hover-cyan transition-colors group">
            <span className="text-xl">🔔</span>
            <span className="absolute top-1 right-1 w-2 h-2 bg-yellow-400 rounded-full animate-pulse" />
          </button>

          {/* Alerts */}
          <button className="relative p-2 rounded-lg hover:bg-hover-cyan transition-colors group">
            <span className="text-xl">🔔</span>
            <span className="absolute top-1 right-1 w-5 h-5 bg-severity-critical rounded-full text-[10px] font-bold flex items-center justify-center">
              3
            </span>
          </button>

          {/* Theme Toggle */}
          <button 
            onClick={toggleTheme}
            className="p-2 rounded-lg hover:bg-hover-cyan transition-all duration-300 group"
            title={theme === 'dark' ? 'Switch to Light Mode' : 'Switch to Dark Mode'}
          >
            <span className="text-xl transition-transform duration-300 group-hover:scale-110 inline-block">
              {theme === 'dark' ? '🌙' : '☀️'}
            </span>
          </button>

          {/* Divider */}
          <div className="w-px h-8 bg-border-cyber" />

          {/* User Profile */}
          <button className="flex items-center gap-3 px-3 py-2 rounded-lg hover:bg-hover-cyan transition-colors">
            <div className="w-8 h-8 rounded-full bg-gradient-cyan flex items-center justify-center">
              <span className="text-sm">👤</span>
            </div>
            <div className="text-left">
              <p className="text-sm font-medium text-gray-200">Admin</p>
              <p className="text-xs text-gray-500">Online</p>
            </div>
          </button>
        </div>
      </header>

      {/* Custom Date Range Modal */}
      {showCustomModal && (
        <div className="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center z-50">
          <div className="bg-cyber-dark border border-border-cyber rounded-lg p-6 w-96">
            <h3 className="text-lg font-semibold text-accent-cyan mb-4">Select Custom Date Range</h3>
            
            <div className="space-y-4">
              <div>
                <label className="block text-sm text-gray-400 mb-2">Start Date & Time</label>
                <input
                  type="datetime-local"
                  value={customStart}
                  onChange={(e) => setCustomStart(e.target.value)}
                  className="w-full px-3 py-2 bg-cyber-bg border border-border-cyber rounded-lg text-gray-200 focus:border-accent-cyan focus:outline-none"
                  style={{ colorScheme: theme }}
                />
              </div>

              <div>
                <label className="block text-sm text-gray-400 mb-2">End Date & Time</label>
                <input
                  type="datetime-local"
                  value={customEnd}
                  onChange={(e) => setCustomEnd(e.target.value)}
                  className="w-full px-3 py-2 bg-cyber-bg border border-border-cyber rounded-lg text-gray-200 focus:border-accent-cyan focus:outline-none"
                  style={{ colorScheme: theme }}
                />
              </div>
            </div>

            <div className="flex gap-3 mt-6">
              <button
                onClick={() => setShowCustomModal(false)}
                className="flex-1 px-4 py-2 rounded-lg border border-border-cyber text-gray-400 hover:bg-hover-cyan transition-colors"
              >
                Cancel
              </button>
              <button
                onClick={handleCustomRangeApply}
                disabled={!customStart || !customEnd}
                className="flex-1 px-4 py-2 rounded-lg bg-accent-cyan text-cyber-dark font-semibold hover:bg-opacity-90 transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
              >
                Apply
              </button>
            </div>
          </div>
        </div>
      )}
    </>
  );
}
