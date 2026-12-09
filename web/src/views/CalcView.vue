<template>
  <div class="page">
    <div class="page-header">
      <div>
        <h2 class="page-title">算料与清单</h2>
        <div class="page-sub">材料清单 · 按尺寸算料 · 按报价单算料</div>
      </div>
      <el-button @click="openRules">
        <el-icon><Setting /></el-icon>算料规则
      </el-button>
    </div>

    <el-tabs v-model="tab">
      <el-tab-pane label="材料清单" name="list">
        <MaterialListPanel />
      </el-tab-pane>
      <el-tab-pane label="按尺寸算料" name="size">
        <CalcSizePanel />
      </el-tab-pane>
      <el-tab-pane label="按报价单" name="quote">
    <div class="toolbar">
      <el-select
        v-model="quotationId"
        filterable
        clearable
        placeholder="选择报价单"
        style="width: 320px"
        @change="loadMaterials"
      >
        <el-option
          v-for="q in quotations"
          :key="q.id"
          :label="`${q.quote_no || '#' + q.id} · ${q.project_name || '未命名'} · ¥${money(q.total)}`"
          :value="q.id"
        />
      </el-select>
      <span class="form-tip" v-if="current">客户：{{ current.client || '—' }} · 合计 ¥{{ money(totalAmount) }}</span>
    </div>

    <div class="card">
      <el-table :data="materials" v-loading="loading" empty-text="先选一张报价单（或在报价单里给工序挂算料规则）">
        <el-table-column prop="name" label="材料" min-width="180" show-overflow-tooltip />
        <el-table-column prop="unit" label="单位" width="80" align="center" />
        <el-table-column label="数量" width="110" align="right">
          <template #default="{ row }">{{ row.qty }}</template>
        </el-table-column>
        <el-table-column label="单价" width="110" align="right">
          <template #default="{ row }">{{ money(row.price) }}</template>
        </el-table-column>
        <el-table-column label="金额" width="120" align="right">
          <template #default="{ row }"><span class="money pos">{{ money(row.amount) }}</span></template>
        </el-table-column>
      </el-table>
      <div v-if="materials.length" style="margin-top: 10px; text-align: right">
        材料合计：<span class="money pos">¥ {{ money(totalAmount) }}</span>
      </div>
    </div>

      </el-tab-pane>
    </el-tabs>

    <!-- 规则编辑弹窗 -->
    <el-dialog v-model="formDialog" :title="form.id ? '编辑算料规则' : '新增算料规则'" width="900px" top="5vh">
      <el-form label-width="76px">
        <el-form-item label="分类">
          <el-select v-model="form.category" filterable allow-create clearable default-first-option placeholder="如：吊顶 / 隔墙 / 柜体" style="width: 200px">
            <el-option v-for="c in categories" :key="c" :label="c" :value="c" />
          </el-select>
        </el-form-item>
        <el-form-item label="规则名">
          <el-input v-model="form.name" placeholder="如：木饰面墙面" style="width: 300px" />
        </el-form-item>
        <el-form-item label="说明">
          <el-input v-model="form.note" placeholder="如：每 1 ㎡ 墙面" style="width: 100%" />
        </el-form-item>
        <el-form-item label="用料">
          <div class="rule-table">
            <div class="rule-head">
              <span>材料</span>
              <span>单位</span>
              <span>计量</span>
              <span>用量</span>
              <span>损耗%</span>
              <span>单根长</span>
              <span></span>
            </div>
            <div v-for="(it, i) in form.items" :key="i" class="rule-row">
              <el-select
                v-model="it.material_name"
                filterable
                allow-create
                clearable
                default-first-option
                placeholder="选材料/输新名"
                @change="(v: string) => onMaterialPick(v, it)"
              >
                <el-option v-for="m in materialOptions" :key="m.id" :label="m.name" :value="m.name">
                  <span>{{ m.name }}</span>
                  <span style="float: right; color: #909399; font-size: 12px">
                    {{ m.unit }}{{ m.price ? ' ¥' + m.price : ' 待定价' }}
                  </span>
                </el-option>
              </el-select>
              <el-input v-model="it.unit" placeholder="单位" />
              <el-select v-model="it.basis">
                <el-option label="按面积" value="area" />
                <el-option label="按周长" value="perimeter" />
              </el-select>
              <el-input-number v-model="it.factor" :min="0.001" :precision="3" :step="0.1" controls-position="right" />
              <el-input-number v-model="it.loss_rate" :min="0" :precision="1" controls-position="right" />
              <el-input-number v-model="it.piece_len" :min="0" :precision="2" :step="0.5" controls-position="right" />
              <el-button link type="danger" @click="form.items.splice(i, 1)">删</el-button>
            </div>
            <el-button size="small" style="margin-top: 6px" @click="form.items.push({ material_name: '', unit: '', basis: 'area', piece_len: 0, factor: 1, loss_rate: 5 })">
              + 加一行材料
            </el-button>
            <div class="form-tip" style="margin-top: 8px">
              按面积：用量是每 1 ㎡ 用多少；按周长：用量是每 1 米周长用多少（1 = 沿周长一圈）；单根长填了就换算成根数。
            </div>
          </div>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="formDialog = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="saveRule">{{ form.id ? '保存修改' : '保存' }}</el-button>
      </template>
    </el-dialog>

    <!-- 算料规则弹窗 -->
    <el-dialog v-model="rulesDialog" title="算料规则" width="760px" top="5vh">
      <div style="display: flex; align-items: center; gap: 10px; margin-bottom: 10px">
        <el-button type="primary" @click="openNewRule">
          <el-icon><Plus /></el-icon>新增规则
        </el-button>
        <span class="form-tip" style="margin: 0">
          报价单挑选工序时挂规则，保存/接单后按「数量 × 系数 × (1+损耗%)」出材料
        </span>
      </div>

      <div v-for="grp in groups" :key="grp.category" class="grp-block">
        <div class="sub-title">{{ grp.category || '未分类' }}</div>
        <el-collapse>
          <el-collapse-item v-for="r in grp.rules" :key="r.id" :name="r.id">
            <template #title>
              <div class="grp-head">
                <span class="grp-name">{{ r.name }}</span>
                <el-tag size="small" :type="r.builtin ? 'info' : 'success'" effect="plain">
                  {{ r.builtin ? '内置' : '自定义' }}
                </el-tag>
                <el-button link type="primary" size="small" @click.stop="openEditRule(r)">编辑</el-button>
                <el-button v-if="!r.builtin" link type="danger" size="small" @click.stop="removeRule(r)">删除</el-button>
              </div>
            </template>
            <div class="form-tip" v-if="r.note" style="margin-bottom: 6px">{{ r.note }}</div>
            <el-table :data="r.items" size="small" border>
              <el-table-column prop="material_name" label="材料" min-width="150" />
              <el-table-column prop="unit" label="单位" width="70" align="center" />
              <el-table-column label="每单位用量" width="110" align="right">
                <template #default="{ row }">{{ row.factor }}</template>
              </el-table-column>
              <el-table-column label="损耗%" width="90" align="right">
                <template #default="{ row }">{{ row.loss_rate }}%</template>
              </el-table-column>
            </el-table>
          </el-collapse-item>
        </el-collapse>
      </div>

    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import CalcSizePanel from './CalcSizePanel.vue'
