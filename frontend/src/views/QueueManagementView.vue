<template>
  <AdminLayout active-item="Antrean" @navigate="$emit('navigate', $event)">
    <div class="queue-workspace mx-auto flex min-h-[calc(100vh-112px)] max-w-[1500px] flex-col gap-4">
      <div class="flex flex-col justify-between gap-3 sm:flex-row sm:items-center">
        <div>
          <h1 class="text-[26px] font-bold tracking-[-.04em] text-[#202b3c]">Manajemen Antrean</h1>
          <p class="mt-1 text-xs text-[#85869a]">{{ todayLabel }}</p>
        </div>
        <div class="flex flex-wrap items-center gap-2">
          <span class="rounded-full bg-[#e8f0ff] px-3.5 py-1.5 text-[11px] font-semibold text-[#4680ff]">{{ eligibleRows.length }} pasien menunggu</span>
          <span class="rounded-full bg-[#f0f1f6] px-3.5 py-1.5 text-[11px] font-semibold text-[#70728b]">{{ queueStore.availableLokets.length }} loket aktif</span>
          <span class="inline-flex items-center gap-2 rounded-full bg-[#e6f9ef] px-3.5 py-1.5 text-[11px] font-semibold text-[#16a05a]"><span class="h-2 w-2 rounded-full" :class="queueStore.wsStatus === 'Connected' ? 'bg-[#2ed06f]' : 'bg-[#e9a23b]'"></span>{{ queueStore.wsStatus === 'Connected' ? 'Terhubung' : 'Menyambungkan' }}</span>
        </div>
      </div>

      <p v-if="errorMessage" role="alert" class="rounded border border-[#fecdca] bg-white px-4 py-3 text-sm text-[#b42318]">{{ errorMessage }}</p>

      <div class="grid min-h-0 flex-1 gap-4 xl:min-h-[calc(100vh-190px)] xl:grid-cols-[minmax(0,1.75fr)_minmax(300px,.72fr)]">
      <section class="flex flex-col gap-4 rounded border border-[#eef1f5] bg-white p-4 shadow-[0_2px_8px_rgba(35,36,67,.025)] xl:col-start-2 xl:row-start-1 xl:aspect-square xl:self-start sm:px-5 sm:py-4">
        <p class="text-center text-[10px] font-bold uppercase tracking-wide text-[#777991]">Sedang dipanggil <span class="text-[#c1c2cf">·</span> {{ queueStore.selectedLoket }}</p>
        <div class="flex min-h-[72px] flex-1 flex-col items-center justify-center gap-2 text-center">
          <p class="text-[38px] font-bold leading-none tracking-[-.055em] text-[#4680ff]">{{ selectedCurrentQueue?.queue_number || '—' }}</p>
          <span v-if="selectedCurrentQueue" class="inline-flex items-center gap-1.5 rounded-full bg-[#e6f9ef] px-3 py-1.5 text-[10px] font-semibold text-[#16a05a]"><span class="h-2 w-2 rounded-full bg-[#2ed06f]"></span>Melayani</span>
          <span v-else class="text-xs text-[#85869a]">Belum ada panggilan</span>
        </div>

        <div class="grid gap-2">
          <button class="inline-flex min-h-11 items-center justify-center gap-2 rounded bg-[#4680ff] px-4 py-2.5 text-xs font-semibold text-white shadow-[0_3px_8px_rgba(70,128,255,.28)] transition hover:bg-[#3a6fe0] disabled:cursor-not-allowed disabled:opacity-50" :disabled="!eligibleRows.length || busy || callingLocked" @click="callNext">
            {{ busy ? 'Memproses...' : callingLocked ? 'Menunggu panggilan selesai...' : 'Panggil Berikutnya' }} <span aria-hidden="true">→</span>
          </button>
          <button class="inline-flex min-h-11 items-center justify-center gap-2 rounded border border-[#eef1f5] bg-white px-3 py-2.5 text-xs font-semibold text-[#202b3c] transition hover:bg-[#f8f7fc] disabled:cursor-not-allowed disabled:opacity-50" :disabled="!selectedCurrentQueue || busy || callingLocked" @click="recall(selectedCurrentQueue)"><svg viewBox="0 0 24 24" class="h-4 w-4" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M11 5 6 9H3v6h3l5 4V5Z"/><path d="M15.5 8.5a5 5 0 0 1 0 7M18.5 5.5a9 9 0 0 1 0 13"/></svg> {{ callingLocked ? 'Sedang memanggil...' : 'Panggil Ulang' }}</button>
        </div>
      </section>

      <section class="flex min-h-[460px] flex-1 flex-col overflow-hidden rounded border border-[#eef1f5] bg-white shadow-[0_2px_8px_rgba(35,36,67,.025)] xl:col-start-1 xl:row-start-1">
        <div class="flex flex-col justify-between gap-3 border-b border-[#eef1f5] px-4 py-3.5 sm:flex-row sm:items-center sm:px-5">
          <div class="flex items-center gap-3"><h2 class="text-sm font-bold tracking-tight text-[#202b3c]">Daftar antrean</h2><span class="rounded-full bg-[#e8f0ff] px-2.5 py-1 text-[10px] font-semibold text-[#4680ff]">{{ filteredRows.length }} pasien</span></div>
          <div class="grid grid-cols-2 gap-2 sm:flex">
            <label class="relative col-span-2 flex min-w-0 items-center sm:col-span-1 sm:w-[210px]"><svg viewBox="0 0 24 24" class="absolute left-3 h-4 w-4 text-[#85869a]" fill="none" stroke="currentColor" stroke-width="1.8"><circle cx="10.8" cy="10.8" r="6.8"/><path d="m16 16 4.5 4.5" stroke-linecap="round"/></svg><input v-model="searchQueue" class="h-9 w-full rounded border border-[#eef1f5] bg-white pl-9 pr-3 text-[11px] text-[#202b3c] outline-none transition placeholder:text-[#8a8ba0] focus:border-[#4680ff] focus:ring-2 focus:ring-[#e8f0ff]" placeholder="Cari nomor antrean..." aria-label="Cari nomor antrean" /></label>
            <select v-model="statusFilter" class="h-9 rounded border border-[#eef1f5] bg-white px-3 text-[11px] text-[#202b3c] outline-none focus:border-[#4680ff] sm:w-[145px]" aria-label="Filter status"><option value="all">Semua status</option><option value="waiting">Menunggu</option><option value="called">Dipanggil</option></select>
            <select v-model="serviceFilter" class="col-span-2 h-9 rounded border border-[#eef1f5] bg-white px-3 text-[11px] text-[#202b3c] outline-none focus:border-[#4680ff] sm:col-span-1 sm:w-[190px]" aria-label="Filter layanan"><option value="all">Semua layanan</option><option v-for="service in services" :key="service" :value="service">{{ service }}</option></select>
          </div>
        </div>

        <div class="flex-1 overflow-auto">
          <table class="w-full min-w-[830px] table-fixed text-left">
            <thead class="sticky top-0 z-10 bg-[#f7f9fb] text-[9px] font-bold uppercase tracking-wide text-[#777991]">
              <tr><th class="w-[14%] px-5 py-3">Nomor</th><th class="w-[20%] px-4 py-3">Kategori layanan</th><th class="w-[22%] px-4 py-3">Waktu</th><th class="w-[16%] px-4 py-3">Status</th><th class="w-[28%] px-4 py-3 text-center">Aksi</th></tr>
            </thead>
            <tbody class="divide-y divide-[#eef1f5]">
              <tr v-for="queue in pageRows" :key="queue.id" class="transition hover:bg-[#f5f8ff]">
                <td class="truncate px-5 py-3.5 text-xs font-bold text-[#4680ff]">{{ queue.queue_number }}</td>
                <td class="truncate px-4 py-3.5 text-xs text-[#202b3c]">{{ serviceLabel(queue) }}</td>
                <td class="px-4 py-3.5 text-xs tabular-nums text-[#777991]">{{ formatDateTimeWIB(queue.called_at || queue.created_at) }}</td>
                <td class="px-4 py-3.5"><span :class="queue.status === 'called' ? 'bg-[#e6f9ef] text-[#16a05a]' : 'bg-[#fff3e5] text-[#b45309]'" class="inline-flex rounded-full px-3 py-1 text-[10px] font-semibold">{{ queue.status === 'called' ? 'Dipanggil' : 'Menunggu' }}</span></td>
                <td class="px-4 py-3 text-center">
                  <div class="flex justify-center gap-1">
                    <button class="grid h-9 w-9 place-items-center rounded bg-[#e8f0ff] text-[#4680ff] transition hover:bg-[#d6e4ff] disabled:cursor-not-allowed disabled:opacity-40" :disabled="busy || callingLocked || queue.status !== 'waiting'" :aria-label="`Panggil antrean ${queue.queue_number}`" :title="`Panggil antrean ${queue.queue_number}`" @click="callQueue(queue)"><svg viewBox="0 0 24 24" class="h-4 w-4" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M11 5 6 9H3v6h3l5 4V5Z"/><path d="M15.5 8.5a5 5 0 0 1 0 7M18.5 5.5a9 9 0 0 1 0 13"/></svg></button>
                    <button class="grid h-9 w-9 place-items-center rounded border border-[#eef1f5] text-[#526174] transition hover:bg-[#f8f7fc] disabled:cursor-not-allowed disabled:opacity-40" :disabled="busy || callingLocked || queue.status !== 'called'" :aria-label="`Panggil ulang antrean ${queue.queue_number}`" :title="`Panggil ulang antrean ${queue.queue_number}`" @click="recall(queue)"><svg viewBox="0 0 24 24" class="h-4 w-4" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M20 7v5h-5"/><path d="M20 12a8 8 0 1 0 2 5"/></svg></button>
                    <button class="grid h-9 w-9 place-items-center rounded bg-[#e6f9ef] text-[#16a05a] transition hover:bg-[#dff2e9] disabled:cursor-not-allowed disabled:opacity-40" :disabled="busy || queue.status !== 'called'" :aria-label="`Selesaikan antrean ${queue.queue_number}`" :title="`Selesaikan antrean ${queue.queue_number}`" @click="completeQueue(queue)"><svg viewBox="0 0 24 24" class="h-4 w-4" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="m5 12 4 4L19 6"/></svg></button>
                  </div>
                </td>
              </tr>
              <tr v-if="loading"><td colspan="5" class="px-5 py-10 text-center text-xs text-[#777991]">Memuat antrean...</td></tr>
              <tr v-else-if="!filteredRows.length"><td colspan="5" class="px-5 py-10 text-center text-xs text-[#85869a]">{{ tableRows.length ? 'Tidak ada antrean yang cocok dengan filter.' : 'Tidak ada antrean untuk loket ini.' }}</td></tr>
            </tbody>
          </table>
        </div>

        <div class="flex items-center justify-between border-t border-[#eef1f5] px-4 py-2.5 text-[10px] text-[#85869a] sm:px-5">
          <span>{{ filteredRows.length ? `${(currentPage - 1) * pageSize + 1}–${Math.min(currentPage * pageSize, filteredRows.length)} dari ${filteredRows.length} antrean` : 'Tidak ada antrean' }}</span>
          <div class="flex items-center gap-2"><span class="hidden sm:inline">Baris per halaman</span><select v-model.number="pageSize" class="h-8 rounded border border-[#eef1f5] bg-white px-2 text-[10px] text-[#202b3c]"><option :value="10">10</option><option :value="25">25</option><option :value="50">50</option></select><button class="grid h-8 w-8 place-items-center rounded bg-[#f5f6fa] text-[#777991] disabled:opacity-40" :disabled="currentPage <= 1" aria-label="Halaman sebelumnya" @click="currentPage -= 1">‹</button><span class="grid h-8 min-w-8 place-items-center rounded bg-[#e8f0ff] px-2 font-semibold text-[#4680ff]">{{ currentPage }} / {{ pageCount }}</span><button class="grid h-8 w-8 place-items-center rounded bg-[#f5f6fa] text-[#777991] disabled:opacity-40" :disabled="currentPage >= pageCount" aria-label="Halaman berikutnya" @click="currentPage += 1">›</button></div>
        </div>
      </section>

      </div>
    </div>
  </AdminLayout>
