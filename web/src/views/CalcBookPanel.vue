<template>
  <div class="cb">
    <div class="cb-toolbar">
      <el-select v-model="currentId" filterable placeholder="选择计算簿" style="width: 220px" @change="loadBook">
        <el-option v-for="b in books" :key="b.id" :label="b.name" :value="b.id" />
      </el-select>
      <el-button @click="createBook">新建</el-button>
      <el-button :disabled="!currentId" @click="renameBook">改名</el-button>
      <el-button :disabled="!currentId" @click="removeBook">删除</el-button>
      <el-button :disabled="!currentId" @click="exportXlsx">导出 Excel</el-button>
      <el-button :disabled="!undoStack.length" @click="doUndo">撤销</el-button>
      <el-button :disabled="!redoStack.length" @click="doRedo">重做</el-button>
      <span class="cb-save-state">{{ saveText }}</span>
    </div>
    <p class="form-tip">
      像科瑞计算簿一样自由写算式：支持 + − × ÷ ^ %、括号、中文变量、ceil/floor/round/min/max/abs/sqrt；
      同一「部位」的行会自动小计，最后合计。改了自动保存。
    </p>

    <template v-if="currentId">
      <!-- 变量 -->
      <div class="cb-card">
        <div class="cb-card-head">
          <b>变量</b>
          <span class="form-tip" style="margin: 0">先定义变量（如 层高=2.8），下面的算式可以直接用它</span>
          <el-button size="small" style="margin-left: auto" @click="addVar">+ 变量</el-button>
        </div>
        <div v-if="!book.vars.length" class="cb-empty">还没有变量</div>
        <div class="cb-var" v-for="(v, i) in book.vars" :key="i">
          <el-input v-model="v.name" placeholder="变量名（中文也行）" style="width: 150px" @input="touch" />
          <span class="cb-eq">=</span>
          <el-input v-model="v.expr" placeholder="值或算式" style="flex: 1; min-width: 120px" @input="touch" />
          <span class="cb-var-val" :class="{ err: varErrors[v.name] }">
            {{ varErrors[v.name] ? '错误' : varValues[v.name] !== undefined ? fmt(varValues[v.name]) : '—' }}
          </span>
          <el-button size="small" type="danger" text @click="removeVar(i)">删</el-button>
        </div>
        <div v-if="varErrorList.length" class="cb-err">
          <div v-for="(e, i) in varErrorList" :key="i">{{ e }}</div>
        </div>
      </div>

      <!-- 明细 -->
      <div class="cb-card">
        <div class="cb-card-head">
          <b>计算明细</b>
          <el-button size="small" style="margin-left: auto" @click="addPart">+ 部位</el-button>
          <el-button size="small" @click="addRow('')">+ 一行</el-button>
        </div>

        <div class="cb-group" v-for="(g, gi) in groups" :key="gi">
          <div class="cb-group-head">
            <el-input
              :model-value="g.part"
              placeholder="部位名称（可留空）"
              style="width: 200px"
              @input="(v: string) => renamePart(g.part, v)"
            />
            <el-button size="small" @click="addRow(g.part)">+ 本部位一行</el-button>
            <span class="cb-sub" v-if="g.rows.length > 1">
              小计：{{ g.subText }}
            </span>
          </div>
          <div v-if="isMobile" class="cb-rows-mobile">
            <div class="cb-row" v-for="(row, ri) in g.rows" :key="row.uid">
              <div class="cb-row-line">
                <el-input v-model="row.name" placeholder="项目" @input="touch" />
                <el-button size="small" type="danger" text @click="delRow(g, ri)">删</el-button>
              </div>
              <el-input
                v-model="row.formula"
                :class="{ 'cb-bad': !!rowError(row) }"
                placeholder="计算式，如 3.2*2.8"
                @input="touch"
              />
              <div v-if="rowError(row)" class="cb-err-line">{{ rowError(row) }}</div>
              <div class="cb-row-line">
                <span class="cb-row-qty" :class="{ 'cb-bad-text': !!rowError(row) }">{{ rowQty(row) }}</span>
                <el-input v-model="row.unit" placeholder="单位" style="width: 70px" @input="touch" />
                <el-input v-model="row.priceText" placeholder="单价" style="width: 80px" @input="touch" />
                <span class="money" style="margin-left: auto">{{ money(rowAmount(row)) }}</span>
              </div>
              <el-input v-model="row.memo" placeholder="备注（可不填）" @input="touch" />
              <el-button size="small" text type="primary" @click="dupRow(g, ri)">复制这一行</el-button>
            </div>
          </div>

          <el-table v-else :data="g.rows" size="small" border class="cb-table">
            <el-table-column label="项目" min-width="150">
              <template #default="{ row }">
                <el-input v-model="row.name" placeholder="如 吊顶面积" @input="touch" />
              </template>
            </el-table-column>
            <el-table-column label="计算式" min-width="200">
              <template #default="{ row }">
                <el-input
                  v-model="row.formula"
                  :class="{ 'cb-bad': !!rowError(row) }"
                  placeholder="如 3.2*2.8 或 ceil(面积/3)"
                  @input="touch"
                />
                <div v-if="rowError(row)" class="cb-err-line">{{ rowError(row) }}</div>
              </template>
            </el-table-column>
            <el-table-column label="数量" width="110" align="right">
              <template #default="{ row }">
                <span :class="{ 'cb-bad-text': !!rowError(row) }">{{ rowQty(row) }}</span>
              </template>
            </el-table-column>
            <el-table-column label="单位" width="80">
              <template #default="{ row }">
                <el-input v-model="row.unit" placeholder="㎡" @input="touch" />
              </template>
            </el-table-column>
            <el-table-column label="单价" width="100" align="right">
              <template #default="{ row }">
                <el-input v-model="row.priceText" @input="touch" />
              </template>
            </el-table-column>
            <el-table-column label="金额" width="110" align="right">
              <template #default="{ row }">
                <span class="money">{{ money(rowAmount(row)) }}</span>
              </template>
            </el-table-column>
            <el-table-column label="备注" width="140">
              <template #default="{ row }">
                <el-input v-model="row.memo" placeholder="备注" @input="touch" />
              </template>
            </el-table-column>
            <el-table-column label="" width="90" align="center">
              <template #default="{ row, $index }">
                <el-button link type="primary" @click="dupRow(g, $index)">复制</el-button>
                <el-button link type="danger" @click="delRow(g, $index)">删</el-button>
              </template>
            </el-table-column>
          </el-table>
        </div>

        <div class="cb-total">
          <span>合计金额：<b class="money">{{ money(grandAmount) }}</b></span>
          <span v-if="grandQtyText">{{ grandQtyText }}</span>
        </div>
        <div class="cb-remark">
          <el-input v-model="book.remark" placeholder="整本备注（如 样板房装修工程量）" @input="touch" />
        </div>
      </div>
    </template>
    <div v-else class="cb-empty">还没有计算簿，点「新建」开始</div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { api, type CalcBook } from '../api'