import MaterialListPanel from './MaterialListPanel.vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { api, type CalcRule, type Quotation } from '../api'
import { money } from '../utils/format'

const tab = ref<'list' | 'size' | 'quote'>('list')
const quotations = ref<Quotation[]>([])
const quotationId = ref<number | undefined>(undefined)
const current = ref<{ project_name: string; client: string } | null>(null)
const materials = ref<{ name: string; unit: string; qty: number; price: number; amount: number }[]>([])
const loading = ref(false)

const rulesDialog = ref(false)
const formDialog = ref(false)

function openNewRule() {
  resetForm()
  formDialog.value = true
}
const materialOptions = ref<PriceItem[]>([])

// 选到已有材料时顺手带上单位；新名称则留给后端自动建档
function onMaterialPick(name: string, it: { material_name: string; unit: string; piece_len: number }) {
  const hit = materialOptions.value.find((m) => m.name === name)
  if (hit && !it.unit) it.unit = hit.unit
  if (hit && hit.piece_len > 0 && !it.piece_len) it.piece_len = hit.piece_len
}

async function loadMaterialOptions() {
  try {
    materialOptions.value = await api.priceItems('material')
  } catch {
    materialOptions.value = []
  }
}
const rules = ref<CalcRule[]>([])
const saving = ref(false)
const form = reactive<{
  id: number
  category: string
  name: string
  note: string
  items: { material_name: string; unit: string; basis: 'area' | 'perimeter'; piece_len: number; factor: number; loss_rate: number }[]
}>({ id: 0, category: '', name: '', note: '', items: [{ material_name: '', unit: '', basis: 'area', piece_len: 0, factor: 1, loss_rate: 5 }] })

