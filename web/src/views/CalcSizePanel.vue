<template>
  <div>
    <div class="sz-chips">
      <button
        v-for="k in KINDS"
        :key="k.key"
        type="button"
        class="sz-chip"
        :class="{ active: kind === k.key }"
        @click="switchKind(k.key)"
      >
        {{ k.name }}
      </button>
    </div>

    <div class="card">
      <p class="form-tip" style="margin: 0 0 10px">
        尺寸可以直接写算式（如 3.2*2.8、5*4-1.2），回车或点处自动算出结果填回去。
        <span style="margin-left: 10px">
          尺寸单位：
          <el-radio-group v-model="dimUnit" size="small">
            <el-radio-button value="m">米</el-radio-button>
            <el-radio-button value="cm">厘米</el-radio-button>
          </el-radio-group>
        </span>
      </p>
      <el-form label-width="110px" style="max-width: 720px">
        <template v-if="kind === 'wall'">
          <el-form-item :label="`长度 L(${dimUnit})`"><MeterInput v-model="p.L" :unit="dimUnit" /></el-form-item>
          <el-form-item :label="`高度 H(${dimUnit})`"><MeterInput v-model="p.H" :unit="dimUnit" /></el-form-item>
          <el-form-item label="竖骨间距(cm)"><MeterInput v-model="p.js" unit="cm" /></el-form-item>
          <el-form-item label="开洞面积(㎡)"><CalcInput v-model="p.open" /></el-form-item>
          <el-form-item label="封板面数">
            <el-radio-group v-model="p.faces">
              <el-radio-button :value="1">单面</el-radio-button>
              <el-radio-button :value="2">双面</el-radio-button>
            </el-radio-group>
          </el-form-item>
          <el-form-item label="封板材质">
            <el-radio-group v-model="p.cover">
              <el-radio-button value="gypsum">石膏板</el-radio-button>
              <el-radio-button value="ply">9厘板</el-radio-button>
            </el-radio-group>
          </el-form-item>
          <el-form-item label="石膏层数" v-if="p.cover === 'gypsum'">
            <el-radio-group v-model="p.layers">
              <el-radio-button :value="1">单层</el-radio-button>
              <el-radio-button :value="2">双层</el-radio-button>
            </el-radio-group>
          </el-form-item>
        </template>

        <template v-else-if="kind === 'ceil' || kind === 'mu'">
          <el-form-item :label="`长 L(${dimUnit})`"><MeterInput v-model="p.L" :unit="dimUnit" /></el-form-item>
          <el-form-item :label="`宽 W(${dimUnit})`"><MeterInput v-model="p.W" :unit="dimUnit" /></el-form-item>
          <el-form-item label="主骨间距(cm)"><MeterInput v-model="p.ms" unit="cm" /></el-form-item>
          <el-form-item label="副骨间距(cm)"><MeterInput v-model="p.cs" unit="cm" /></el-form-item>
          <el-form-item label="吊杆间距(cm)" v-if="kind === 'ceil'">
            <MeterInput v-model="p.ds" unit="cm" />
          </el-form-item>
          <el-form-item label="板层">
            <el-radio-group v-model="p.layers">
              <el-radio-button :value="1">单层石膏板</el-radio-button>
              <el-radio-button :value="2">9厘板+石膏板</el-radio-button>
            </el-radio-group>
          </el-form-item>
        </template>

        <template v-else-if="kind === 'edge' || kind === 'eyelid'">
          <el-form-item :label="`长度 L(${dimUnit})`"><MeterInput v-model="p.L" :unit="dimUnit" /></el-form-item>
          <el-form-item label="下垂高(cm)"><MeterInput v-model="p.H" :unit="dimUnit" /></el-form-item>
          <el-form-item label="平面宽(cm)"><MeterInput v-model="p.W" :unit="dimUnit" /></el-form-item>
          <el-form-item label="龙骨间距(cm)"><MeterInput v-model="p.js" unit="cm" /></el-form-item>
          <template v-if="kind === 'edge'">
            <el-form-item label="立面石膏层"><el-input-number v-model="p.gsH" :min="1" :max="3" /></el-form-item>
            <el-form-item label="底面石膏层"><el-input-number v-model="p.gsW" :min="1" :max="3" /></el-form-item>
          </template>
          <template v-else>
            <el-form-item label="9厘板层数"><el-input-number v-model="p.plyL" :min="1" :max="2" /></el-form-item>
            <el-form-item label="垂面石膏层"><el-input-number v-model="p.gsH" :min="1" :max="3" /></el-form-item>
            <el-form-item label="平面石膏层"><el-input-number v-model="p.gsW" :min="1" :max="3" /></el-form-item>
          </template>
        </template>

        <template v-else-if="kind === 'alu'">
          <el-form-item :label="`长 L(${dimUnit})`"><MeterInput v-model="p.L" :unit="dimUnit" /></el-form-item>
          <el-form-item :label="`宽 W(${dimUnit})`"><MeterInput v-model="p.W" :unit="dimUnit" /></el-form-item>
          <el-form-item label="板规格">
            <el-select v-model="p.spec" style="width: 200px">
              <el-option label="300×600" value="300x600" />
              <el-option label="600×600" value="600x600" />
              <el-option label="600×1200" value="600x1200" />
            </el-select>
          </el-form-item>
          <el-form-item label="铺贴方向">
            <el-radio-group v-model="p.dir">
              <el-radio-button value="long">顺长边</el-radio-button>
              <el-radio-button value="cross">顺短边</el-radio-button>
            </el-radio-group>
          </el-form-item>
        </template>

        <template v-else-if="kind === 'keel'">
          <el-form-item :label="`墙长 L(${dimUnit})`"><MeterInput v-model="p.L" :unit="dimUnit" /></el-form-item>
          <el-form-item :label="`高度 H(${dimUnit})`"><MeterInput v-model="p.H" :unit="dimUnit" /></el-form-item>
          <el-form-item label="龙骨间距(cm)">
            <MeterInput v-model="p.spacing" unit="cm" />
            <span class="form-tip" style="margin-left: 8px">常用 40 或 30</span>
          </el-form-item>
          <el-form-item label="单根料长(cm)">
            <MeterInput v-model="p.stock" unit="cm" />
            <span class="form-tip" style="margin-left: 8px">轻钢龙骨一般 3 米</span>
          </el-form-item>
          <el-form-item label="接头重叠(cm)">
            <MeterInput v-model="p.overlap" unit="cm" />
            <span class="form-tip" style="margin-left: 8px">接长时两根重叠部分，一般 0.2</span>
          </el-form-item>
        </template>

        <template v-else-if="kind === 'keel'">
          <el-form-item :label="`墙长 L(${dimUnit})`"><MeterInput v-model="p.L" :unit="dimUnit" /></el-form-item>
          <el-form-item :label="`高度 H(${dimUnit})`"><MeterInput v-model="p.H" :unit="dimUnit" /></el-form-item>
          <el-form-item label="龙骨间距(cm)">
            <MeterInput v-model="p.spacing" unit="cm" />
            <span class="form-tip" style="margin-left: 8px">常用 40 或 30</span>
          </el-form-item>
          <el-form-item label="单根料长(cm)">
            <MeterInput v-model="p.stock" unit="cm" />
            <span class="form-tip" style="margin-left: 8px">轻钢龙骨一般 3 米</span>
          </el-form-item>
          <el-form-item label="接头重叠(cm)">
            <MeterInput v-model="p.overlap" unit="cm" />
            <span class="form-tip" style="margin-left: 8px">接长时两根重叠部分，一般 0.2</span>
          </el-form-item>
        </template>

        <template v-else-if="kind === 'perimeter'">
          <el-form-item :label="`长 L(${dimUnit})`"><MeterInput v-model="p.L" :unit="dimUnit" /></el-form-item>
          <el-form-item :label="`宽 W(${dimUnit})`"><MeterInput v-model="p.W" :unit="dimUnit" /><span class="form-tip" style="margin-left:8px">不填就只按长度算</span></el-form-item>
          <el-form-item label="材料名称">
            <el-input v-model="p.matName" placeholder="如：阴阳角条 / 石膏线 / 踢脚线" style="width: 220px" />
          </el-form-item>
          <el-form-item label="单根长度(cm)">
            <MeterInput v-model="p.pieceLen" unit="cm" />
            <span class="form-tip" style="margin-left: 8px">周长 ÷ 单根长度 = 根数</span>
          </el-form-item>
        </template>

        <template v-else>
          <el-form-item :label="`宽 W(${dimUnit})`"><MeterInput v-model="p.W" :unit="dimUnit" /></el-form-item>
          <el-form-item label="高 H(m)"><MeterInput v-model="p.H" :unit="dimUnit" /></el-form-item>
          <el-form-item label="深 D(m)"><MeterInput v-model="p.D" unit="cm" /></el-form-item>
          <el-form-item label="中间立板"><el-input-number v-model="p.mid" :min="0" :max="6" /></el-form-item>
          <el-form-item label="每格层板"><el-input-number v-model="p.shelf" :min="0" :max="10" /></el-form-item>
          <el-form-item label="门扇数"><el-input-number v-model="p.door" :min="0" :max="8" /></el-form-item>
          <el-form-item label="抽屉数"><el-input-number v-model="p.drawer" :min="0" :max="10" /></el-form-item>
          <el-form-item label="要背板">
            <el-switch v-model="p.back" :active-value="1" :inactive-value="0" />
          </el-form-item>
        </template>

        <el-form-item label="损耗%"><el-input-number v-model="p.waste" :min="0" :max="30" /></el-form-item>
        <el-form-item label=" " v-if="false"></el-form-item>
        <el-form-item label="位置">
          <el-input v-model="roomName" placeholder="如：客厅 / 主卧" style="width: 220px" />
        </el-form-item>
      </el-form>

      <el-divider content-position="left">计算结果</el-divider>
      <div class="res-line">
        <b class="money pos">{{ result.qty }} {{ result.unit }}</b>
        <span class="form-tip">{{ result.note }}</span>
      </div>
      <div v-if="result.cutPlan && result.cutPlan.length" class="cut-plan">
        <div class="cut-plan-head">
          <span>每根 {{ p.stock }}m 料怎么切</span>
          <span class="form-tip">共 {{ result.cutPlan.length }} 根</span>
        </div>
        <div class="cut-bar" v-for="(bar, i) in result.cutPlan" :key="i">
          <span class="cut-no">#{{ i + 1 }}</span>
          <span class="cut-segs">{{ bar.map((v) => v.toFixed(2)).join(' + ') }}</span>
          <span class="cut-rest">余 {{ (p.stock - bar.reduce((a, b) => a + b, 0)).toFixed(2) }}m</span>
        </div>
      </div>

      <el-table :data="result.mats" size="small" border style="margin-top: 10px">
        <el-table-column prop="name" label="材料" min-width="220" />
        <el-table-column label="数量" width="110" align="right">
          <template #default="{ row }">{{ row.qty }}</template>
        </el-table-column>
        <el-table-column prop="unit" label="单位" width="80" align="center" />
      </el-table>
      <div style="margin-top: 12px">
        <el-button type="primary" :disabled="!(result.qty > 0)" @click="saveEntry">录入保存</el-button>
        <el-button :disabled="!(result.qty > 0)" @click="saveAsRule">存为规则</el-button>
        <span class="form-tip" style="margin-left: 10px">录入后可累加；存为规则后可在「尺寸算料规则」里一键套用</span>
      </div>
    </div>

    <div class="card" style="margin-top: 14px">
      <div class="list-head">
        <b>待算料清单（{{ rooms.length }} 条）</b>
        <div>
          <el-button size="small" type="success" plain :disabled="!rooms.length" @click="sumAll">一键算料</el-button>
          <el-button size="small" :disabled="!rooms.length" @click="clearRooms">清空</el-button>
        </div>
      </div>
      <el-table :data="rooms" size="small" border empty-text="还没有录入，先填参数点「录入保存」">
        <el-table-column label="类型" width="160">
          <template #default="{ row }">{{ kindName(row.kind) }}</template>
        </el-table-column>
        <el-table-column prop="room" label="位置" width="120" />
        <el-table-column label="数量" width="120" align="right">
          <template #default="{ row }">{{ row.qty }} {{ row.unit }}</template>
        </el-table-column>
        <el-table-column label="操作" width="80" align="right">
          <template #default="{ row }">
            <el-button link type="danger" @click="removeRoom(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>

      <template v-if="totalMats.length">
        <el-divider content-position="left">材料合计</el-divider>
        <el-table :data="totalMats" size="small" border>
          <el-table-column prop="name" label="材料" min-width="220" />
          <el-table-column label="合计" width="130" align="right">
            <template #default="{ row }">{{ row.qty }}</template>
          </el-table-column>
          <el-table-column prop="unit" label="单位" width="80" align="center" />
        </el-table>
      </template>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { api, type CalcRoom } from '../api'