import { evalFormula, evalVars } from '../utils/formula'
import { money } from '../utils/format'
import { useIsMobile } from '../composables/useIsMobile'

interface Row {
  uid: number
  part: string
  name: string
  formula: string
  unit: string
  priceText: string
  memo: string
}
const uid = (() => {
  let n = 1
  return () => n++
})()

const isMobile = useIsMobile()
const books = ref<CalcBook[]>([])
const currentId = ref<number | null>(null)
const saveText = ref('')
const book = reactive<{ name: string; remark: string; vars: { name: string; expr: string }[]; rows: Row[] }>({
  name: '',
  remark: '',
  vars: [],
  rows: [],
})

const varResult = computed(() => evalVars(book.vars))
const varValues = computed(() => varResult.value.values)
const varErrors = computed(() => varResult.value.errors)
const varErrorList = computed(() =>
  Object.entries(varErrors.value).map(([k, v]) => `变量「${k}」：${v}`),
)

function rowError(r: Row): string {
  if (!(r.formula || '').trim()) return ''
  return evalFormula(r.formula, varValues.value).error
}
function rowQty(r: Row): number {
  const res = evalFormula(r.formula, varValues.value)
  return res.value === null ? 0 : Number(res.value.toFixed(4))
}
function rowAmount(r: Row): number {
  const p = Number(r.priceText || 0)
  return Number((rowQty(r) * (Number.isFinite(p) ? p : 0)).toFixed(2))
}

interface Group {
  part: string
  rows: Row[]
  subText: string
}
const groups = computed<Group[]>(() => {
  const map = new Map<string, Row[]>()
  for (const r of book.rows) {
    const key = (r.part || '').trim()
    if (!map.has(key)) map.set(key, [])
    map.get(key)!.push(r)
  }
  return [...map.entries()].map(([part, rows]) => {
    const byUnit = new Map<string, number>()
    for (const r of rows) {
      const u = (r.unit || '').trim() || '—'
      byUnit.set(u, Number(((byUnit.get(u) || 0) + rowQty(r)).toFixed(4)))
    }
    const subText = [...byUnit.entries()]
      .filter(([, v]) => v !== 0)
      .map(([u, v]) => `${fmt(v)} ${u}`)
      .join('，')
    return { part, rows, subText }
  })
})