const totalAmount = computed(() => Number(materials.value.reduce((s, r) => s + r.amount, 0).toFixed(2)))
const categories = computed(() => [...new Set(rules.value.map((r) => r.category).filter(Boolean))])
const groups = computed(() => {
  const map = new Map<string, CalcRule[]>()
  for (const r of rules.value) {
    const c = r.category || ''
    if (!map.has(c)) map.set(c, [])
    map.get(c)!.push(r)
  }
  return [...map.entries()]
    .sort((a, b) => (a[0] === '' ? 1 : b[0] === '' ? -1 : a[0].localeCompare(b[0])))
    .map(([category, list]) => ({ category, rules: list }))
})

async function loadQuotations() {
  try {
    quotations.value = await api.quotations()
  } catch {
    quotations.value = []
  }
}

async function loadMaterials() {
  current.value = null
  materials.value = []
  if (!quotationId.value) return
  loading.value = true
  try {
    const r = await api.quotationMaterials(quotationId.value)
    current.value = { project_name: r.project_name, client: r.client }
    materials.value = r.items || []
    if (!materials.value.length) ElMessage.info('这张报价单没有算料结果：给工序挂上算料规则后再试')
  } catch (e: any) {
    ElMessage.error(e.message)
  } finally {
    loading.value = false
  }
}

async function openRules() {
  rulesDialog.value = true
  await Promise.all([loadRules(), loadMaterialOptions()])
}

async function loadRules() {
  try {
    rules.value = await api.calcRules()
  } catch {
    rules.value = []
  }
}

function resetForm() {
  form.id = 0
  form.category = ''
  form.name = ''
  form.note = ''
  form.items = [{ material_name: '', unit: '', basis: 'area', piece_len: 0, factor: 1, loss_rate: 5 }]
}

function openEditRule(r: CalcRule) {
  form.id = r.id
  form.category = r.category || ''
  form.name = r.name
  form.note = r.note || ''
  form.items = r.items.map((i) => ({
    material_name: i.material_name,
    unit: i.unit,
    basis: (i.basis as 'area' | 'perimeter') || 'area',
    piece_len: i.piece_len || 0,
    factor: i.factor,
    loss_rate: i.loss_rate,
  }))
  if (!form.items.length) {
    form.items = [{ material_name: '', unit: '', basis: 'area', piece_len: 0, factor: 1, loss_rate: 5 }]
  }
  formDialog.value = true
}

async function saveRule() {
  if (!form.name.trim()) {
    ElMessage.warning('请填写规则名')
    return
  }
  const items = form.items.filter((x) => x.material_name.trim())
  if (!items.length) {
    ElMessage.warning('至少填一行材料')
    return
  }
  saving.value = true
  try {
    if (form.id) {
      await api.updateCalcRule(form.id, {
        name: form.name.trim(),
        category: form.category.trim(),
        note: form.note,
        items,
      })
      ElMessage.success('规则已修改')
    } else {
      await api.createCalcRule({ name: form.name.trim(), category: form.category.trim(), note: form.note, items })
      ElMessage.success('规则已保存')
    }
    resetForm()
    formDialog.value = false
    await loadRules()
  } catch (e: any) {
    ElMessage.error(e.message)
  } finally {
    saving.value = false
  }
}

async function removeRule(r: CalcRule) {
  try {
    await ElMessageBox.confirm(`确定删除规则「${r.name}」？`, '删除确认', { type: 'warning' })
  } catch {
    return
  }
  try {
    await api.deleteCalcRule(r.id)
    ElMessage.success('已删除')
    await loadRules()
  } catch (e: any) {
    ElMessage.error(e.message)
  }
}

onMounted(loadQuotations)
</script>

<style scoped>
.grp-block {
  margin-bottom: 12px;
}
.sub-title {
  font-size: 13px;
  color: #909399;
  margin: 6px 0 8px;
}
.grp-head {
  display: flex;
  align-items: center;
  gap: 10px;
}
.grp-name {
  font-weight: 600;
  font-size: 14px;
}
.rule-table {
  width: 100%;
}
.rule-head,
.rule-row {
  display: grid;
  grid-template-columns: minmax(0, 1.6fr) 70px 96px 104px 84px 92px 34px;
  gap: 8px;
  align-items: center;
}
.rule-head {
  font-size: 12px;
  color: #909399;
  margin-bottom: 8px;
}
.rule-row {
  margin-bottom: 8px;
}
.rule-row :deep(.el-select),
.rule-row :deep(.el-input),
.rule-row :deep(.el-input-number) {
  width: 100% !important;
}
@media (max-width: 900px) {
  .rule-table {
    overflow-x: auto;
  }
  .rule-head,
  .rule-row {
    min-width: 640px;
  }
}
</style>
