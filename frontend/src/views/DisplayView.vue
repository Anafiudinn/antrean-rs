<template>
  <main class="min-h-screen bg-[#f1f4fb] text-[#202b3c]">
    <header class="flex min-h-[58px] flex-wrap items-center justify-between gap-x-4 gap-y-2 bg-[#343fc9] px-4 py-2 text-white sm:px-7 lg:px-8">
      <div class="flex min-w-0 items-center gap-3">
        <span class="grid h-10 w-10 shrink-0 place-items-center rounded-lg bg-[#4d73f5] text-white shadow-[0_3px_8px_rgba(15,23,80,.2)]" aria-hidden="true">
          <svg viewBox="0 0 24 24" class="h-5 w-5" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round"><path d="M12 5v14M5 12h14"/></svg>
        </span>
        <div class="min-w-0">
          <p class="truncate text-sm font-bold tracking-tight text-white sm:text-base">{{ displaySettings.name }}</p>
          <p class="mt-0.5 truncate text-[11px] text-white/75 sm:text-xs">{{ displaySettings.address || 'Informasi antrean pasien' }}</p>
        </div>
      </div>
      <div class="flex shrink-0 items-center gap-3 sm:gap-5">
        <button type="button" class="grid h-9 w-9 place-items-center rounded border border-white/20 text-white transition hover:bg-white/10 sm:w-auto sm:px-3" :aria-label="audioEnabled ? 'Suara aktif' : 'Aktifkan suara'" @click="enableAudio">
          <svg viewBox="0 0 24 24" class="h-4 w-4" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M11 5 6 9H3v6h3l5 4V5Z"/><path d="M15.5 8.5a5 5 0 0 1 0 7M18.5 5.5a9 9 0 0 1 0 13"/></svg>
          <span class="ml-2 hidden text-[10px] font-semibold sm:inline">{{ audioEnabled ? 'Suara aktif' : 'Aktifkan suara' }}</span>
        </button>
        <div class="text-right">
          <p class="hidden text-[9px] uppercase tracking-wide text-white/75 sm:block">{{ displayDate }}</p>
          <p class="text-sm font-bold tabular-nums sm:text-base">{{ displayTime }} WIB</p>
        </div>
        <span :class="queueStore.wsStatus === 'Connected' ? 'bg-[#e6f9ef] text-[#16a05a]' : 'bg-[#fff4dd] text-[#b45309]'" class="inline-flex min-w-[64px] items-center justify-center gap-2 rounded-full px-3 py-1.5 text-[10px] font-bold sm:min-w-[84px] sm:text-[11px]">
          <span class="h-2 w-2 rounded-full" :class="queueStore.wsStatus === 'Connected' ? 'bg-[#2ed06f]' : 'bg-[#e9a23b]'"></span>
          {{ queueStore.wsStatus === 'Connected' ? 'LIVE' : 'OFFLINE' }}
        </span>
      </div>
    </header>

    <div v-if="displaySettings.running" class="overflow-hidden border-b border-[#dce4ff] bg-[#eef2ff] py-2">
      <p class="display-ticker w-max whitespace-nowrap px-4 text-xs font-medium text-[#343fc9] sm:text-sm">
        {{ displaySettings.running }}
      </p>
    </div>

    <div class="w-full pb-6">
      <p v-if="displayError" role="alert" class="mx-auto mb-4 mt-4 max-w-[1380px] px-4">
        <span class="block rounded border border-[#fecdca] bg-white px-4 py-2.5 text-sm text-[#b42318]">
        {{ displayError }}
        </span>
      </p>

      <section aria-label="Panggilan aktif dan video informasi" class="mx-auto grid w-full max-w-[1220px] gap-4 px-2 pt-6 sm:pt-2 md:min-h-[386px] md:grid-cols-[1fr_1fr] md:gap-8 md:pt-10">
        <article class="relative flex min-h-[300px] flex-col overflow-hidden rounded border border-[#cbdcff] bg-gradient-to-br from-white via-[#f8faff] to-[#edf3ff] p-5 shadow-[0_3px_12px_rgba(70,128,255,.08)] sm:p-6 md:min-h-0 md:p-5">
          <span class="absolute inset-y-0 left-0 w-1 bg-[#4680ff]" aria-hidden="true"></span>
          <div class="inline-flex w-fit items-center gap-2 rounded-full bg-[#e6f9ef] px-3 py-1.5 text-[10px] font-bold tracking-wide text-[#16a05a]">
            <span class="h-2 w-2 rounded-full" :class="queueStore.currentQueue ? 'bg-[#2ed06f]' : 'bg-[#a6b0bd]'"></span>
            {{ queueStore.currentQueue ? 'SEDANG DIPANGGIL' : 'MENUNGGU PANGGILAN' }}
          </div>

          <div class="mt-3 flex flex-1 flex-col items-center justify-center text-center">
            <p class="text-sm font-medium text-[#748195] sm:text-base">Nomor antrean Anda</p>
            <p class="mt-4 max-w-full overflow-hidden text-ellipsis whitespace-nowrap text-[clamp(4rem,7vw,5.5rem)] font-extrabold leading-none tracking-[-.055em] text-[#4680ff]">
              {{ queueStore.currentQueue || '---' }}
            </p>
          </div>

          <div class="mt-auto flex items-center justify-between gap-4 rounded-xl border border-[#e4eaf5] bg-[#f4f7fc] px-4 py-3.5 sm:px-5 sm:py-4">
            <div class="min-w-0">
              <p class="text-sm font-medium text-[#748195] sm:text-base">Silakan menuju</p>
              <p class="mt-1 truncate text-2xl font-bold leading-tight text-[#202b3c] sm:text-[30px]">
                {{ queueStore.currentLoket || 'Loket' }}
              </p>
            </div>
            <span class="grid h-12 w-12 shrink-0 place-items-center rounded-lg bg-[#4680ff] text-white shadow-[0_3px_8px_rgba(70,128,255,.2)] sm:h-[52px] sm:w-[52px]" aria-hidden="true">
              <svg viewBox="0 0 24 24" class="h-6 w-6" fill="none" stroke="currentColor" stroke-width="2.2">
                <path d="M5 12h14m-6-6 6 6-6 6" stroke-linecap="round" stroke-linejoin="round" />
              </svg>
            </span>
          </div>
        </article>

        <article class="min-h-[300px] min-w-0 overflow-hidden rounded border border-[#dbe3ef] bg-white shadow-[0_3px_12px_rgba(35,36,67,.04)] md:min-h-0">
          <div class="flex h-11 items-center border-b border-[#e4e9f2] bg-gradient-to-r from-[#f7f9ff] to-[#edf3ff] px-4">
            <p class="text-[10px] font-bold uppercase tracking-wide text-[#748195]">MEDIA RUMAH SAKIT</p>
          </div>

          <div class="w-full overflow-hidden bg-[#111827]">
            <div class="relative aspect-video">
              <iframe
                v-if="videoId && videoReady"
                :src="videoUrl"
                class="pointer-events-none absolute inset-0 h-full w-full select-none border-0"
                title="Video informasi rumah sakit"
                loading="lazy"
                referrerpolicy="strict-origin-when-cross-origin"
                allow="accelerometer; autoplay; clipboard-write; encrypted-media; gyroscope; picture-in-picture; web-share"
              ></iframe>
              <div v-else-if="videoId" class="absolute inset-0 flex items-center justify-center p-4 text-center text-white/75">
                <p class="text-xs font-medium">Memuat video informasi...</p>
              </div>
              <div v-else class="absolute inset-0 flex flex-col justify-between p-4 text-white sm:p-5">
                <p class="text-xs font-medium text-white/90">Video informasi rumah sakit</p>
                <span class="grid h-14 w-14 place-items-center self-center rounded bg-[#ff0033] text-white shadow-lg">
                  <svg viewBox="0 0 24 24" class="ml-1 h-7 w-7" fill="currentColor" aria-hidden="true">
                    <path d="M8 5.5v13l11-6.5-11-6.5Z" />
                  </svg>
                </span>
                <div class="flex items-center gap-3 text-[10px] text-white/75">
                  <span class="text-xs">▶</span>
                  <span>0:00</span>
                  <span class="ml-auto">☼</span>
                  <span>⛶</span>
                </div>
              </div>
            </div>
          </div>

        </article>
      </section>

      <section aria-labelledby="recent-title" class="mx-auto mt-7 max-w-[1280px] px-4 sm:mt-8">
        <div class="mb-4 flex items-center justify-between gap-6">
          <h1 id="recent-title" class="text-lg font-bold tracking-tight text-[#202b3c] sm:text-xl">Panggilan terakhir per loket</h1>
          <span class="rounded-full bg-[#e8f0ff] px-3 py-1.5 text-[10px] font-semibold text-[#4680ff] sm:text-[11px]">
            {{ activeDesks.length }} loket aktif
          </span>
        </div>

        <div v-if="activeDesks.length" class="grid grid-cols-2 gap-3 sm:grid-cols-3 sm:gap-4 md:grid-cols-4">
          <article
            v-for="desk in activeDesks"
            :key="desk.id"
            :class="[
              isCallingDesk(desk.name)
                ? 'border-[#343fc9] bg-gradient-to-br from-[#343fc9] via-[#4169e8] to-[#4d73f5] text-white shadow-[0_8px_20px_rgba(70,128,255,.28)] ring-2 ring-[#4680ff]/30'
                : recentQueueByDesk.get(desk.name)
                  ? 'border-[#bfd2ff] bg-gradient-to-br from-[#eef4ff] to-[#f8faff]'
                  : 'border-[#e3eaf3] bg-gradient-to-br from-white to-[#f3f6fb]',
            ]"
            class="flex min-h-[116px] min-w-0 flex-col justify-between rounded border p-3.5 shadow-[0_2px_8px_rgba(35,36,67,.035)] transition-all duration-300 sm:min-h-[130px] sm:p-4"
          >
            <div class="flex items-center gap-2.5">
              <span
                :class="[
                  isCallingDesk(desk.name)
                    ? 'bg-white text-[#343fc9]'
                    : recentQueueByDesk.get(desk.name)
                      ? 'bg-[#4680ff] text-white'
                      : 'bg-[#e8f0ff] text-[#4680ff]',
                ]"
                class="grid h-9 w-9 shrink-0 place-items-center rounded text-xs font-bold"
              >
                {{ desk.number }}
              </span>
              <div class="min-w-0">
                <p
                  :class="isCallingDesk(desk.name) ? 'text-white' : 'text-[#202b3c]'"
                  class="truncate text-sm font-semibold"
                >
                  {{ desk.name }}
                </p>
                <p
                  :class="[
                    isCallingDesk(desk.name)
                      ? 'font-semibold text-[#a7f3d0]'
                      : recentQueueByDesk.get(desk.name)
                        ? 'text-[#16a05a]'
                        : 'text-[#748195]',
                  ]"
                  class="mt-1 flex items-center gap-1.5 text-[11px]"
                >
                  <span
                    v-if="isCallingDesk(desk.name)"
                    class="inline-block h-2 w-2 shrink-0 animate-pulse rounded-full bg-[#2ed06f]"
                    aria-hidden="true"
                  ></span>
                  <span>
                    {{ isCallingDesk(desk.name) ? 'Sedang dipanggil' : recentQueueByDesk.get(desk.name) ? 'Terakhir dipanggil' : 'Menunggu panggilan' }}
                  </span>
                </p>
              </div>
            </div>
            <div class="flex items-end justify-between gap-2">
              <p
                :class="[
                  isCallingDesk(desk.name)
                    ? 'text-white'
                    : recentQueueByDesk.get(desk.name)
                      ? 'text-[#4680ff]'
                      : 'text-[#9aa6b5]',
                ]"
                class="truncate text-2xl font-bold leading-none tracking-tight sm:text-[26px]"
              >
                {{ (isCallingDesk(desk.name) ? queueStore.currentQueue : null) || recentQueueByDesk.get(desk.name)?.queue_number || '—' }}
              </p>
              <p
                :class="isCallingDesk(desk.name) ? 'text-white/80' : 'text-[#748195]'"
                class="shrink-0 text-[10px] tabular-nums"
              >
                {{ formatCallTime(recentQueueByDesk.get(desk.name)?.called_at) }}
              </p>
            </div>
          </article>
        </div>
        <p v-else-if="!displayError" class="rounded border border-[#e3eaf3] bg-gradient-to-br from-white to-[#f3f6fb] px-4 py-5 text-center text-sm text-[#748195]">
          Belum ada loket aktif.
        </p>
      </section>

      <footer class="mx-auto mt-5 flex max-w-[1380px] items-center justify-between gap-3 border-t border-[#e4e9ef] px-4 pt-3 text-[10px] sm:text-[11px]">
        <p class="flex items-center gap-2 text-[#16a05a]">
          <span class="h-2 w-2 rounded-full bg-[#2ed06f]"></span>
          Informasi antrean diperbarui otomatis
        </p>
        <p class="text-right text-[#748195]">{{ historyStatus }}</p>
      </footer>
    </div>
  </main>