import { useSizeRulePreset } from '../composables/useSizeRulePreset'
import {
  DEFAULT_PARAMS,
  DEFAULT_SPEC,
  KINDS,
  computeCalc,
  type CalcKind,
  type CalcParams,
  type CalcSpec,
} from '../utils/calcSize'
import type { PriceItem } from '../api'
import CalcInput from '../components/CalcInput.vue'
import MeterInput from '../components/MeterInput.vue'

const kind = ref<CalcKind>('ceil')
const p = reactive<CalcParams>({ ...DEFAULT_PARAMS })
const roomName = ref('')
const rooms = ref<CalcRoom[]>([])
const totalMats = ref<{ name: string; qty: number; unit: string }[]>([])

// 材料规格（每根长度 / 每张面积）
const materials = ref<PriceItem[]>([])
const spec = computed<CalcSpec>(() => {
  const norm = (n: string) => n.replace(/\s+/g, '').replace(/[（(].*?[)）]/g, '')
  const find = (name: string) => {
    const target = norm(name)
    const exact = materials.value.find((m) => norm(m.name) === target)
    if (exact) return exact
    const hit = materials.value.find((m) => target.includes(norm(m.name)) || norm(m.name).includes(target.split(' ')[0]))
    return hit
  }
  return {
    sheetArea: (() => {
      const b = materials.value.find((m) => m.piece_area > 0 && /石膏板|9厘|背板|生态板/.test(m.name))
      return b?.piece_area || DEFAULT_SPEC.sheetArea
    })(),
    pieceLen: (name: string) => find(name)?.piece_len || 0,
  }
})

