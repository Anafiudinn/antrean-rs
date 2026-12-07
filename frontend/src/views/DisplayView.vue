<template>
  <main class="flex min-h-screen flex-col bg-[#eef2ff] text-[#202b3c]">
    <header class="mx-3 mt-3 grid min-h-14 grid-cols-[minmax(0,1fr)_auto] items-center gap-3 rounded-xl bg-gradient-to-r from-[#1e3a8a] to-[#1d4ed8] px-3 py-2 text-white shadow-[0_8px_18px_rgba(30,58,138,.22)] sm:mx-4 sm:px-5 lg:grid-cols-[minmax(0,1fr)_auto_minmax(0,1fr)]">
      <div class="flex min-w-0 items-center gap-2.5">
        <span class="grid h-9 w-9 shrink-0 place-items-center rounded bg-white/15 text-white" aria-hidden="true">
          <svg viewBox="0 0 24 24" class="h-5 w-5" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M4 20V8l8-5 8 5v12H4Z"/><path d="M9 20v-6h6v6M12 7v4m-2-2h4"/></svg>
        </span>
        <div class="min-w-0">
          <p class="truncate text-xs font-bold tracking-tight sm:text-sm">RSUD SEHAT CENTRAL</p>
          <p class="mt-0.5 truncate text-[10px] text-white/70 sm:text-[11px]">Informasi antrean pasien</p>
        </div>
      </div>

      <span class="hidden items-center gap-2 text-[10px] font-medium text-white/80 lg:flex">
        <span class="h-2 w-2 rounded-full" :class="queueStore.wsStatus === 'Connected' ? 'bg-[#2ed06f]' : 'bg-[#fbbf24]'"></span>
        {{ queueStore.wsStatus === 'Connected' ? 'SISTEM AKTIF' : 'MENYAMBUNGKAN' }}
      </span>

      <div class="col-start-2 flex items-center justify-end gap-2 sm:gap-3 lg:col-start-3">
        <button
          type="button"
          class="inline-flex h-9 w-9 items-center justify-center rounded border border-white/20 text-white transition hover:bg-white/10 sm:w-auto sm:px-3"
          :aria-label="audioEnabled ? 'Suara aktif' : 'Aktifkan suara'"
          @click="enableAudio"
        >
          <svg viewBox="0 0 24 24" class="h-4 w-4" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M11 5 6 9H3v6h3l5 4V5Z"/><path d="M15.5 8.5a5 5 0 0 1 0 7M18.5 5.5a9 9 0 0 1 0 13"/></svg>
          <span class="ml-2 hidden text-[10px] font-semibold sm:inline">{{ audioEnabled ? 'Suara aktif' : 'Aktifkan suara' }}</span>
        </button>
        <div class="text-right">
          <p class="hidden text-[9px] uppercase tracking-wide text-white/70 sm:block">{{ displayDate }}</p>
          <p class="text-xs font-bold tabular-nums sm:text-base">{{ displayTime }} WIB</p>
        </div>
        <span :class="queueStore.wsStatus === 'Connected' ? 'bg-[#2ed06f]' : 'bg-[#fbbf24]'" class="hidden h-2.5 w-2.5 rounded-full lg:block" :title="queueStore.wsStatus"></span>
      </div>
    </header>

    <div class="mx-auto grid w-full max-w-[1500px] flex-1 grid-cols-1 content-start gap-4 px-4 py-4 sm:px-6 lg:min-h-[calc(100vh-160px)] lg:grid-cols-[minmax(0,.92fr)_minmax(0,1fr)] lg:content-stretch">
      <p v-if="displayError" role="alert" class="rounded border border-[#fecdca] bg-white px-4 py-3 text-sm text-[#b42318] lg:col-span-2">
        {{ displayError }}
      </p>

      <section aria-label="Panggilan aktif dan video informasi" class="flex min-w-0 flex-col gap-4 lg:min-h-0">
        <article class="flex min-h-[230px] flex-col rounded-lg border border-[#dbe3f0] bg-white p-4 shadow-[0_3px_12px_rgba(20,40,90,.06)] sm:min-h-[250px] sm:p-5">
          <div class="flex items-center justify-between gap-3">
            <div class="flex items-center gap-2">
              <span class="grid h-8 w-8 place-items-center rounded bg-[#eef2ff] text-[#4f46e5]" aria-hidden="true">
                <svg viewBox="0 0 24 24" class="h-4 w-4" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M4 6h16v12H4z"/><path d="M8 10h8m-8 4h5"/></svg>
              </span>
              <p class="text-[10px] font-bold uppercase tracking-wide text-[#667085]">Nomor antrean</p>
            </div>
            <span :class="queueStore.currentQueue ? 'bg-[#eef2ff] text-[#4f46e5]' : 'bg-[#f2f4f7] text-[#667085]'" class="rounded-full px-3 py-1 text-[10px] font-bold">
              {{ queueStore.currentQueue ? 'Aktif' : 'Menunggu' }}
            </span>
          </div>

          <div class="flex flex-1 flex-col justify-center">
            <p class="text-xs font-semibold text-[#667085]">Dipanggil sekarang</p>
            <p class="mt-1 overflow-hidden text-ellipsis whitespace-nowrap text-[clamp(3.75rem,8vw,4.75rem)] font-extrabold leading-none tracking-[-.055em] text-[#312e81]">
              {{ queueStore.currentQueue || '—' }}
            </p>
          </div>

          <div class="flex items-center gap-3 rounded-lg border border-[#e4e7ec] bg-[#f8fafc] p-3">
            <span class="grid h-9 w-9 shrink-0 place-items-center rounded bg-[#eef2ff] text-[#4f46e5]" aria-hidden="true">
              <svg viewBox="0 0 24 24" class="h-4 w-4" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M5 12h14m-6-6 6 6-6 6"/></svg>
            </span>
            <div class="min-w-0">
              <p class="text-[11px] font-semibold text-[#667085]">Tujuan</p>
              <p class="truncate text-base font-bold leading-tight text-[#202b3c] sm:text-lg">Menuju {{ queueStore.currentLoket || 'Loket' }}</p>
            </div>
          </div>
        </article>

        <article class="min-h-[220px] flex-1 overflow-hidden rounded-lg bg-[#111827] shadow-[0_3px_12px_rgba(20,40,90,.1)]">
          <div class="relative aspect-video w-full">
            <iframe
              v-if="videoId"
              :src="videoUrl"
              class="absolute inset-0 h-full w-full border-0"
              title="Video informasi rumah sakit"
              loading="lazy"
              referrerpolicy="strict-origin-when-cross-origin"
              allow="accelerometer; autoplay; clipboard-write; encrypted-media; gyroscope; picture-in-picture; web-share"
              allowfullscreen
            ></iframe>
            <div v-else class="absolute inset-0 flex flex-col justify-between p-4 text-white sm:p-5">
              <p class="text-[10px] font-semibold uppercase tracking-wide text-white/70">Informasi & layanan rumah sakit</p>
              <span class="grid h-12 w-12 place-items-center self-center rounded-xl bg-white/10 text-[#c7d2fe]">
                <svg viewBox="0 0 24 24" class="ml-0.5 h-6 w-6" fill="currentColor" aria-hidden="true"><path d="M8 5.5v13l11-6.5-11-6.5Z"/></svg>
              </span>
              <div class="flex items-center gap-3 text-[10px] text-white/65">
                <span aria-hidden="true">▶</span><span>Video informasi</span><span class="ml-auto">YouTube</span>
              </div>
            </div>
          </div>
        </article>
      </section>

      <section aria-labelledby="recent-title" class="flex min-h-[320px] min-w-0 flex-col rounded-lg border border-[#dbe3f0] bg-white p-4 shadow-[0_3px_12px_rgba(20,40,90,.06)] sm:p-5 lg:min-h-0">
        <div class="flex items-center justify-between gap-3">
          <h1 id="recent-title" class="text-base font-bold tracking-tight text-[#202b3c] sm:text-lg">Daftar Antrean</h1>
          <span class="rounded-full bg-[#f2f4f7] px-3 py-1.5 text-[10px] font-semibold text-[#667085] sm:text-[11px]">
            {{ activeDesks.length }} loket
          </span>
        </div>

        <div v-if="activeDesks.length" class="mt-4 flex flex-col gap-3">
          <article
            v-for="desk in activeDesks"
            :key="desk.id"
            :class="recentQueueByDesk.get(desk.name)?.status === 'called' ? 'border-[#c7d2fe] bg-[#eef2ff]' : 'border-[#e4e7ec] bg-white'"
            class="flex min-h-[76px] items-center justify-between gap-3 border px-3.5 py-3 sm:min-h-[84px] sm:px-4"
          >
            <div class="flex min-w-0 items-center gap-2.5">
              <span :class="recentQueueByDesk.get(desk.name)?.status === 'called' ? 'bg-[#4f46e5]' : 'bg-[#d0d5dd]'" class="h-2 w-2 shrink-0 rounded-full"></span>
              <div class="min-w-0">
                <p class="truncate text-xs font-bold uppercase tracking-wide text-[#344054] sm:text-sm">{{ desk.name }}</p>
                <p :class="recentQueueByDesk.get(desk.name)?.status === 'called' ? 'text-[#667085]' : 'text-[#98a2b3]'" class="mt-0.5 text-[10px] sm:text-[11px]">
                  {{ recentQueueByDesk.get(desk.name)?.status === 'called' ? 'Sedang dipanggil' : recentQueueByDesk.get(desk.name) ? 'Panggilan terakhir' : 'Menunggu panggilan' }}
                </p>
              </div>
            </div>
            <p :class="recentQueueByDesk.get(desk.name)?.status === 'called' ? 'text-[#312e81]' : 'text-[#202b3c]'" class="shrink-0 text-[clamp(1.5rem,3vw,2.4rem)] font-extrabold leading-none tracking-tight">
              {{ recentQueueByDesk.get(desk.name)?.queue_number || '—' }}
            </p>
          </article>
        </div>
        <p v-else-if="!displayError" class="mt-4 border border-[#e4e7ec] px-4 py-6 text-center text-sm text-[#667085]">
          Belum ada loket aktif.
        </p>
      </section>
    </div>

    <footer class="mt-auto flex min-h-11 flex-wrap items-center justify-between gap-x-4 gap-y-1 bg-gradient-to-r from-[#1e3a8a] to-[#4338ca] px-4 py-2.5 text-[10px] text-white sm:px-6 sm:text-[11px]">
      <p class="flex items-center gap-2 font-medium">
        <span class="h-2 w-2 shrink-0 rounded-full bg-[#2ed06f]"></span>
        Selamat datang — silakan perhatikan nomor antrean pada layar.
      </p>
      <p class="text-white/75">{{ historyStatus }}</p>
    </footer>
  </main>
