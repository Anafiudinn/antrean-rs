<template>
  <section class="overflow-hidden rounded border border-[#eef1f5] bg-white shadow-[0_2px_8px_rgba(16,24,40,0.02)]">
    <div class="flex items-center justify-between border-b border-[#eef1f5] px-5 py-5 sm:px-6"><div><h2 class="text-lg font-bold text-[#202b3c]">Antrean Menunggu</h2><p class="mt-1 text-sm text-[#667085]">Daftar pasien yang siap dipanggil</p></div><span class="rounded-full bg-[#e8f0ff] px-3 py-1 text-xs font-semibold text-[#4680ff]">{{ queues.length }} pasien</span></div>
    <div class="overflow-x-auto"><table class="w-full min-w-[840px] text-left"><thead class="bg-[#f7f9fb] text-xs uppercase tracking-wide text-[#98a2b3]"><tr><th class="px-5 py-3 font-semibold sm:px-6">Nomor</th><th class="px-5 py-3 font-semibold">Waktu Masuk</th><th class="px-5 py-3 font-semibold">Loket Tujuan</th><th class="px-5 py-3 font-semibold">Status</th><th class="px-5 py-3 text-right font-semibold sm:px-6">Aksi</th></tr></thead><tbody class="divide-y divide-[#eef1f5]"><tr v-for="(queue, index) in queues" :key="queue.id || index" class="transition hover:bg-[#f5f8ff]"><td class="px-5 py-4 sm:px-6"><span class="text-lg font-bold text-[#4680ff]">{{ queue.queue_number }}</span></td><td class="px-5 py-4 text-sm text-[#667085]">{{ formatDateTimeWIB(queue.created_at) }}</td><td class="px-5 py-4"><select v-model="lokets[queue.id || index]" class="rounded border border-[#eef1f5] bg-white px-2.5 py-2 text-xs text-[#475467] outline-none focus:border-[#4680ff]"><option>Loket 1</option><option>Loket 2</option><option>Loket 3</option></select></td><td class="px-5 py-4"><span class="rounded-full bg-[#e6f9ef] px-2.5 py-1 text-xs font-semibold text-[#16a05a]">Menunggu</span></td><td class="px-5 py-4 text-right sm:px-6"><div class="flex justify-end gap-2"><button class="rounded border border-[#eef1f5] px-3 py-2 text-xs font-semibold text-[#475467] transition hover:border-[#4680ff] hover:text-[#4680ff]" @click="$emit('print', queue)">Cetak Voucher</button><button class="rounded bg-[#4680ff] px-3.5 py-2 text-xs font-semibold text-white transition hover:bg-[#3a6fe0]" @click="$emit('call', queue, lokets[queue.id || index])">Panggil</button></div></td></tr><tr v-if="queues.length === 0"><td colspan="5" class="px-6 py-14 text-center text-sm text-[#98a2b3]">Tidak ada antrean yang sedang menunggu.</td></tr></tbody></table></div>
  </section>
</template>

<script setup>
import { formatDateTimeWIB } from '@/utils/date';
import { reactive } from 'vue';

defineProps({ queues: { type: Array, default: () => [] } });
defineEmits(['call', 'print']);
const lokets = reactive({});
</script>
