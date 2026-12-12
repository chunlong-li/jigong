<template>
  <CalcInput :model-value="shown" :placeholder="placeholder" @update:model-value="onChange" />
</template>

<script setup lang="ts">
import { computed } from 'vue'
import CalcInput from './CalcInput.vue'

// 内部统一用「米」存储；界面按 unit 显示（m 或 cm）
const props = defineProps<{
  modelValue: number
  unit: 'm' | 'cm'
  placeholder?: string
}>()

const emit = defineEmits<{ 'update:modelValue': [number] }>()

const shown = computed(() => {
  const v = Number(props.modelValue || 0)
  if (!v) return 0
  return props.unit === 'cm' ? Number((v * 100).toFixed(2)) : Number(v.toFixed(3))
})

function onChange(v: number) {
  const n = Number(v || 0)
  emit('update:modelValue', props.unit === 'cm' ? Number((n / 100).toFixed(4)) : n)
}
</script>