</template>

<script setup>
import { computed, onMounted, onUnmounted, ref, watch } from 'vue';
import { useQueueStore } from '@/stores/queueStore';
import api from '@/services/api';
import { announceQueue, stopAnnouncement, unlockCallAudio } from '@/services/callAudio';

const queueStore = useQueueStore();
const activeDesks = ref([]);
const recentCalls = ref([]);
const displayError = ref('');
const historyStatus = ref('Riwayat panggilan belum tersedia');
const now = ref(new Date());
const videoId = ref('');
const audioEnabled = ref(false);
let clockInterval;

const enableAudio = async () => {
  audioEnabled.value = await unlockCallAudio();
};

const displayDate = computed(() => new Intl.DateTimeFormat('id-ID', {
  weekday: 'long',
  day: 'numeric',
  month: 'long',
  year: 'numeric',
  timeZone: 'Asia/Jakarta',
}).format(now.value));

const displayTime = computed(() => new Intl.DateTimeFormat('id-ID', {
  hour: '2-digit',
  minute: '2-digit',
  timeZone: 'Asia/Jakarta',
  hour12: false,
}).format(now.value));

const videoUrl = computed(() => videoId.value
  ? `https://www.youtube-nocookie.com/embed/${videoId.value}?autoplay=1&mute=1&playsinline=1&rel=0`
  : '');