const result = computed(() => computeCalc(kind.value, p, spec.value))

// 套用「尺寸算料规则」
const { pendingApply } = useSizeRulePreset()

watch(
  pendingApply,
  (v) => {
    if (!v) return
    switchKind(v.kind)
    Object.assign(p, v.params || {})
    if (v.name) roomName.value = v.name
    pendingApply.value = null
  },
  { deep: true },
)

function kindName(k: string) {
  return KINDS.find((x) => x.key === k)?.name || k
}

function switchKind(k: CalcKind) {
  kind.value = k
  Object.assign(p, { ...DEFAULT_PARAMS })
  if (k === 'ceil') Object.assign(p, { ms: 1, cs: 0.4, ds: 1, layers: 2 })
  if (k === 'mu') Object.assign(p, { ms: 0.8, cs: 0.3, layers: 2 })
  if (k === 'edge') Object.assign(p, { js: 0.4, gsH: 3, gsW: 1 })
  if (k === 'eyelid') Object.assign(p, { js: 0.4, plyL: 1, gsH: 1, gsW: 1 })
  if (k === 'cab') Object.assign(p, { D: 0.6, mid: 0, shelf: 2, door: 2, drawer: 0, back: 1 })
  if (k === 'keel') Object.assign(p, { spacing: 0.4, stock: 3, overlap: 0.2 })
}

