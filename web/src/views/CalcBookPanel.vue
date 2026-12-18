<template>
  <div class="cb">
    <div class="cb-toolbar">
      <el-select v-model="currentId" filterable placeholder="选择计算簿" style="width: 220px" @change="loadBook">
        <el-option v-for="b in books" :key="b.id" :label="b.name" :value="b.id" />
      </el-select>
      <el-button @click="createBook">新建</el-button>
      <el-button :disabled="!currentId" @click="renameBook">改名</el-button>
      <el-button :disabled="!currentId" @click="removeBook">删除</el-button>
      <el-button @click="funcDialog = true">函数说明</el-button>
      <el-button :disabled="!currentId" @click="openTemplates">套用模板</el-button>
      <el-button :disabled="!currentId || !book.rows.length" @click="openSaveTemplate">存为模板</el-button>
      <el-button :disabled="!currentId" @click="exportXlsx">导出 Excel</el-button>
      <el-button :disabled="!undoStack.length" @click="doUndo">撤销</el-button>
      <el-button :disabled="!redoStack.length" @click="doRedo">重做</el-button>
      <span class="cb-save-state">{{ saveText }}</span>
    </div>
    <p class="form-tip">
      自由写算式：支持 + − × ÷ ^ %、括号、中文变量、比较运算，以及 ceil/floor/round/min/max/abs/sqrt 等函数；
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
          <FormulaInput
            v-model="v.expr"
            :vars="varList"
            placeholder="值或算式"
            style="flex: 1; min-width: 120px"
            @update:model-value="touch"
          />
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
              小计：{{ g.subText }}<template v-if="g.subAmount"> · 金额 {{ money(g.subAmount) }}</template>
            </span>
            <span class="cb-sub" v-else-if="g.subAmount">金额 {{ money(g.subAmount) }}</span>
          </div>
          <div v-if="isMobile" class="cb-rows-mobile">
            <div class="cb-row" v-for="(row, ri) in g.rows" :key="row.uid">
              <div class="cb-row-line">
                <el-input v-model="row.name" placeholder="项目" @input="touch" />
                <el-button size="small" type="danger" text @click="delRow(g, ri)">删</el-button>
              </div>
              <FormulaInput
                v-model="row.formula"
                :vars="varList"
                :class="{ 'cb-bad': !!rowError(row) }"
                placeholder="计算式，如 3.2*2.8"
                @update:model-value="touch"
              />
              <div v-if="rowError(row)" class="cb-err-line">{{ rowError(row) }}</div>
              <div v-if="priceError(row)" class="cb-err-line">{{ priceError(row) }}</div>
              <div class="cb-row-line">
                <span class="cb-row-qty" :class="{ 'cb-bad-text': !!rowError(row) }">{{ rowQty(row) }}</span>
                <el-input v-model="row.unit" placeholder="单位" style="width: 70px" @input="touch" />
                <FormulaInput
                  v-model="row.priceText"
                  :vars="varList"
                  :class="{ 'cb-bad': !!priceError(row) }"
                  placeholder="单价"
                  style="width: 96px"
                  @update:model-value="touch"
                />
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
                <FormulaInput
                  v-model="row.formula"
                  :vars="varList"
                  :class="{ 'cb-bad': !!rowError(row) }"
                  placeholder="如 3.2*2.8 或 ceil(面积/3)"
                  @update:model-value="touch"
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
            <el-table-column label="单价" width="120" align="right">
              <template #default="{ row }">
                <FormulaInput
                  v-model="row.priceText"
                  :vars="varList"
                  :class="{ 'cb-bad': !!priceError(row) }"
                  placeholder="可写算式"
                  @update:model-value="touch"
                />
                <div v-if="priceError(row)" class="cb-err-line">{{ priceError(row) }}</div>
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

    <el-dialog v-model="funcDialog" title="计算簿 · 函数与写法" :width="isMobile ? '94%' : '680px'">
      <el-table :data="funcHelp" size="small" border max-height="420">
        <el-table-column prop="name" label="写法" width="180" />
        <el-table-column prop="desc" label="说明" />
        <el-table-column prop="ex" label="例子" width="200" />
      </el-table>
      <div class="form-tip" style="margin-bottom: 0; line-height: 1.8">
        <div>运算符：+ − × ÷ ^ %（百分号）、括号、比较 &gt; &lt; &gt;= &lt;= == !=；变量名可用中文（在「变量」里先定义）。</div>
        <div>
          <b>比较结果可以直接当系数用</b>：条件成立得 1、不成立得 0，
          所以 <code>数量 * (面积>10)</code> 就是「成立时乘 1 等于本身，不成立时乘 0 等于 0」，
          等价于 <code>if(面积>10, 数量, 0)</code>。
        </div>
      </div>
    </el-dialog>

    <!-- 套用模板 / 导入 -->
    <el-dialog v-model="tplDialog" title="套用消耗量模板" :width="isMobile ? '94%' : '760px'" top="6vh">
      <p class="form-tip" style="margin-top: 0">
        按每 1 {{ tplUnit }} 的用量换算。内置的是<strong>现场经验参考值（非官方定额）</strong>，也可保存自己的模板或导入 CSV/Excel。
      </p>
      <div class="cb-tpl-list">
        <div class="cb-tpl" v-for="t in templates" :key="t.id">
          <div class="cb-tpl-main">
            <div class="cb-tpl-name">
              {{ t.name }}
              <el-tag v-if="t.kind === 'builtin'" size="small" effect="plain">参考值</el-tag>
              <el-tag v-else size="small" type="success" effect="plain">我的</el-tag>
              <span class="form-tip" style="margin: 0">每 1 {{ t.unit }}</span>
            </div>
            <div class="cb-tpl-items">
              <span v-for="(it, i) in t.items" :key="i">{{ it.name }} {{ it.per }}{{ it.unit }}</span>
            </div>
          </div>
          <div class="cb-tpl-actions">
            <el-button size="small" type="primary" plain @click="applyTemplate(t)">套用</el-button>
            <el-button v-if="t.kind !== 'builtin'" size="small" type="danger" text @click="removeTemplate(t)">删</el-button>
          </div>
        </div>
      </div>
      <template #footer>
        <el-button @click="openImport">导入 CSV/Excel</el-button>
        <el-button @click="tplDialog = false">关闭</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="saveTplDialog" title="把当前明细存为模板" :width="isMobile ? '94%' : '520px'">
      <el-form label-width="110px" :label-position="isMobile ? 'top' : 'right'">
        <el-form-item label="模板名称"><el-input v-model="tplForm.name" placeholder="如 我家吊顶消耗" /></el-form-item>
        <el-form-item label="计量单位"><el-input v-model="tplForm.unit" placeholder="㎡ / m / 项" /></el-form-item>
        <el-form-item label="对应工程量">
          <el-input v-model="tplForm.base" placeholder="这套用量对应多少（如 8.96）" />
          <div class="form-tip">按当前明细的合计数量折算成每 1 单位用量（按单位分组时取第一个单位）</div>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="saveTplDialog = false">取消</el-button>
        <el-button type="primary" @click="saveAsTemplate">保存</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="importDialog" title="导入消耗量表（CSV / Excel）" :width="isMobile ? '94%' : '520px'">
      <el-form label-width="110px" :label-position="isMobile ? 'top' : 'right'">
        <el-form-item label="文件">
          <input type="file" accept=".csv,.xlsx,.xls" @change="onFilePick" />
          <div class="form-tip">表头需要包含：名称（项目/材料）、单位、用量；用量会除以下面的工程量</div>
        </el-form-item>
        <el-form-item label="模板名称"><el-input v-model="importForm.name" placeholder="如 湖北2020定额-吊顶" /></el-form-item>
        <el-form-item label="计量单位"><el-input v-model="importForm.unit" placeholder="㎡" /></el-form-item>
        <el-form-item label="表里的工程量"><el-input v-model="importForm.base" placeholder="表里用量是按多少算的（如 100）" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="importDialog = false">取消</el-button>
        <el-button type="primary" :loading="importing" @click="doImport">导入</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { api, type CalcBook, type CalcTemplate } from '../api'