</template>

<script setup>
import { computed, onMounted, onUnmounted, ref, watch } from 'vue';
import { useQueueStore } from '@/stores/queueStore';
import AdminLayout from '@/layouts/AdminLayout.vue';
import api from '@/services/api';
import { announceQueue } from '@/services/callAudio';
import { formatDateTimeWIB } from '@/utils/date';

defineEmits(['navigate']);
const queueStore = useQueueStore();
const waitingRows = computed(() => queueStore.waitingList);
const searchQueue = ref('');
const statusFilter = ref('all');
const serviceFilter = ref('all');
const pageSize = ref(25);
const currentPage = ref(1);
const categories = ref([]);
const serviceLabel = (queue) => queue.category_name || queue.service_name || categories.value.find((category) => category.id === queue.category_id)?.name || `Layanan ${queue.category_id}`;
const selectedDesk = computed(() => queueStore.availableDesks.find((desk) => desk.name === queueStore.selectedLoket));
const eligibleCategoryIDs = computed(() => selectedDesk.value?.category_ids || []);
const eligibleRows = computed(() => {
  return waitingRows.value.filter((queue) => eligibleCategoryIDs.value.includes(queue.category_id));
});
const calledRows = computed(() => queueStore.calledQueues.filter((queue) => (
  queue.loket_number === queueStore.selectedLoket
  && eligibleCategoryIDs.value.includes(queue.category_id)
)));
const selectedCurrentQueue = computed(() => [...calledRows.value]
  .sort((left, right) => new Date(left.called_at) - new Date(right.called_at))
  .at(-1));
