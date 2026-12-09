<template>
  <div class="page">
    <div class="page-header">
      <div>
        <h2 class="page-title">价格明细</h2>
        <div class="page-sub">材料用于进料登记自动带价；施工价格按包工包料 / 包工分别计价</div>
      </div>
      <div style="display: flex; gap: 8px; flex-wrap: wrap">
        <el-button @click="openCatEdit">编辑分类</el-button>
        <el-button @click="openCreate('labor')">
          <el-icon><Plus /></el-icon>添加工序
        </el-button>
        <el-button type="primary" @click="openCreate('material')">
          <el-icon><Plus /></el-icon>添加材料
        </el-button>
      </div>
    </div>

    <div class="toolbar">
      <el-input v-model="keyword" placeholder="搜索名称 / 规格" clearable style="width: 240px">
        <template #prefix><el-icon><Search /></el-icon></template>
      </el-input>
      <span class="form-tip">共 {{ filtered.length }} 条 · 点击分类展开</span>
    </div>

    <div class="card">
      <el-collapse v-model="opened" class="price-collapse">
        <el-collapse-item v-if="materialItems.length" name="material">
          <template #title>
            <div class="grp-head">
              <span class="grp-name">材料</span>
              <el-tag size="small" effect="plain">{{ materialItems.length }}</el-tag>
            </div>
          </template>
          <div v-for="sub in materialGroups" :key="sub.category" class="sub-group">
            <div class="sub-title" v-if="sub.category">{{ sub.category }}</div>
            <div v-if="isMobile" class="m-list">
              <div class="m-card" v-for="row in sub.items" :key="row.id">
                <div class="m-card-head">
                  <b>{{ row.name }}</b>
                  <span class="money pos">¥ {{ money(row.price > 0 ? row.price : row.price_area) }}</span>
                </div>
                <div class="m-card-row" v-if="row.spec"><span>规格</span><b>{{ row.spec }}</b></div>
                <div class="m-card-row"><span>单位</span><b>{{ row.unit || '—' }}</b></div>
                <div class="m-card-actions">
                  <el-button size="small" @click="openEdit(row)">编辑</el-button>
                  <el-button size="small" type="danger" plain @click="remove(row)">删除</el-button>
                </div>
              </div>
            </div>
            <el-table v-else :data="sub.items" size="small" border>
              <el-table-column prop="name" label="名称" min-width="160" show-overflow-tooltip />
              <el-table-column prop="spec" label="规格" min-width="140" show-overflow-tooltip />
              <el-table-column prop="unit" label="单位" width="80" align="center" />
              <el-table-column label="单价(元)" width="110" align="right">
                <template #default="{ row }">
                  <span class="money">{{ money(row.price > 0 ? row.price : row.price_area) }}</span>
                </template>
              </el-table-column>
              <el-table-column prop="remark" label="备注" min-width="120" show-overflow-tooltip />
              <el-table-column label="操作" width="120" align="right">
                <template #default="{ row }">
                  <el-button link type="primary" @click="openEdit(row)">编辑</el-button>
                  <el-button link type="danger" @click="remove(row)">删除</el-button>
                </template>
              </el-table-column>
            </el-table>
          </div>
        </el-collapse-item>

        <el-collapse-item v-for="grp in laborGroups" :key="grp.category" :name="'labor-' + grp.category">
          <template #title>
            <div class="grp-head">
              <span class="grp-name">{{ grp.category || '未分类' }}</span>
              <el-tag size="small" type="warning" effect="plain">{{ grp.items.length }}</el-tag>
            </div>
          </template>
          <div v-if="isMobile" class="m-list">
            <div class="m-card" v-for="row in grp.items" :key="row.id">
              <div class="m-card-head">
                <b>{{ row.name }}</b>
                <span class="form-tip">{{ row.unit || '' }}</span>
              </div>
              <div class="m-card-row"><span>包工包料·同行</span><b class="money">¥ {{ money(row.price) }}</b></div>
              <div class="m-card-row"><span>包工包料·客户</span><b class="money pos">¥ {{ money(row.client_price) }}</b></div>
              <div class="m-card-row"><span>包工·同行</span><b class="money">¥ {{ money(row.price_only) }}</b></div>
              <div class="m-card-row"><span>包工·客户</span><b class="money pos">¥ {{ money(row.client_price_only) }}</b></div>
              <div class="m-card-actions">
                <el-button size="small" @click="openEdit(row)">编辑</el-button>
                <el-button size="small" type="danger" plain @click="remove(row)">删除</el-button>
              </div>
            </div>
          </div>
          <el-table v-else :data="grp.items" size="small" border>
            <el-table-column prop="name" label="名称" min-width="150" show-overflow-tooltip />
            <el-table-column prop="spec" label="规格" min-width="130" show-overflow-tooltip />
            <el-table-column prop="unit" label="单位" width="70" align="center" />
            <el-table-column label="包工包料·同行" width="125" align="right">
              <template #default="{ row }"><span class="money">{{ money(row.price) }}</span></template>
            </el-table-column>
            <el-table-column label="包工包料·客户" width="125" align="right">
              <template #default="{ row }"><span class="money pos">{{ money(row.client_price) }}</span></template>
            </el-table-column>
            <el-table-column label="包工·同行" width="110" align="right">
              <template #default="{ row }"><span class="money">{{ money(row.price_only) }}</span></template>
            </el-table-column>
            <el-table-column label="包工·客户" width="110" align="right">
              <template #default="{ row }"><span class="money pos">{{ money(row.client_price_only) }}</span></template>
            </el-table-column>
            <el-table-column label="操作" width="120" align="right">
              <template #default="{ row }">
                <el-button link type="primary" @click="openEdit(row)">编辑</el-button>
                <el-button link type="danger" @click="remove(row)">删除</el-button>
              </template>
            </el-table-column>
          </el-table>
        </el-collapse-item>

        <div v-if="!materialItems.length && !laborGroups.length" class="m-empty">
          还没有价格条目，点右上角「添加材料 / 添加工序」
        </div>
      </el-collapse>
    </div>

    <el-dialog v-model="dialog" :title="dialogTitle" width="560px">
      <el-form :model="form" label-width="90px">
        <el-form-item label="类型">
          <el-radio-group v-model="form.kind" :disabled="editing">
            <el-radio-button value="material">材料</el-radio-button>
            <el-radio-button value="labor">工序</el-radio-button>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="分类">
          <el-select
            v-model="form.category"
            filterable
            allow-create
            clearable
            default-first-option
            :placeholder="form.kind === 'material' ? '如：板材 / 五金（可留空）' : '选择或输入新分类'"
            style="width: 100%"
          >
            <el-option
              v-for="c in (form.kind === 'material' ? materialCategories : laborCategories)"
              :key="c.id"
              :label="c.name"
              :value="c.name"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="名称" required>
          <el-input v-model="form.name" :placeholder="form.kind === 'material' ? '如：水泥、螺纹钢' : '如：砌墙、贴砖'" />
        </el-form-item>
        <el-form-item label="规格">
          <el-input v-model="form.spec" placeholder="如：P.O 42.5、HRB400 Φ12" />
        </el-form-item>
        <el-form-item label="单位">
          <el-input v-model="form.unit" placeholder="吨 / 方 / ㎡ / 米" style="width: 160px" />
        </el-form-item>
        <template v-if="form.kind === 'material'">
          <el-form-item label="每件长度">
            <CalcInput
              :model-value="form.piece_len || 0"
              placeholder="如 4 或 2.4+1.6"
              @update:model-value="(v) => (form.piece_len = v)"
            />
            <span class="form-tip" style="margin-left: 8px">米/件（可写算式）</span>
          </el-form-item>
          <el-form-item label="每件面积">
            <CalcInput
              :model-value="form.piece_area || 0"
              placeholder="如 1.22*2.44"
              @update:model-value="(v) => (form.piece_area = v)"
            />
            <span class="form-tip" style="margin-left: 8px">㎡/张（可写算式，1.22*2.44=2.976）</span>
          </el-form-item>
          <el-form-item label="单价(元)">
            <el-input-number v-model="form.price" :min="0" :precision="2" :step="10" style="width: 100%" />
          </el-form-item>
          <el-form-item label="每平方单价">
            <el-input-number v-model="form.price_area" :min="0" :precision="2" :step="10" style="width: 100%" />
          </el-form-item>
        </template>
        <template v-else>
          <el-divider content-position="left">包工包料价格</el-divider>
          <el-form-item label="同行价格">
            <el-input-number v-model="form.price" :min="0" :precision="2" :step="10" style="width: 100%" />
            <div class="form-tip">包工包料 · 报给同行 / 合作方</div>
          </el-form-item>
          <el-form-item label="客户价格">
            <el-input-number v-model="form.client_price" :min="0" :precision="2" :step="10" style="width: 100%" />
            <div class="form-tip">包工包料 · 报给客户</div>
          </el-form-item>
          <el-divider content-position="left">包工价格</el-divider>
          <el-form-item label="同行价格">
            <el-input-number v-model="form.price_only" :min="0" :precision="2" :step="10" style="width: 100%" />
            <div class="form-tip">只包工 · 报给同行 / 合作方</div>
          </el-form-item>
          <el-form-item label="客户价格">
            <el-input-number v-model="form.client_price_only" :min="0" :precision="2" :step="10" style="width: 100%" />
            <div class="form-tip">只包工 · 报给客户</div>
          </el-form-item>
        </template>
        <el-form-item label="备注">
          <el-input v-model="form.remark" type="textarea" :rows="2" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialog = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="save">保存</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="catEditDialog" title="编辑分类" width="480px">
      <el-form label-width="80px">
        <el-form-item label="类型">
          <el-radio-group v-model="catKind" @change="onCatKindChange">
            <el-radio-button value="material">材料</el-radio-button>
            <el-radio-button value="labor">工序</el-radio-button>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="分类">
          <el-select v-model="catEditingId" style="width: 100%" @change="onCatPick">
            <el-option :value="0" label="＋ 新建分类" />
            <el-option v-for="c in catList" :key="c.id" :label="c.name" :value="c.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="名称">
          <el-input v-model="catName" placeholder="新分类名 / 改名后的名称" />
        </el-form-item>
      </el-form>
      <p class="form-tip">改名后，该分类下的所有价目条目会一起更新。</p>
      <template #footer>
        <el-button @click="catEditDialog = false">取消</el-button>
        <el-button type="primary" :loading="catSaving" @click="saveCat">{{ catEditingId ? '保存改名' : '新建分类' }}</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { api, type PriceCategory, type PriceItem } from '../api'
