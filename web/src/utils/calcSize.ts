// 按房间尺寸算料（参考木工报价 App 的参数化算法）
// 公式说明：板材 1.22×2.44=2.976㎡/张；龙骨按 4m/根；损耗用倍数 k=1+损耗%

export type CalcKind = 'wall' | 'ceil' | 'mu' | 'edge' | 'eyelid' | 'alu' | 'cab' | 'perimeter' | 'layout' | 'keel'

export interface CalcResult {
  qty: number
  unit: string
  mats: { name: string; qty: number; unit: string }[]
  note: string
  /** 龙骨排料等：每根料的切割方案 */
  cutPlan?: number[][]
}

export const DEFAULT_SHEET_AREA = 1.22 * 2.44 // 2.976 ㎡/张

export interface CalcSpec {
  sheetArea: number                 // 板材每张面积（㎡）
  pieceLen: (name: string) => number // 每根/每件长度（米），0 表示不换算
}

export const DEFAULT_SPEC: CalcSpec = {
  sheetArea: DEFAULT_SHEET_AREA,
  pieceLen: () => 0,
}

const round = (v: number, p = 2) => Number(v.toFixed(p))

// 按板子大小排满：整片算整片，余量 ≤0.5 片算 0.5，>0.5 片算 1 片
function pieceCount(len: number, size: number): number {
  if (!(len > 0) || !(size > 0)) return 0
  const full = Math.floor(len / size + 1e-9)
  const rem = len - full * size
  if (rem <= 1e-9) return full
  const frac = rem / size
  return full + (frac <= 0.5 + 1e-9 ? 0.5 : 1)
}

// 数量按 0.5 进位
const halfUp = (v: number) => Math.ceil(v * 2 - 1e-9) / 2

export const KINDS: { key: CalcKind; name: string; unit: string }[] = [
  { key: 'wall', name: '轻钢龙骨隔墙', unit: '㎡' },
  { key: 'ceil', name: '轻钢龙骨吊顶', unit: '㎡' },
  { key: 'mu', name: '木作吊顶（木龙骨）', unit: '㎡' },
  { key: 'edge', name: '边吊', unit: '米' },
  { key: 'eyelid', name: '双眼皮吊顶', unit: '米' },
  { key: 'alu', name: '铝扣板吊顶', unit: '㎡' },
  { key: 'cab', name: '柜子（投影面积）', unit: '㎡' },
  { key: 'perimeter', name: '按周长（边角/线条）', unit: '米' },
  { key: 'layout', name: '按排版（扣板/板材）', unit: '㎡' },
  { key: 'keel', name: '龙骨排料（3米料）', unit: '根' },
]

export interface CalcParams {
  L: number
  W: number
  H: number
  open: number
  faces: number
  layers: number
  cover: 'gypsum' | 'ply'
  ms: number
  cs: number
  ds: number
  js: number
  gsH: number
  gsW: number
  plyL: number
  waste: number
  spec: string
  dir: 'long' | 'cross'
  pieceLen: number
  matName: string
  panelSpec: string
  panelDir: 'long' | 'cross'
  panelRound: 'whole' | 'half'
  spacing: number
  stock: number
  overlap: number
  D: number
  mid: number
  shelf: number
  door: number
  drawer: number
  back: number
}

export const DEFAULT_PARAMS: CalcParams = {
  L: 0,
  W: 0,
  H: 0,
  open: 0,
  faces: 2,
  layers: 2,
  cover: 'gypsum',
  ms: 1,
  cs: 0.4,
  ds: 1,
  js: 0.4,
  gsH: 1,
  gsW: 1,
  plyL: 1,
  waste: 5,
  spec: '600x600',
  dir: 'long',
  pieceLen: 3,
  matName: '阴阳角条',
  panelSpec: '300*600',
  panelDir: 'long',
  panelRound: 'whole',
  spacing: 0.4,
  stock: 3,
  overlap: 0.2,
  D: 0.6,
  mid: 0,
  shelf: 2,
  door: 0,
  drawer: 0,
  back: 1,
}

