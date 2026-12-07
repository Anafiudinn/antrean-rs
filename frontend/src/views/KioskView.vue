<template>
  <main class="kiosk-page relative isolate flex min-h-screen flex-col overflow-hidden bg-[#f5f6fb] px-5 py-5 text-[#292a40] sm:px-8 sm:py-6 xl:px-10">
    <div class="pointer-events-none absolute -left-36 top-[24%] -z-10 h-[390px] w-[390px] rounded-full bg-[#ebe8ff]/70 blur-3xl" aria-hidden="true"></div>
    <div class="pointer-events-none absolute -right-28 top-[34%] -z-10 h-[330px] w-[330px] rounded-full bg-[#e4f5f0]/80 blur-3xl" aria-hidden="true"></div>
    <div class="pointer-events-none absolute bottom-[12%] left-[42%] -z-10 h-44 w-44 rounded-full bg-[#fff0e4]/80 blur-3xl" aria-hidden="true"></div>

    <header class="mx-auto flex w-full max-w-[1530px] items-center justify-between gap-4 rounded-[22px] border border-white/90 bg-white/90 px-4 py-3 shadow-[0_8px_30px_rgba(37,38,75,.045)] backdrop-blur sm:rounded-full sm:px-6 sm:py-3.5">
      <div class="flex min-w-0 items-center gap-3">
        <span class="grid h-11 w-11 shrink-0 place-items-center rounded-[15px] bg-[#6554ed] text-2xl font-medium text-white shadow-[0_5px_12px_rgba(101,84,237,.2)]" aria-hidden="true">+</span>
        <div class="min-w-0"><p class="truncate text-xs font-extrabold tracking-[-.02em] text-[#292a40] sm:text-sm">RSUD SEHAT CENTRAL</p><p class="mt-0.5 truncate text-[10px] text-[#85869a] sm:text-[11px]">Anjungan pendaftaran pasien</p></div>
      </div>
      <div class="flex shrink-0 items-center gap-3 sm:gap-5">
        <div class="hidden text-right sm:block"><p class="text-[10px] font-medium text-[#85869a]">{{ displayDate }}</p><p class="mt-0.5 text-base font-bold tabular-nums tracking-tight text-[#292a40]">{{ displayTime }}</p></div>
        <span class="inline-flex items-center gap-2 rounded-full bg-[#e6f7f0] px-3 py-2 text-[10px] font-bold text-[#078764] sm:px-3.5"><span class="h-2 w-2 animate-pulse rounded-full bg-[#15966f]"></span>LAYANAN AKTIF</span>
      </div>
    </header>

    <section class="mx-auto mt-12 w-full max-w-[1530px] text-center sm:mt-12">
      <h1 class="mt-4 text-3xl font-extrabold tracking-[-.055em] text-[#25263b] sm:text-[42px] sm:leading-tight">Pilih layanan Anda</h1>
      <p class="mx-auto mt-2 max-w-xl text-sm leading-relaxed text-[#777991] sm:text-base">Silakan pilih kategori layanan untuk mengambil nomor antrean.</p>
    </section>

    <p v-if="actionError" role="alert" class="mx-auto mt-6 w-full max-w-3xl rounded-2xl border border-[#fecdca] bg-white px-4 py-3 text-sm text-[#b42318] shadow-sm">{{ actionError }}</p>

    <section v-if="categoryError || loadingCategories || (!categories.length && !loadingCategories)" class="my-auto flex min-h-[260px] items-center justify-center px-4">
      <p v-if="categoryError" role="alert" class="max-w-xl rounded-2xl border border-[#fecdca] bg-white px-6 py-5 text-center text-sm text-[#b42318] shadow-sm">{{ categoryError }}</p>
      <div v-else-if="loadingCategories" role="status" class="flex flex-col items-center gap-4 text-center text-sm text-[#777991]"><span class="h-9 w-9 animate-spin rounded-full border-[3px] border-[#e9e6ff] border-t-[#6554ed]"></span>Memuat kategori layanan...</div>
      <p v-else class="max-w-xl rounded-2xl border border-[#e3e5ef] bg-white px-6 py-5 text-center text-sm text-[#777991] shadow-sm">Belum ada kategori layanan aktif. Silakan hubungi administrator.</p>
    </section>

    <section v-else class="mx-auto my-auto grid w-full max-w-[1450px] grid-cols-1 gap-4 py-10 md:grid-cols-2 xl:grid-cols-3 xl:gap-6" aria-label="Pilih kategori layanan">
      <button v-for="(cat, index) in categories" :key="cat.id" :disabled="isCreating" :aria-busy="isCreating && activeCategoryId === cat.id" :aria-label="`Ambil nomor antrean ${cat.name}`" @click="handleTakeQueue(cat)" :class="categoryTheme(index).card" class="group relative flex min-h-[300px] flex-col items-stretch overflow-hidden rounded-[25px] border bg-white p-6 text-left shadow-[0_8px_25px_rgba(37,38,75,.035)] transition duration-200 hover:-translate-y-1 hover:shadow-[0_16px_35px_rgba(37,38,75,.09)] focus-visible:outline-none focus-visible:ring-4 focus-visible:ring-[#e7e3ff] disabled:cursor-wait disabled:opacity-55 sm:min-h-[340px] sm:p-7">
        <div class="flex items-start justify-between">
          <span :class="categoryTheme(index).badge" class="grid h-[58px] w-[58px] place-items-center rounded-[19px] text-2xl font-extrabold">{{ cat.prefix }}</span>
          <span class="pt-2 text-xs font-semibold tabular-nums tracking-wide text-[#a0a1b3]">{{ String(index + 1).padStart(2, '0') }}</span>
        </div>
        <div class="mt-7">
          <h2 class="text-[23px] font-bold tracking-[-.04em] text-[#292a40] sm:text-[26px]">{{ cat.name }}</h2>
          <p class="mt-2 max-w-[270px] text-sm leading-relaxed text-[#777991]">{{ categoryDescription(cat) }}</p>
        </div>
        <span :class="categoryTheme(index).action" class="mt-auto flex min-h-[54px] items-center justify-between gap-3 rounded-[15px] px-5 text-sm font-bold transition group-hover:brightness-[.98]">
          <span>{{ isCreating && activeCategoryId === cat.id ? 'Menyiapkan nomor...' : 'Ambil nomor antrean' }}</span>
          <svg viewBox="0 0 24 24" class="h-5 w-5 shrink-0 transition-transform group-hover:translate-x-1" fill="none" stroke="currentColor" stroke-width="2"><path d="M5 12h14m-6-6 6 6-6 6" stroke-linecap="round" stroke-linejoin="round" /></svg>
        </span>
      </button>
    </section>

    <footer class="mx-auto flex w-full max-w-[1530px] items-center justify-between gap-4 border-t border-[#e2e4ed] px-1 pt-4 text-[10px] text-[#85869a] sm:text-[11px]">
      <p>Sistem Antrean Terintegrasi v2.0</p>
      <div class="inline-flex items-center gap-2 rounded-full border border-white bg-white/80 px-3.5 py-2 text-[#078764] shadow-sm"><span class="h-2 w-2 rounded-full bg-[#15966f]"></span><span>Nomor tersedia tanpa menunggu printer</span></div>
    </footer>

    <div v-if="isCreating" class="fixed inset-0 z-20 flex items-center justify-center bg-[#25263b]/25 p-5 backdrop-blur-sm" role="status" aria-live="polite">
      <div class="w-full max-w-sm rounded-[26px] border border-white bg-white p-8 text-center shadow-[0_25px_80px_rgba(25,26,54,.2)]"><span class="mx-auto mb-5 block h-10 w-10 animate-spin rounded-full border-[3px] border-[#e9e6ff] border-t-[#6554ed]"></span><p class="text-lg font-bold text-[#292a40]">Menyiapkan nomor antrean</p><p class="mt-2 text-sm text-[#777991]">Mohon tunggu sebentar.</p></div>
    </div>

    <div v-else-if="successTicket" class="fixed inset-0 z-20 flex items-center justify-center bg-[#25263b]/25 p-5 backdrop-blur-sm">
      <div class="w-full max-w-md rounded-[28px] border border-white bg-white p-8 text-center shadow-[0_25px_80px_rgba(25,26,54,.2)] sm:p-10">
        <span class="inline-flex rounded-full bg-[#e6f7f0] px-3.5 py-1.5 text-[10px] font-extrabold tracking-[.1em] text-[#078764]">NOMOR ANTREAN ANDA</span>
        <div class="my-6 text-6xl font-extrabold tracking-[-.06em] text-[#6554ed]">{{ successTicket.queue_number }}</div>
        <p class="mb-3 text-sm text-[#777991]">Silakan ambil struk bila printer tersedia.</p>
        <p class="text-xs text-[#a0a1b3]">Kembali ke pilihan layanan...</p>
      </div>
    </div>
  </main>