const tableRows = computed(() => [...eligibleRows.value, ...calledRows.value]
  .sort((left, right) => new Date(left.created_at) - new Date(right.created_at)));
const services = computed(() => [...new Set(tableRows.value.map(serviceLabel))]);
const filteredRows = computed(() => tableRows.value.filter((queue) => {
  const query = searchQueue.value.trim().toLocaleLowerCase('id-ID');
  const service = serviceLabel(queue);
  return (!query || queue.queue_number.toLocaleLowerCase('id-ID').includes(query))
    && (statusFilter.value === 'all' || queue.status === statusFilter.value)
    && (serviceFilter.value === 'all' || service === serviceFilter.value);
}));
const pageCount = computed(() => Math.max(1, Math.ceil(filteredRows.value.length / pageSize.value)));
const pageRows = computed(() => filteredRows.value.slice((currentPage.value - 1) * pageSize.value, currentPage.value * pageSize.value));
watch([searchQueue, statusFilter, serviceFilter, pageSize], () => { currentPage.value = 1; });
const todayLabel = new Intl.DateTimeFormat('id-ID', { day: 'numeric', month: 'long', year: 'numeric', timeZone: 'Asia/Jakarta' }).format(new Date());
const loading = ref(false);
const busy = ref(false);
const callingLocked = ref(false);
const errorMessage = ref('');
let callCooldownTimer = null;

