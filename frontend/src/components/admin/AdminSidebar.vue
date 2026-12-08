<template>
  <div v-if="open" class="fixed inset-0 z-30 bg-slate-950/40 lg:hidden" @click="$emit('close')"></div>
  <aside :class="open ? 'translate-x-0' : '-translate-x-full lg:translate-x-0'" class="admin-sidebar fixed bottom-0 left-0 top-0 z-40 flex w-[260px] flex-col bg-[#263445] text-[#c5cdd8] shadow-[2px_0_12px_rgba(20,30,45,.18)] transition-transform duration-200">
    <div class="flex h-16 shrink-0 items-center gap-3 px-6">
      <span class="grid h-9 w-9 place-items-center rounded-lg bg-[#4680ff] text-white" aria-hidden="true">
        <svg viewBox="0 0 24 24" class="h-5 w-5" fill="none" stroke="currentColor" stroke-width="2.2"><path d="M12 5v14M5 12h14" stroke-linecap="round"/></svg>
      </span>
      <span class="text-[17px] font-semibold text-white">Admin Panel</span>
      <button class="ml-auto text-2xl leading-none text-[#c5cdd8] lg:hidden" aria-label="Tutup menu" @click="$emit('close')">×</button>
    </div>

    <nav class="flex-1 overflow-y-auto px-3 pb-4 pt-3">
      <template v-for="group in groups" :key="group.title">
        <p class="mb-2 mt-5 px-3 text-[11px] font-bold uppercase tracking-wide text-white first:mt-0">{{ group.title }}</p>
        <button
          v-for="item in group.items" :key="item.label"
          :class="activeItem === item.label ? 'bg-white/10 text-white' : 'hover:bg-white/5 hover:text-white'"
          class="mb-0.5 flex w-full items-center gap-3 rounded-md px-3 py-2.5 text-left text-[14px] transition"
          @click="navigate(item.path)"
        >
          <svg viewBox="0 0 24 24" class="h-[18px] w-[18px] shrink-0" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><path :d="item.icon"/></svg>
          <span class="flex-1">{{ item.title || item.label }}</span>
          <span v-if="item.badge" class="rounded-full bg-[#f1c40f] px-2 py-0.5 text-[10px] font-bold text-[#1f2937]">{{ item.badge }}</span>
          <svg viewBox="0 0 24 24" class="h-4 w-4 opacity-60" fill="none" stroke="currentColor" stroke-width="2"><path d="m9 6 6 6-6 6"/></svg>
        </button>
      </template>
    </nav>

    <div class="shrink-0 border-t border-white/10 p-4">
      <p class="text-[11px] font-bold uppercase tracking-wide text-white/60">Loket aktif</p>
      <p class="mt-1 text-[15px] font-semibold text-white">{{ selectedLoket || 'Loket 1' }}</p>
      <p class="mt-1 flex items-center gap-1.5 text-[11px] text-[#2ed06f]"><span class="h-1.5 w-1.5 rounded-full bg-[#2ed06f]"></span>Terhubung · Mode lokal</p>
    </div>
  </aside>
</template>

<script setup>
defineProps({ activeItem: { type: String, default: 'Dashboard' }, open: { type: Boolean, default: false }, selectedLoket: { type: String, default: 'Loket 1' } });
const emit = defineEmits(['navigate', 'close']);
const navigate = (path) => { emit('navigate', path); emit('close'); };

const groups = [
  { title: 'Navigasi', items: [
    { label: 'Dashboard', path: '/petugas', icon: 'M3 11 12 3l9 8M5 9.5V21h5v-6h4v6h5V9.5' },
    { label: 'Antrean', title: 'Antrean', path: '/petugas/antrean', badge: 'LIVE', icon: 'M4 5h16M4 10h16M4 15h10M4 20h10' },
  ] },
  { title: 'Pengelolaan', items: [
    { label: 'Master Data', path: '/petugas/master-data', icon: 'M4 4h7v7H4zM14 4h6v7h-6zM4 14h7v6H4zM14 14h6v6h-6z' },
    { label: 'Pengaturan', path: '/petugas/pengaturan', icon: 'M12 15a3 3 0 1 0 0-6 3 3 0 0 0 0 6zM19 12l2 1-2 3-2-.8-1.5.9-.4 2h-3l-.4-2-1.5-.9-2 .8-2-3 2-1v-2l-2-1 2-3 2 .8 1.5-.9.4-2h3l.4 2 1.5.9 2-.8 2 3-2 1z' },
  ] },
  {title: 'form publik', items: [
    {label: 'Form Pendaftaran', path: '/kiosk', icon: 'M4 12a8 8 0 1 1 0 16 8 8 0 0 1 0-16zM8 10a4 4 0 1 1 0 8 4 4 0 0 1 0-8zM8 12c0-1.1.9-2 2-2s2 .9 2 2- .9 2-2 2-2-.9-2-2z' },
    {label: 'Display Tv', path: '/display', icon: 'M21 11.5a8.38 8.38 0 0 0-.9-3.18M21 11.5a8.38 8.38 0 0 1-.9 3.18M3 11.5a8.38 8.38 0 0 0 .9 3.18M3 11.5a8.38 8.38 0 0 1 .9-3.18M11 20.5a8.38 8.38 0 0 0 2 0m-2-3.5a2.5 2.5 0 0 1 2.5 2.5 2.5 2.5 0 0 1-2.5 2.5 2.5 2.5 0 0 1-2.5-2.5 2.5 2.5 0 0 1 2.5-2.5zM5 18.39a9.22 9.22 0 0 1 0-6.78M19 18.39a9.22 9.22 0 0 0 0-6.78'},
  ]},
];  
</script>