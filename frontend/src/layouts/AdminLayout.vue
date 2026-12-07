<template>
  <div class="admin-shell min-h-screen bg-[#f3f6f9] text-[#202b3c]">
    <AdminTopbar
      :current-loket="queueStore.selectedLoket"
      :lokets="queueStore.availableLokets"
      :notifications="notifications"
      :notification-count="queueStore.waitingList.length"
      :loket-error="headerError"
      @toggle-sidebar="sidebarOpen = !sidebarOpen"
      @update:current-loket="queueStore.setSelectedLoket"
      @navigate="$emit('navigate', $event)"
    />
    <AdminSidebar :active-item="activeItem" :open="sidebarOpen" :selected-loket="queueStore.selectedLoket" @navigate="$emit('navigate', $event)" @close="sidebarOpen = false" />
    <main class="admin-main min-h-[calc(100vh-64px)] px-4 pb-6 pt-2 sm:px-6 lg:ml-[260px] lg:px-7">
      <slot />
    </main>
  </div>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue';
import AdminSidebar from '@/components/admin/AdminSidebar.vue';
import AdminTopbar from '@/components/admin/AdminTopbar.vue';
import api from '@/services/api';
import { useQueueStore } from '@/stores/queueStore';

defineProps({ activeItem: { type: String, default: 'Dashboard' } });
defineEmits(['navigate']);

const sidebarOpen = ref(false);
const queueStore = useQueueStore();
const headerError = ref('');
const notifications = computed(() => queueStore.waitingList.slice(0, 5));

onMounted(async () => {
  const errors = [];
  try { queueStore.setAvailableDesks((await api.listDesks()).data); } catch (e) { errors.push(e); }
  try { queueStore.setWaitingQueues((await api.listWaitingQueues()).data); } catch (e) { errors.push(e); }
  if (errors.length) {
    headerError.value = 'Data admin belum tersinkron';
    console.error(headerError.value, errors);
  }
});
</script>