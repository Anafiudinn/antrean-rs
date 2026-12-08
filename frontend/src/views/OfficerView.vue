<template>
  <AdminLayout active-item="Dashboard" @navigate="$emit('navigate', $event)">
    <div class="mx-auto max-w-[1450px] space-y-6">
      <h1 class="sr-only">Dashboard</h1>

      <!-- Kartu statistik -->
      <div class="grid gap-5 sm:grid-cols-2 xl:grid-cols-4">
        <StatTile label="Total antrean hari ini" :value="total.toLocaleString('id-ID')" sub="↑ +12,5% dari kemarin" type="line" tone="blue" />
        <StatTile label="Sudah dilayani" :value="served.toLocaleString('id-ID')" sub="↑ Hari ini" type="area" tone="green" />
        <StatTile label="Menunggu" :value="queueStore.waitingList.length" sub="↓ Antre sekarang" type="bars" tone="yellow" />
        <StatTile label="Loket buka" :value="openDesks" :sub="`dari ${desks.length} loket`" type="wave" tone="blue" />
      </div>

      <div class="grid gap-6 xl:grid-cols-[minmax(0,1fr)_minmax(300px,.42fr)]">
        <!-- Grafik utama -->
        <section class="bg-white">
          <div class="flex items-center justify-between border-b border-[#eef1f5] px-7 py-5">
            <h2 class="text-[15px] font-semibold text-[#202b3c]">Analitik antrean</h2>
            <div class="flex overflow-hidden border border-[#20c997] text-[13px]">
              <button v-for="r in ranges" :key="r" :class="range === r ? 'bg-[#4680ff] text-white' : 'text-[#20c997]'" class="px-3 py-1.5 font-medium" @click="range = r">{{ r }}</button>
            </div>
          </div>
          <div class="px-7 py-5">
            <div class="flex flex-wrap gap-x-16 gap-y-4">
              <div class="flex items-center gap-3"><span class="grid h-11 w-11 place-items-center rounded-full bg-[#4680ff] text-white">●</span><div><p class="text-[14px]">Antrean masuk</p><p class="text-[22px] font-light">{{ total.toLocaleString('id-ID') }}</p></div></div>
              <div class="flex items-center gap-3"><span class="grid h-11 w-11 place-items-center rounded-full bg-[#2ed06f] text-white">✓</span><div><p class="text-[14px]">Selesai dilayani</p><p class="text-[22px] font-light">{{ served.toLocaleString('id-ID') }}</p></div></div>
            </div>
            <VueApexCharts type="area" height="320" :options="areaOptions" :series="areaSeries" />
          </div>
        </section>

        <!-- Pie + progress -->
        <section class="bg-white">
          <div class="border-b border-[#eef1f5] px-7 py-5"><h2 class="text-[15px] font-semibold text-[#202b3c]">Layanan terbanyak</h2></div>
          <div class="px-5 pt-4">
            <VueApexCharts type="pie" height="260" :options="pieOptions" :series="pieSeries" />
          </div>
          <div class="px-7 pb-4">
            <div v-for="(s, i) in services" :key="s.name" class="border-t border-[#eef1f5] py-3.5">
              <div class="flex justify-between text-[14px]"><span class="text-[#526174]">{{ s.name }}</span><span class="font-semibold text-[#202b3c]">{{ s.pct }}%</span></div>
              <div class="mt-2 h-1 bg-[#eef1f5]"><div class="h-1" :style="{ width: s.pct + '%', backgroundColor: pieColors[i] }"></div></div>
            </div>
          </div>
        </section>
      </div>

      <!-- Tabel -->
      <div class="grid gap-6 xl:grid-cols-[minmax(0,1.65fr)_minmax(260px,.65fr)]">
        <section class="overflow-hidden bg-white">
          <div class="flex items-center justify-between border-b border-[#eef1f5] px-6 py-4">
            <div><h2 class="text-[15px] font-semibold">Status loket</h2><p class="mt-0.5 text-xs text-[#748195]">{{ desks.length }} loket terdaftar</p></div>
            <button class="rounded bg-[#4680ff] px-3 py-1.5 text-xs font-semibold text-white hover:bg-[#3a6fe0]" @click="$emit('navigate','/petugas/master-data')">Kelola loket</button>
          </div>
          <div class="overflow-x-auto">
            <table class="w-full min-w-[580px] text-left">
              <thead class="bg-[#f7f9fb] text-xs font-semibold text-[#64748b]"><tr><th class="px-6 py-3">Loket</th><th class="px-3 py-3">Layanan</th><th class="px-3 py-3">Sedang melayani</th><th class="px-6 py-3 text-right">Status</th></tr></thead>
              <tbody class="divide-y divide-[#edf1f5]">
                <tr v-for="desk in desks" :key="desk.name" class="hover:bg-[#f8fafc]">
                  <td class="px-6 py-3"><div class="flex items-center gap-2.5"><span class="grid h-8 w-8 place-items-center rounded text-[11px] font-bold text-white" :style="{ backgroundColor: desk.color }">{{ desk.number }}</span><span class="text-[13px] font-semibold text-[#344256]">{{ desk.name }}</span></div></td>
                  <td class="px-3 py-3 text-[13px] text-[#64748b]">{{ desk.service }}</td>
                  <td class="px-3 py-3 text-[13px] font-bold" :style="{ color: desk.color }">{{ desk.queue || '—' }}</td>
                  <td class="px-6 py-3 text-right"><span :class="desk.open ? 'bg-[#e6f9ef] text-[#16a05a]' : 'bg-[#fff3e0] text-[#b45309]'" class="rounded-full px-2.5 py-1 text-[11px] font-semibold">{{ desk.open ? 'Buka' : 'Istirahat' }}</span></td>
                </tr>
              </tbody>
            </table>
          </div>
        </section>

        <section class="overflow-hidden bg-white">
          <div class="border-b border-[#eef1f5] px-6 py-4"><h2 class="text-[15px] font-semibold">Panggilan terakhir</h2><p class="mt-0.5 text-xs text-[#748195]">Aktivitas terbaru</p></div>
          <div class="divide-y divide-[#edf1f5]">
            <div v-for="item in activities" :key="item.no" class="flex items-center gap-3 px-6 py-3">
              <span class="grid h-8 w-12 shrink-0 place-items-center rounded bg-[#e8f0ff] text-[11px] font-bold text-[#4680ff]">{{ item.no }}</span>
              <div class="min-w-0 flex-1"><p class="truncate text-[13px] font-semibold text-[#344256]">{{ item.status }}</p><p class="text-[11px] text-[#8996a8]">{{ item.desk }} · {{ item.time }}</p></div>
              <span :class="item.skipped ? 'text-[#b45309]' : 'text-[#16a05a]'" class="text-[11px] font-semibold">{{ item.skipped ? 'Dilewati' : 'Dipanggil' }}</span>
            </div>
          </div>
          <button class="w-full border-t border-[#edf1f5] px-6 py-3 text-left text-[13px] font-semibold text-[#4680ff] hover:bg-[#f5f8ff]" @click="$emit('navigate','/petugas/antrean')">Buka manajemen antrean</button>
        </section>
      </div>
    </div>
  </AdminLayout>
