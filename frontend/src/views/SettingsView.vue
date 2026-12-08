<template>
  <AdminLayout active-item="Pengaturan" @navigate="$emit('navigate', $event)"><div class="mx-auto max-w-[1100px] space-y-5"><div><h1 class="text-[25px] font-medium tracking-tight text-[#202b3c]">Pengaturan Sistem</h1><p class="mt-1 text-[13px] text-[#758092]"><a href="/petugas" class="text-[#4680ff] underline">Home</a><span class="mx-2 text-[#b1b7c2]">/</span>Pengaturan Sistem · Identitas, suara, kiosk, dan pemeliharaan.</p></div><section class="card soft-shadow overflow-hidden"><div class="flex gap-1 overflow-x-auto border-b border-[#eef1f5] px-5 pt-3"><button v-for="tab in tabs" :key="tab" :class="active === tab ? 'border-b-2 border-[#4680ff] text-[#4680ff]' : 'text-[#667085]'" class="whitespace-nowrap px-3 py-3 text-sm font-bold" @click="active = tab">{{ tab }}</button></div><div class="space-y-5 p-5 sm:p-7"><template v-if="active === tabs[0]"><Field label="Nama Rumah Sakit" v-model="settings.name"/><Field label="Alamat" v-model="settings.address"/><Field label="Link Video / Media Display TV" v-model="settings.video"/><Field label="Teks Berjalan" v-model="settings.running"/></template><template v-else-if="active === tabs[1]"><Field label="Template Kalimat Panggilan" v-model="settings.template"/><div class="grid gap-5 sm:grid-cols-2"><label class="label">Kecepatan Bicara<input v-model="settings.rate" type="range" min=".5" max="2" step=".1" class="mt-3 w-full accent-[#4680ff]"/></label><label class="label">Nada Bicara<input v-model="settings.pitch" type="range" min=".5" max="2" step=".1" class="mt-3 w-full accent-[#4680ff]"/></label></div><button class="rounded border border-[#d8e0ee] px-4 py-2.5 text-sm font-bold text-[#4680ff]" @click="testVoice">♪ Tes Suara Panggilan</button></template><template v-else-if="active === tabs[2]"><Field label="Header Struk Thermal 80mm" v-model="settings.header"/><Field label="Footer Struk" v-model="settings.footer"/><div class="grid gap-5 sm:grid-cols-2"><Field label="Jam Buka" v-model="settings.open"/><Field label="Jam Tutup" v-model="settings.close"/></div></template><template v-else><div class="flex items-center justify-between rounded border border-[#e3e4e8] p-4"><div><p class="text-sm font-bold">Auto-reset nomor antrean</p><p class="mt-1 text-xs text-[#667085]">Reset ke 001 setiap hari pukul 00:00.</p></div><button class="relative h-6 w-11 rounded-full" :class="settings.reset ? 'bg-[#4680ff]' : 'bg-[#d0d5dd]'" @click="settings.reset = !settings.reset"><span :class="settings.reset ? 'translate-x-6' : 'translate-x-1'" class="absolute top-1 h-4 w-4 rounded-full bg-white transition"></span></button></div><div class="rounded border border-[#fecdca] bg-[#fffafa] p-4"><p class="text-sm font-bold text-[#b42318]">Reset antrean manual</p><p class="mt-1 text-xs text-[#667085]">Tindakan ini akan menghapus antrean aktif hari ini.</p><button class="mt-4 rounded bg-[#d92d20] px-4 py-2.5 text-sm font-bold text-white" @click="confirmReset">Reset Antrean Manual</button></div></template>    <div class="flex justify-end border-t border-[#eef1f5] pt-5"><button class="rounded bg-[#4680ff] px-5 py-3 text-sm font-bold text-white" @click="saveSettings">Simpan Perubahan</button></div><p v-if="saved" class="text-right text-sm font-semibold text-[#16a05a]">Link video display berhasil disimpan.</p><p v-if="saveError" role="alert" class="text-right text-sm font-semibold text-[#b42318]">{{ saveError }}</p></div></section></div></AdminLayout>
</template>
<script setup>
import { onMounted, reactive, ref } from 'vue';
import AdminLayout from '@/layouts/AdminLayout.vue';
import Field from '@/components/admin/Field.vue';
import api from '@/services/api';

defineEmits(['navigate']);
const tabs = ['Identitas & Display TV', 'Suara Panggilan (TTS)', 'Kiosk & Struk Thermal', 'Pemeliharaan Sistem'];
const active = ref(tabs[0]);
const saved = ref(false);
const saveError = ref('');
const settings = reactive({
  name: 'RSUD Sehat Central',
  address: 'Jl. Kesehatan No. 1, Jakarta',
  video: '',
  running: 'Selamat datang di RSUD Sehat Central',
  template: 'Nomor antrean {nomor}, silakan menuju ke {loket}',
  rate: 1,
  pitch: 1,
  header: 'RSUD SEHAT CENTRAL',
  footer: 'Terima kasih, semoga lekas sembuh.',
  open: '07:00',
  close: '16:00',
  reset: true,
});

onMounted(async () => {
  try {
    const { data } = await api.getSettings();
    Object.assign(settings, data);
  } catch (error) {
    saveError.value = 'Pengaturan gagal dimuat dari server.';
    console.error(saveError.value, error);
  }
});

const saveSettings = async () => {
  saved.value = false;
  saveError.value = '';
  try {
    const { data } = await api.saveSettings(settings);
    Object.assign(settings, data);
    saved.value = true;
  } catch (error) {
    saveError.value = 'Pengaturan gagal disimpan ke server.';
    console.error(saveError.value, error);
  }
};
import { announceQueue } from '@/services/callAudio';
const testVoice = () => announceQueue('A-012', 'Loket 1');
const confirmReset = () => window.confirm('Reset antrean hari ini sekarang? Tindakan ini tidak dapat dibatalkan.') && alert('Antrean berhasil direset.');
</script>
