import { defineStore } from 'pinia';
import { ref } from 'vue';

const defaultLokets = ['Loket 1', 'Loket 2', 'Loket 3'];
const readSelectedLoket = () => {
  try {
    const savedLoket = window.localStorage.getItem('antrean-admin-loket');
    return savedLoket?.trim() ? savedLoket : defaultLokets[0];
  } catch (error) {
    console.warn('Loket tersimpan tidak dapat dibaca dari localStorage:', error);
    return defaultLokets[0];
  }
};

export const useQueueStore = defineStore('queue', () => {
  const currentQueue = ref(null);
  const currentQueueId = ref(null);
  const currentLoket = ref(null);
  const selectedLoket = ref(readSelectedLoket());
  const availableLokets = ref(defaultLokets);
  const availableDesks = ref([]);
  const waitingList = ref([]);
  const calledQueues = ref([]);
  const wsStatus = ref('Disconnected');

  let ws = null;
  let reconnectTimer = null;
  let manualClose = false;

  const setSelectedLoket = (loket) => {
    if (typeof loket !== 'string' || !availableLokets.value.includes(loket)) return;
    selectedLoket.value = loket;
    try {
      window.localStorage.setItem('antrean-admin-loket', loket);
    } catch (error) {
      console.warn('Pilihan loket tidak dapat disimpan ke localStorage:', error);
    }
  };

  const setAvailableLokets = (lokets) => {
    const names = [...new Set(lokets.map((loket) => loket.trim()).filter(Boolean))];
    availableLokets.value = names.length ? names : defaultLokets;
    if (!availableLokets.value.includes(selectedLoket.value)) {
      setSelectedLoket(availableLokets.value[0]);
    }
  };

  const setAvailableDesks = (desks) => {
    availableDesks.value = desks
      .filter((desk) => desk.is_active)
      .map((desk) => ({ ...desk, category_ids: [...(desk.category_ids || [])] }));
    setAvailableLokets(availableDesks.value.map((desk) => desk.name));
  };

  const addWaitingQueue = (queue) => {
    if (!waitingList.value.some((item) => item.id === queue.id)) {
      waitingList.value.push(queue);
    }
  };

  const setWaitingQueues = (queues) => {
    const merged = new Map(queues.map((queue) => [queue.id, queue]));
    for (const queue of waitingList.value) {
      if (!merged.has(queue.id)) merged.set(queue.id, queue);
    }
    waitingList.value = Array.from(merged.values()).sort(
      (left, right) => new Date(left.created_at) - new Date(right.created_at),
    );
  };

  const setCalledQueues = (queues) => {
    calledQueues.value = queues
      .filter((queue) => queue.status === 'called')
      .sort((left, right) => new Date(left.called_at) - new Date(right.called_at));
  };

  const addCalledQueue = (queue) => {
    calledQueues.value = [
      ...calledQueues.value.filter((item) => item.id !== queue.id),
      queue,
    ].sort((left, right) => new Date(left.called_at) - new Date(right.called_at));
  };

  const resolveWebSocketUrl = () => {
    if (import.meta.env.VITE_WS_URL) {
      return import.meta.env.VITE_WS_URL;
    }
    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
    const host = window.location.hostname || 'localhost';
    return `${protocol}//${host}:8080/ws`;
  };

  const disconnectWebSocket = () => {
    manualClose = true;
    if (reconnectTimer) {
      clearTimeout(reconnectTimer);
      reconnectTimer = null;
    }
    if (ws) {
      ws.close();
      ws = null;
    }
    wsStatus.value = 'Disconnected';
  };

  const connectWebSocket = () => {
    if (ws && (ws.readyState === WebSocket.OPEN || ws.readyState === WebSocket.CONNECTING)) {
      return;
    }
    manualClose = false;
    ws = new WebSocket(resolveWebSocketUrl());

    ws.onopen = () => { wsStatus.value = 'Connected'; };
    ws.onclose = () => {
      wsStatus.value = 'Disconnected';
      ws = null;
      if (!manualClose) {
        reconnectTimer = setTimeout(connectWebSocket, 3000);
      }
    };

    ws.onmessage = (event) => {
      try {
        const message = JSON.parse(event.data);
        if (message.event === 'NEW_QUEUE') {
          addWaitingQueue(message.data);
        } else if (message.event === 'CALL_QUEUE') {
          currentQueueId.value = message.data.id;
          currentQueue.value = message.data.queue_number;
          currentLoket.value = message.data.loket;
          waitingList.value = waitingList.value.filter((queue) => queue.id !== message.data.id);
          addCalledQueue({
            ...message.data,
            loket_number: message.data.loket,
          });
        } else if (message.event === 'UPDATE_QUEUE_STATUS') {
          waitingList.value = waitingList.value.filter((queue) => queue.id !== message.data.id);
          calledQueues.value = calledQueues.value.filter((queue) => queue.id !== message.data.id);
          if (currentQueueId.value === message.data.id) {
            currentQueueId.value = null;
            currentQueue.value = null;
            currentLoket.value = null;
          }
        }
      } catch (err) {
        console.error('WebSocket parse error:', err);
      }
    };
  };

  return {
    currentQueue,
    currentQueueId,
    currentLoket,
    selectedLoket,
    availableLokets,
    availableDesks,
    waitingList,
    calledQueues,
    wsStatus,
    setSelectedLoket,
    setAvailableLokets,
    setAvailableDesks,
    addWaitingQueue,
    setWaitingQueues,
    setCalledQueues,
    addCalledQueue,
    connectWebSocket,
    disconnectWebSocket,
  };
});