</template>

<script setup>
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue';
import { useQueueStore } from '@/stores/queueStore';
import api from '@/services/api';
import { announceQueue, stopAnnouncement, unlockCallAudio } from '@/services/callAudio';

const queueStore = useQueueStore();
const activeDesks = ref([]);
const recentCalls = ref([]);
const displayError = ref('');
const historyStatus = ref('Riwayat panggilan belum tersedia');
const now = ref(new Date());
const displaySettings = ref({
  name: 'RSUD Sehat Central',
  address: '',
  video: '',
  running: '',
});
const videoId = ref('');
const videoReady = ref(false);
const audioEnabled = ref(false);
let clockInterval;
let videoLoadTimer = null;
let videoIdleHandle = null;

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
  ? `https://www.youtube-nocookie.com/embed/${videoId.value}?autoplay=1&mute=1&controls=0&disablekb=1&fs=0&iv_load_policy=3&loop=1&playlist=${videoId.value}&playsinline=1&rel=0`
  : '');

const isCallingDesk = (deskName) => Boolean(queueStore.currentQueue && queueStore.currentLoket === deskName);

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

const scheduleVideoLoad = () => {
  if (!videoId.value || videoReady.value) return;
  videoLoadTimer = setTimeout(() => {
    if (typeof window !== 'undefined' && typeof window.requestIdleCallback === 'function') {
      videoIdleHandle = window.requestIdleCallback(() => {
        videoReady.value = true;
      }, { timeout: 1500 });
    } else {
      videoReady.value = true;
    }
  }, 1500);
};