</template>

<script setup>
import { computed, onMounted, onUnmounted, ref } from 'vue';
import api from '@/services/api';
import { formatDateTimeWIB } from '@/utils/date';

const categories = ref([]);
const successTicket = ref(null);
const loadingCategories = ref(true);
const categoryError = ref('');
const actionError = ref('');
const isCreating = ref(false);
const activeCategoryId = ref(null);
const now = ref(new Date());
let successTimeout;
let clockInterval;

const displayDate = computed(() => new Intl.DateTimeFormat('id-ID', { weekday: 'long', day: 'numeric', month: 'long', year: 'numeric', timeZone: 'Asia/Jakarta' }).format(now.value));
const displayTime = computed(() => new Intl.DateTimeFormat('id-ID', { hour: '2-digit', minute: '2-digit', timeZone: 'Asia/Jakarta', hour12: false }).format(now.value));
const themes = [
  { badge: 'bg-[#f0edff] text-[#6554ed]', action: 'bg-[#6554ed] text-white', card: 'border-[#e6e2ff] hover:border-[#c9c1ff]' },
  { badge: 'bg-[#e5f5f0] text-[#23866f]', action: 'bg-[#eaf6f2] text-[#23866f]', card: 'border-[#e2eee9] hover:border-[#bde3d5]' },
  { badge: 'bg-[#fff0e4] text-[#bb6a2d]', action: 'bg-[#fff2e8] text-[#a85d25]', card: 'border-[#f0e7df] hover:border-[#f2d0b6]' },
];
const categoryTheme = (index) => themes[index % themes.length];
const categoryDescription = (category) => {
  if (category.description) return category.description;
  const name = `${category.name} ${category.prefix}`.toLocaleLowerCase('id-ID');
  if (name.includes('bpjs') || category.prefix === 'B') return 'Untuk peserta layanan BPJS Kesehatan.';
  if (name.includes('asuransi') || name.includes('vip') || category.prefix === 'C') return 'Untuk pengguna asuransi atau layanan VIP.';
  if (category.prefix === 'A') return 'Untuk pasien dengan pembayaran mandiri.';
  return 'Pilih layanan ini untuk mengambil nomor antrean.';
};

