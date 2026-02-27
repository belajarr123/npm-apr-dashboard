/**
 * Utility functions for safe numeric formatting
 * These functions prevent "Cannot read properties of undefined (reading 'toFixed')" errors
 */

/**
 * Safely formats a number to fixed decimal places
 * @param value - The number to format (can be null or undefined)
 * @param decimals - Number of decimal places (default: 2)
 * @returns Formatted string with specified decimal places
 */
export const safeToFixed = (value: number | null | undefined, decimals: number = 2): string => {
  return (value ?? 0).toFixed(decimals);
};

/**
 * Safely formats a number as a percentage
 * @param value - The number to format (can be null or undefined)
 * @param decimals - Number of decimal places (default: 2)
 * @returns Formatted percentage string
 */
export const safePercent = (value: number | null | undefined, decimals: number = 2): string => {
  return `${safeToFixed(value, decimals)}%`;
};

/**
 * Safely formats large numbers with K/M/B suffixes
 * @param value - The number to format (can be null or undefined)
 * @param decimals - Number of decimal places (default: 1)
 * @returns Formatted string with suffix
 */
export const formatNumber = (value: number | null | undefined, decimals: number = 1): string => {
  const num = value ?? 0;
  
  if (num >= 1_000_000_000) {
    return `${(num / 1_000_000_000).toFixed(decimals)}B`;
  }
  if (num >= 1_000_000) {
    return `${(num / 1_000_000).toFixed(decimals)}M`;
  }
  if (num >= 1_000) {
    return `${(num / 1_000).toFixed(decimals)}K`;
  }
  
  return num.toLocaleString();
};

/**
 * Safely formats bytes to human-readable format
 * @param bytes - The number of bytes (can be null or undefined)
 * @param decimals - Number of decimal places (default: 0 for GB/MB, 2 for KB)
 * @returns Formatted string with unit
 */
export const formatBytes = (bytes: number | null | undefined, decimals: number = 0): string => {
  const value = bytes ?? 0;
  
  if (value >= 1_000_000_000) {
    return `${(value / 1_000_000_000).toFixed(decimals)} GB`;
  }
  if (value >= 1_000_000) {
    return `${(value / 1_000_000).toFixed(decimals)} MB`;
  }
  if (value >= 1_000) {
    return `${(value / 1_000).toFixed(2)} KB`;
  }
  
  return `${value} B`;
};

/**
 * Safely gets the absolute value and formats it
 * @param value - The number (can be null or undefined)
 * @param decimals - Number of decimal places (default: 2)
 * @returns Formatted absolute value
 */
export const safeAbsToFixed = (value: number | null | undefined, decimals: number = 2): string => {
  return Math.abs(value ?? 0).toFixed(decimals);
};

/**
 * Safely formats a rate of change with +/- prefix
 * @param value - The change value (can be null or undefined)
 * @param decimals - Number of decimal places (default: 2)
 * @returns Formatted change string with +/- prefix
 */
export const formatChange = (value: number | null | undefined, decimals: number = 2): string => {
  const num = value ?? 0;
  const prefix = num >= 0 ? '+' : '';
  return `${prefix}${num.toFixed(decimals)}`;
};

/**
 * Safely checks if a value is valid for calculations
 * @param value - The value to check
 * @returns true if value is a valid number
 */
export const isValidNumber = (value: any): value is number => {
  return typeof value === 'number' && !isNaN(value) && isFinite(value);
};

/**
 * Safely ensures a value is a valid number
 * @param value - The value to normalize
 * @param defaultValue - Default value to use if invalid (default: 0)
 * @returns Valid number
 */
export const ensureNumber = (value: any, defaultValue: number = 0): number => {
  return isValidNumber(value) ? value : defaultValue;
};