onMounted(async () => {
  clockInterval = setInterval(() => { now.value = new Date(); }, 10000);
  const [desksResult, recentResult, settingsResult] = await Promise.allSettled([
    api.listDesks(),
    api.listRecentCalls(),
    api.getSettings(),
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
  if (settingsResult.status === 'fulfilled') {
    Object.assign(displaySettings.value, settingsResult.value.data);
    videoId.value = extractYouTubeId(displaySettings.value.video || '');
  } else {
    displayError.value = 'Pengaturan display gagal dimuat. Pastikan backend terbaru aktif.';
    console.error(displayError.value, settingsResult.reason);
  }
  await nextTick();
  scheduleVideoLoad();
});

onUnmounted(() => {
  clearInterval(clockInterval);
  if (videoLoadTimer) clearTimeout(videoLoadTimer);
  if (videoIdleHandle && typeof window !== 'undefined' && typeof window.cancelIdleCallback === 'function') {
    window.cancelIdleCallback(videoIdleHandle);
  }
  stopAnnouncement();
});
</script>

<style scoped>
.display-ticker {
  animation: display-ticker-scroll 24s linear infinite;
}

@keyframes display-ticker-scroll {
  from {
    transform: translateX(100vw);
  }
  to {
    transform: translateX(-100%);
  }
}

@media (prefers-reduced-motion: reduce) {
  .display-ticker {
    animation: none;
    margin-inline: auto;
  }
}
</style>
