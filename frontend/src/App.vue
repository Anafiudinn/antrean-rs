<template>
  <div class="min-h-screen">
    <component :is="activeComponent" @navigate="navigate" />
  </div>
</template>

<script setup>
import { ref, computed, defineAsyncComponent, onMounted, onUnmounted } from 'vue';
import { useQueueStore } from '@/stores/queueStore';

const viewComponents = {
  kiosk: defineAsyncComponent(() => import('@/views/KioskView.vue')),
  display: defineAsyncComponent(() => import('@/views/DisplayView.vue')),
  officer: defineAsyncComponent(() => import('@/views/OfficerView.vue')),
  'queue-management': defineAsyncComponent(() => import('@/views/QueueManagementView.vue')),
  'master-data': defineAsyncComponent(() => import('@/views/MasterDataView.vue')),
  settings: defineAsyncComponent(() => import('@/views/SettingsView.vue')),
};

const queueStore = useQueueStore();
const viewByPath = {
  '/kiosk': 'kiosk',
  '/display': 'display',
  '/petugas': 'officer',
  '/petugas/antrean': 'queue-management',
  '/petugas/master-data': 'master-data',
  '/petugas/pengaturan': 'settings',
};
const currentView = ref(viewByPath[window.location.pathname] || 'officer');

const activeComponent = computed(() => viewComponents[currentView.value] || viewComponents.officer);

const pathByView = Object.fromEntries(Object.entries(viewByPath).map(([path, view]) => [view, path]));

const navigate = (target) => {
  const path = pathByView[target] || target;
  const view = viewByPath[path] || 'officer';
  if (window.location.pathname !== path) window.history.pushState({}, '', path);
  currentView.value = view;
};

const handlePopState = () => {
  currentView.value = viewByPath[window.location.pathname] || 'officer';
};

const handlePageHide = () => {
  queueStore.disconnectWebSocket();
};

const handlePageShow = (event) => {
  if (event.persisted) {
    queueStore.connectWebSocket();
  }
};

// Jalankan koneksi WebSocket terpusat saat aplikasi dimuat
onMounted(() => {
  queueStore.connectWebSocket();
  window.addEventListener('popstate', handlePopState);
  window.addEventListener('pagehide', handlePageHide);
  window.addEventListener('pageshow', handlePageShow);
});

onUnmounted(() => {
  queueStore.disconnectWebSocket();
  window.removeEventListener('popstate', handlePopState);
  window.removeEventListener('pagehide', handlePageHide);
  window.removeEventListener('pageshow', handlePageShow);
});
</script>
