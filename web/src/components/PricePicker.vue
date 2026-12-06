<template>
  <el-dialog
    :model-value="modelValue"
    :title="step === 1 ? '选择施工项目' : '填写明细'"
    width="560px"
    top="4vh"
    append-to-body
    class="price-picker"
    @update:model-value="(v: boolean) => emit('update:modelValue', v)"
  >
    <!-- 第一步：选项目 -->
    <div v-if="step === 1" class="pk-body">
      <el-input v-model="kw" placeholder="搜项目名称，如：衣柜" clearable class="pk-search">
        <template #prefix><el-icon><Search /></el-icon></template>
      </el-input>

      <div class="pk-chips">
        <button
          v-for="c in categoryChips"
          :key="c"
          type="button"
          class="pk-chip"
          :class="{ active: catFilter === c }"
          @click="catFilter = c"
        >
          {{ c === '' ? '全部' : c }}<span class="pk-chip-num">{{ countOf(c) }}</span>
        </button>
      </div>

      <div class="pk-chips">
        <el-button size="small" type="warning" plain @click="step = 3">
          <el-icon><Plus /></el-icon>添加工时
        </el-button>
        <span class="pk-lbl">按工地 + 员工记一条工时</span>
      </div>

      <div class="pk-list">
        <div v-for="it in visibleItems" :key="it.key" class="pk-item">
          <div class="pk-item-main">
            <div class="pk-name">{{ it.name }}</div>
            <div class="pk-meta">
              <span v-if="it.category" class="pk-tag">{{ it.category }}</span>
              <span class="pk-unit">{{ it.unit || '' }}</span>
            </div>
          </div>
          <div v-if="it.kind === 'labor'" class="pk-prices">
            <div class="pk-line">
              <span class="pk-lbl">同行报价</span>
              <button v-if="it.peerOnly > 0" type="button" class="pk-btn" @click="pick(it, 'only', it.peerOnly)">
                包工 {{ money(it.peerOnly) }}
              </button>
              <button v-if="it.peerAll > 0" type="button" class="pk-btn" @click="pick(it, 'all', it.peerAll)">
                包料 {{ money(it.peerAll) }}
              </button>
            </div>
            <div class="pk-line">
              <span class="pk-lbl">客户报价</span>
              <button v-if="it.clientOnly > 0" type="button" class="pk-btn pk-btn-client" @click="pick(it, 'only', it.clientOnly)">
                包工 {{ money(it.clientOnly) }}
              </button>
              <button v-if="it.clientAll > 0" type="button" class="pk-btn pk-btn-client" @click="pick(it, 'all', it.clientAll)">
                包料 {{ money(it.clientAll) }}
              </button>
            </div>
          </div>
          <div v-else class="pk-prices">
            <div class="pk-line">
              <span class="pk-lbl">单价</span>
              <button v-if="it.peerAll > 0" type="button" class="pk-btn" @click="pick(it, 'material', it.peerAll)">
                {{ money(it.peerAll) }}
              </button>
              <span v-else class="pk-lbl">未定价</span>
            </div>
          </div>
        </div>
        <div v-if="!visibleItems.length" class="pk-empty">没有匹配的项目，可点下方「手写一行」</div>
      </div>
    </div>

    <!-- 第三步：添加工时 -->
    <div v-else-if="step === 3" class="pk-body">
      <el-form label-width="72px" class="pk-form">
        <el-form-item label="工地">
          <el-select v-model="hours.projectId" filterable clearable placeholder="选择工地（可不选）" style="width: 100%">
            <el-option v-for="pr in projects" :key="pr.id" :label="pr.name" :value="pr.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="员工">
          <el-select v-model="hours.workerId" filterable placeholder="选择员工" style="width: 100%">
            <el-option v-for="w in workers" :key="w.id" :label="`${w.name}（¥${money(rateOf(w))}/天）`" :value="w.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="工数">
          <el-input-number v-model="hours.days" :min="0" :precision="2" :step="0.5" style="width: 160px" />
          <span class="pk-lbl" style="margin-left: 8px">天</span>
        </el-form-item>
        <el-form-item label="单价">
          <el-input-number v-model="hours.price" :min="0" :precision="2" :step="10" style="width: 160px" />
        </el-form-item>
        <el-form-item label="金额">
          <span class="money pos">¥ {{ money(hoursAmount) }}</span>
        </el-form-item>
      </el-form>
    </div>

    <!-- 第二步：填明细 -->
    <div v-else class="pk-body">
      <el-form label-width="72px" class="pk-form">
        <el-form-item label="项目">
          <div>
            <div class="pk-name">{{ draft.name }}</div>
            <el-tag size="small" effect="plain" style="margin-top: 4px">
              {{ draft.mode === 'only' ? '包工' : draft.mode === 'all' ? '包工包料' : '材料' }}
            </el-tag>
          </div>
        </el-form-item>
        <el-form-item label="房间">
          <el-input v-model="draft.room" placeholder="如：客厅（可不填）" />
        </el-form-item>
        <el-form-item label="尺寸">
          <el-input v-model="draft.size" placeholder="可输入算式，如 5*6=30" @change="onSize" />
        </el-form-item>
        <el-form-item label="单位">
          <el-input v-model="draft.unit" style="width: 140px" />
        </el-form-item>
        <el-form-item label="数量">
          <el-input-number v-model="draft.quantity" :min="0" :precision="3" :step="1" style="width: 180px" />
        </el-form-item>
        <el-form-item label="单价">
          <el-input-number v-model="draft.unit_price" :min="0" :precision="2" :step="10" style="width: 180px" />
        </el-form-item>
        <el-form-item label="金额">
          <span class="money pos">¥ {{ money(amount) }}</span>
        </el-form-item>
      </el-form>
    </div>

    <template #footer>
      <div class="pk-footer">
        <template v-if="step === 1">
          <el-button @click="close">关闭</el-button>
          <el-button @click="manual">+ 手写一行</el-button>
        </template>
        <template v-else-if="step === 3">
          <el-button @click="step = 1">返回</el-button>
          <el-button type="primary" @click="confirmHours">添加</el-button>
        </template>
        <template v-else>
          <el-button @click="back">返回</el-button>
          <el-button type="primary" @click="confirm">添加</el-button>
        </template>
      </div>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { money } from '../utils/format'