async function loadRooms() {
  try {
    rooms.value = await api.calcRooms()
  } catch {
    rooms.value = []
  }
}

async function saveEntry() {
  if (!(result.value.qty > 0)) {
    ElMessage.warning('先把尺寸填对')
    return
  }
  try {
    await api.createCalcRoom({
      kind: kind.value,
      room: roomName.value.trim(),
      params: JSON.stringify({ ...p }),
      qty: result.value.qty,
      unit: result.value.unit,
    })
    ElMessage.success('已录入')
    await loadRooms()
  } catch (e: any) {
    ElMessage.error(e.message)
  }
}

async function saveAsRule() {
  let name = ''
  try {
    const r = await ElMessageBox.prompt('给这套参数起个名字（如：主卧吊顶）', '存为规则', {
      inputValue: roomName.value || '',
      inputPlaceholder: '规则名称',
      confirmButtonText: '保存',
      cancelButtonText: '取消',
    })
    name = (r.value || '').trim()
  } catch {
    return
  }
  if (!name) {
    ElMessage.warning('名称不能为空')
    return
  }
  try {
    await api.createSizeRule({
      name,
      kind: kind.value,
      params: JSON.stringify({ ...p }),
      remark: result.value.note,
    })
    ElMessage.success('已保存为规则')
  } catch (e: any) {
    ElMessage.error(e.message)
  }
}