const waitMs = (ms) => new Promise((resolve) => setTimeout(resolve, ms));

const startCallCooldown = (ms = 4000) => {
  callingLocked.value = true;
  if (callCooldownTimer) clearTimeout(callCooldownTimer);
  callCooldownTimer = setTimeout(() => {
    callingLocked.value = false;
    callCooldownTimer = null;
  }, ms);
};

const errorText = (error) => {
  const response = error.response?.data;
  if (error.response?.status === 404) {
    return 'Backend antrean belum memuat API terbaru. Restart backend dari folder backend lalu muat ulang halaman.';
  }
  return typeof response === 'string' ? response : response?.error || error.message || 'Terjadi kesalahan saat menghubungi server.';
};

const loadQueues = async () => {
  loading.value = true;
  errorMessage.value = '';
  const [waitingResult, calledResult, categoriesResult, desksResult] = await Promise.allSettled([
    api.listWaitingQueues(),
    api.listCalledQueues(),
    api.listCategories(),
    api.listDesks(),
  ]);
  if (waitingResult.status === 'fulfilled') {
    queueStore.setWaitingQueues(waitingResult.value.data);
  } else {
    errorMessage.value = errorText(waitingResult.reason);
  }
  if (calledResult.status === 'fulfilled') {
    queueStore.setCalledQueues(calledResult.value.data);
  } else if (calledResult.reason.response?.status === 404) {
    try {
      const recentResult = await api.listRecentCalls();
      queueStore.setCalledQueues(recentResult.data.filter((queue) => queue.status === 'called'));
    } catch (error) {
      errorMessage.value = errorMessage.value || errorText(error);
    }
  } else {
    errorMessage.value = errorMessage.value || errorText(calledResult.reason);
  }
  if (categoriesResult.status === 'fulfilled') {
    categories.value = categoriesResult.value.data;
  } else {
    console.warn('Kategori layanan tidak dapat dimuat:', categoriesResult.reason);
  }
  if (desksResult.status === 'fulfilled') {
    queueStore.setAvailableDesks(desksResult.value.data);
  } else {
    console.warn('Data loket tidak dapat dimuat:', desksResult.reason);
  }
  loading.value = false;
};