const recentQueueByDesk = computed(() => {
  const queues = new Map();
  for (const queue of recentCalls.value) {
    if (queue.loket_number && !queues.has(queue.loket_number)) {
      queues.set(queue.loket_number, queue);
    }
  }
  return queues;
});

const timestamp = (queue) => {
  const value = Date.parse(queue.called_at || queue.created_at || '');
  return Number.isNaN(value) ? 0 : value;
};

const mergeRecentCalls = (queues) => {
  const latestByDesk = new Map();
  for (const queue of [...queues].sort((left, right) => timestamp(right) - timestamp(left))) {
    if (queue.loket_number && !latestByDesk.has(queue.loket_number)) {
      latestByDesk.set(queue.loket_number, queue);
    }
  }
  recentCalls.value = Array.from(latestByDesk.values());
};

const formatCallTime = (value) => {
  if (!value) return '';
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return '';
  return new Intl.DateTimeFormat('id-ID', {
    hour: '2-digit',
    minute: '2-digit',
    timeZone: 'Asia/Jakarta',
    hour12: false,
  }).format(date);
};

const extractYouTubeId = (value) => {
  const input = value.trim();
  if (/^[\w-]{11}$/.test(input)) return input;
  try {
    const url = new URL(input);
    const host = url.hostname.toLowerCase();
    if (host === 'youtu.be') return url.pathname.slice(1).match(/^[\w-]{11}$/)?.[0] || '';
    if (!['youtube.com', 'www.youtube.com', 'm.youtube.com', 'youtube-nocookie.com', 'www.youtube-nocookie.com'].includes(host)) return '';
    const id = url.searchParams.get('v') || url.pathname.match(/^\/embed\/([\w-]{11})$/)?.[1];
    return id && /^[\w-]{11}$/.test(id) ? id : '';
  } catch {
    return '';
  }
};

