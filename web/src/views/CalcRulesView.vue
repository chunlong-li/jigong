<template>
  <div class="page">
    <div class="page-header">
      <div>
        <h2 class="page-title">算料规则</h2>
        <div class="page-sub">施工项目按面积/长度自动换算材料用量；报价单选项目时可挂规则，接单出材料清单</div>
      </div>
      <el-button type="primary" @click="openNew">
        <el-icon><Plus /></el-icon>新增自定义规则
      </el-button>
    </div>

    <div class="card">
      <el-input v-model="keyword" placeholder="搜索规则 / 材料" clearable style="width: 260px; margin-bottom: 12px">
        <template #prefix><el-icon><Search /></el-icon></template>
      </el-input>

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
                <el-button v-if="!r.builtin" link type="danger" size="small" @click.stop="removeRule(r)">删除</el-button>
              </div>
            </template>
            <div class="form-tip" v-if="r.note" style="margin-bottom: 6px">{{ r.note }}</div>
            <el-table :data="r.items" size="small" border>
              <el-table-column prop="material_name" label="材料" min-width="160" />
              <el-table-column prop="unit" label="单位" width="80" align="center" />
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

      <div v-if="!groups.length" class="m-empty">还没有算料规则</div>
    </div>

    <el-dialog v-model="dialog" title="新增算料规则" width="720px">
      <el-form label-width="80px">
        <el-form-item label="分类">
          <el-select v-model="form.category" filterable allow-create clearable default-first-option placeholder="如：吊顶 / 隔墙 / 柜体" style="width: 100%">
            <el-option v-for="c in categories" :key="c" :label="c" :value="c" />
          </el-select>
        </el-form-item>
        <el-form-item label="规则名">
          <el-input v-model="form.name" placeholder="如：木饰面墙面" />
        </el-form-item>
        <el-form-item label="说明">
          <el-input v-model="form.note" placeholder="如：每 1 ㎡ 墙面" />
        </el-form-item>
        <el-form-item label="用料">
          <div style="width: 100%">
            <div v-for="(it, i) in form.items" :key="i" class="rule-row">
              <el-input v-model="it.material_name" placeholder="材料名（与价格明细一致才能带价）" style="width: 220px" />
              <el-input v-model="it.unit" placeholder="单位" style="width: 80px" />
              <el-input-number v-model="it.factor" :min="0.001" :precision="3" :step="0.1" style="width: 120px" />
              <el-input-number v-model="it.loss_rate" :min="0" :precision="1" style="width: 100px" />
              <span class="form-tip">%</span>
              <el-button link type="danger" @click="form.items.splice(i, 1)">删</el-button>
            </div>
            <el-button size="small" @click="form.items.push({ material_name: '', unit: '', factor: 1, loss_rate: 5 })">
              + 加一行材料
            </el-button>
          </div>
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
import { api, type CalcRule } from '../api'
import { useIsMobile } from '../composables/useIsMobile'

const isMobile = useIsMobile()
const rules = ref<CalcRule[]>([])
const keyword = ref('')
const dialog = ref(false)
const saving = ref(false)
const form = reactive<{
  category: string
  name: string
  note: string
  items: { material_name: string; unit: string; factor: number; loss_rate: number }[]
}>({
  category: '',
  name: '',
  note: '',
  items: [{ material_name: '', unit: '', factor: 1, loss_rate: 5 }],
})

const categories = computed(() => [...new Set(rules.value.map((r) => r.category).filter(Boolean))])

const filtered = computed(() => {
  const k = keyword.value.trim()
  if (!k) return rules.value
  return rules.value.filter((r) => r.name.includes(k) || r.items.some((i) => i.material_name.includes(k)))
})

const groups = computed(() => {
  const map = new Map<string, CalcRule[]>()
  for (const r of filtered.value) {
    const c = r.category || ''
    if (!map.has(c)) map.set(c, [])
    map.get(c)!.push(r)
  }
  return [...map.entries()]
    .sort((a, b) => (a[0] === '' ? 1 : b[0] === '' ? -1 : a[0].localeCompare(b[0])))
    .map(([category, list]) => ({ category, rules: list }))
})

async function load() {
  try {
    rules.value = await api.calcRules()
  } catch (e: any) {
    ElMessage.error(e.message)
  }
}

function openNew() {
  form.category = ''
  form.name = ''
  form.note = ''
  form.items = [{ material_name: '', unit: '', factor: 1, loss_rate: 5 }]
  dialog.value = true
}

async function save() {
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
    await api.createCalcRule({ name: form.name.trim(), category: form.category.trim(), note: form.note, items })
    ElMessage.success('规则已保存')
    dialog.value = false
    await load()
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
    await load()
  } catch (e: any) {
    ElMessage.error(e.message)
  }
}

onMounted(load)
</script>

<style scoped>
.grp-block {
  margin-bottom: 14px;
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
.rule-row {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 8px;
  flex-wrap: wrap;
}
</style>
