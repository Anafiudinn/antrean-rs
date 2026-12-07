<template>
  <AdminLayout active-item="Master Data" @navigate="$emit('navigate', $event)">
    <div class="mx-auto max-w-[1400px] space-y-5">
      <div>
        <h1 class="text-[25px] font-medium tracking-tight text-[#202b3c]">Master Data</h1>
        <p class="mt-1 text-[13px] text-[#758092]"><a href="/petugas" class="text-[#4680ff] underline">Home</a><span class="mx-2 text-[#b1b7c2]">/</span>Master Data <span class="mx-2 text-[#b1b7c2]">/</span> Kelola layanan dan loket.</p>
      </div>

      <p v-if="errorMessage" role="alert" class="rounded border border-[#fecdca] bg-[#fffafa] px-3.5 py-2.5 text-sm text-[#b42318]">
        {{ errorMessage }}
      </p>
      <p v-if="successMessage" role="status" class="rounded border border-[#abefc6] bg-[#e6f9ef] px-3.5 py-2.5 text-sm text-[#027a48]">
        {{ successMessage }}
      </p>

      <section class="card soft-shadow overflow-hidden">
        <div class="flex gap-1 overflow-x-auto border-b border-[#eef1f5] px-4 pt-2">
          <button
            v-for="tab in tabs"
            :key="tab"
            :class="active === tab ? 'border-b-2 border-[#4680ff] text-[#4680ff]' : 'text-[#667085]'"
            class="whitespace-nowrap px-3 py-3 text-xs font-bold sm:text-sm"
            @click="active = tab"
          >
            {{ tab }}
          </button>
        </div>
        <div class="flex flex-col justify-between gap-3 p-4 sm:flex-row sm:items-center">
          <div>
            <h2 class="text-base font-bold">{{ active }}</h2>
            <p class="mt-1 text-xs text-[#667085]">{{ descriptions[active] }}</p>
          </div>
          <button class="rounded bg-[#4680ff] px-3.5 py-2 text-xs font-bold text-white transition hover:bg-[#3a6fe0]" @click="openCreate">
            + Tambah {{ addLabels[active] }}
          </button>
        </div>
        <div class="overflow-x-auto">
          <table class="w-full min-w-[660px] text-left">
            <thead class="bg-[#f5f8ff] text-[10px] uppercase tracking-wider text-[#98a2b3]">
              <tr>
                <th v-for="head in headers" :key="head" class="px-4 py-2.5 font-semibold">{{ head }}</th>
                <th class="px-4 py-2.5 text-right font-semibold">Aksi</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-[#eef1f5]">
              <tr v-for="row in currentRows" :key="row.id" class="hover:bg-[#f5f8ff]">
                <td v-for="(value, index) in row.values" :key="`${index}-${value}`" class="px-4 py-3 text-xs" :class="index === 0 ? 'font-semibold text-[#202b3c]' : 'text-[#667085]'">
                  <span v-if="index === row.values.length - 1" :class="row.item.is_active ? 'bg-[#e6f9ef] text-[#16a05a]' : 'bg-[#f2f4f7] text-[#667085]'" class="rounded-full px-2 py-1 text-[10px] font-semibold">
                    {{ value }}
                  </span>
                  <template v-else>{{ value }}</template>
                </td>
                <td class="whitespace-nowrap px-4 py-3 text-right">
                  <button class="mr-3 text-xs font-bold text-[#4680ff] hover:underline" @click="openEdit(row.item)">Edit</button>
                  <button v-if="row.item.is_active" class="text-xs font-bold text-[#f04438] hover:underline" @click="deactivate(row.item)">Nonaktifkan</button>
                  <span v-else class="text-[11px] text-[#98a2b3]">Nonaktif</span>
                </td>
              </tr>
              <tr v-if="loading">
                <td :colspan="headers.length + 1" class="px-4 py-10 text-center text-xs text-[#667085]">Memuat data…</td>
              </tr>
              <tr v-else-if="!currentRows.length">
                <td :colspan="headers.length + 1" class="px-4 py-10 text-center text-xs text-[#98a2b3]">Belum ada data. Tambahkan data pertama untuk mulai.</td>
              </tr>
            </tbody>
          </table>
        </div>
      </section>
    </div>

    <div v-if="modalOpen" class="fixed inset-0 z-50 flex items-center justify-center bg-slate-950/40 p-3 sm:p-5" @click.self="closeModal">
      <form class="max-h-[90vh] w-full max-w-lg overflow-y-auto rounded bg-white p-5 shadow-2xl sm:p-6" @submit.prevent="saveItem">
        <div class="mb-5 flex items-start justify-between gap-3">
          <div>
            <h2 class="text-lg font-bold text-[#202b3c]">{{ editingId ? 'Edit' : 'Tambah' }} {{ addLabels[active] }}</h2>
            <p class="mt-1 text-xs text-[#667085]">Data disimpan ke database antrean.</p>
          </div>
          <button type="button" class="rounded px-2 py-1 text-lg text-[#667085] hover:bg-[#f2f4f7]" aria-label="Tutup form" @click="closeModal">×</button>
        </div>

        <div v-if="active === tabs[0]" class="space-y-4">
          <label class="block"><span class="label mb-1.5 block">Nama layanan</span><input v-model.trim="form.name" required maxlength="80" class="w-full rounded border border-[#d0d5dd] px-3 py-2.5 text-sm outline-none focus:border-[#4680ff] focus:ring-2 focus:ring-[#e8f0ff]" placeholder="Contoh: Pasien Umum" /></label>
          <div class="grid grid-cols-2 gap-3">
            <label class="block"><span class="label mb-1.5 block">Prefix nomor</span><input v-model.trim="form.prefix" required maxlength="8" class="w-full rounded border border-[#d0d5dd] px-3 py-2.5 text-sm uppercase outline-none focus:border-[#4680ff]" placeholder="A" /></label>
            <label class="block"><span class="label mb-1.5 block">Kuota harian</span><input v-model.number="form.daily_quota" required type="number" min="1" class="w-full rounded border border-[#d0d5dd] px-3 py-2.5 text-sm outline-none focus:border-[#4680ff]" /></label>
          </div>
        </div>

        <div v-else-if="active === tabs[1]" class="space-y-4">
          <label class="block"><span class="label mb-1.5 block">Nama loket</span><input v-model.trim="form.name" required maxlength="80" class="w-full rounded border border-[#d0d5dd] px-3 py-2.5 text-sm outline-none focus:border-[#4680ff]" placeholder="Loket 01" /></label>
          <label class="block"><span class="label mb-1.5 block">Nomor loket</span><input v-model.trim="form.number" required maxlength="20" class="w-full rounded border border-[#d0d5dd] px-3 py-2.5 text-sm outline-none focus:border-[#4680ff]" placeholder="01" /></label>
          <fieldset>
            <legend class="label mb-2">Kategori yang dilayani</legend>
            <p v-if="!activeCategories.length" class="text-xs text-[#b42318]">Buat atau aktifkan kategori layanan terlebih dahulu.</p>
            <label v-for="category in categories" :key="category.id" class="mb-2 flex items-center gap-2 text-sm text-[#344054]">
              <input v-model="form.category_ids" type="checkbox" :value="category.id" :disabled="!category.is_active && !form.category_ids.includes(category.id)" class="rounded border-[#d0d5dd] accent-[#4680ff] disabled:opacity-50" />
              {{ category.name }} <span class="text-xs text-[#98a2b3]">({{ category.prefix }}{{ category.is_active ? '' : ' · nonaktif' }})</span>
            </label>
          </fieldset>
        </div>

        <div v-else class="space-y-4">
          <label class="block"><span class="label mb-1.5 block">Nama penjamin</span><input v-model.trim="form.name" required maxlength="80" class="w-full rounded border border-[#d0d5dd] px-3 py-2.5 text-sm outline-none focus:border-[#4680ff]" placeholder="BPJS" /></label>
          <div class="grid grid-cols-2 gap-3">
            <label class="block"><span class="label mb-1.5 block">Kode</span><input v-model.trim="form.code" required maxlength="20" class="w-full rounded border border-[#d0d5dd] px-3 py-2.5 text-sm uppercase outline-none focus:border-[#4680ff]" placeholder="BPJS" /></label>
            <label class="block"><span class="label mb-1.5 block">Prioritas</span><input v-model.number="form.priority" required type="number" min="0" class="w-full rounded border border-[#d0d5dd] px-3 py-2.5 text-sm outline-none focus:border-[#4680ff]" /></label>
          </div>
        </div>

        <label class="mt-4 flex items-center gap-2 text-xs font-medium text-[#475467]">
          <input v-model="form.is_active" type="checkbox" class="rounded border-[#d0d5dd] accent-[#4680ff]" />
          Aktif
        </label>
        <p v-if="errorMessage" role="alert" class="mt-4 rounded bg-[#fffafa] px-3 py-2 text-xs text-[#b42318]">{{ errorMessage }}</p>
        <div class="mt-6 flex justify-end gap-2 border-t border-[#eef1f5] pt-4">
          <button type="button" class="rounded border border-[#d0d5dd] px-3.5 py-2 text-xs font-semibold text-[#475467]" :disabled="saving" @click="closeModal">Batal</button>
          <button type="submit" class="rounded bg-[#4680ff] px-4 py-2 text-xs font-bold text-white disabled:opacity-50" :disabled="saving || (active === tabs[1] && (!activeCategories.length || !form.category_ids.length))">
            {{ saving ? 'Menyimpan…' : 'Simpan' }}
          </button>
        </div>
      </form>
    </div>
  </AdminLayout>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue';
import AdminLayout from '@/layouts/AdminLayout.vue';
import api from '@/services/api';
import { useQueueStore } from '@/stores/queueStore';

defineEmits(['navigate']);
const tabs = ['Kategori Layanan', 'Daftar Loket', 'Voucher / Penjamin'];
const active = ref(tabs[0]);
const queueStore = useQueueStore();
const categories = ref([]);
const desks = ref([]);
const vouchers = ref([]);
const loading = ref(false);
const saving = ref(false);
const modalOpen = ref(false);
const editingId = ref(null);
const errorMessage = ref('');
const successMessage = ref('');
const descriptions = {
  'Kategori Layanan': 'Atur prefix nomor antrean dan kuota harian.',
  'Daftar Loket': 'Tentukan nomor loket dan kategori layanan yang ditangani.',
  'Voucher / Penjamin': 'Atur kode dan prioritas penjamin pasien.',
};
const addLabels = {
  'Kategori Layanan': 'Kategori',
  'Daftar Loket': 'Loket',
  'Voucher / Penjamin': 'Penjamin',
};
const headers = computed(() => active.value === tabs[0]
  ? ['Nama layanan', 'Prefix', 'Kuota harian', 'Status']
  : active.value === tabs[1]
    ? ['Nama loket', 'Nomor', 'Kategori ditangani', 'Status']
    : ['Nama penjamin', 'Kode', 'Prioritas', 'Status']);
const currentRows = computed(() => {
  if (active.value === tabs[0]) {
    return categories.value.map((item) => ({
      id: item.id,
      item,
      values: [item.name, item.prefix, item.daily_quota, item.is_active ? 'Aktif' : 'Nonaktif'],
    }));
  }
  if (active.value === tabs[1]) {
    return desks.value.map((item) => ({
      id: item.id,
      item,
      values: [
        item.name,
        item.number,
        item.category_ids.map((id) => categories.value.find((category) => category.id === id)?.name || 'Kategori nonaktif').join(', ') || '—',
        item.is_active ? 'Aktif' : 'Nonaktif',
      ],
    }));
  }
  return vouchers.value.map((item) => ({
    id: item.id,
    item,
    values: [item.name, item.code, item.priority, item.is_active ? 'Aktif' : 'Nonaktif'],
  }));
});
const activeCategories = computed(() => categories.value.filter((category) => category.is_active));
const form = ref({});

const emptyForm = () => {
  if (active.value === tabs[0]) return { name: '', prefix: '', daily_quota: 100, is_active: true };
  if (active.value === tabs[1]) return { name: '', number: '', category_ids: [], is_active: true };
  return { name: '', code: '', priority: 0, is_active: true };
};
const errorText = (error) => {
  const response = error.response?.data;
  return typeof response === 'string' ? response : response?.error || error.message || 'Terjadi kesalahan saat menghubungi server.';
};

const loadData = async () => {
  loading.value = true;
  errorMessage.value = '';
  try {
    const [categoryResponse, deskResponse, voucherResponse] = await Promise.all([
      api.listCategories(),
      api.listDesks(),
      api.listVouchers(),
    ]);
    categories.value = categoryResponse.data;
    desks.value = deskResponse.data;
    vouchers.value = voucherResponse.data;
    queueStore.setAvailableDesks(desks.value);
  } catch (error) {
    errorMessage.value = errorText(error);
  } finally {
    loading.value = false;
  }
};

const openCreate = () => {
  editingId.value = null;
  form.value = emptyForm();
  errorMessage.value = '';
  successMessage.value = '';
  modalOpen.value = true;
};
const openEdit = (item) => {
  editingId.value = item.id;
  form.value = { ...item, category_ids: [...(item.category_ids || [])] };
  errorMessage.value = '';
  successMessage.value = '';
  modalOpen.value = true;
};
const closeModal = () => {
  if (!saving.value) modalOpen.value = false;
};

const saveItem = async () => {
  saving.value = true;
  errorMessage.value = '';
  const create = !editingId.value;
  try {
    if (active.value === tabs[0]) {
      if (create) await api.createCategory(form.value);
      else await api.updateCategory(editingId.value, form.value);
    } else if (active.value === tabs[1]) {
      if (create) await api.createDesk(form.value);
      else await api.updateDesk(editingId.value, form.value);
    } else if (create) {
      await api.createVoucher(form.value);
    } else {
      await api.updateVoucher(editingId.value, form.value);
    }
    modalOpen.value = false;
    successMessage.value = `${addLabels[active.value]} berhasil ${create ? 'ditambahkan' : 'diperbarui'}.`;
    await loadData();
  } catch (error) {
    errorMessage.value = errorText(error);
  } finally {
    saving.value = false;
  }
};

const deactivate = async (item) => {
  if (!item.is_active) return;
  if (!window.confirm(`Nonaktifkan "${item.name}"? Data dan riwayat terkait tetap disimpan.`)) return;
  errorMessage.value = '';
  successMessage.value = '';
  try {
    if (active.value === tabs[0]) await api.deleteCategory(item.id);
    else if (active.value === tabs[1]) await api.deleteDesk(item.id);
    else await api.deleteVoucher(item.id);
    successMessage.value = `${addLabels[active.value]} berhasil dinonaktifkan.`;
    await loadData();
  } catch (error) {
    errorMessage.value = errorText(error);
  }
};

onMounted(loadData);
</script>
