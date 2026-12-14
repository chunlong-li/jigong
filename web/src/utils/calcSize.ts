// 按房间尺寸算料（参考木工报价 App 的参数化算法）
// 公式说明：板材 1.22×2.44=2.976㎡/张；龙骨按 4m/根；损耗用倍数 k=1+损耗%

export type CalcKind = 'wall' | 'ceil' | 'mu' | 'edge' | 'eyelid' | 'alu' | 'cab' | 'keel'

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

// 常见条材的每件长度（米）：收边条/角条 3m，木龙骨 4m，其它龙骨 3m
export function defaultPieceLen(name: string): number {
  const n = name.replace(/\s+/g, '')
  if (/收边|边角|角条|线条|踢脚/.test(n)) return 3
  if (/木龙骨/.test(n)) return 4
  if (/龙骨/.test(n)) return 3
  return 0
}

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
  spacing: number
  stock: number
  overlap: number
  cs3: number
  ms3: number
  hangerLen: number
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
  spacing: 0.4,
  stock: 3,
  overlap: 0.2,
  cs3: 0.3,
  ms3: 1,
  hangerLen: 1,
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
    // 双层 = 一层石膏板 + 一层 9厘板（每面各一层）；单层按所选材质
    const gypArea = layers === 2 ? boardArea : p.cover === 'gypsum' ? boardArea : 0
    const plyArea = layers === 2 ? boardArea : p.cover === 'ply' ? boardArea : 0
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
      note: `长${L}×高${H}·竖骨${Math.round(s * 1000)}·${faces === 2 ? '双面' : '单面'}·${
        layers === 2 ? '石膏板+9厘板' : p.cover === 'gypsum' ? '石膏板' : '9厘板'
      }`,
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
    const longMM = Math.max(sp[0], sp[1]) || 600
    const shortMM = Math.min(sp[0], sp[1]) || 300
    const a = (p.dir === 'long' ? longMM : shortMM) / 1000 // 沿 L
    const b = (p.dir === 'long' ? shortMM : longMM) / 1000 // 沿 W
    const boardL = longMM / 1000
    const boardS = shortMM / 1000
    const stock = Math.max(0.5, +p.stock || 3)

    // ---- 扣板：整片 + 补边 ----
    const nCols = Math.floor(L / a + 1e-9)
    const nRows = Math.floor(W / b + 1e-9)
    const remL = Math.max(0, L - nCols * a)
    const remW = Math.max(0, W - nRows * b)
    const full = nCols * nRows
    const perBoardFor = (pl: number, pw: number) => {
      const fit = (bl: number, bs: number) => Math.floor(bl / pl + 1e-9) * Math.floor(bs / pw + 1e-9)
      return Math.max(1, fit(boardL, boardS), fit(boardS, boardL))
    }
    let edgeColBoards = 0
    if (remL > 1e-6 && nRows > 0) edgeColBoards = Math.ceil(nRows / perBoardFor(remL, Math.min(b, boardS)))
    let edgeRowBoards = 0
    if (remW > 1e-6 && nCols > 0) edgeRowBoards = Math.ceil(nCols / perBoardFor(remW, Math.min(a, boardL)))
    let cornerBoards = 0
    if (remL > 1e-6 && remW > 1e-6) {
      const colLeft = edgeColBoards * perBoardFor(remL, Math.min(b, boardS)) - nRows
      const rowLeft = edgeRowBoards * perBoardFor(remW, Math.min(a, boardL)) - nCols
      if (!(colLeft > 0 || rowLeft > 0)) cornerBoards = 1
    }
    const boards = full + edgeColBoards + edgeRowBoards + cornerBoards

    // ---- 三角龙骨：沿 W 方向铺（每块板的位置一条），间距 = 板长边 ----
    // 条数 = ceil(L / 板长边)；每条长度 = W；一根 3m 只能出 1 条时，最后一条用余料接长
    const triCount = L > 0 ? Math.max(1, Math.ceil(L / boardL - 1e-9)) : 0
    const triLen = W
    const triPerBar = Math.max(1, Math.floor(stock / Math.max(triLen, 1e-6) + 1e-9))
    let triBars = triCount > 0 ? Math.ceil(triCount / triPerBar) : 0
    let triSpliced = 0
    if (triPerBar === 1 && triCount > 1) {
      // 剩余料可以接出最后一条，省一根整料
      triBars = triCount - 1
      triSpliced = 1
    }

    // ---- 主龙骨：垂直三角龙骨，跨 L 方向，间距 ms3（默认 1 米）----
    const ms3 = Math.max(0.2, +p.ms3 || 1)
    const mainCount = W > 0 ? Math.max(1, Math.ceil(W / ms3 - 1e-9)) : 0
    const mainLen = L
    const mainPerBar = Math.max(1, Math.floor(stock / Math.max(mainLen, 1e-6) + 1e-9))
    const mainBars = mainCount > 0 ? Math.ceil(mainCount / mainPerBar) : 0

    // ---- 吊杆：每根主龙骨 2 个吊点，每点 hangerLen 米，按 3 米/根 ----
    const hangerLen = Math.max(0.2, +p.hangerLen || 1)
    const hangerPoints = mainCount * 2
    const hangerBars = Math.ceil((hangerPoints * hangerLen) / stock - 1e-9)

    const perim = round(2 * (L + W) * k, 2)
    const mats = [
      { name: `铝扣板 ${p.spec}`, qty: boards, unit: '张' },
      { name: '三角龙骨', qty: triBars, unit: '根' },
      { name: '主龙骨', qty: mainBars, unit: '根' },
      { name: '吊杆', qty: hangerBars, unit: '根' },
      { name: '收边条', qty: perim, unit: 'm' },
    ]
    const triNote = triSpliced
      ? `三角龙骨${triCount}条(含1条接长)→${triBars}根整料`
      : `三角龙骨${triCount}条→${triBars}根`
    const note = `${L}×${W}·${p.spec}·整板${full}+补边${boards - full}｜${triNote}｜主龙骨${mainCount}条×${mainLen}m→${mainBars}根｜吊杆${hangerPoints}点×${hangerLen}m→${hangerBars}根`
    return { qty: round(L * W), unit: '㎡', mats, note }
  }

  if (kind === 'keel') {
    const L = +p.L || 0
    const H = +p.H || 0
    const spacing = Math.max(0.1, +p.spacing || 0.4)
    const stock = Math.max(0.5, +p.stock || 3)
    const overlap = Math.max(0, +p.overlap || 0)

    const segmentsOf = (h: number) => {
      const out: number[] = []
      let need = h * k
      let guard = 0
      while (need > 1e-6 && guard++ < 100) {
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

    const bars: number[][] = []
    for (const seg of allSegs.slice().sort((x, y) => y - x)) {
      let placed = false
      for (const bar of bars) {
        const used = bar.reduce((x, y) => x + y, 0)
        if (used + seg <= stock + 1e-6) {
          bar.push(seg)
          placed = true
          break
        }
      }
      if (!placed) bars.push([seg])
    }
    for (const bar of bars) bar.sort((x, y) => y - x)

    const totalLen = allSegs.reduce((x, y) => x + y, 0)
    const usage = bars.length > 0 ? (totalLen / (bars.length * stock)) * 100 : 0

    return {
      qty: bars.length,
      unit: '根',
      mats: [{ name: `龙骨 ${stock}m`, qty: bars.length, unit: '根' }],
      note: `${lines} 根立骨 × 每根 ${perLine.length} 段 = ${allSegs.length} 段 / ${totalLen.toFixed(2)}m；共需 ${bars.length} 根 ${stock}m，利用率 ${usage.toFixed(1)}%`,
      cutPlan: bars.map((bar) => bar.map((v) => Number(v.toFixed(2)))),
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
    const len = spec.pieceLen(m.name) || defaultPieceLen(m.name)
    if (!(len > 0)) return m
    const isTrim = /收边|边角|角条|线条|踢脚/.test(m.name)
    return {
      name: m.name,
      qty: Math.ceil(m.qty / len - 1e-9),
      unit: isTrim ? '条' : '根',
    }
  })
  return r
}