const readVideoId = () => {
  try {
    return extractYouTubeId(window.localStorage.getItem('antrean-display-video-url') || '');
  } catch (error) {
    console.warn('URL video display tidak dapat dibaca dari localStorage:', error);
    return '';
  }
};

watch(() => queueStore.currentQueue, (queueNumber) => {
  if (!queueNumber || !queueStore.currentLoket) return;
  mergeRecentCalls([{
    id: queueStore.currentQueueId,
    queue_number: queueNumber,
    loket_number: queueStore.currentLoket,
    called_at: new Date().toISOString(),
  }, ...recentCalls.value]);
  announceQueue(queueNumber, queueStore.currentLoket);
});

onMounted(async () => {
  videoId.value = readVideoId();
  clockInterval = setInterval(() => { now.value = new Date(); }, 10000);
  const [desksResult, recentResult] = await Promise.allSettled([
    api.listDesks(),
    api.listRecentCalls(),
  ]);
  if (desksResult.status === 'fulfilled') {
    activeDesks.value = desksResult.value.data.filter((desk) => desk.is_active);
  } else {
    displayError.value = 'Daftar loket gagal dimuat. Pastikan backend aktif.';
    console.error(displayError.value, desksResult.reason);
  }
  if (recentResult.status === 'fulfilled') {
    mergeRecentCalls([...recentCalls.value, ...recentResult.value.data]);
    historyStatus.value = recentCalls.value.length ? 'Riwayat panggilan tersedia' : 'Riwayat panggilan belum tersedia';
  } else {
    historyStatus.value = recentResult.reason.response?.status === 404
      ? 'Riwayat panggilan belum tersedia · perbarui backend'
      : 'Riwayat panggilan gagal dimuat';
    console.error(historyStatus.value, recentResult.reason);
  }
});

onUnmounted(() => {
  clearInterval(clockInterval);
  stopAnnouncement();
});
</script>