const grandAmount = computed(() => Number(book.rows.reduce((s, r) => s + rowAmount(r), 0).toFixed(2)))
const grandQtyText = computed(() => {
  const byUnit = new Map<string, number>()
  for (const r of book.rows) {
    const u = (r.unit || '').trim() || '—'
    byUnit.set(u, Number(((byUnit.get(u) || 0) + rowQty(r)).toFixed(4)))
  }
  const parts = [...byUnit.entries()]
    .filter(([, v]) => v !== 0)
    .map(([u, v]) => `${fmt(v)} ${u}`)
  return parts.length ? '合计：' + parts.join('，') : ''
})

const fmt = (v: number) => String(Number(Number(v || 0).toFixed(4)))

function snapshot() {
  return JSON.stringify({ name: book.name, remark: book.remark, vars: book.vars, rows: book.rows })
}
const undoStack = ref<string[]>([])
const redoStack = ref<string[]>([])
let timer: ReturnType<typeof setTimeout> | null = null

function touch() {
  if (undoStack.value.length === 0 || undoStack.value[undoStack.value.length - 1] !== snapshot()) {
    undoStack.value.push(snapshot())
  }
  if (undoStack.value.length > 80) undoStack.value.shift()
  redoStack.value = []
  scheduleSave()
}

function applySnap(s: string) {
  try {
    const o = JSON.parse(s)
    book.name = o.name
    book.remark = o.remark || ''
    book.vars = o.vars || []
    book.rows = (o.rows || []).map((r: any) => ({ ...r, uid: r.uid || uid() }))
  } catch {
    /* ignore */
  }
  scheduleSave()
}

function doUndo() {
  const prev = undoStack.value.pop()
  if (!prev) return
  redoStack.value.push(snapshot())
  applySnap(prev)
}

function doRedo() {
  const next = redoStack.value.pop()
  if (!next) return
  undoStack.value.push(snapshot())
  applySnap(next)
}

function scheduleSave() {
  if (!currentId.value) return
  saveText.value = '正在保存…'
  if (timer) clearTimeout(timer)
  timer = setTimeout(saveBook, 1000)
}

async function saveBook() {
  if (!currentId.value) return
  try {
    await api.saveCalcBook(currentId.value, payload())
    saveText.value = '已保存 ' + new Date().toLocaleTimeString('zh-CN', { hour12: false })
    await refreshList()
  } catch (e: any) {
    saveText.value = '保存失败：' + e.message
  }
}

function payload() {
  return {
    name: book.name,
    remark: book.remark,
    vars: JSON.stringify(book.vars),
    rows: book.rows.map((r, i) => ({
      part: r.part,
      name: r.name,
      formula: r.formula,
      unit: r.unit,
      qty: rowQty(r),
      price: Number(r.priceText || 0) || 0,
      memo: r.memo,
      sort_order: i,
    })),
  }
}

function toRow(x: { part: string; name: string; formula: string; unit: string; price: number; memo: string }): Row {
  return {
    uid: uid(),
    part: x.part || '',
    name: x.name || '',
    formula: x.formula || '',
    unit: x.unit || '',
    priceText: x.price ? String(x.price) : '',
    memo: x.memo || '',
  }
}

async function refreshList() {
  books.value = await api.calcBooks()
}

async function loadBook() {
  if (!currentId.value) return
  undoStack.value = []
  redoStack.value = []
  saveText.value = ''
  const b = await api.calcBook(currentId.value)
  book.name = b.name
  book.remark = b.remark || ''
  try {
    book.vars = JSON.parse(b.vars || '[]')
  } catch {
    book.vars = []
  }
  book.rows = (b.rows || []).map(toRow)
}

async function createBook() {
  let name = ''
  try {
    const r = await ElMessageBox.prompt('给计算簿起个名字', '新建计算簿', { inputPlaceholder: '如 样板房工程量' })
    name = (r.value || '').trim()
  } catch {
    return
  }
  if (!name) return
  const b = await api.createCalcBook({ name })
  await refreshList()
  currentId.value = b.id
  await loadBook()
}

async function renameBook() {
  let name = ''
  try {
    const r = await ElMessageBox.prompt('新的名字', '改名', { inputValue: book.name })
    name = (r.value || '').trim()
  } catch {
    return
  }
  if (!name || !currentId.value) return
  book.name = name
  await saveBook()
}

