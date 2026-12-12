import { ref } from 'vue'
import type { CalcKind, CalcParams } from '../utils/calcSize'

export interface SizeRuleApply {
  kind: CalcKind
  params: Partial<CalcParams>
  name?: string
}

// 按尺寸算料：规则套用的临时通道（算料页 → 面板）
const pendingApply = ref<SizeRuleApply | null>(null)

export function useSizeRulePreset() {
  return { pendingApply }
}