import { useIsMobile } from '../composables/useIsMobile'

const isMobile = useIsMobile()
import { money } from '../utils/format'
import CalcInput from '../components/CalcInput.vue'

const list = ref<PriceItem[]>([])
const saving = ref(false)
const dialog = ref(false)
const editing = ref(false)
const keyword = ref('')
const opened = ref<string[]>([]) // 默认全部折叠

const materialCategories = ref<PriceCategory[]>([])
const laborCategories = ref<PriceCategory[]>([])


const form = reactive<Partial<PriceItem>>({
  kind: 'material',
  category: '',
  name: '',
  spec: '',
  unit: '',
  price: 0,
  client_price: 0,
  price_only: 0,
  client_price_only: 0,
  price_area: 0,
  piece_len: 0,
  piece_area: 0,
  remark: '',
})

const dialogTitle = computed(() => `${editing.value ? '编辑' : '添加'}${form.kind === 'material' ? '材料' : '工序'}`)

const filtered = computed(() => {
  const kw = keyword.value.trim()
  if (!kw) return list.value
  return list.value.filter((x) => x.name.includes(kw) || (x.spec || '').includes(kw))
})

const materialItems = computed(() => filtered.value.filter((x) => x.kind === 'material'))


// 材料组内再按原分类分组（没填分类的排在最后）
const materialGroups = computed(() => {
  const map = new Map<string, PriceItem[]>()
  for (const it of materialItems.value) {
    const cat = it.category || ''
    if (!map.has(cat)) map.set(cat, [])
    map.get(cat)!.push(it)
  }
  return [...map.entries()]
    .sort((a, b) => (a[0] === '' ? 1 : b[0] === '' ? -1 : a[0].localeCompare(b[0])))
    .map(([category, items]) => ({ category, items }))
})