async function removeBook() {
  if (!currentId.value) return
  try {
    await ElMessageBox.confirm(`删除计算簿「${book.name}」？删除后不能恢复`, '删除确认', { type: 'warning' })
  } catch {
    return
  }
  await api.deleteCalcBook(currentId.value)
  currentId.value = null
  await refreshList()
  if (books.value.length) {
    currentId.value = books.value[0].id
    await loadBook()
  }
}

function exportXlsx() {
  if (!currentId.value) return
  window.open(api.calcBookXlsx(currentId.value), '_blank')
}

function addVar() {
  book.vars.push({ name: '', expr: '' })
  touch()
}
function removeVar(i: number) {
  book.vars.splice(i, 1)
  touch()
}

function renamePart(oldName: string, next: string) {
  const from = (oldName || '').trim()
  for (const r of book.rows) {
    if ((r.part || '').trim() === from) r.part = next
  }
  touch()
}

function addPart() {
  const r = toRow({ part: '新部位', name: '', formula: '', unit: '', price: 0, memo: '' })
  book.rows.push(r)
  touch()
}
function addRow(part: string) {
  book.rows.push(toRow({ part, name: '', formula: '', unit: '', price: 0, memo: '' }))
  touch()
}
function dupRow(g: Group, idx: number) {
  const r = g.rows[idx]
  const copy = { ...r, uid: uid() }
  const pos = book.rows.indexOf(r)
  book.rows.splice(pos + 1, 0, copy)
  touch()
}
function delRow(g: Group, idx: number) {
  const r = g.rows[idx]
  const pos = book.rows.indexOf(r)
  book.rows.splice(pos, 1)
  touch()
}

onMounted(async () => {
  try {
    await refreshList()
    if (books.value.length) {
      currentId.value = books.value[0].id
      await loadBook()
    }
  } catch (e: any) {
    ElMessage.error(e.message)
  }
})

watch(
  () => book.rows.map((r) => r.part),
  () => {
    /* 部位重命名时保持分组 */
  },
  { deep: true },
)
</script>

<style scoped>
.cb-toolbar {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  margin-bottom: 8px;
}
.cb-save-state {
  font-size: 12px;
  color: #909399;
}
.cb-card {
  border: 1px solid #ebeef5;
  border-radius: 10px;
  padding: 12px;
  margin-bottom: 12px;
  background: #fff;
}
.cb-card-head {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-bottom: 10px;
  flex-wrap: wrap;
}
.cb-var {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 8px;
}
.cb-eq {
  color: #909399;
}
.cb-var-val {
  width: 70px;
  text-align: right;
  color: #1f5c4d;
  font-weight: 600;
  font-size: 13px;
}
.cb-var-val.err {
  color: #f56c6c;
}
.cb-err {
  color: #f56c6c;
  font-size: 12px;
  line-height: 1.6;
}
.cb-group {
  margin-bottom: 14px;
}
.cb-group-head {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 6px;
  flex-wrap: wrap;
}
.cb-sub {
  font-size: 12px;
  color: #606266;
  margin-left: auto;
}
.cb-err-line {
  color: #f56c6c;
  font-size: 12px;
  line-height: 1.4;
  margin-top: 2px;
}
.cb-bad :deep(.el-input__wrapper) {
  box-shadow: 0 0 0 1px #f56c6c inset;
}
.cb-bad-text {
  color: #f56c6c;
}
.cb-total {
  display: flex;
  align-items: center;
  gap: 16px;
  justify-content: space-between;
  padding-top: 8px;
  border-top: 1px solid #f0f2f5;
  font-size: 14px;
  flex-wrap: wrap;
}
.cb-remark {
  margin-top: 10px;
}
.cb-rows-mobile {
  display: flex;
  flex-direction: column;
  gap: 10px;
}
.cb-row {
  border: 1px solid #ebeef5;
  border-radius: 8px;
  padding: 8px;
  display: flex;
  flex-direction: column;
  gap: 6px;
  background: #fcfcfd;
}
.cb-row-line {
  display: flex;
  align-items: center;
  gap: 6px;
}
.cb-row-qty {
  min-width: 70px;
  text-align: right;
  font-weight: 600;
  color: #1f5c4d;
}
.cb-empty {
  color: #909399;
  font-size: 13px;
  padding: 10px 0;
}
@media (max-width: 768px) {
  .cb-toolbar :deep(.el-select) {
    width: 100% !important;
  }
  .cb-var {
    flex-wrap: wrap;
  }
  .cb-var :deep(.el-input) {
    width: 100% !important;
  }
  .cb-group-head :deep(.el-input) {
    width: 100% !important;
  }
  .cb-sub {
    margin-left: 0;
  }
}
</style>
