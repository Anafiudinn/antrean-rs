<template>
  <article class="rounded border border-[#eef1f5] bg-white p-3.5 shadow-[0_2px_8px_rgba(16,24,40,0.025)]">
    <div class="mb-2.5 flex items-center justify-between gap-2"><div :class="toneClass" class="flex h-8 w-8 items-center justify-center rounded"><slot name="icon">▦</slot></div><span v-if="trend" :class="trendPositive ? 'bg-[#e6f9ef] text-[#16a05a]' : 'bg-[#fff1e9] text-[#b45309]'" class="rounded-sm px-1.5 py-0.5 text-[10px] font-semibold">{{ trend }}</span></div>
    <p class="text-xs font-medium text-[#64748b]">{{ label }}</p><p class="mt-0.5 text-[25px] font-bold leading-tight tracking-[-0.6px] text-[#202b3c]">{{ value }}</p>
  </article>
</template>

<script setup>
import { computed } from 'vue';

const props = defineProps({ label: String, value: [String, Number], trend: String, trendPositive: Boolean, tone: { type: String, default: 'blue' } });
const toneClass = computed(() => ({
  blue: 'bg-[#e8f0ff] text-[#4680ff]',
  teal: 'bg-[#e5f7f5] text-[#0f766e]',
  amber: 'bg-[#fff4dd] text-[#b45309]',
  coral: 'bg-[#ffebe8] text-[#c2413b]',
}[props.tone] || 'bg-[#e8f0ff] text-[#4680ff]'));
</script>