async function removeRoom(row: CalcRoom) {
  try {
    await api.deleteCalcRoom(row.id)
    await loadRooms()
  } catch (e: any) {
    ElMessage.error(e.message)
  }
}

async function clearRooms() {
  try {
    await ElMessageBox.confirm('清空整份待算料清单？', '清空', { type: 'warning' })
  } catch {
    return
  }
  for (const r of rooms.value) await api.deleteCalcRoom(r.id)
  totalMats.value = []
  await loadRooms()
}

function sumAll() {
  const map = new Map<string, { name: string; qty: number; unit: string }>()
  for (const r of rooms.value) {
    let params: CalcParams
    try {
      params = JSON.parse(r.params) as CalcParams
    } catch {
      continue
    }
    const res = computeCalc(r.kind as CalcKind, params, spec.value)
    for (const m of res.mats) {
      const key = m.name + '|' + m.unit
      const cur = map.get(key) || { name: m.name, qty: 0, unit: m.unit }
      cur.qty = Number((cur.qty + m.qty).toFixed(2))
      map.set(key, cur)
    }
  }
  totalMats.value = [...map.values()].sort((a, b) => a.name.localeCompare(b.name))
  ElMessage.success(`已汇总 ${rooms.value.length} 条`)
}

async function loadMaterials() {
  try {
    materials.value = await api.priceItems('material')
  } catch {
    materials.value = []
  }
}

onMounted(async () => {
  await Promise.all([loadRooms(), loadMaterials()])
})
</script>

<style scoped>
.sz-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-bottom: 12px;
}
.sz-chip {
  border: 1px solid #e4e7ed;
  background: #fff;
  border-radius: 16px;
  padding: 7px 14px;
  font-size: 13px;
  color: #606266;
  cursor: pointer;
}
.sz-chip.active {
  background: #1f5c4d;
  border-color: #1f5c4d;
  color: #fff;
}
@media (max-width: 768px) {
  .sz-chip {
    flex: 1 1 46%;
    text-align: center;
    padding: 8px 8px;
    font-size: 13px;
  }
}
.cut-plan {
  margin-top: 10px;
  border: 1px solid #ebeef5;
  border-radius: 8px;
  padding: 10px 12px;
}

.cut-plan-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 13px;
  font-weight: 600;
  color: #303133;
  margin-bottom: 8px;
}

.cut-bar {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 5px 0;
  border-top: 1px dashed #f0f2f5;
  font-size: 13px;
}

.cut-no {
  color: #909399;
  width: 34px;
  flex: none;
}

.cut-segs {
  flex: 1;
  font-family: var(--num, monospace);
  color: #303133;
}

.cut-rest {
  color: #909399;
  font-size: 12px;
  flex: none;
}

.res-line {
  display: flex;
  align-items: baseline;
  gap: 12px;
}
.list-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 10px;
}
</style>