</template>

<script setup>
import { computed, defineAsyncComponent, ref } from 'vue';
const VueApexCharts = defineAsyncComponent(() => import('vue3-apexcharts'));
import { useQueueStore } from '@/stores/queueStore';
import AdminLayout from '@/layouts/AdminLayout.vue';
import StatTile from '@/components/admin/StatTile.vue';

defineEmits(['navigate']);
const queueStore = useQueueStore();
const total = computed(() => queueStore.waitingList.length + 18);
const served = computed(() => Math.max(0, total.value - queueStore.waitingList.length));

// TODO: ganti data dummy di bawah dengan data dari API kalau sudah ada
const desks = [
  { name: 'Loket 01', number: '01', service: 'Pasien Umum', queue: 'A-012', open: true, color: '#4680ff' },
  { name: 'Loket 02', number: '02', service: 'BPJS & JKN', queue: 'B-008', open: true, color: '#2ed06f' },
  { name: 'Loket 03', number: '03', service: 'Pendaftaran', queue: '', open: false, color: '#f1c40f' },
  { name: 'Loket 04', number: '04', service: 'Pasien Umum', queue: 'A-019', open: true, color: '#e2534a' },
];
const openDesks = computed(() => desks.filter((d) => d.open).length);
const activities = [
  { no: 'A-012', status: 'Nomor dipanggil', desk: 'Loket 01', time: '10:42' },
  { no: 'B-008', status: 'Nomor dipanggil', desk: 'Loket 02', time: '10:39' },
  { no: 'A-011', status: 'Nomor dilewati', desk: 'Loket 01', time: '10:36', skipped: true },
  { no: 'C-004', status: 'Nomor dipanggil', desk: 'Loket 03', time: '10:31' },
  { no: 'A-010', status: 'Nomor dipanggil', desk: 'Loket 01', time: '10:28' },
];

