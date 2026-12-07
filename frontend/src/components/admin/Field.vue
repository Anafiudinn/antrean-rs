<template>
  <label class="block">
    <span class="label mb-1.5 block">{{ label }}</span>
    <input :value="modelValue" class="w-full rounded border border-[#dbe2ea] bg-white px-3 py-2.5 text-sm text-[#202b3c] outline-none transition focus:border-[#4680ff] focus:ring-2 focus:ring-[#e8f0ff]" @input="$emit('update:modelValue', $event.target.value)" />
  </label>
</template>
<script setup>
defineProps({ label: String, modelValue: [String, Number] });
defineEmits(['update:modelValue']);
</script>