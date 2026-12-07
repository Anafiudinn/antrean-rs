<template>
  <article :class="bg" class="relative overflow-hidden px-7 py-6 text-white">
    <p class="text-[15px] font-medium">{{ label }}</p>
    <div class="mt-2 flex items-end justify-between gap-3">
      <p class="text-[34px] font-light leading-none">{{ value }}</p>
      <svg viewBox="0 0 100 40" class="h-10 w-24 shrink-0" fill="none" stroke="#fff" stroke-width="2" stroke-linejoin="round" aria-hidden="true">
        <path v-if="type === 'line'" d="M2 32 L20 26 L34 30 L52 16 L66 22 L82 8 L98 4"/>
        <path v-else-if="type === 'wave'" d="M2 36 C10 6 22 4 34 22 S54 6 68 14 S88 10 98 8"/>
        <path v-else-if="type === 'area'" d="M2 38 L20 18 L36 26 L56 8 L72 14 L98 4 L98 38 Z" fill="rgba(255,255,255,.4)"/>
        <g v-else fill="#fff" stroke="none"><rect x="2" y="22" width="10" height="16"/><rect x="18" y="14" width="10" height="24"/><rect x="34" y="20" width="10" height="18"/><rect x="50" y="6" width="10" height="32"/><rect x="66" y="16" width="10" height="22"/><rect x="82" y="2" width="12" height="36"/></g>
      </svg>
    </div>
    <p class="mt-2 text-[13px] text-white/80">{{ sub }}</p>
  </article>
</template>

<script setup>
import { computed } from 'vue';
const props = defineProps({ label: String, value: [String, Number], sub: String, type: { type: String, default: 'line' }, tone: { type: String, default: 'blue' } });
const bg = computed(() => ({ blue: 'bg-[#4680ff]', green: 'bg-[#2ed06f]', yellow: 'bg-[#f1c40f]' }[props.tone] || 'bg-[#4680ff]'));
</script>