import { evalFormula, evalVars } from '../utils/formula'
import { money } from '../utils/format'
import FormulaInput from '../components/FormulaInput.vue'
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
const funcDialog = ref(false)
const funcHelp = [
  { name: 'ceil(x)', desc: '向上取整到整数（进一位）', ex: 'ceil(8.2) = 9' },
  { name: 'floor(x)', desc: '向下取整到整数（舍去小数）', ex: 'floor(8.9) = 8' },
  { name: 'round(x, 位数)', desc: '四舍五入，第二位可省略', ex: 'round(3.1416, 2) = 3.14' },
  { name: 'roundup(x, 位数)', desc: '向上进位到指定小数位', ex: 'roundup(3.141, 2) = 3.15' },
  { name: 'rounddown(x, 位数)', desc: '向下舍去到指定小数位', ex: 'rounddown(3.149, 2) = 3.14' },
  { name: 'trunc(x) / int(x)', desc: '直接截掉小数（不四舍五入）', ex: 'trunc(3.9) = 3' },
  { name: 'min(a,b,…)', desc: '取最小值', ex: 'min(3,1,2) = 1' },
  { name: 'max(a,b,…)', desc: '取最大值', ex: 'max(3,1,2) = 3' },
  { name: 'sum(a,b,…)', desc: '求和', ex: 'sum(1,2,3) = 6' },
  { name: 'avg(a,b,…)', desc: '求平均', ex: 'avg(2,4) = 3' },
  { name: 'abs(x)', desc: '绝对值（去掉负号）', ex: 'abs(-3) = 3' },
  { name: 'sqrt(x)', desc: '开平方', ex: 'sqrt(16) = 4' },
  { name: 'pow(a,b) 或 a^b', desc: 'a 的 b 次方', ex: 'pow(2,3) = 8' },
  { name: 'mod(a,b)', desc: '取余数', ex: 'mod(7,3) = 1' },
  { name: 'if(条件, 值1, 值2)', desc: '如果条件成立取 值1，否则取 值2（没走到的分支不会报错）', ex: 'if(面积>10, 面积*1.1, 面积*1.05)' },
  { name: 'if(条件, 值1)', desc: '只写两个：条件成立取 值1，不成立就是 0', ex: 'if(面积>10, 面积*1.1)' },
  { name: 'and(…), or(…), not(x)', desc: '逻辑与、或、非（1 为真，0 为假）', ex: 'and(面积>5, 面积<20)' },
  { name: 'pi()', desc: '圆周率 π', ex: 'pi() = 3.14159…' },
]
const tplDialog = ref(false)
const saveTplDialog = ref(false)
const importDialog = ref(false)
const importing = ref(false)
const templates = ref<CalcTemplate[]>([])
const tplForm = reactive({ name: '', unit: '㎡', base: '' })
const importForm = reactive({ name: '', unit: '㎡', base: '1' })
let importFile: File | null = null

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
const varList = computed(() =>
  book.vars
    .filter((v) => (v.name || '').trim())
    .map((v) => ({ name: v.name.trim(), value: varValues.value[v.name.trim()] })),
)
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
function rowPrice(r: Row): number {
  const raw = (r.priceText || '').trim()
  if (!raw) return 0
  const res = evalFormula(raw, varValues.value)
  return res.value === null ? 0 : res.value
}
function priceError(r: Row): string {
  const raw = (r.priceText || '').trim()
  if (!raw) return ''
  return evalFormula(raw, varValues.value).error
}
function rowAmount(r: Row): number {
  return Number((rowQty(r) * rowPrice(r)).toFixed(2))
}