function computeCore(kind: CalcKind, p: CalcParams, sheetArea: number): CalcResult {
  const k = 1 + (Number(p.waste) || 0) / 100
  const sheetSheets = (area: number, kk: number) => Math.ceil((area * kk) / sheetArea)

  if (kind === 'wall') {
    const L = +p.L || 0
    const H = +p.H || 0
    const s = +p.js || 0.4
    const area = Math.max(0, L * H - (+p.open || 0))
    const topBottom = 2 * L * k
    const nV = Math.max(1, Math.ceil(L / s) + 1)
    const vLen = nV * H
    const rows = H > 3 ? 2 : 1
    const cross = rows * L * k
    const faces = +p.faces || 2
    const layers = Math.max(1, +p.layers || 1)
    const boardArea = area * faces
    const gypArea = p.cover === 'gypsum' ? boardArea * layers : 0
    const plyArea = p.cover === 'gypsum' ? 0 : boardArea
    const frameLen = topBottom + cross + vLen
    const frameN = Math.ceil(frameLen / 3)
    const mats = [
      { name: '天地龙骨', qty: round(topBottom), unit: 'm' },
      { name: '竖龙骨', qty: nV, unit: '根' },
      { name: '通贯横撑', qty: round(cross), unit: 'm' },
      { name: '轻钢龙骨 3m', qty: frameN, unit: '根' },
      { name: '自攻钉', qty: Math.round(area * 26), unit: '颗' },
    ]
    if (gypArea > 0) mats.push({ name: '纸面石膏板 1220×2440', qty: sheetSheets(gypArea, k), unit: '张' })
    if (plyArea > 0) mats.push({ name: '9厘底板 1220×2440', qty: sheetSheets(plyArea, k), unit: '张' })
    return {
      qty: round(area),
      unit: '㎡',
      mats,
      note: `长${L}×高${H}·竖骨${Math.round(s * 1000)}·${faces === 2 ? '双面' : '单面'}·${p.cover === 'gypsum' ? '石膏板' : '9厘板'}`,
    }
  }

  if (kind === 'ceil' || kind === 'mu') {
    const L = +p.L || 0
    const W = +p.W || 0
    const area = L * W
    const per = 2 * (L + W)
    const ms = kind === 'ceil' ? +p.ms || 1 : Math.max(0.2, +p.ms || 0.8)
    const cs = kind === 'ceil' ? +p.cs || 0.4 : Math.max(0.15, +p.cs || 0.3)
    const ds = +p.ds || 1
    const nMain = Math.max(2, Math.ceil(W / ms) + 1)
    const mainLen = nMain * L * k
    const nSec = Math.max(2, Math.ceil(L / cs) + 1)
    const secLen = nSec * W * k
    const layers = Math.min(2, Math.max(1, Math.round(+p.layers || 2)))
    const plyArea = layers === 2 ? area : 0
    const gypArea = area
    const mats: { name: string; qty: number; unit: string }[] = []
    if (kind === 'ceil') {
      const hangers = Math.ceil(L / ds) * nMain
      mats.push({ name: '主龙骨', qty: round(mainLen), unit: 'm' })
      mats.push({ name: '副龙骨', qty: round(secLen), unit: 'm' })
      mats.push({ name: '吊杆', qty: hangers, unit: '个' })
      mats.push({ name: '边龙骨', qty: round(per * k), unit: 'm' })
    } else {
      const frameN = Math.ceil((mainLen + secLen) / 4)
      mats.push({ name: '木龙骨 4m', qty: frameN, unit: '根' })
      mats.push({ name: '膨胀栓 / 木楔', qty: Math.max(1, Math.ceil(L / 0.6)) * 2, unit: '个' })
    }
    if (plyArea > 0) mats.push({ name: '9厘底板 1220×2440', qty: sheetSheets(plyArea, k), unit: '张' })
    mats.push({ name: '纸面石膏板 1220×2440', qty: sheetSheets(gypArea, k), unit: '张' })
    mats.push({ name: '自攻钉', qty: Math.round(area * 26), unit: '颗' })
    return {
      qty: round(area),
      unit: '㎡',
      mats,
      note: `${L}×${W}·${kind === 'ceil' ? '轻钢' : '木'}龙骨·主骨${Math.round(ms * 1000)}·副骨${Math.round(cs * 1000)}`,
    }
  }

  if (kind === 'edge' || kind === 'eyelid') {
    const L = +p.L || 0
    const H = (+p.H || 0) / 100
    const W = (+p.W || 0) / 100
    const js = Math.max(0.2, +p.js || 0.4)
    const areaB = W * L
    const areaV = H * L
    const mats: { name: string; qty: number; unit: string }[] = []
    let frameN = 0
    let n = 0
    if (kind === 'edge') {
      const gH = Math.min(3, Math.max(1, Math.round(+p.gsH || 3)))
      const gW = Math.min(3, Math.max(1, Math.round(+p.gsW || 1)))
      const plyArea = areaB + areaV
      const gypArea = areaB * gW + areaV * gH
      n = Math.max(1, Math.ceil(L / js) + 1)
      const frameLen = 4 * L + 2 * W * n + H * n
      frameN = Math.ceil((frameLen * 1.05) / 4)
      mats.push({ name: '9厘底板 1220×2440', qty: sheetSheets(plyArea, k), unit: '张' })
      mats.push({ name: '纸面石膏板 1220×2440', qty: sheetSheets(gypArea, k), unit: '张' })
      mats.push({ name: '木龙骨 4m', qty: frameN, unit: '根' })
      mats.push({ name: '膨胀栓 / 木楔', qty: (Math.ceil(L / 0.6) + 1) * 2, unit: '个' })
      mats.push({ name: '自攻钉', qty: Math.round(gypArea * 25), unit: '颗' })
      mats.push({ name: '阴阳角条', qty: round(L * 2), unit: 'm' })
      return { qty: round(L), unit: '米', mats, note: `长${L}·垂${(H * 100).toFixed(0)}·宽${(W * 100).toFixed(0)}·立面${gH}层/底面${gW}层` }
    }
    const plyL = Math.min(2, Math.max(1, Math.round(+p.plyL || 1)))
    const gsH = Math.min(3, Math.max(1, Math.round(+p.gsH || 1)))
    const gsW = Math.min(3, Math.max(1, Math.round(+p.gsW || 1)))
    const plyArea = (areaV + areaB) * plyL
    const gypArea = areaV * gsH + areaB * gsW
    n = Math.max(1, Math.ceil(L / js) + 1)
    const frameLen = 2 * L + n * (H + W)
    frameN = Math.ceil((frameLen * 1.05) / 4)
    mats.push({ name: '9厘底板 1220×2440', qty: sheetSheets(plyArea, k), unit: '张' })
    mats.push({ name: '纸面石膏板 1220×2440', qty: sheetSheets(gypArea, k), unit: '张' })
    mats.push({ name: '木龙骨 4m', qty: frameN, unit: '根' })
    mats.push({ name: '膨胀栓 / 木楔', qty: n * 2, unit: '个' })
    mats.push({ name: '自攻钉', qty: Math.round(gypArea * 25), unit: '颗' })
    mats.push({ name: '阴阳角条', qty: round(L * 2), unit: 'm' })
    return { qty: round(L), unit: '米', mats, note: `长${L}·垂${(H * 100).toFixed(0)}·宽${(W * 100).toFixed(0)}·9厘${plyL}层` }
  }

  if (kind === 'alu') {
    const L = +p.L || 0
    const W = +p.W || 0
    const sp = (p.spec || '600x600').split('x').map((v) => Number(v) || 0)
    const long = Math.max(sp[0], sp[1]) || 600
    const short = Math.min(sp[0], sp[1]) || 300
    const a = (p.dir === 'long' ? long : short) / 1000
    const b = (p.dir === 'long' ? short : long) / 1000
    const fit = (total: number, size: number) => {
      if (!(total > 0)) return { k: 0, cut: false, w: 0 }
      const cnt = Math.max(1, Math.ceil(total / size - 1e-9))
      let r = total - (cnt - 1) * size
      if (!(r > 0.0005)) r = size
      return { k: cnt, cut: Math.abs(r - size) > 0.002, w: r }
    }
    const cr = fit(W, b)
    const cc = fit(L, a)
    const rows = cr.k
    const cols = cc.k
    const full = Math.max(0, rows - (cr.cut ? 1 : 0)) * Math.max(0, cols - (cc.cut ? 1 : 0))
    const edgeRow = cr.cut ? cols : 0
    const edgeCol = cc.cut ? rows - (cr.cut ? 1 : 0) : 0
    // 补边板：一块板能否对开两张
    const perBoard = (w: number, h: number) => {
      const L1 = Math.max(w, h)
      const S1 = Math.min(w, h)
      if (L1 <= long / 2 + 0.5 && S1 <= short + 0.5) return 2
      if (L1 <= long + 0.5 && S1 <= short / 2 + 0.5) return 2
      return 1
    }
    const edgePieces = edgeRow + edgeCol
    let edgeBoards = 0
    if (edgePieces > 0) {
      const w = cr.cut ? cr.w * 1000 : 0
      const h = cc.cut ? cc.w * 1000 : 0
      const per = perBoard(w || cc.w * 1000, h || cr.w * 1000)
      edgeBoards = Math.ceil(edgePieces / per)
    }
    const boards = full + edgeBoards
    const area = L * W
    const mats = [
      { name: `铝扣板 ${p.spec}`, qty: boards, unit: '张' },
      { name: '三角龙骨', qty: round((rows + 1) * L, 2), unit: 'm' },
      { name: '主龙骨', qty: round((cols + 1) * W, 2), unit: 'm' },
      { name: '吊杆', qty: rows * Math.max(1, Math.round(cols / 2)), unit: '个' },
    ]
    return { qty: round(area), unit: '㎡', mats, note: `${L}×${W}·${p.spec}·整板${full}+补边${edgeBoards}` }
  }

  if (kind === 'layout') {
    const L = +p.L || 0
    const W = +p.W || 0
    const sp = (p.panelSpec || '').split(/[*xX×]/).map((v) => Number(v.trim()) || 0)
    let a = (sp[0] || 300) / 1000
    let b = (sp[1] || 600) / 1000
    if (p.panelDir === 'cross') {
      const t = a
      a = b
      b = t
    }
    const whole = p.panelRound !== 'half'
    const cols = whole ? Math.ceil(L / a - 1e-9) : pieceCount(L, a)
    const rows = whole ? Math.ceil(W / b - 1e-9) : pieceCount(W, b)
    const base = cols * rows
    const pieces = whole ? Math.ceil(base * k - 1e-9) : halfUp(base * k)
    const name = p.matName?.trim() || `扣板 ${p.panelSpec || '300*600'}`
    return {
      qty: round(L * W),
      unit: '㎡',
      mats: [{ name, qty: pieces, unit: '片' }],
      note: `(L÷${a})×(W÷${b}) = ${cols}×${rows} = ${base} 片，含损耗后 ${pieces} 片`,
    }
  }

  if (kind === 'keel') {
    const L = +p.L || 0
    const H = +p.H || 0
    const spacing = Math.max(0.1, +p.spacing || 0.4)
    const stock = Math.max(0.5, +p.stock || 3)
    const overlap = Math.max(0, +p.overlap || 0)

    // 每个立骨位要切的段：整根尽量用 3 米，接长时余段加上重叠
    const segmentsOf = (h: number) => {
      const out: number[] = []
      let need = h * k
      let guard = 0
      while (need > 1e-6 && guard++ < 50) {
        const take = Math.min(stock, need)
        out.push(Number(take.toFixed(3)))
        need -= take
        if (need > 1e-6) need += overlap
      }
      return out
    }

    const lines = H > 0 && L > 0 ? Math.max(1, Math.ceil(L / spacing) + 1) : 0
    const perLine = lines > 0 ? segmentsOf(H) : []
    const allSegs: number[] = []
    for (let i = 0; i < lines; i++) allSegs.push(...perLine)

    // 一维装箱：长的先放（FFD），装不下的开新料
    const bars: number[][] = []
    const sorted = allSegs.slice().sort((a, b) => b - a)
    for (const seg of sorted) {
      if (seg > stock + 1e-6) {
        // 单段超过料长：按整根计（理论上不会发生，因为上面按 stock 切）
        bars.push([seg])
        continue
      }
      let placed = false
      for (const bar of bars) {
        const used = bar.reduce((a, b) => a + b, 0)
        if (used + seg <= stock + 1e-6) {
          bar.push(seg)
          placed = true
          break
        }
      }
      if (!placed) bars.push([seg])
    }
    // 每根料内的段从长到短排序，方便锯
    for (const bar of bars) bar.sort((a, b) => b - a)

    const totalLen = allSegs.reduce((a, b) => a + b, 0)
    const usedLen = bars.length * stock
    const wasteLen = usedLen - totalLen
    const usage = usedLen > 0 ? (totalLen / usedLen) * 100 : 0

    const detail = bars
      .map((bar, i) => {
        const used = bar.reduce((a, b) => a + b, 0)
        return `${i + 1}. ${bar.map((v) => v.toFixed(2)).join(' + ')} = ${used.toFixed(2)}m（余 ${(stock - used).toFixed(2)}m）`
      })
      .join('；')

    return {
      qty: bars.length,
      unit: '根',
      mats: [{ name: `龙骨 ${stock}m`, qty: bars.length, unit: '根' }],
      note: `${lines} 根立骨 × 每根 ${perLine.length} 段 = ${allSegs.length} 段 / ${totalLen.toFixed(2)}m；共需 ${bars.length} 根 ${stock}m，利用率 ${usage.toFixed(1)}%`,
      cutPlan: bars.map((b) => b.map((v) => Number(v.toFixed(2)))),
    }
  }

  if (kind === 'perimeter') {
    const L = +p.L || 0
    const W = +p.W || 0
    const per = W > 0 ? 2 * (L + W) : L
    const perK = per * k
    const pl = +p.pieceLen || 0
    const pieces = pl > 0 ? Math.ceil(perK / pl) : 0
    const mats = pl > 0
      ? [{ name: p.matName || '阴阳角条', qty: pieces, unit: '根' }]
      : [{ name: p.matName || '阴阳角条', qty: round(perK), unit: '米' }]
    return {
      qty: round(per),
      unit: '米',
      mats,
      note: W > 0 ? `(${L}+${W})×2=周长${round(per)}米` : `周长${round(per)}米`,
    }
  }

  // cab
  const W = (+p.W || 0) * 1000
  const H = (+p.H || 0) * 1000
  const D = (+p.D || 0) * 1000
  const t = 18
  const mid = Math.max(0, Math.round(+p.mid || 0))
  const bays = mid + 1
  const bayW = bays > 1 ? (W - 2 * t - mid * t) / bays : W - 2 * t
  const shelf = Math.max(0, Math.round(+p.shelf || 0)) * bays
  const door = Math.max(0, Math.round(+p.door || 0))
  const drawer = Math.max(0, Math.round(+p.drawer || 0))
  const parts: { name: string; w: number; h: number; cnt: number }[] = []
  const add = (name: string, w: number, h: number, cnt: number) => {
    if (cnt > 0) parts.push({ name, w: Math.round(w), h: Math.round(h), cnt })
  }
  add('侧板', D, H, 2)
  add('顶板', W - 2 * t, D, 1)
  add('底板', W - 2 * t, D, 1)
  if (mid) add('中间立板', D - 20, H - 2 * t, mid)
  add('层板', bayW, D - 20, shelf)
  if (door) add('门板', (W - 2 * t) / door, H, door)
  if (+p.back) add('背板(9厘)', W - 2 * t, H - 2 * t, 1)
  add('抽屉面板', bayW, 180, drawer * bays)
  let area = 0
  let edge = 0
  for (const q of parts) {
    area += (q.w * q.h * q.cnt) / 1e6
    edge += (2 * (q.w + q.h) * q.cnt) / 1000
  }
  const mats = [
    { name: '板材(18厘)', qty: sheetSheets(area, k), unit: '张' },
    { name: '封边条', qty: round(edge), unit: 'm' },
    { name: '铰链', qty: door ? door * Math.max(3, Math.ceil(H / 700)) : 0, unit: '个' },
    { name: '抽屉滑轨', qty: drawer * bays, unit: '副' },
  ].filter((m) => m.qty > 0)
  return {
    qty: round((W * H) / 1e6),
    unit: '㎡',
    mats,
    note: `宽${W / 1000}×高${H / 1000}×深${D / 1000}·${bays}格·层板${shelf}·门${door}`,
  }
}

// 对外入口：按材料规格换算（长度→根数、板材按实际面积）
export function computeCalc(kind: CalcKind, p: CalcParams, spec: CalcSpec = DEFAULT_SPEC): CalcResult {
  const sheetArea = spec.sheetArea > 0 ? spec.sheetArea : DEFAULT_SHEET_AREA
  const r = computeCore(kind, p, sheetArea)
  r.mats = r.mats.map((m) => {
    if (m.unit !== 'm') return m
    const len = spec.pieceLen(m.name)
    if (!(len > 0)) return m
    return { name: m.name, qty: Math.ceil(m.qty / len), unit: '根' }
  })
  return r
}