const laborGroups = computed(() => {
  const map = new Map<string, PriceItem[]>()
  for (const it of filtered.value.filter((x) => x.kind === 'labor')) {
    const cat = it.category || ''
    if (!map.has(cat)) map.set(cat, [])
    map.get(cat)!.push(it)
  }
  return [...map.entries()]
    .sort((a, b) => (a[0] === '' ? 1 : b[0] === '' ? -1 : a[0].localeCompare(b[0])))
    .map(([category, items]) => ({ category, items }))
})

async function load() {
  try {
    list.value = await api.priceItems()
  } catch (e: any) {
    ElMessage.error(e.message)
  }
}

async function loadCategories() {
  try {
    ;[materialCategories.value, laborCategories.value] = await Promise.all([
      api.priceCategories('material'),
      api.priceCategories('labor'),
    ])
  } catch {
    materialCategories.value = []
    laborCategories.value = []
  }
}

function openCreate(kind: 'material' | 'labor') {
  editing.value = false
  Object.assign(form, {
    id: undefined,
    kind,
    category: '',
    name: '',
    spec: '',
    unit: '',
    price: 0,
    client_price: 0,
    price_only: 0,
    client_price_only: 0,
    price_area: 0,
    piece_len: 0,
    piece_area: 0,
    remark: '',
  })
  dialog.value = true
}