interface Group {
  part: string
  rows: Row[]
  subText: string
  subAmount: number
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
    const subAmount = Number(rows.reduce((sum, r) => sum + rowAmount(r), 0).toFixed(2))
    return { part, rows, subText, subAmount }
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
      price: rowPrice(r),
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

async function loadTemplates() {
  try {
    templates.value = await api.calcTemplates()
  } catch {
    templates.value = []
  }
}

async function openTemplates() {
  await loadTemplates()
  tplDialog.value = true
}

function openImport() {
  tplDialog.value = false
  importForm.name = ''
  importForm.unit = '㎡'
  importForm.base = '1'
  importFile = null
  importDialog.value = true
}

function onFilePick(e: Event) {
  const f = (e.target as HTMLInputElement).files?.[0]
  importFile = f || null
  if (f && !importForm.name) importForm.name = f.name.replace(/\.(csv|xlsx|xls)$/i, '')
}

async function doImport() {
  if (!importFile) {
    ElMessage.warning('请先选择文件')
    return
  }
  importing.value = true
  try {
    const fd = new FormData()
    fd.append('file', importFile)
    fd.append('name', importForm.name)
    fd.append('unit', importForm.unit)
    fd.append('base', importForm.base || '1')
    const t = await api.importCalcTemplate(fd)
    ElMessage.success(`已导入模板「${t.name}」，${t.items.length} 项`)
    importDialog.value = false
    await loadTemplates()
    tplDialog.value = true
  } catch (e: any) {
    ElMessage.error(e.message)
  } finally {
    importing.value = false
  }
}

function openSaveTemplate() {
  tplForm.name = book.name + ' 消耗'
  tplForm.unit = '㎡'
  tplForm.base = ''
  saveTplDialog.value = true
}

/** 把当前明细存为模板：按给定工程量折算成每 1 单位用量 */
function saveAsTemplate() {
  const base = Number(tplForm.base || 0)
  if (!tplForm.name.trim()) {
    ElMessage.warning('请填模板名称')
    return
  }
  if (!(base > 0)) {
    ElMessage.warning('请填对应工程量（大于 0）')
    return
  }
  const items = book.rows
    .filter((r) => r.name.trim() && rowQty(r) > 0)
    .map((r) => ({
      name: r.name.trim(),
      unit: r.unit.trim(),
      per: Number((rowQty(r) / base).toFixed(4)),
      memo: r.memo || '',
    }))
  if (!items.length) {
    ElMessage.warning('当前明细里没有可保存的行')
    return
  }
  ;(async () => {
    try {
      await api.createCalcTemplate({ name: tplForm.name.trim(), unit: tplForm.unit, items })
      ElMessage.success('已存为模板')
      saveTplDialog.value = false
      await loadTemplates()
    } catch (e: any) {
      ElMessage.error(e.message)
    }
  })()
}

function applyTemplate(t: CalcTemplate) {
  const base = Number(tplForm.base || 0)
  tplDialog.value = false
  ;(async () => {
    let qty = 0
    try {
      const r = await ElMessageBox.prompt(`输入本次工程量（${t.unit}）`, `套用「${t.name}」`, {
        inputValue: book.rows.length ? '' : '',
        inputPlaceholder: '如 8.96',
      })
      qty = Number((r.value || '').trim())
    } catch {
      return
    }
    if (!(qty > 0)) {
      ElMessage.warning('工程量必须大于 0')
      return
    }
    // 尝试用价格明细里的同名材料自动带出单价
    let prices: { name: string; price: number; price_area?: number }[] = []
    try {
      const ps = await api.priceItems('material')
      prices = ps.map((x: any) => ({ name: x.name, price: Number(x.price || 0) || Number(x.price_area || 0), price_area: x.price_area }))
    } catch {
      prices = []
    }
    const priceOf = (name: string) => {
      const hit = prices.find((p) => p.name === name) || prices.find((p) => p.name.includes(name) || name.includes(p.name))
      return hit ? hit.price : 0
    }
    for (const it of t.items) {
      book.rows.push(
        toRow({
          part: t.name,
          name: it.name,
          formula: `${qty}*${it.per}`,
          unit: it.unit,
          price: priceOf(it.name),
          memo: '',
        }),
      )
    }
    touch()
    ElMessage.success(`已套用「${t.name}」，新增 ${t.items.length} 行`)
  })()
  void base
}

async function removeTemplate(t: CalcTemplate) {
  try {
    await ElMessageBox.confirm(`删除模板「${t.name}」？`, '删除确认', { type: 'warning' })
  } catch {
    return
  }
  try {
    await api.deleteCalcTemplate(t.id)
    await loadTemplates()
  } catch (e: any) {
    ElMessage.error(e.message)
  }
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
.cb-tpl-list {
  max-height: 52vh;
  overflow: auto;
}
.cb-tpl {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px 4px;
  border-bottom: 1px dashed #ebeef5;
}
.cb-tpl-main {
  flex: 1;
  min-width: 0;
}
.cb-tpl-name {
  font-size: 14px;
  font-weight: 600;
  color: #303133;
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}
.cb-tpl-items {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  font-size: 12px;
  color: #909399;
  margin-top: 4px;
}
.cb-tpl-actions {
  flex: none;
  display: flex;
  gap: 6px;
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