// Grafik area
const ranges = ['7D', '30D', '90D'];
const range = ref('30D');
const months = ['Jan', 'Feb', 'Mar', 'Apr', 'Mei', 'Jun', 'Jul', 'Agu', 'Sep', 'Okt', 'Nov', 'Des'];
const dataSets = {
  '7D': [[31, 40, 28, 51, 42, 60, 85], [87, 76, 65, 89, 95, 76, 85]],
  '30D': [[31, 40, 28, 51, 42, 85, 77, 95, 87, 73, 69, 85], [87, 76, 65, 89, 95, 76, 89, 67, 78, 95, 87, 92]],
  '90D': [[20, 35, 45, 40, 62, 70, 66, 80, 76, 88, 84, 90], [60, 55, 70, 65, 80, 75, 90, 85, 92, 88, 95, 91]],
};
const areaSeries = computed(() => [
  { name: 'Antrean masuk', data: dataSets[range.value][0] },
  { name: 'Selesai dilayani', data: dataSets[range.value][1] },
]);
const areaOptions = computed(() => ({
  chart: { toolbar: { show: false }, fontFamily: 'inherit', animations: { speed: 400 } },
  colors: ['#4680ff', '#04a9f5'],
  stroke: { curve: 'smooth', width: 2 },
  fill: { type: 'gradient', gradient: { opacityFrom: 0.45, opacityTo: 0.08 } },
  markers: { size: 4, strokeWidth: 2, strokeColors: undefined },
  dataLabels: { enabled: false },
  xaxis: { categories: range.value === '7D' ? ['Sen', 'Sel', 'Rab', 'Kam', 'Jum', 'Sab', 'Min'] : months, axisBorder: { show: false }, axisTicks: { show: false } },
  yaxis: { min: 20, max: 100 },
  grid: { borderColor: '#eef1f5' },
  legend: { position: 'bottom', markers: { shape: 'circle' } },
}));

// Pie
const services = [{ name: 'Pasien Umum', pct: 45.8 }, { name: 'BPJS & JKN', pct: 38.7 }, { name: 'Pendaftaran', pct: 15.5 }];
const pieColors = ['#4680ff', '#2ed06f', '#f1c40f'];
const pieSeries = services.map((s) => s.pct);
const pieOptions = {
  chart: { fontFamily: 'inherit' },
  labels: services.map((s) => s.name),
  colors: ['#04a9f5', '#a58bd6', '#1de9b6'],
  legend: { show: false },
  dataLabels: { enabled: false },
  stroke: { colors: ['#fff'], width: 2 },
};
</script>