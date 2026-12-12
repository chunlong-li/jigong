<template>
  <el-input
    v-model="text"
    :placeholder="placeholder"
    class="calc-input"
    @focus="onFocus"
    @blur="commit"
    @keyup.enter="commit"
  />
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'

// 内部统一用「米」存储；界面按 unit 显示（m 或 cm）
const props = defineProps<{
  modelValue: number
  unit: 'm' | 'cm'
  placeholder?: string
}>()

const emit = defineEmits<{ 'update:modelValue': [number] }>()

function display(): string {
  const v = Number(props.modelValue || 0)
  if (!v) return ''
  const n = props.unit === 'cm' ? v * 100 : v
  return String(Number(n.toFixed(props.unit === 'cm' ? 2 : 3)))
}

const text = ref(display())

// 值或单位变化时重新显示（切换厘米/米立刻换算）
watch(
  () => [props.modelValue, props.unit],
  () => {
    text.value = display()
  },
)

function evalExpr(src: string): number | null {
  const s = (src || '').replace(/\s/g, '').replace(/×/g, '*').replace(/÷/g, '/').replace(/[，,]/g, '')
  if (!s) return null
  if (!/^[-+*/().\d%]+$/.test(s)) return null
  try {
    const v = Function(`"use strict";return (${s.replace(/%/g, '/100')})`)()
    return typeof v === 'number' && Number.isFinite(v) ? v : null
  } catch {
    return null
  }
}

function onFocus() {
  text.value = display()
  const el = document.activeElement as HTMLInputElement | null
  el?.select?.()
}

function commit() {
  const v = evalExpr(text.value)
  if (v === null) {
    text.value = display()
    return
  }
  const inMeter = props.unit === 'cm' ? v / 100 : v
  emit('update:modelValue', Number(inMeter.toFixed(4)))
  text.value = display()
}
</script>