import type { PriceItem } from '../api'

export interface PickedRow {
  name: string
  room: string
  size: string
  unit: string
  quantity: number
  unit_price: number
  mode: string
  path: string[]
}

const props = defineProps<{
  modelValue: boolean
  materialPrices: PriceItem[]
  laborPrices: PriceItem[]
  projects?: { id: number; name: string }[]
  workers?: { id: number; name: string; internal_rate: number; external_rate: number }[]
  // 取员工单价（报价单/结算单口径不同）
  workerRate?: (w: { internal_rate: number; external_rate: number }) => number
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', v: boolean): void
  (e: 'add', row: PickedRow): void
  (e: 'manual'): void
}>()

interface Item {
  key: string
  name: string
  category: string
  unit: string
  spec: string
  kind: 'material' | 'labor'
  peerOnly: number
  peerAll: number
  clientOnly: number
  clientAll: number
}

const step = ref(1)
const hours = reactive({ projectId: 0, workerId: 0, days: 1, price: 0 })
const kw = ref('')
const catFilter = ref('')

const draft = reactive<PickedRow>({
  name: '',
  room: '',
  size: '',
  unit: '',
  quantity: 1,
  unit_price: 0,
  mode: '',
  path: [],
})

watch(
  () => props.modelValue,
  (v) => {
    if (v) {
      step.value = 1
      Object.assign(hours, { projectId: 0, workerId: 0, days: 1, price: 0 })
      kw.value = ''
      catFilter.value = ''
    }
  },
)

const allItems = computed<Item[]>(() => {
  const out: Item[] = []
  for (const p of props.laborPrices) {
    out.push({
      key: 'l' + p.id,
      name: p.name,
      category: p.category || '',
      unit: p.unit,
      spec: p.spec,
      kind: 'labor',
      peerOnly: p.price_only || 0,
      peerAll: p.price || 0,
      clientOnly: p.client_price_only || 0,
      clientAll: p.client_price || 0,
    })
  }
  for (const p of props.materialPrices) {
    out.push({
      key: 'm' + p.id,
      name: p.name,
      category: p.category || '材料',
      unit: p.unit,
      spec: p.spec,
      kind: 'material',
      peerOnly: 0,
      peerAll: p.price || 0,
      clientOnly: 0,
      clientAll: 0,
    })
  }
  return out
})

const categoryChips = computed(() => {
  const set = new Set<string>([''])
  for (const it of allItems.value) set.add(it.category || '未分类')
  return [...set]
})

function countOf(cat: string) {
  return allItems.value.filter((it) => (cat === '' ? true : (it.category || '未分类') === cat)).length
}

const visibleItems = computed(() => {
  const k = kw.value.trim()
  return allItems.value.filter((it) => {
    if (k && !it.name.includes(k) && !it.spec.includes(k)) return false
    if (catFilter.value && (it.category || '未分类') !== catFilter.value) return false
    return true
  })
})

function pick(it: Item, mode: 'all' | 'only' | 'material', price: number) {
  draft.name = `${it.category || '未分类'}/${it.name}`
  draft.mode = mode
  draft.unit = it.unit
  draft.size = ''
  draft.quantity = 1
  draft.unit_price = price
  draft.path =
    it.kind === 'material'
      ? ['material', it.category || '未分类', it.name]
      : ['labor', mode, it.category || '未分类', it.name]
  step.value = 2
}

// 尺寸算式：5*6=30、5+6=11，结果填数量
function onSize() {
  const v = parseSize(draft.size)
  if (v !== null) {
    draft.quantity = v
    ElMessage.success(`尺寸计算：${draft.size} = ${v}`)
  }
}

