<template>
  <header class="admin-topbar sticky top-0 z-30 flex h-16 items-center justify-between bg-[#f3f6f9]/95 px-4 backdrop-blur sm:px-6 lg:ml-[260px] lg:px-7">
    <div class="flex min-w-0 flex-1 items-center gap-3">
      <button class="grid h-9 w-9 place-items-center rounded text-[#526174] hover:bg-white lg:hidden" aria-label="Buka menu" @click="$emit('toggle-sidebar')">
        <svg viewBox="0 0 24 24" class="h-5 w-5" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M4 6h16M4 12h16M4 18h16" stroke-linecap="round"/></svg>
      </button>
      <form class="hidden w-[min(320px,30vw)] items-center gap-2 px-1 md:flex" @submit.prevent="searchPage">
        <svg viewBox="0 0 24 24" class="h-5 w-5 shrink-0 text-[#526174]" fill="none" stroke="currentColor" stroke-width="1.8"><circle cx="10.8" cy="10.8" r="6.8"/><path d="m16 16 4.5 4.5" stroke-linecap="round"/></svg>
        <input v-model="search" class="w-full min-w-0 bg-transparent text-sm text-[#202b3c] outline-none placeholder:text-[#8a97a8]" placeholder="Cari halaman..." aria-label="Cari halaman admin" />
        <kbd class="whitespace-nowrap text-[11px] text-[#8a97a8]">⌘K</kbd>
      </form>
    </div>

    <div class="flex shrink-0 items-center gap-2 sm:gap-3">
      <span v-if="loketError" class="hidden text-[11px] font-medium text-[#d92d20] sm:inline" role="status">{{ loketError }}</span>
      <label class="flex items-center gap-2 rounded bg-white px-3 py-1.5 text-xs font-medium shadow-[0_1px_4px_rgba(30,40,60,.06)]">
        <span class="hidden sm:inline text-[#526174]">Loket</span>
        <select :value="currentLoket" class="max-w-[110px] bg-transparent text-xs font-semibold text-[#202b3c] outline-none" aria-label="Pilih loket aktif" @change="$emit('update:currentLoket', $event.target.value)">
          <option v-for="loket in lokets" :key="loket" :value="loket">{{ loket }}</option>
        </select>
      </label>
      <div class="relative">
        <button class="relative grid h-10 w-10 place-items-center rounded text-[#526174] transition hover:bg-white" :aria-expanded="notificationsOpen" aria-label="Pemberitahuan" @click="notificationsOpen = !notificationsOpen">
          <svg viewBox="0 0 24 24" class="h-[22px] w-[22px]" fill="none" stroke="currentColor" stroke-width="1.6"><path d="M18 8a6 6 0 0 0-12 0c0 7-3 7-3 9h18c0-2-3-2-3-9m-8 12h4" stroke-linecap="round" stroke-linejoin="round"/></svg>
          <span v-if="notificationCount" class="absolute right-0.5 top-0.5 grid h-[18px] min-w-[18px] place-items-center rounded-full bg-[#2ed06f] px-1 text-[10px] font-bold text-white">{{ notificationCount > 99 ? '99+' : notificationCount }}</span>
        </button>
        <section v-if="notificationsOpen" class="absolute right-0 top-12 z-50 w-[min(20rem,calc(100vw-1.5rem))] overflow-hidden rounded bg-white text-[#202b3c] shadow-xl">
          <div class="border-b border-[#eef1f5] px-4 py-3">
            <h2 class="text-sm font-semibold">Pemberitahuan</h2>
            <p class="mt-0.5 text-xs text-[#748195]">{{ notificationCount ? `${notificationCount} antrean menunggu` : 'Tidak ada antrean menunggu' }}</p>
          </div>
          <div v-if="notifications.length" class="max-h-64 divide-y divide-[#eef1f5] overflow-y-auto">
            <div v-for="item in notifications" :key="item.id" class="flex items-center gap-3 px-4 py-3">
              <span class="grid h-8 w-12 shrink-0 place-items-center rounded bg-[#e8f0ff] text-[11px] font-bold text-[#4680ff]">{{ item.queue_number }}</span>
              <div><p class="text-xs font-semibold">Antrean menunggu</p><p class="text-[11px] text-[#8a97a8]">{{ item.created_at }}</p></div>
            </div>
          </div>
          <p v-else class="px-4 py-4 text-xs text-[#748195]">Antrean baru akan muncul di sini.</p>
        </section>
      </div>
      <span class="grid h-9 w-9 place-items-center rounded-full bg-[#4680ff] text-xs font-bold text-white" title="Petugas">P</span>
    </div>
  </header>
</template>

<script setup>
import { ref } from 'vue';
defineProps({
  currentLoket: { type: String, default: 'Loket 1' },
  lokets: { type: Array, default: () => [] },
  notifications: { type: Array, default: () => [] },
  notificationCount: { type: Number, default: 0 },
  loketError: { type: String, default: '' },
});
const emit = defineEmits(['toggle-sidebar', 'update:currentLoket', 'navigate']);
const notificationsOpen = ref(false);
const search = ref('');
const searchPages = [
  { title: 'dashboard', path: '/petugas' },
  { title: 'antrean', path: '/petugas/antrean' },
  { title: 'master data', path: '/petugas/master-data' },
  { title: 'pengaturan', path: '/petugas/pengaturan' },
];
const searchPage = () => {
  const query = search.value.trim().toLocaleLowerCase('id-ID');
  if (!query) return;
  const page = searchPages.find((item) => item.title.includes(query));
  if (page) { emit('navigate', page.path); search.value = ''; }
};
</script>