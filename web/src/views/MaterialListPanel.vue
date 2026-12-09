<template>
  <div>
    <div class="card">
      <div class="toolbar">
        <el-input v-model="keyword" placeholder="搜索项目 / 客户 / 标题" clearable style="width: 260px">
          <template #prefix><el-icon><Search /></el-icon></template>
        </el-input>
        <span class="form-tip">共 {{ filtered.length }} 份</span>
        <el-button size="small" @click="load">刷新</el-button>
        <span class="form-tip">报价单接单或开启「自动出材料清单」后在此生成</span>
      </div>

      <!-- 桌面表格 -->
      <el-table v-if="!isMobile" :data="filtered" v-loading="loading" empty-text="还没有材料清单，报价单点「已接单」后自动生成">
        <el-table-column prop="title" label="标题" min-width="180" show-overflow-tooltip />
        <el-table-column prop="project_name" label="项目" min-width="160" show-overflow-tooltip />
        <el-table-column prop="client" label="客户" width="130" show-overflow-tooltip />
        <el-table-column label="材料项" width="90" align="center">
          <template #default="{ row }">{{ row.item_count || 0 }}</template>
        </el-table-column>
        <el-table-column label="金额" width="130" align="right">
          <template #default="{ row }"><span class="money pos">{{ money(row.total) }}</span></template>
        </el-table-column>
        <el-table-column prop="created_at" label="生成时间" width="170" />
        <el-table-column label="操作" width="200" align="right">
          <template #default="{ row }">
            <el-button size="small" @click="view(row)">查看</el-button>
            <el-button size="small" type="success" plain @click="exportXlsx(row)">导出</el-button>
            <el-button size="small" type="danger" text @click="remove(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>

      <!-- 手机卡片 -->
      <div v-else class="m-list">
        <div class="m-card" v-for="row in filtered" :key="row.id">
          <div class="m-card-head">
            <b>{{ row.title || '材料清单' }}</b>
            <span class="money pos">{{ money(row.total) }}</span>
          </div>
          <div class="m-card-row" v-if="row.project_name"><span>项目</span><b>{{ row.project_name }}</b></div>
          <div class="m-card-row" v-if="row.client"><span>客户</span><b>{{ row.client }}</b></div>
          <div class="m-card-row"><span>材料项</span><b>{{ row.item_count || 0 }}</b></div>
          <div class="m-card-row"><span>时间</span><b>{{ row.created_at }}</b></div>
          <div class="m-card-actions">
            <el-button size="small" @click="view(row)">查看</el-button>
            <el-button size="small" type="success" plain @click="exportXlsx(row)">导出</el-button>
            <el-button size="small" type="danger" text @click="remove(row)">删除</el-button>
          </div>
        </div>
        <div v-if="!filtered.length" class="m-empty">还没有材料清单：报价单接单、或打开「自动出材料清单」开关后保存即可生成</div>
      </div>
    </div>

    <el-dialog
      v-model="dialog"
      :title="'材料清单 · ' + (viewing?.title || '')"
      :width="isMobile ? '94%' : '720px'"
      top="6vh"
    >
      <div v-if="viewing" class="ml-meta">
        <div class="ml-meta-row"><span>项目</span><b>{{ viewing.project_name || '—' }}</b></div>
        <div class="ml-meta-row"><span>客户</span><b>{{ viewing.client || '—' }}</b></div>
        <div class="ml-meta-row"><span>时间</span><b>{{ viewing.created_at }}</b></div>
      </div>

      <!-- 手机端：材料行列表 -->
      <div v-if="isMobile" class="ml-list">
        <div class="ml-row" v-for="(it, i) in viewing?.items || []" :key="i">
          <div class="ml-row-main">
            <span class="ml-name">{{ it.name }}</span>
            <b class="money pos">¥ {{ money(it.amount) }}</b>
          </div>
          <div class="ml-row-sub">
            {{ it.qty }} {{ it.unit }} × ¥ {{ money(it.price) }}
          </div>
        </div>
        <div v-if="!(viewing?.items || []).length" class="m-empty">没有材料项</div>
      </div>

      <!-- 桌面端：表格 -->
      <el-table v-else :data="viewing?.items || []" size="small" border max-height="460">
        <el-table-column type="index" label="#" width="50" align="center" />
        <el-table-column prop="name" label="材料" min-width="180" show-overflow-tooltip />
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

      <div class="ml-total">
        <span>合计</span>
        <b class="money pos">¥ {{ money(viewing?.total || 0) }}</b>
      </div>

      <template #footer>
        <el-button @click="dialog = false">关闭</el-button>
        <el-button type="primary" @click="viewing && exportXlsx(viewing)">导出 Excel</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { api, type MaterialList } from '../api'
import { money } from '../utils/format'
import { useIsMobile } from '../composables/useIsMobile'

const isMobile = useIsMobile()
const list = ref<MaterialList[]>([])
const keyword = ref('')
const loading = ref(false)
const dialog = ref(false)
const viewing = ref<MaterialList | null>(null)

const filtered = computed(() => {
  const k = keyword.value.trim()
  if (!k) return list.value
  return list.value.filter(
    (x) => (x.title || '').includes(k) || (x.project_name || '').includes(k) || (x.client || '').includes(k),
  )
})

async function load() {
  loading.value = true
  try {
    list.value = await api.materialLists()
  } catch (e: any) {
    ElMessage.error(e.message)
  } finally {
    loading.value = false
  }
}

async function view(row: MaterialList) {
  try {
    viewing.value = await api.materialList(row.id)
    dialog.value = true
  } catch (e: any) {
    ElMessage.error(e.message)
  }
}

function exportXlsx(row: MaterialList) {
  window.open(`/api/material-lists/${row.id}/excel`, '_blank')
}

async function remove(row: MaterialList) {
  try {
    await ElMessageBox.confirm(`删除材料清单「${row.title}」？`, '删除确认', { type: 'warning' })
  } catch {
    return
  }
  try {
    await api.deleteMaterialList(row.id)
    ElMessage.success('已删除')
    await load()
  } catch (e: any) {
    ElMessage.error(e.message)
  }
}

onMounted(load)
</script>

<style scoped>
.ml-meta {
  margin-bottom: 10px;
  font-size: 13px;
  color: #606266;
}

.ml-meta-row {
  display: flex;
  gap: 8px;
  padding: 2px 0;
}

.ml-meta-row span {
  color: #909399;
  min-width: 36px;
}

.ml-list {
  max-height: 58vh;
  overflow-y: auto;
}

.ml-row {
  padding: 10px 2px;
  border-bottom: 1px dashed #ebeef5;
}

.ml-row-main {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 10px;
}

.ml-name {
  font-weight: 600;
  font-size: 14px;
  color: #303133;
}

.ml-row-sub {
  margin-top: 3px;
  font-size: 12px;
  color: #909399;
}

.ml-total {
  display: flex;
  align-items: baseline;
  justify-content: flex-end;
  gap: 8px;
  margin-top: 12px;
  font-size: 14px;
}

@media (max-width: 768px) {
  .ml-total {
    font-size: 15px;
  }
}
</style>
