<template>
  <el-dialog
    :model-value="modelValue"
    title="按尺寸算料"
    :width="isMobile ? '94%' : '720px'"
    top="5vh"
    append-to-body
    @update:model-value="(v: boolean) => emit('update:modelValue', v)"
  >
    <div class="sc-units">
      尺寸单位：
      <el-radio-group v-model="dimUnit" size="small">
        <el-radio-button value="m">米</el-radio-button>
        <el-radio-button value="cm">厘米</el-radio-button>
      </el-radio-group>
    </div>

    <div class="sc-chips">
      <button
        v-for="k in KINDS"
        :key="k.key"
        type="button"
        class="sc-chip"
        :class="{ active: kind === k.key }"
        @click="switchKind(k.key)"
      >
        {{ k.name }}
      </button>
    </div>

    <el-form label-width="110px" :label-position="isMobile ? 'top' : 'right'">
      <!-- 隔墙 -->
      <template v-if="kind === 'wall'">
        <el-form-item :label="`长度 L(${dimUnit})`"><MeterInput v-model="p.L" :unit="dimUnit" /></el-form-item>
        <el-form-item :label="`高度 H(${dimUnit})`"><MeterInput v-model="p.H" :unit="dimUnit" /></el-form-item>
        <el-form-item label="竖骨间距(cm)"><MeterInput v-model="p.js" unit="cm" /></el-form-item>
        <el-form-item label="开洞面积(㎡)"><CalcInput v-model="p.open" /></el-form-item>
        <el-form-item label="封板层数">
          <el-radio-group v-model="p.layers">
            <el-radio-button :value="1">单层</el-radio-button>
            <el-radio-button :value="2">双层（石膏板+9厘板）</el-radio-button>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="单层材质" v-if="p.layers === 1">
          <el-radio-group v-model="p.cover">
            <el-radio-button value="gypsum">石膏板</el-radio-button>
            <el-radio-button value="ply">9厘板</el-radio-button>
          </el-radio-group>
        </el-form-item>
      </template>

      <!-- 吊顶 -->
      <template v-else-if="kind === 'ceil' || kind === 'mu'">
        <el-form-item :label="`长 L(${dimUnit})`"><MeterInput v-model="p.L" :unit="dimUnit" /></el-form-item>
        <el-form-item :label="`宽 W(${dimUnit})`"><MeterInput v-model="p.W" :unit="dimUnit" /></el-form-item>
        <el-form-item label="主骨间距(cm)"><MeterInput v-model="p.ms" unit="cm" /></el-form-item>
        <el-form-item label="副骨间距(cm)"><MeterInput v-model="p.cs" unit="cm" /></el-form-item>
        <el-form-item label="板层">
          <el-radio-group v-model="p.layers">
            <el-radio-button :value="1">单层石膏板</el-radio-button>
            <el-radio-button :value="2">9厘板+石膏板</el-radio-button>
          </el-radio-group>
        </el-form-item>
      </template>

      <!-- 边吊 / 双眼皮 -->
      <template v-else-if="kind === 'edge' || kind === 'eyelid'">
        <el-form-item :label="`长度 L(${dimUnit})`"><MeterInput v-model="p.L" :unit="dimUnit" /></el-form-item>
        <el-form-item label="下垂高(cm)"><MeterInput v-model="p.H" :unit="dimUnit" /></el-form-item>
        <el-form-item label="平面宽(cm)"><MeterInput v-model="p.W" :unit="dimUnit" /></el-form-item>
        <el-form-item label="龙骨间距(cm)"><MeterInput v-model="p.js" unit="cm" /></el-form-item>
      </template>

      <!-- 铝扣板 -->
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
      </template>

      <!-- 龙骨排料 -->
      <template v-else-if="kind === 'keel'">
        <el-form-item :label="`墙长 L(${dimUnit})`"><MeterInput v-model="p.L" :unit="dimUnit" /></el-form-item>
        <el-form-item :label="`高度 H(${dimUnit})`"><MeterInput v-model="p.H" :unit="dimUnit" /></el-form-item>
        <el-form-item label="龙骨间距(cm)"><MeterInput v-model="p.spacing" unit="cm" /></el-form-item>
        <el-form-item label="单根料长(cm)"><MeterInput v-model="p.stock" unit="cm" /></el-form-item>
        <el-form-item label="接头重叠(cm)"><MeterInput v-model="p.overlap" unit="cm" /></el-form-item>
      </template>

      <!-- 柜子 -->
      <template v-else>
        <el-form-item :label="`宽 W(${dimUnit})`"><MeterInput v-model="p.W" :unit="dimUnit" /></el-form-item>
        <el-form-item label="高 H(m)"><MeterInput v-model="p.H" :unit="dimUnit" /></el-form-item>
        <el-form-item :label="`深 D(${dimUnit})`"><MeterInput v-model="p.D" :unit="dimUnit" /></el-form-item>
        <el-form-item label="中间立板(cm)"><MeterInput v-model="p.mid" unit="cm" /></el-form-item>
        <el-form-item label="每格层板"><CalcInput v-model="p.shelf" /></el-form-item>
        <el-form-item label="门扇数"><CalcInput v-model="p.door" /></el-form-item>
      </template>

      <el-form-item label="损耗%"><CalcInput v-model="p.waste" /></el-form-item>
    </el-form>

    <div class="sc-result">
      <b class="money pos">{{ result.qty }} {{ result.unit }}</b>
      <span class="form-tip" style="margin: 0">{{ result.note }}</span>
    </div>

    <el-table :data="result.mats" size="small" border max-height="240">
      <el-table-column prop="name" label="材料" min-width="180" />
      <el-table-column label="数量" width="100" align="right">
        <template #default="{ row }">{{ row.qty }}</template>
      </el-table-column>
      <el-table-column prop="unit" label="单位" width="70" align="center" />
    </el-table>

    <template #footer>
      <el-button @click="emit('update:modelValue', false)">取消</el-button>
      <el-button type="primary" :disabled="!(result.qty > 0)" @click="apply">用这些材料</el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import CalcInput from './CalcInput.vue'