function openEdit(row: PriceItem) {
  editing.value = true
  Object.assign(form, {
    id: row.id,
    kind: row.kind,
    category: row.category,
    name: row.name,
    spec: row.spec,
    unit: row.unit,
    price: row.price,
    client_price: row.client_price,
    price_only: row.price_only,
    client_price_only: row.client_price_only,
    price_area: row.price_area || 0,
    piece_len: row.piece_len || 0,
    piece_area: row.piece_area || 0,
    remark: row.remark,
  })
  dialog.value = true
}

async function save() {
  if (!form.name?.trim()) {
    ElMessage.warning('请填写名称')
    return
  }
  saving.value = true
  try {
    if (editing.value && form.id) {
      await api.updatePriceItem(form.id, form)
      ElMessage.success('已保存')
    } else {
      await api.createPriceItem(form)
      ElMessage.success('已添加')
    }
    dialog.value = false
    await load()
    await loadCategories()
  } catch (e: any) {
    ElMessage.error(e.message)
  } finally {
    saving.value = false
  }
}

async function remove(row: PriceItem) {
  try {
    await ElMessageBox.confirm(`确定删除「${row.name}」？`, '删除确认', { type: 'warning' })
  } catch {
    return
  }
  try {
    await api.deletePriceItem(row.id)
    ElMessage.success('已删除')
    await load()
  } catch (e: any) {
    ElMessage.error(e.message)
  }
}

const catEditDialog = ref(false)
const catKind = ref<'material' | 'labor'>('labor')
const catList = ref<PriceCategory[]>([])
const catName = ref('')
const catEditingId = ref<number>(0)
const catSaving = ref(false)

function openCatEdit() {
  catKind.value = 'labor'
  catName.value = ''
  catEditingId.value = 0
  catEditDialog.value = true
  loadCatList()
}

async function loadCatList() {
  try {
    catList.value = await api.priceCategories(catKind.value)
  } catch {
    catList.value = []
  }
}

async function onCatKindChange() {
  catEditingId.value = 0
  catName.value = ''
  await loadCatList()
}

function onCatPick(id: number) {
  if (!id) {
    catName.value = ''
    return
  }
  const c = catList.value.find((x) => x.id === id)
  catName.value = c?.name || ''
}

async function saveCat() {
  const name = catName.value.trim()
  if (!name) {
    ElMessage.warning('请填写分类名称')
    return
  }
  catSaving.value = true
  try {
    if (catEditingId.value) {
      await api.renamePriceCategory(catEditingId.value, name)
      ElMessage.success('分类已改名')
    } else {
      await api.createPriceCategory(catKind.value, name)
      ElMessage.success('分类已新建')
    }
    catEditDialog.value = false
    await load()
    await loadCategories()
  } catch (e: any) {
    ElMessage.error(e.message)
  } finally {
    catSaving.value = false
  }
}

onMounted(async () => {
  await load()
  await loadCategories()
})
</script>

<style scoped>
.rule-add {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}
.price-collapse {
  border: none;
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
.sub-group {
  margin-bottom: 12px;
}
.sub-title {
  font-size: 12px;
  color: #909399;
  margin: 4px 0 6px;
}
</style>