const callQueue = async (queue) => {
  if (!queue?.id || busy.value || callingLocked.value) return;
  if (!selectedDesk.value?.category_ids.includes(queue.category_id)) {
    errorMessage.value = `Antrean ini bukan layanan yang ditangani ${queueStore.selectedLoket}.`;
    return;
  }
  busy.value = true;
  errorMessage.value = '';
  try {
    await api.callQueue(queue.id, queueStore.selectedLoket);
    queueStore.waitingList = queueStore.waitingList.filter((item) => item.id !== queue.id);
    queueStore.addCalledQueue({
      ...queue,
      status: 'called',
      loket_number: queueStore.selectedLoket,
      called_at: new Date().toISOString(),
    });
    startCallCooldown();
  } catch (error) {
    errorMessage.value = errorText(error);
  } finally {
    busy.value = false;
  }
};

const callNext = async () => {
  if (busy.value || callingLocked.value || !eligibleRows.value.length) return;
  busy.value = true;
  errorMessage.value = '';
  try {
    const response = await api.callNextQueue(queueStore.selectedLoket);
    const queue = response.data;
    queueStore.waitingList = queueStore.waitingList.filter((item) => item.id !== queue.id);
    queueStore.calledQueues = queueStore.calledQueues.filter((item) => item.loket_number !== queueStore.selectedLoket);
    queueStore.addCalledQueue({
      ...queue,
      loket_number: queue.loket_number || queueStore.selectedLoket,
    });
    startCallCooldown();
  } catch (error) {
    errorMessage.value = errorText(error);
  } finally {
    busy.value = false;
  }
};

const recall = async (queue) => {
  if (!queue?.queue_number || busy.value || callingLocked.value) return;
  callingLocked.value = true;
  try {
    await Promise.all([
      announceQueue(queue.queue_number, queue.loket_number || queueStore.selectedLoket),
      waitMs(3500),
    ]);
  } finally {
    callingLocked.value = false;
  }
};

const completeQueue = async (queue) => {
  if (!queue?.id || busy.value) return;
  busy.value = true;
  errorMessage.value = '';
  try {
    await api.updateQueueStatus(queue.id, 'completed');
    queueStore.calledQueues = queueStore.calledQueues.filter((item) => item.id !== queue.id);
  } catch (error) {
    errorMessage.value = errorText(error);
  } finally {
    busy.value = false;
  }
};

const keyHandler = (event) => {
  if (event.target?.closest?.('input, textarea, select, button')) return;
  if (event.code === 'Space') {
    event.preventDefault();
    callNext();
  }
  if (event.key.toLowerCase() === 'r') recall(selectedCurrentQueue.value);
};

onMounted(() => {
  loadQueues();
  window.addEventListener('keydown', keyHandler);
});
onUnmounted(() => {
  if (callCooldownTimer) clearTimeout(callCooldownTimer);
  window.removeEventListener('keydown', keyHandler);
});
</script>
