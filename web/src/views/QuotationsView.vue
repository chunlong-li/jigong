<template>
  <div class="page">
    <div class="page-header">
      <div>
        <h2 class="page-title">报价单</h2>
        <div class="page-sub">项目未定时也能先报价；明细从施工价格两级选择</div>
      </div>
      <el-button type="primary" @click="openCreate">
        <el-icon><Plus /></el-icon>新建报价单
      </el-button>
    </div>

    <div class="card">
      <template v-for="sec in quoteSections" :key="sec.key">
      <div v-if="sec.groups.length" class="sec-head">
        <span>{{ sec.title }}</span>
        <el-tag size="small" :type="sec.key === 'done' || sec.key === 'abandoned' ? 'info' : 'warning'" effect="plain">{{ sec.count }}</el-tag>
      </div>
      <div v-for="g in sec.groups" :key="sec.key + '|' + g.key" class="cust-group">
        <div class="cust-head" @click="toggleGroup(g.key)">
          <div class="cust-left">
            <el-icon class="cust-caret" :class="{ open: isGroupOpen(g.key) }"><ArrowRight /></el-icon>
            <b class="cust-name">{{ g.name }}</b>
            <el-tag size="small" effect="plain">{{ g.rows.length }} 张</el-tag>
          </div>
          <div class="cust-right">
            <span v-if="g.pending > 0 && sec.key !== 'abandoned'" class="cust-unsettled">{{ g.pending }} 张未完成</span>
            <span class="form-tip">合计 ¥{{ money(g.total) }}</span>
          </div>
        </div>
        <div v-show="isGroupOpen(g.key)" class="cust-body">
      <div v-if="isMobile" class="m-list" v-loading="loading">
            <div v-for="row in g.rows" :key="row.id" class="m-card">
              <div class="m-card-head">
                <span class="m-card-title">{{ row.project_name || '未命名项目' }}</span>
                <el-tag v-if="row.abandoned" size="small" type="danger" effect="plain">弃单</el-tag>
                <el-tag v-else-if="row.accepted" size="small" type="success" effect="plain">已接单</el-tag>
                <el-tag v-else-if="row.completed" size="small" type="info" effect="plain">已完成</el-tag>
                <el-tag v-else size="small" :type="row.quote_type === '同行报价' ? 'warning' : 'success'" effect="plain">
                  {{ row.quote_type || '客户报价' }}
                </el-tag>
              </div>
              <div class="m-card-row"><span>编号</span><b>{{ row.quote_no }}</b></div>
              <div class="m-card-row"><span>客户</span><b>{{ row.client || '—' }}</b></div>
              <div class="m-card-row"><span>日期</span><b>{{ row.quote_date }}</b></div>
              <div class="m-card-row"><span>金额</span><b class="money">¥ {{ money(row.total) }}</b></div>
              <div class="m-card-row" v-if="row.material_cost > 0">
                <span>材料预算</span><b class="money warn">¥ {{ money(row.material_cost) }}</b>
              </div>
              <div class="m-card-row" v-if="row.material_cost > 0">
                <span>毛利</span><b class="money pos">¥ {{ money(row.total - row.material_cost) }}</b>
              </div>
              <div class="m-card-actions">
                <el-button size="small" @click="openEdit(row)">编辑</el-button>
                <el-button size="small" type="success" plain :disabled="!!row.accepted" @click="accept(row)">
                  {{ row.accepted ? '已接单' : '接单' }}
                </el-button>
                <el-button size="small" type="warning" plain :disabled="!!row.completed" @click="complete(row)">
                  {{ row.completed ? '已完成' : '完成' }}
                </el-button>
                <el-button size="small" type="primary" plain @click="exportExcel(row)">导出</el-button>
                <el-button size="small" :type="row.abandoned ? 'success' : 'info'" plain @click="toggleAbandon(row)">
                  {{ row.abandoned ? '再启' : '弃单' }}
                </el-button>
                <el-button size="small" type="danger" plain @click="remove(row)">删除</el-button>
              </div>
            </div>
          </div>

      <el-table v-else :data="g.rows" v-loading="loading" empty-text="还没有报价单">
            <el-table-column prop="quote_no" label="报价编号" width="150" />
            <el-table-column prop="project_name" label="项目名称" min-width="170" show-overflow-tooltip />
            <el-table-column prop="client" label="客户" width="130" show-overflow-tooltip />
            <el-table-column label="报价类型" width="100" align="center">
              <template #default="{ row }">
                <el-tag size="small" :type="row.quote_type === '同行报价' ? 'warning' : 'success'" effect="plain">
                  {{ row.quote_type || '客户报价' }}
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column prop="quote_date" label="日期" width="110" />
            <el-table-column label="材料预算" width="120" align="right">
              <template #default="{ row }">
                <span v-if="row.material_cost > 0" class="money warn">{{ money(row.material_cost) }}</span>
                <span v-else class="form-tip">—</span>
              </template>
            </el-table-column>
            <el-table-column label="毛利" width="110" align="right">
              <template #default="{ row }">
                <span v-if="row.material_cost > 0" class="money pos">{{ money(row.total - row.material_cost) }}</span>
                <span v-else class="form-tip">—</span>
              </template>
            </el-table-column>
            <el-table-column label="金额" width="130" align="right">
              <template #default="{ row }"><span class="money">{{ money(row.total) }}</span></template>
            </el-table-column>
            <el-table-column label="接单" width="90" align="center">
              <template #default="{ row }">
                <el-tag v-if="row.accepted" size="small" type="success" effect="plain">已接单</el-tag>
                <span v-else class="muted">—</span>
              </template>
            </el-table-column>
            <el-table-column label="操作" width="380" align="right">
              <template #default="{ row }">
                <el-button link type="primary" @click="openEdit(row)">编辑</el-button>
                <el-button link :type="row.accepted ? 'info' : 'success'" :disabled="!!row.accepted" @click="accept(row)">
                  {{ row.accepted ? '已接单' : '已接单' }}
                </el-button>
                <el-button link :type="row.completed ? 'info' : 'warning'" :disabled="!!row.completed" @click="complete(row)">
                  {{ row.completed ? '已完成' : '已完成' }}
                </el-button>
                <el-button link type="success" @click="exportExcel(row)">导出 Excel</el-button>
                <el-button link :type="row.abandoned ? 'success' : 'info'" @click="toggleAbandon(row)">
                  {{ row.abandoned ? '再启' : '弃单' }}
                </el-button>
                <el-button link type="danger" @click="remove(row)">删除</el-button>
              </template>
            </el-table-column>
          </el-table>
        </div>
      </div>
      </template>
      <div v-if="!list.length" class="m-empty">还没有报价单</div>
    </div>

    <el-dialog v-model="acceptMatDialog" :title="'接单材料清单 · ' + acceptProject" width="680px" append-to-body>
      <p class="form-tip" style="margin-top: 0">按报价单明细与所选算料规则自动汇总，可据此备料。</p>
      <el-table :data="acceptMaterials" size="small" border max-height="420">
        <el-table-column prop="name" label="材料" min-width="150" show-overflow-tooltip />
        <el-table-column prop="unit" label="单位" width="70" align="center" />
        <el-table-column label="数量" width="100" align="right">
          <template #default="{ row }">{{ row.qty }}</template>
        </el-table-column>
        <el-table-column label="单价" width="100" align="right">
          <template #default="{ row }">{{ money(row.price) }}</template>
        </el-table-column>
        <el-table-column label="金额" width="110" align="right">
          <template #default="{ row }"><span class="money pos">{{ money(row.amount) }}</span></template>
        </el-table-column>
      </el-table>
      <template #footer>
        <el-button type="primary" @click="acceptMatDialog = false">知道了</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="materialDialog" title="材料清单（按当前明细自动算）" width="720px" append-to-body>
      <p class="form-tip" style="margin-top: 0">
        按「工序数量 × 每单位用量 × (1+损耗%)」汇总；规则在「价格明细 → 施工 → 算料」里配置。
      </p>
      <el-table :data="materialList" size="small" border max-height="420" empty-text="当前明细没有可算的材料（先给工序配算料规则）">
        <el-table-column prop="name" label="材料" min-width="150" show-overflow-tooltip />
        <el-table-column prop="spec" label="规格" min-width="120" show-overflow-tooltip />
        <el-table-column prop="unit" label="单位" width="70" align="center" />
        <el-table-column label="数量" width="100" align="right">
          <template #default="{ row }">{{ row.qty }}</template>
        </el-table-column>
        <el-table-column label="单价" width="100" align="right">
          <template #default="{ row }">{{ money(row.price) }}</template>
        </el-table-column>
        <el-table-column label="金额" width="110" align="right">
          <template #default="{ row }"><span class="money pos">{{ money(row.amount) }}</span></template>
        </el-table-column>
      </el-table>
      <div style="margin-top: 10px; text-align: right">
        材料合计：<span class="money pos">¥ {{ money(materialTotal) }}</span>
      </div>
      <template #footer>
        <el-button @click="materialDialog = false">关闭</el-button>
      </template>
    </el-dialog>

    <PricePicker
      v-model="pickerOpen"
      :material-prices="materialPrices"
      :labor-prices="laborPrices"
      :projects="projects"
      :calc-rules="ruleOptions"
      :worker-rate="(w: any) => (form.quote_type === '同行报价' ? w.internal_rate : w.external_rate)"
      @add="onPicked"
      @manual="addItem"
      @update:model-value="(v: boolean) => { if (!v) replaceIndex = -1 }"
    />

    <el-dialog v-model="dialog" :title="editing ? '编辑报价单' : '新建报价单'" width="980px" top="5vh">
      <el-form :model="form" label-width="86px">
        <el-row :gutter="12">
          <el-col :span="12">
            <el-form-item label="项目名称" required>
              <el-input v-model="form.project_name" placeholder="还没定也能填，如：御景园 12 号楼吊顶" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="报价类型">
              <el-radio-group v-model="form.quote_type" @change="onQuoteTypeChange">
                <el-radio-button value="客户报价">客户报价</el-radio-button>
                <el-radio-button value="同行报价">同行报价</el-radio-button>
              </el-radio-group>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="承包方式">
              <el-radio-group v-model="form.contract_type" @change="onContractTypeChange">
                <el-radio-button value="包工包料">包工包料</el-radio-button>
                <el-radio-button value="包工">包工</el-radio-button>
              </el-radio-group>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="报价编号">
              <el-input v-model="form.quote_no" placeholder="自动生成，可修改" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="报价日期">
              <el-date-picker v-model="form.quote_date" type="date" value-format="YYYY-MM-DD" style="width: 100%" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="客户">
              <el-select
                v-model="customerPick"
                filterable
                clearable
                allow-create
                default-first-option
                placeholder="选择客户，或直接输入名称"
                style="width: 100%"
                @change="onCustomerChange"
              >
                <el-option v-for="c in customerOptions" :key="c.id" :label="c.name" :value="c.name" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="税率(%)">
              <el-input-number v-model="form.tax_rate" :min="0" :max="100" :precision="2" style="width: 100%" />
            </el-form-item>
          </el-col>
        </el-row>

        <div class="page-header" style="margin: 6px 0 10px">
          <strong style="font-size: 14px">报价明细</strong>
          <div class="detail-tools">
            <span class="form-tip">可选：{{ form.contract_type }} 的施工价格</span>
            <el-button size="small" type="primary" plain @click="pickerOpen = true">
              <el-icon><Plus /></el-icon>添加一行
            </el-button>
            <el-button size="small" type="success" plain @click="openMaterials">
              <el-icon><Box /></el-icon>材料清单
            </el-button>
          </div>
        </div>

        <!-- 手机端：逐条卡片编辑 -->
        <div v-if="isMobile" class="m-list item-cards">
          <div class="m-card item-card" v-for="(row, i) in form.items" :key="i">
            <div class="item-head">
              <span class="item-no">#{{ i + 1 }}</span>
              <el-button link type="danger" @click="removeItem(i)">
                <el-icon><Delete /></el-icon>删除
              </el-button>
            </div>
            <div class="item-field">
              <label>项目名称</label>
              <div class="item-name-row">
                <el-input v-model="row.name" size="small" placeholder="名称（如：工时）" />
                <el-button size="small" @click="openPickerFor(i)">选价格</el-button>
              </div>
            </div>
            <div class="item-grid2">
              <div class="item-field">
                <label>备注</label>
                <el-input v-model="row.room" size="small" placeholder="客厅" />
              </div>
              <div class="item-field">
                <label>单位</label>
                <el-input v-model="row.unit" size="small" placeholder="㎡" />
              </div>
              <div class="item-field">
                <label>数量</label>
                <el-input-number v-model="row.quantity" size="small" :min="0" :precision="3" :controls="false" style="width: 100%" />
              </div>
              <div class="item-field">
                <label>单价</label>
                <el-input-number v-model="row.unit_price" size="small" :min="0" :precision="2" :controls="false" style="width: 100%" />
              </div>
            </div>
            <div class="item-grid2">
              <div class="item-field">
                <label>尺寸</label>
                <el-input v-model="row.spec" size="small" placeholder="5*6" @change="onSizeChange(row)" />
              </div>
              <div class="item-field">
                <label>金额</label>
                <span class="money pos item-amount">¥ {{ money(row.quantity * row.unit_price) }}</span>
              </div>
            </div>
          </div>
          <div v-if="!form.items.length" class="m-empty">请添加报价明细</div>
        </div>

        <div v-else class="items-scroll">
          <el-table :data="form.items" size="small" border class="items-table" empty-text="请添加报价明细">
          <el-table-column label="序号" width="52" align="center">
            <template #default="{ $index }">{{ $index + 1 }}</template>
          </el-table-column>
          <el-table-column label="备注" width="95">
            <template #default="{ row }">
              <el-input v-model="row.room" size="small" placeholder="客厅" />
            </template>
          </el-table-column>
          <el-table-column label="项目名称" min-width="220">
            <template #default="{ row }">
              <el-cascader
                v-if="row.path && row.path.length"
                v-model="row.path"
                :options="cascaderOptions"
                :props="{ expandTrigger: 'hover' }"
                :show-all-levels="false"
                size="small"
                clearable
                filterable
                style="width: 100%"
                placeholder="选择分类 / 条目"
                @change="(val: any) => onPickItem(row, val)"
              />
              <el-input
                v-else
                v-model="row.name"
                size="small"
                placeholder="名称（如：工时）"
              />
            </template>
          </el-table-column>
          <el-table-column label="尺寸" width="150">
            <template #default="{ row }">
              <el-input
                v-model="row.spec"
                size="small"
                placeholder="5*6 或 5+6"
                @change="onSizeChange(row)"
              />
            </template>
          </el-table-column>
          <el-table-column label="单位" width="70">
            <template #default="{ row }">
              <el-input v-model="row.unit" size="small" placeholder="㎡" />
            </template>
          </el-table-column>
          <el-table-column label="数量" width="95">
            <template #default="{ row }">
              <el-input-number v-model="row.quantity" size="small" :min="0" :precision="3" :controls="false" style="width: 100%" />
            </template>
          </el-table-column>
          <el-table-column label="单价(元)" width="105">
            <template #default="{ row }">
              <el-input-number v-model="row.unit_price" size="small" :min="0" :precision="2" :controls="false" style="width: 100%" />
            </template>
          </el-table-column>
          <el-table-column label="金额(元)" width="105" align="right">
            <template #default="{ row }">
              <span class="money">{{ money(row.quantity * row.unit_price) }}</span>
            </template>
          </el-table-column>
          <el-table-column label="" width="48" align="center">
            <template #default="{ $index }">
              <el-button link type="danger" @click="removeItem($index)">
                <el-icon><Delete /></el-icon>
              </el-button>
            </template>
          </el-table-column>
        </el-table>
        </div>

        <div class="table-footer">
          <span>小计：<span class="money">¥ {{ money(subtotal) }}</span></span>
          <span v-if="form.tax_rate">税金：<span class="money">¥ {{ money(taxAmount) }}</span></span>
          <span>合计：<span class="money pos" style="font-size: 16px">¥ {{ money(total) }}</span></span>
        </div>

        <el-form-item label="备注" style="margin-top: 8px">
          <el-input v-model="form.remark" type="textarea" :rows="2" placeholder="工期、付款方式、有效期等" />
        </el-form-item>
      </el-form>

      <template #footer>
        <el-button @click="dialog = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="save">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { api, type CalcRule, type Customer, type PriceItem, type Quotation } from '../api'
