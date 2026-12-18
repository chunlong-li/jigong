<template>
  <div class="fx-wrap" ref="wrapEl">
    <el-input
      ref="inputRef"
      :model-value="modelValue"
      :placeholder="placeholder"
      class="calc-input"
      @input="onInput"
      @blur="onBlur"
      @keydown="onKeydown"
    />
    <Teleport to="body">
      <div v-if="open && suggestions.length" class="fx-pop" :style="popStyle">
        <div
          v-for="(s, i) in suggestions"
          :key="s.name"
          class="fx-item"
          :class="{ active: i === active }"
          @mousedown.prevent
          @click="pick(s.name, s.kind)"
        >
          <b class="fx-name">{{ s.name }}</b>
          <span class="fx-desc">{{ s.desc }}</span>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, ref } from 'vue'
import { FORMULA_FUNCS } from '../utils/formula'

// 公式输入框：输入英文前缀自动列出函数，点击/回车选入
const props = defineProps<{
  modelValue: string
  placeholder?: string
  vars?: { name: string; value?: number }[]
}>()
const emit = defineEmits<{ 'update:modelValue': [string] }>()

const FUNC_DESC: Record<string, string> = {
  ceil: '向上取整，如 ceil(8.2)=9',
  floor: '向下取整，如 floor(8.9)=8',
  round: '四舍五入，round(x, 位数)',
  roundup: '向上进位到小数位',
  rounddown: '向下舍去到小数位',
  trunc: '截掉小数',
  int: '取整（截断小数）',
  min: '取最小值',
  max: '取最大值',
  sum: '求和',
  avg: '求平均',
  abs: '绝对值',
  sqrt: '开平方',
  pow: '乘方，pow(2,3)=8',
  mod: '取余数',
  if: '如果条件成立…否则…',
  and: '逻辑与',
  or: '逻辑或',
  not: '逻辑非',
  pi: '圆周率',
}

const wrapEl = ref<HTMLElement>()
const inputRef = ref<any>()
const open = ref(false)
const active = ref(0)
const prefix = ref('')
const popStyle = ref<Record<string, string>>({})

function place() {
  const e = el()
  if (!e) return
  const r = e.getBoundingClientRect()
  popStyle.value = {
    position: 'fixed',
    left: `${r.left}px`,
    top: `${r.bottom + 4}px`,
    width: `${Math.max(r.width, 160)}px`,
    zIndex: '3000',
  }
}

interface Item {
  name: string
  desc: string
  kind: 'fn' | 'var'
}

const suggestions = computed<Item[]>(() => {
  const pre = prefix.value
  if (!pre) return []
  const low = pre.toLowerCase()
  const out: Item[] = []
  // 用户变量优先
  for (const v of props.vars || []) {
    const name = (v.name || '').trim()
    if (!name || !name.toLowerCase().startsWith(low)) continue
    out.push({
      name,
      desc: `变量${v.value !== undefined ? ' = ' + Number(v.value.toFixed(4)) : ''}`,
      kind: 'var',
    })
  }
  for (const name of FORMULA_FUNCS) {
    if (name.startsWith(low)) out.push({ name, desc: FUNC_DESC[name] || '', kind: 'fn' })
  }
  return out
})

function el(): HTMLInputElement | null {
  return inputRef.value?.input || inputRef.value?.$el?.querySelector?.('input') || null
}

function onInput(v: string) {
  emit('update:modelValue', v)
  const e = el()
  const pos = e?.selectionStart ?? v.length
  // 取光标前最后一个“单词”（只认英文函数名）
  const before = v.slice(0, pos)
  const m = before.match(/[A-Za-z_\u4e00-\u9fa5][A-Za-z0-9_\u4e00-\u9fa5]*$/)
  if (m) {
    prefix.value = m[0]
    active.value = 0
    open.value = true
  } else {
    prefix.value = ''
    open.value = false
  }
  if (open.value) nextTick(place)
}

function pick(name: string, kind: 'fn' | 'var' = 'fn') {
  const e = el()
  const v = props.modelValue || ''
  const pos = e?.selectionStart ?? v.length
  const before = v.slice(0, pos)
  const m = before.match(/[A-Za-z_\u4e00-\u9fa5][A-Za-z0-9_\u4e00-\u9fa5]*$/)
  const start = m ? pos - m[0].length : pos
  const after = v.slice(pos)
  // 函数补上括号，光标放到括号中间；变量直接插入名字
  let insert = kind === 'var' ? name : `${name}()`
  let caret = start + insert.length - (kind === 'var' ? 0 : 1)
  if (kind === 'fn' && after.startsWith('(')) {
    insert = name
    caret = start + name.length
  }
  const nextV = v.slice(0, start) + insert + after
  emit('update:modelValue', nextV)
  open.value = false
  prefix.value = ''
  nextTick(() => {
    const input = el()
    if (!input) return
    input.focus()
    input.setSelectionRange(caret, caret)
  })
}

function onKeydown(ev: KeyboardEvent) {
  if (!open.value || !suggestions.value.length) return
  if (ev.key === 'ArrowDown') {
    ev.preventDefault()
    active.value = (active.value + 1) % suggestions.value.length
  } else if (ev.key === 'ArrowUp') {
    ev.preventDefault()
    active.value = (active.value - 1 + suggestions.value.length) % suggestions.value.length
  } else if (ev.key === 'Enter' || ev.key === 'Tab') {
    ev.preventDefault()
    pick(suggestions.value[active.value].name, suggestions.value[active.value].kind)
  } else if (ev.key === 'Escape') {
    open.value = false
  }
}

function onBlur() {
  // 延迟关闭，保证点击项能触发
  setTimeout(() => (open.value = false), 120)
}

onMounted(() => {
  // 点击外部关闭
  document.addEventListener('mousedown', (e) => {
    if (!wrapEl.value) return
    const t = e.target as HTMLElement
    if (wrapEl.value.contains(t)) return
    if (t.closest?.('.fx-pop')) return
    open.value = false
  })
  window.addEventListener('resize', () => {
    if (open.value) place()
  })
  window.addEventListener('scroll', () => {
    if (open.value) place()
  }, true)
})
</script>

<style scoped>
.fx-wrap {
  position: relative;
  width: 100%;
}
.fx-pop {
  position: absolute;
  z-index: 20;
  left: 0;
  right: 0;
  top: calc(100% + 2px);
  background: #fff;
  border: 1px solid #e4e7ed;
  border-radius: 8px;
  box-shadow: 0 6px 18px rgba(0, 0, 0, 0.1);
  max-height: 220px;
  overflow: auto;
}
.fx-item {
  display: flex;
  align-items: baseline;
  gap: 8px;
  padding: 6px 10px;
  cursor: pointer;
  font-size: 13px;
}
.fx-item:hover,
.fx-item.active {
  background: #f2f7f5;
}
.fx-name {
  color: #1f5c4d;
  font-family: ui-monospace, Menlo, Consolas, monospace;
}
.fx-desc {
  color: #909399;
  font-size: 12px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
</style>
