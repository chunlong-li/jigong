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

const props = defineProps<{ modelValue: number; placeholder?: string }>()
const emit = defineEmits<{ 'update:modelValue': [number] }>()

const text = ref(props.modelValue ? String(props.modelValue) : '')

watch(
  () => props.modelValue,
  (v) => {
    // 换了一条记录：直接显示新的值
    const next = v === 0 || v === undefined || v === null ? '' : String(v)
    if (evalExpr(text.value) !== v) text.value = next
  },
)

/** 安全算式：支持 + - * / ( ) 与小数、百分号 */
function evalExpr(src: string): number | null {
  const s = src.replace(/\s/g, '').replace(/×/g, '*').replace(/÷/g, '/').replace(/[，,]/g, '')
  if (!s) return null
  if (!/^[-+*/().\d%]+$/.test(s)) return null
  try {
    // 仅允许数字与四则运算符，用 Function 构造（字符已白名单校验）
    const v = Function(`"use strict";return (${s.replace(/%/g, '/100')})`)()
    return typeof v === 'number' && Number.isFinite(v) ? v : null
  } catch {
    return null
  }
}

function onFocus() {
  // 聚焦时清空，方便直接敲算式
  text.value = props.modelValue ? String(props.modelValue) : ''
  const el = document.activeElement as HTMLInputElement | null
  el?.select?.()
}

function commit() {
  const v = evalExpr(text.value)
  if (v === null) {
    // 算不出来就还原成原值
    text.value = props.modelValue ? String(props.modelValue) : ''
    return
  }
  const rounded = Number(v.toFixed(4))
  emit('update:modelValue', rounded)
  // 清掉算式，显示结果
  text.value = String(rounded)
}
</script>

<style scoped>
.calc-input {
  width: 160px;
}
@media (max-width: 768px) {
  .calc-input {
    width: 100% !important;
  }
}
</style>