import { money, today } from '../utils/format'
import PricePicker, { type PickedRow } from '../components/PricePicker.vue'
import { useIsMobile } from '../composables/useIsMobile'
import { DEFAULT_PARAMS, computeCalc, type CalcKind, type CalcParams } from '../utils/calcSize'

const isMobile = useIsMobile()

interface ItemRow {
  room: string
  name: string
  spec: string
  unit: string
  mode: string
  calc_rule_id: number
  size_rule_id: number
  size_kind: string
  size_params: string
  size_mats: string
  quantity: number
  unit_price: number
  path: string[]
}

const list = ref<Quotation[]>([])
// ---- 按客户折叠：未完成 / 已完成 两段，各自按客户分组 ----
const openGroups = ref<Record<string, boolean>>({})

function toggleGroup(key: string) {
  openGroups.value[key] = !isGroupOpen(key)
}

function isGroupOpen(key: string) {
  const v = openGroups.value[key]
  if (v !== undefined) return v
  const g = allGroups.value.find((x) => x.key === key)
  return !!g && g.pending > 0
}

function buildGroups(rows: Quotation[]) {
  const map = new Map<string, Quotation[]>()
  for (const r of rows) {
    const name = (r.client || '').trim() || '未指定客户'
    if (!map.has(name)) map.set(name, [])
    map.get(name)!.push(r)
  }
  return [...map.entries()]
    .map(([name, list2]) => {
      const sorted = list2.slice().sort((a, b) => (b.quote_date || '').localeCompare(a.quote_date || '') || b.id - a.id)
      let total = 0
      for (const r of sorted) total += Number(r.total || 0)
      return { key: name, name, rows: sorted, pending: sorted.filter((r) => !r.completed).length, total: Number(total.toFixed(2)) }
    })
    .sort((a, b) => {
      if (a.name === '未指定客户') return 1
      if (b.name === '未指定客户') return -1
      return a.name.localeCompare(b.name)
    })
}

