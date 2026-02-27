import axios from 'axios';

export const apiClient = axios.create({
  baseURL: '/api', // proxy via vite
  timeout: 10000,
  headers: { 'Content-Type': 'application/json' },
});