function parseSize(input: string): number | null {
  if (!input) return null
  const expr = input.replace(/×/g, '*').replace(/÷/g, '/').replace(/\s+/g, '')
  if (!/^[0-9.+\-*/()]+$/.test(expr)) return null
  if (/[+\-*/.]$/.test(expr)) return null
  try {
    const v = Function('"use strict";return (' + expr + ')')()
    if (typeof v === 'number' && isFinite(v) && v > 0) return Math.round(v * 1000) / 1000
  } catch {
    /* ignore */
  }
  return null
}

const amount = computed(() => Number((Number(draft.quantity || 0) * Number(draft.unit_price || 0)).toFixed(2)))

function back() {
  step.value = 1
}

const projects = computed(() => props.projects || [])
const workers = computed(() => props.workers || [])

function rateOf(w: { internal_rate: number; external_rate: number }) {
  return props.workerRate ? props.workerRate(w) : w.external_rate || w.internal_rate || 0
}

watch(
  () => hours.workerId,
  (id) => {
    const w = workers.value.find((x) => x.id === id)
    if (w) hours.price = rateOf(w)
  },
)

const hoursAmount = computed(() => Number((Number(hours.days || 0) * Number(hours.price || 0)).toFixed(2)))

function confirmHours() {
  const w = workers.value.find((x) => x.id === hours.workerId)
  if (!w) {
    ElMessage.warning('请选择员工')
    return
  }
  const pr = projects.value.find((x) => x.id === hours.projectId)
  emit('add', {
    name: pr ? `工时/${w.name}（${pr.name}）` : `工时/${w.name}`,
    room: '',
    size: '',
    unit: '天',
    quantity: hours.days,
    unit_price: hours.price,
    mode: '',
    path: [],
  })
  step.value = 1
  emit('update:modelValue', false)
}

function close() {
  emit('update:modelValue', false)
}

function manual() {
  emit('manual')
  close()
}

function confirm() {
  if (!draft.name) {
    ElMessage.warning('请先选择项目')
    return
  }
  emit('add', { ...draft })
  close()
}
</script>

<style scoped>
.pk-body {
  max-height: 62vh;
  overflow-y: auto;
}
.pk-search {
  margin-bottom: 10px;
}
.pk-chips {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
  margin-bottom: 10px;
  align-items: center;
}
.pk-chip {
  border: 1px solid #e4e7ed;
  background: #fff;
  border-radius: 16px;
  padding: 6px 14px;
  font-size: 13px;
  color: #606266;
  cursor: pointer;
  line-height: 1;
}
.pk-chip.active {
  background: #1f5c4d;
  border-color: #1f5c4d;
  color: #fff;
}
.pk-chip-num {
  margin-left: 4px;
  font-size: 11px;
  opacity: 0.75;
}
.pk-list {
  border-top: 1px solid #f0f2f5;
}
.pk-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 12px 2px;
  border-bottom: 1px solid #f0f2f5;
}
.pk-name {
  font-size: 15px;
  color: #303133;
  font-weight: 500;
}
.pk-meta {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-top: 4px;
}
.pk-tag {
  background: #f4f4f5;
  color: #909399;
  font-size: 11px;
  padding: 2px 6px;
  border-radius: 4px;
}
.pk-unit {
  font-size: 12px;
  color: #c0c4cc;
}
.pk-prices {
  display: flex;
  flex-direction: column;
  gap: 6px;
  flex-shrink: 0;
}
.pk-line {
  display: flex;
  align-items: center;
  gap: 6px;
  justify-content: flex-end;
}
.pk-lbl {
  font-size: 11px;
  color: #b1b3b8;
  white-space: nowrap;
}
.pk-btn {
  border-radius: 6px;
  padding: 5px 9px;
  font-size: 12px;
  cursor: pointer;
  border: 1px solid #e6c9a8;
  background: #fdf8f2;
  color: #a06b2c;
  white-space: nowrap;
  line-height: 1.2;
}
.pk-btn-client {
  border-color: #bfe0d3;
  background: #f2faf6;
  color: #2f7d5f;
}
.pk-btn:hover {
  filter: brightness(0.97);
}
.pk-price {
  border-radius: 8px;
  padding: 8px 12px;
  font-size: 13px;
  cursor: pointer;
  border: 1px solid #e6c9a8;
  background: #fdf8f2;
  color: #a06b2c;
  white-space: nowrap;
}
.pk-price-all {
  border-color: #bfe0d3;
  background: #f2faf6;
  color: #2f7d5f;
}
.pk-price:hover {
  filter: brightness(0.97);
}
.pk-empty {
  text-align: center;
  color: #909399;
  padding: 28px 0;
  font-size: 13px;
}
.pk-footer {
  display: flex;
  gap: 12px;
}
.pk-footer .el-button {
  flex: 1;
}
.pk-form :deep(.el-form-item) {
  margin-bottom: 14px;
}
</style>