const allGroups = computed(() => buildGroups(list.value))

const quoteSections = computed(() => {
  const pending = list.value.filter((r) => !r.completed && !r.abandoned)
  const done = list.value.filter((r) => r.completed && !r.abandoned)
  const abandoned = list.value.filter((r) => !!r.abandoned)
  const made = buildGroups(done)
  for (const g of made) {
    if (openGroups.value['done|' + g.key] === undefined) openGroups.value['done|' + g.key] = false
    g.key = 'done|' + g.key
  }
  const madeAb = buildGroups(abandoned)
  for (const g of madeAb) {
    if (openGroups.value['abandoned|' + g.key] === undefined) openGroups.value['abandoned|' + g.key] = false
    g.key = 'abandoned|' + g.key
  }
  for (const g of buildGroups(pending)) {
    if (openGroups.value[g.key] === undefined) openGroups.value[g.key] = true
  }
  return [
    { key: 'todo', title: '未完成', count: pending.length, groups: buildGroups(pending) },
    { key: 'done', title: '已完成', count: done.length, groups: made },
    { key: 'abandoned', title: '弃单', count: abandoned.length, groups: madeAb },
  ]
})

const loading = ref(false)
const saving = ref(false)
const dialog = ref(false)
const editing = ref(false)
const pickerOpen = ref(false)
const materialDialog = ref(false)
const acceptMatDialog = ref(false)
const acceptProject = ref('')
const acceptMaterials = ref<{ name: string; unit: string; qty: number; price: number; amount: number }[]>([])
const materialList = ref<{ name: string; spec: string; unit: string; qty: number; price: number; amount: number }[]>([])
const materialTotal = computed(() => Number(materialList.value.reduce((s2, r) => s2 + r.amount, 0).toFixed(2)))