onMounted(async () => {
  clockInterval = setInterval(() => { now.value = new Date(); }, 10000);
  try {
    const response = await api.listCategories(true);
    categories.value = response.data;
  } catch (error) {
    const response = error.response?.data;
    categoryError.value = typeof response === 'string'
      ? response
      : response?.error || 'Gagal memuat kategori layanan. Pastikan backend aktif.';
  } finally {
    loadingCategories.value = false;
  }
});

const printTicket = (ticket, cat) => api.printTicket({
  queue_number: ticket.queue_number,
  category: cat.name,
  date_time: formatDateTimeWIB(ticket.created_at),
  footer_text: 'Terima kasih - Harap tunggu panggilan di ruang tunggu'
});

const showSuccess = () => {
  successTimeout = setTimeout(() => {
    successTicket.value = null;
  }, 2200);
};

const handleTakeQueue = async (cat) => {
  if (isCreating.value) return;
  isCreating.value = true;
  activeCategoryId.value = cat.id;
  actionError.value = '';
  successTicket.value = null;
  clearTimeout(successTimeout);

  try {
    const response = await api.createQueue(cat.id, cat.prefix);
    successTicket.value = response.data;
    showSuccess();
    // Printer bersifat opsional: nomor sudah sah dan tidak boleh tertahan jika printer offline.
    printTicket(response.data, cat).catch((error) => console.warn('Cetak tiket gagal:', error));
  } catch (error) {
    const response = error.response?.data;
    actionError.value = typeof response === 'string'
      ? response
      : response?.error || error.message || 'Gagal membuat nomor antrean. Silakan coba lagi.';
  } finally {
    isCreating.value = false;
    activeCategoryId.value = null;
  }
};

onUnmounted(() => {
  clearTimeout(successTimeout);
  clearInterval(clockInterval);
});
</script>
