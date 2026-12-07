<template>
  <section class="rounded border border-[#eef1f5] bg-white p-5 shadow-[0_2px_8px_rgba(16,24,40,0.02)] sm:p-6"><div class="mb-6 flex items-start justify-between"><div class="flex items-center gap-3"><div class="flex h-11 w-11 items-center justify-center rounded bg-[#f2f4f7] text-xl text-[#475467]"><slot name="icon">▦</slot></div><div><h2 class="text-lg font-bold text-[#202b3c]">{{ title }}</h2><p class="mt-1 text-sm text-[#667085]">{{ description }}</p></div></div><button class="rounded bg-[#e8f0ff] px-3 py-2 text-xs font-semibold text-[#4680ff] hover:bg-[#d6e4ff]">+ {{ addLabel }}</button></div><slot /></section>
</template>
<script setup>
defineProps({ title: String, description: String, addLabel: String });
</script>