async function openMaterials() {
  try {
    const rules = await api.calcRules()
    const byId = new Map<number, CalcRule>()
    for (const r of rules) byId.set(r.id, r)

    const map = new Map<string, { name: string; unit: string; qty: number; price: number; amount: number }>()
    let used = 0
    for (const it of form.items) {
      if (!it.calc_rule_id) continue
      const rule = byId.get(it.calc_rule_id)
      if (!rule) continue
      used++
      for (const ri of rule.items) {
        const qty = Number(it.quantity || 0) * Number(ri.factor || 0) * (1 + Number(ri.loss_rate || 0) / 100)
        const key = ri.material_name + '|' + ri.unit
        const cur = map.get(key) || {
          name: ri.material_name,
          unit: ri.unit,
          qty: 0,
          price: materialPrices.value.find((m) => m.name === ri.material_name)?.price || 0,
          amount: 0,
        }
        cur.qty = Number((cur.qty + qty).toFixed(3))
        cur.amount = Number((cur.qty * cur.price).toFixed(2))
        map.set(key, cur)
      }
    }
    materialList.value = [...map.values()].sort((a, b) => a.name.localeCompare(b.name))
    if (!used) {
      ElMessage.info('还没有给明细挂算料规则：添加一行时选一条「算料规则」')
    }
    materialDialog.value = true
  } catch (e: any) {
    ElMessage.error(e.message)
  }
}

