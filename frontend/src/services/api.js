import axios from 'axios';

const resolveBackendApiUrl = () => {
  if (import.meta.env.VITE_API_BASE_URL) {
    return import.meta.env.VITE_API_BASE_URL;
  }
  const protocol = window.location.protocol === 'https:' ? 'https:' : 'http:';
  const host = window.location.hostname || 'localhost';
  return `${protocol}//${host}:8080/api`;
};

const api = axios.create({
  baseURL: resolveBackendApiUrl(),
  headers: {
    'Content-Type': 'application/json',
  },
});

const printAgent = axios.create({
  baseURL: import.meta.env.VITE_PRINT_AGENT_URL || 'http://localhost:8081',
  timeout: 1500,
  headers: {
    'Content-Type': 'application/json',
  },
});

export default {
  // Backend Go API
  listWaitingQueues() {
    return api.get('/queues');
  },
  listCalledQueues() {
    return api.get('/queues/called');
  },
  listRecentCalls() {
    return api.get('/queues/recent');
  },
  createQueue(categoryId, prefix) {
    return api.post('/queues', { category_id: categoryId, prefix });
  },
  callQueue(id, loket) {
    return api.post('/queues/call', { id, loket });
  },
  callNextQueue(loket) {
    return api.post('/queues/call-next', { loket });
  },
  updateQueueStatus(id, status) {
    return api.post('/queues/status', { id, status });
  },
  listCategories(activeOnly = false) {
    return api.get('/categories', { params: activeOnly ? { active: 1 } : {} });
  },
  createCategory(data) {
    return api.post('/categories', data);
  },
  updateCategory(id, data) {
    return api.put(`/categories/${id}`, data);
  },
  deleteCategory(id) {
    return api.delete(`/categories/${id}`);
  },
  listDesks() {
    return api.get('/desks');
  },
  createDesk(data) {
    return api.post('/desks', data);
  },
  updateDesk(id, data) {
    return api.put(`/desks/${id}`, data);
  },
  deleteDesk(id) {
    return api.delete(`/desks/${id}`);
  },
  listVouchers() {
    return api.get('/vouchers');
  },
  createVoucher(data) {
    return api.post('/vouchers', data);
  },
  updateVoucher(id, data) {
    return api.put(`/vouchers/${id}`, data);
  },
  deleteVoucher(id) {
    return api.delete(`/vouchers/${id}`);
  },
  getSettings() {
    return api.get('/settings');
  },
  saveSettings(settings) {
    return api.put('/settings', settings);
  },
  
  // Local Print Agent Kiosk API
  printTicket(data) {
    return printAgent.post('/print', data);
  }
};
