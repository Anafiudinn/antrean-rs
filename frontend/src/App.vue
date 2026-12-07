<template>
  <div class="min-h-screen">
    <component :is="activeComponent" @navigate="navigate" />
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue';
import KioskView from '@/views/KioskView.vue';
import DisplayView from '@/views/DisplayView.vue';
import OfficerView from '@/views/OfficerView.vue';
import QueueManagementView from '@/views/QueueManagementView.vue';
import MasterDataView from '@/views/MasterDataView.vue';
import SettingsView from '@/views/SettingsView.vue';
import { useQueueStore } from '@/stores/queueStore';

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

const activeComponent = computed(() => {
  if (currentView.value === 'kiosk') return KioskView;
  if (currentView.value === 'display') return DisplayView;
  if (currentView.value === 'queue-management') return QueueManagementView;
  if (currentView.value === 'master-data') return MasterDataView;
  if (currentView.value === 'settings') return SettingsView;
  return OfficerView;
});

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

// Jalankan koneksi WebSocket terpusat saat aplikasi dimuat
onMounted(() => {
  queueStore.connectWebSocket();
  window.addEventListener('popstate', handlePopState);
});

onUnmounted(() => window.removeEventListener('popstate', handlePopState));
</script>