const projects = ref<{ id: number; name: string }[]>([])
const calcRules = ref<CalcRule[]>([])

// 规则下拉：旧规则（系数）+ 新规则（按尺寸）
const ruleOptions = computed(() => {
  const out: { id: number; name: string; builtin: boolean; kind: 'calc' | 'size'; sizeKind?: string; params?: string }[] = []
  for (const r of calcRules.value) out.push({ id: r.id, name: r.name, builtin: r.builtin, kind: 'calc' })
  return out
})

/** 按报价单这一行的尺寸算出材料（尺寸规则用） */
function matsForSizeRule(row: ItemRow, params: string, sizeKind: string) {
  let base: Record<string, unknown> = {}
  try {
    base = JSON.parse(params || '{}')
  } catch {
    base = {}
  }
  const p = { ...DEFAULT_PARAMS, ...(base as object) } as CalcParams
  // 行里填了尺寸就优先用（5*6 / 5+6）
  const dims = parseDims(row.spec)
  if (dims.L > 0) p.L = dims.L
  if (dims.W > 0) p.W = dims.W
  const res = computeCalc(sizeKind as CalcKind, p)
  return res.mats.map((m) => ({ name: m.name, unit: m.unit, qty: m.qty, price: 0 }))
}

function splitRule(v: number) {
  return { calc: Number(v || 0), size: 0 }
}

/** 保存前：有尺寸算料的行，按当前尺寸重算材料 */
function prepareItems() {
  for (const it of form.items) {
    const { calc } = splitRule(it.calc_rule_id)
    it.calc_rule_id = calc
    it.size_rule_id = 0
    if (it.size_kind && it.size_params) {
      try {
        it.size_mats = JSON.stringify(matsForSizeRule(it, it.size_params, it.size_kind))
      } catch {
        it.size_mats = it.size_mats || ''
      }
    } else {
      it.size_mats = ''
    }
  }
}

function parseDims(spec: string) {
  const s2 = (spec || '').replace(/\s/g, '')
  const m = s2.match(/(\d+(?:\.\d+)?)[*x×+]?(\d+(?:\.\d+)?)?/)
  if (!m) return { L: 0, W: 0 }
  return { L: Number(m[1]) || 0, W: Number(m[2]) || 0 }
}
const workers = ref<{ id: number; name: string; internal_rate: number; external_rate: number }[]>([])
const customerOptions = ref<Customer[]>([])
const customerPick = ref('')

// 选客户（或手输名字）：同步到 client 与 customer_id
function onCustomerChange(v: string) {
  const name = (v || '').trim()
  form.client = name
  const hit = customerOptions.value.find((c) => c.name === name)
  form.customer_id = hit ? hit.id : 0
}
const materialPrices = ref<PriceItem[]>([])
const laborPrices = ref<PriceItem[]>([])

const form = reactive<Partial<Quotation> & { items: ItemRow[] }>({
  project_id: 0,
  project_name: '',
  contract_type: '包工包料',
  quote_no: '',
  quote_date: today(),
  client: '',
  title: '报价单',
  tax_rate: 0,
  remark: '',
  items: [],
})

// 三套价目：材料 / 包工包料 / 包工；第一级在级联里显示，但名称只记「分类/条目」
const priceSources = computed(() => [
  { key: 'material', label: '材料', items: materialPrices.value },
  { key: 'labor', label: '施工', items: laborPrices.value },
])

function priceOf(p: PriceItem, mode: string): number {
  if (mode === 'material') return p.price
  const peer = form.quote_type === '同行报价'
  if (mode === 'only') return peer ? p.price_only || 0 : p.client_price_only || p.price_only || 0
  return peer ? p.price : p.client_price || p.price
}

interface CascadeNode {
  value: string
  label: string
  children?: CascadeNode[]
}