import MeterInput from './MeterInput.vue'
import { DEFAULT_PARAMS, KINDS, computeCalc, type CalcKind, type CalcParams } from '../utils/calcSize'
import { useIsMobile } from '../composables/useIsMobile'

export interface SizeCalcApply {
  kind: CalcKind
  params: CalcParams
  mats: { name: string; unit: string; qty: number }[]
  note: string
  qty: number
  unit: string
}

const props = defineProps<{
  modelValue: boolean
  initialKind?: CalcKind
  initialL?: number
  initialW?: number
}>()

const emit = defineEmits<{
  'update:modelValue': [boolean]
  apply: [SizeCalcApply]
}>()

const isMobile = useIsMobile()
const DIM_KEY = 'jigong.dimUnit'
const dimUnit = ref<'m' | 'cm'>((localStorage.getItem(DIM_KEY) as 'm' | 'cm') || 'm')
const kind = ref<CalcKind>(props.initialKind || 'ceil')
const p = reactive<CalcParams>({ ...DEFAULT_PARAMS })

const result = computed(() => computeCalc(kind.value, p))

function switchKind(k: CalcKind) {
  kind.value = k
  Object.assign(p, { ...DEFAULT_PARAMS })
  if (k === 'wall') Object.assign(p, { js: 0.4, faces: 2, cover: 'gypsum', layers: 1 })
  if (k === 'ceil') Object.assign(p, { ms: 1, cs: 0.4, ds: 1, layers: 2 })
  if (k === 'mu') Object.assign(p, { ms: 0.8, cs: 0.3, layers: 2 })
  if (k === 'edge') Object.assign(p, { js: 0.4, gsH: 3, gsW: 1 })
  if (k === 'eyelid') Object.assign(p, { js: 0.4, plyL: 1, gsH: 1, gsW: 1 })
  if (k === 'cab') Object.assign(p, { D: 0.6, mid: 0, shelf: 2, door: 2, drawer: 0, back: 1 })
  if (k === 'keel') Object.assign(p, { spacing: 0.4, stock: 3, overlap: 0.2 })
  if (props.initialL) p.L = props.initialL
  if (props.initialW) p.W = props.initialW
}

watch(
  () => props.modelValue,
  (v) => {
    if (!v) return
    switchKind(props.initialKind || 'ceil')
    if (props.initialL) p.L = props.initialL
    if (props.initialW) p.W = props.initialW
  },
)

function apply() {
  emit('apply', {
    kind: kind.value,
    params: { ...p },
    mats: result.value.mats.map((m) => ({ name: m.name, unit: m.unit, qty: m.qty })),
    note: result.value.note,
    qty: result.value.qty,
    unit: result.value.unit,
  })
  emit('update:modelValue', false)
}
</script>

<style scoped>
.sc-units {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 13px;
  color: #606266;
  margin-bottom: 10px;
}

.sc-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-bottom: 12px;
}

.sc-chip {
  border: 1px solid #e4e7ed;
  background: #fff;
  border-radius: 16px;
  padding: 6px 12px;
  font-size: 13px;
  color: #606266;
  cursor: pointer;
}

.sc-chip.active {
  background: #1f5c4d;
  border-color: #1f5c4d;
  color: #fff;
}

.sc-result {
  display: flex;
  align-items: baseline;
  gap: 10px;
  margin: 4px 0 10px;
}

@media (max-width: 768px) {
  .sc-chip {
    flex: 1 1 46%;
    text-align: center;
  }
}
</style>