function catChildren(items: PriceItem[], mode: string): CascadeNode[] {
  const map = new Map<string, CascadeNode[]>()
  for (const p of items) {
    const cat = p.category || '未分类'
    if (!map.has(cat)) map.set(cat, [])
    // 只显示最后两级：分类 / 条目
    map.get(cat)!.push({
      value: p.name,
      label: `${cat} / ${p.name}${p.spec ? '（' + p.spec + '）' : ''}`,
    })
  }
  return [...map.entries()].map(([cat, children]) => ({ value: cat, label: cat, children }))
}

const cascaderOptions = computed<CascadeNode[]>(() => [
  { value: 'material', label: '材料', children: catChildren(materialPrices.value, 'material') },
  {
    value: 'labor',
    label: '施工',
    children: [
      { value: 'all', label: '包工包料', children: catChildren(laborPrices.value, 'all') },
      { value: 'only', label: '包工', children: catChildren(laborPrices.value, 'only') },
    ],
  },
])

// 由「分类/条目」+ price_mode 还原级联路径
function pathOf(name: string, mode?: string): string[] {
  if (!name.includes('/')) return []
  const [cat, nm] = name.split('/')
  const hitMat = materialPrices.value.find((p) => (p.category || '未分类') === cat && p.name === nm)
  if (hitMat) return ['material', cat, nm]
  const hitLabor = laborPrices.value.find((p) => (p.category || '未分类') === cat && p.name === nm)
  if (hitLabor) return ['labor', mode === 'only' ? 'only' : 'all', cat, nm]
  return []
}

const subtotal = computed(() =>
  Number(form.items.reduce((s, it) => s + Number(it.quantity || 0) * Number(it.unit_price || 0), 0).toFixed(2)),
)
const taxAmount = computed(() => Number(((subtotal.value * (form.tax_rate || 0)) / 100).toFixed(2)))
const total = computed(() => Number((subtotal.value + taxAmount.value).toFixed(2)))

function emptyRow(): ItemRow {
  return { room: '', name: '', spec: '', unit: '', quantity: 1, unit_price: 0, path: [] }
}

// 尺寸支持简单算式：5*6=30、5+6=11，算出的数直接填到数量
function parseSize(input: string): number | null {
  if (!input) return null
  const expr = input.replace(/×/g, '*').replace(/÷/g, '/').replace(/\s+/g, '')
  if (!/^[0-9.+\-*/()]+$/.test(expr)) return null
  if (/[+\-*/.]$/.test(expr)) return null
  try {
    // eslint-disable-next-line no-new-func
    const v = Function('"use strict";return (' + expr + ')')()
    if (typeof v === 'number' && isFinite(v) && v > 0) return Math.round(v * 1000) / 1000
  } catch {
    /* ignore */
  }
  return null
}

function onSizeChange(row: ItemRow) {
  const v = parseSize(row.spec)
  if (v !== null) {
    row.quantity = v
    ElMessage.success(`尺寸计算：${row.spec} = ${v}`)
  }
}

function onPickItem(row: ItemRow, val: string[] | null) {
  if (!val || val.length < 2) {
    row.name = ''
    row.mode = ''
    return
  }
  if (val[0] === 'material') {
    if (val.length < 3) return
    const [, cat, name] = val
    const p = materialPrices.value.find((x) => (x.category || '未分类') === cat && x.name === name)
    if (!p) return
    row.name = `${cat}/${p.name}`
    row.spec = p.spec
    row.unit = p.unit
    row.mode = 'material'
    row.unit_price = priceOf(p, 'material')
    return
  }
  // 施工：labor / all|only / 分类 / 条目
  if (val.length < 4) return
  const [, mode, cat, name] = val
  const p = laborPrices.value.find((x) => (x.category || '未分类') === cat && x.name === name)
  if (!p) return
  row.name = `${cat}/${p.name}`
  row.spec = p.spec
  row.unit = p.unit
  row.mode = mode
  row.unit_price = priceOf(p, mode)
}

function onQuoteTypeChange() {
  // 切换报价类型后，已选条目按新口径重算单价（材料价不受影响）
  for (const it of form.items) {
    if (!it.mode || !it.path || it.path.length < 3) continue
    if (it.mode === 'material') {
      const cat = it.path[1]
      const nm = it.path[2]
      const p = materialPrices.value.find((x) => (x.category || '未分类') === cat && x.name === nm)
      if (p) it.unit_price = priceOf(p, 'material')
      continue
    }
    const cat = it.path[2]
    const nm = it.path[3]
    const p = laborPrices.value.find((x) => (x.category || '未分类') === cat && x.name === nm)
    if (p) it.unit_price = priceOf(p, it.mode)
  }
}

function onContractTypeChange() {
  // 切换承包方式后，已选条目按新价目重匹配；匹配不到就保留原名称
  for (const it of form.items) {
    if (!it.name) continue
    const [cat, name] = it.name.split('/')
    const p = currentPrices.value.find((x) => (x.category || '未分类') === cat && x.name === name)
    if (p) it.path = [cat, p.name]
  }
}

async function loadPrices() {
  try {
    ;[materialPrices.value, laborPrices.value, projects.value, workers.value, calcRules.value] = await Promise.all([
      api.priceItems('material'),
      api.priceItems('labor'),
      api.projects(),
      api.workers(),
      api.calcRules(),
    ])
  } catch {
    /* ignore */
  }
}

async function load() {
  loading.value = true
  try {
    list.value = await api.quotations()
  } catch (e: any) {
    ElMessage.error(e.message)
  } finally {
    loading.value = false
  }
}

function genNo(): string {
  const d = new Date()
  const p = (x: number) => String(x).padStart(2, '0')
  return `BJ${d.getFullYear()}${p(d.getMonth() + 1)}${p(d.getDate())}-${p(d.getHours())}${p(d.getMinutes())}`
}

function openCreate() {
  editing.value = false
  Object.assign(form, {
    id: undefined,
    project_id: 0,
    project_name: '',
    contract_type: '包工包料',
    quote_type: '客户报价',
    customer_id: 0,
    client: '',
    quote_no: genNo(),
    quote_date: today(),
    title: '报价单',
    tax_rate: 0,
    remark: '',
    items: [emptyRow()],
  })
  customerPick.value = ''
  dialog.value = true
}

async function openEdit(row: Quotation) {
  try {
    const full = await api.quotation(row.id)
    editing.value = true
    Object.assign(form, {
      ...full,
      contract_type: full.contract_type || '包工包料',
      quote_type: full.quote_type || '客户报价',
      items: full.items.map((it) => ({
        room: it.room || '',
        name: it.name,
        spec: it.spec,
        unit: it.unit,
        price_mode: it.mode || '',
        calc_rule_id: it.calc_rule_id || 0,
        size_rule_id: it.size_rule_id || 0,
        size_kind: it.size_kind || '',
        size_params: it.size_params || '',
        size_mats: it.size_mats || '',
        quantity: it.quantity,
        unit_price: it.unit_price,
        path: pathOf(it.name, it.price_mode),
        mode: it.price_mode || (it.name.includes('/') ? 'material' : ''),
        calc_rule_id: it.calc_rule_id || 0,
        size_rule_id: it.size_rule_id || 0,
        size_kind: it.size_kind || '',
        size_params: it.size_params || '',
        size_mats: it.size_mats || '',
      })),
    })
    customerPick.value = full.client || ''
    dialog.value = true
  } catch (e: any) {
    ElMessage.error(e.message)
  }
}

// 从价格选择器带回来的明细
const replaceIndex = ref(-1)

function openPickerFor(i: number) {
  replaceIndex.value = i
  pickerOpen.value = true
}

function onPicked(row: PickedRow) {
  if (replaceIndex.value >= 0) {
    const target = form.items[replaceIndex.value]
    if (target) {
      Object.assign(target, {
        room: row.room || target.room,
        name: row.name,
        spec: row.size,
        unit: row.unit,
        mode: row.mode,
        path: row.path,
        quantity: row.quantity,
        unit_price: row.unit_price,
      })
    }
    replaceIndex.value = -1
    return
  }
  form.items.push({
    room: row.room,
    name: row.name,
    spec: row.size,
    unit: row.unit,
    mode: row.mode,
    calc_rule_id: row.calc_rule_id || 0,
    size_rule_id: row.size_rule_id || 0,
    size_kind: row.size_kind || '',
    size_params: row.size_params || '',
    size_mats: row.size_mats_json || row.size_mats || '',
    path: row.path,
    quantity: row.quantity,
    unit_price: row.unit_price,
  })
}

function addItem() {
  form.items.push(emptyRow())
}

function removeItem(i: number) {
  form.items.splice(i, 1)
}

async function save() {
  if (!form.project_name?.trim()) {
    ElMessage.warning('请填写项目名称')
    return
  }
  const items = form.items.filter((it) => it.name?.trim())
  if (items.length === 0) {
    ElMessage.warning('请至少选择一条报价明细')
    return
  }
  // 做了「按尺寸算料」的明细，必须填尺寸
  for (const it of items) {
    if (it.size_kind && it.size_params) {
      const dims = parseDims(it.spec)
      if (!(dims.L > 0)) {
        ElMessage.warning(`「${it.name}」按尺寸算过料，必须填写尺寸（如 3.2*2.8）`)
        return
      }
    }
  }
  saving.value = true
  try {
    prepareItems()
    const payload = {
      ...form,
      project_id: 0,
      subtotal: subtotal.value,
      tax_amount: taxAmount.value,
      total: total.value,
      items: items.map((it, i) => ({
        room: it.room,
        name: it.name,
        spec: it.spec,
        unit: it.unit,
        price_mode: it.mode || '',
        calc_rule_id: it.calc_rule_id || 0,
        size_rule_id: it.size_rule_id || 0,
        size_kind: it.size_kind || '',
        size_params: it.size_params || '',
        size_mats: it.size_mats || '',
        quantity: it.quantity,
        unit_price: it.unit_price,
        amount: Number((Number(it.quantity || 0) * Number(it.unit_price || 0)).toFixed(2)),
        sort_order: i,
      })),
    }
    if (editing.value && form.id) {
      await api.updateQuotation(form.id, payload)
    } else {
      await api.createQuotation(payload)
    }
    ElMessage.success('已保存')
    dialog.value = false
    await load()
  } catch (e: any) {
    ElMessage.error(e.message)
  } finally {
    saving.value = false
  }
}

async function accept(row: Quotation) {
  try {
    await ElMessageBox.confirm(
      `接单后会按这张报价单自动新建工地项目「${row.project_name || row.quote_no}」，金额 ¥${money(row.total)}。是否接单？`,
      '已接单',
      { type: 'warning', confirmButtonText: '接单', cancelButtonText: '取消' },
    )
  } catch {
    return
  }
  try {
    const r = await api.acceptQuotation(row.id)
    ElMessage.success(`已接单，已新建项目「${r.project_name}」`)
    if (r.materials && r.materials.length) {
      acceptMaterials.value = r.materials
      acceptProject.value = r.project_name
      acceptMatDialog.value = true
    }
    await load()
  } catch (e: any) {
    ElMessage.error(e.message)
  }
}

async function toggleAbandon(row: Quotation) {
  const on = !row.abandoned
  try {
    await ElMessageBox.confirm(
      on
        ? `确定把报价单「${row.quote_no || row.id}」标记为弃单？会移到底部「弃单」分类，可随时点「再启」。`
        : `确定重新启用报价单「${row.quote_no || row.id}」？`,
      on ? '弃单' : '再启',
      { type: 'warning' },
    )
  } catch {
    return
  }
  try {
    await api.abandonQuotation(row.id, on)
    ElMessage.success(on ? '已弃单' : '已再启')
    await load()
  } catch (e: any) {
    ElMessage.error(e.message)
  }
}

async function complete(row: Quotation) {
  try {
    await ElMessageBox.confirm(
      `确定把报价单「${row.quote_no || row.id}」标记为已完成？完成后不会再出现在结算单的「按报价单结算」里。`,
      '完成报价单',
      { type: 'warning', confirmButtonText: '已完成', cancelButtonText: '取消' },
    )
  } catch {
    return
  }
  try {
    await api.completeQuotation(row.id)
    ElMessage.success('已标记为已完成')
    await load()
  } catch (e: any) {
    ElMessage.error(e.message)
  }
}

async function remove(row: Quotation) {
  try {
    await ElMessageBox.confirm(`确定删除报价单「${row.quote_no || row.id}」？`, '删除确认', { type: 'warning' })
  } catch {
    return
  }
  try {
    await api.deleteQuotation(row.id)
    ElMessage.success('已删除')
    await load()
  } catch (e: any) {
    ElMessage.error(e.message)
  }
}

function exportExcel(row: Quotation) {
  window.open(`/api/quotations/${row.id}/excel`, '_blank')
}

onMounted(async () => {
  await loadPrices()
  await load()
  try {
    customerOptions.value = await api.customers()
  } catch {
    /* ignore */
  }
})
</script>

<style scoped>
.sec-head {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 10px 4px 6px;
  font-size: 13px;
  font-weight: 600;
  color: #606266;
  background: #fafafa;
  border-radius: 6px;
  margin-top: 6px;
}

.sec-head:first-child {
  margin-top: 0;
}

.cust-group {
  border-bottom: 1px solid #f0f2f5;
}

.cust-body {
  overflow-x: auto;
  padding-bottom: 4px;
}

.cust-group:last-child {
  border-bottom: none;
}

.cust-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 12px 4px;
  cursor: pointer;
  user-select: none;
}

.cust-left {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}

.cust-name {
  font-size: 14px;
  color: #303133;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.cust-caret {
  transition: transform .2s;
  color: #909399;
}

.cust-caret.open {
  transform: rotate(90deg);
}

.cust-right {
  display: flex;
  align-items: center;
  gap: 10px;
  flex: none;
  font-size: 13px;
}

.cust-unsettled {
  color: #e6a23c;
  font-weight: 600;
}

@media (max-width: 768px) {
  .cust-head {
    padding: 10px 2px;
  }
  .cust-right {
    flex-direction: column;
    align-items: flex-end;
    gap: 2px;
    font-size: 12px;
  }
}

.detail-tools {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}


.auto-row .form-tip {
  margin: 0;
}

.item-cards {
  margin-top: 4px;
}

.item-card {
  padding: 12px;
}

.item-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 8px;
}

.item-no {
  font-size: 12px;
  color: #909399;
}

.item-name-row {
  display: flex;
  gap: 8px;
  align-items: center;
}

.item-field {
  display: flex;
  flex-direction: column;
  gap: 4px;
  margin-bottom: 8px;
}

.item-field label {
  font-size: 12px;
  color: #909399;
}

.item-grid2 {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 0 10px;
}

.item-amount {
  font-size: 15px;
  line-height: 32px;
}

.items-scroll {
  width: 100%;
  overflow-x: auto;
}

@media (max-width: 768px) {
  .detail-tools {
    gap: 8px;
  }

  .detail-tools .el-button {
    flex: 1 1 40%;
    margin-left: 0;
  }

  .detail-tools .form-tip {
    flex: 1 1 100%;
    margin: 0;
    font-size: 12px;
  }



  .items-scroll .el-table {
    min-width: 860px;
  }
}
</style>
