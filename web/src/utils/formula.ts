/**
 * 计算簿公式引擎
 * 支持：数字、中文变量、+ - * / ^ %、括号、函数 ceil/floor/round/min/max/abs/sqrt
 * 变量由外部传入（先算变量，再算行），不能递归引用自己。
 */
export interface FormulaError {
  message: string
}

export const FORMULA_FUNCS = [
  'ceil', 'floor', 'round', 'roundup', 'rounddown', 'trunc', 'int',
  'min', 'max', 'sum', 'avg', 'abs', 'sqrt', 'pow', 'mod',
  'if', 'and', 'or', 'not',
  'pi',
]

type Tok =
  | { t: 'num'; v: number }
  | { t: 'id'; v: string }
  | { t: 'op'; v: string }
  | { t: 'lp' }
  | { t: 'rp' }
  | { t: 'comma' }
  | { t: 'end' }

function tokenize(src: string): Tok[] | string {
  const s = src.replace(/\s+/g, '').replace(/×/g, '*').replace(/÷/g, '/').replace(/−/g, '-').replace(/（/g, '(').replace(/）/g, ')').replace(/，/g, ',')
  const out: Tok[] = []
  let i = 0
  while (i < s.length) {
    const c = s[i]
    if (/[0-9.]/.test(c)) {
      let j = i
      while (j < s.length && /[0-9.]/.test(s[j])) j++
      // 科学计数法 1e3
      if (j < s.length && (s[j] === 'e' || s[j] === 'E')) {
        let k = j + 1
        if (k < s.length && (s[k] === '+' || s[k] === '-')) k++
        if (k < s.length && /[0-9]/.test(s[k])) {
          while (k < s.length && /[0-9]/.test(s[k])) k++
          j = k
        }
      }
      const n = Number(s.slice(i, j))
      if (!Number.isFinite(n)) return `数字格式不对：${s.slice(i, j)}`
      out.push({ t: 'num', v: n })
      i = j
      continue
    }
    if (/[A-Za-z_\u4e00-\u9fa5]/.test(c)) {
      let j = i
      while (j < s.length && /[A-Za-z0-9_\u4e00-\u9fa5]/.test(s[j])) j++
      out.push({ t: 'id', v: s.slice(i, j) })
      i = j
      continue
    }
    if (c === '>' || c === '<' || c === '=' || c === '!') {
      const two = s.slice(i, i + 2)
      if (two === '>=' || two === '<=' || two === '==' || two === '!=') {
        out.push({ t: 'op', v: two })
        i += 2
      } else if (c === '>' || c === '<') {
        out.push({ t: 'op', v: c })
        i++
      } else {
        return `公式里不能有 “${c}”`
      }
      continue
    }
    if ('+-*/^%'.includes(c)) {
      out.push({ t: 'op', v: c })
      i++
      continue
    }
    if (c === '(') {
      out.push({ t: 'lp' })
      i++
      continue
    }
    if (c === ')') {
      out.push({ t: 'rp' })
      i++
      continue
    }
    if (c === ',') {
      out.push({ t: 'comma' })
      i++
      continue
    }
    return `公式里不能有 “${c}”`
  }
  out.push({ t: 'end' })
  return out
}

export interface FormulaResult {
  value: number | null
  error: string
}

export function evalFormula(src: string, vars: Record<string, number> = {}): FormulaResult {
  const raw = (src || '').trim()
  if (!raw) return { value: null, error: '' }
  if (raw.length > 500) return { value: null, error: '公式太长（最多 500 字）' }
  const toks = tokenize(raw)
  if (typeof toks === 'string') return { value: null, error: toks }
  let pos = 0
  const peek = () => toks[pos]
  const err = (m: string): never => {
    throw new Error(m)
  }
  function parseExpr(): number {
    let v = parseAdd()
    for (;;) {
      const t = peek()
      if (t.t === 'op' && ['>', '<', '>=', '<=', '==', '!='].includes(t.v)) {
        pos++
        const r = parseAdd()
        v = t.v === '>' ? (v > r ? 1 : 0) : t.v === '<' ? (v < r ? 1 : 0)
          : t.v === '>=' ? (v >= r ? 1 : 0) : t.v === '<=' ? (v <= r ? 1 : 0)
          : t.v === '==' ? (Math.abs(v - r) < 1e-9 ? 1 : 0) : Math.abs(v - r) < 1e-9 ? 0 : 1
      } else break
    }
    return v
  }
  function parseAdd(): number {
    let v = parseTerm()
    for (;;) {
      const t = peek()
      if (t.t === 'op' && (t.v === '+' || t.v === '-')) {
        pos++
        const r = parseTerm()
        v = t.v === '+' ? v + r : v - r
      } else break
    }
    return v
  }
  function parseTerm(): number {
    let v = parseUnary()
    for (;;) {
      const t = peek()
      if (t.t === 'op' && (t.v === '*' || t.v === '/')) {
        pos++
        const r = parseUnary()
        if (t.v === '*') v *= r
        else {
          if (r === 0) err('除数不能为 0')
          v /= r
        }
      } else break
    }
    return v
  }
  function parseUnary(): number {
    const t = peek()
    if (t.t === 'op' && (t.v === '-' || t.v === '+')) {
      pos++
      const v = parseUnary()
      return t.v === '-' ? -v : v
    }
    return parsePower()
  }
  function parsePower(): number {
    const base = parsePrimary()
    const t = peek()
    if (t.t === 'op' && t.v === '^') {
      pos++
      const exp = parseUnary()
      return Math.pow(base, exp)
    }
    return base
  }
  function parsePrimary(): number {
    const t = peek()
    if (t.t === 'num') {
      pos++
      let v = t.v
      // 百分号
      while (peek().t === 'op' && (peek() as { v: string }).v === '%') {
        pos++
        v /= 100
      }
      return v
    }
    if (t.t === 'id') {
      pos++
      const name = t.v
      if (peek().t === 'lp') {
        if (!FORMULA_FUNCS.includes(name)) err(`“${name}” 不是可用函数，可用：${FORMULA_FUNCS.join('、')}`)
        pos++
        // 先收集每个参数（各自容错），if 可以对没走到的分支里的错误免疫
        const raws: { v: number | null; e: string }[] = []
        if (peek().t !== 'rp') {
          for (;;) {
            try {
              raws.push({ v: parseExpr(), e: '' })
            } catch (err: any) {
              raws.push({ v: null, e: err?.message || '公式错误' })
            }
            if (peek().t === 'comma') {
              pos++
              continue
            }
            break
          }
        }
        if (peek().t !== 'rp') err('括号没配对')
        pos++
        if (name === 'if') {
          if (raws.length < 2) err('if(条件, 成立时, 不成立时) 参数不够')
          if (raws[0].v === null) throw new Error(raws[0].e || '条件算不出来')
          const take = raws[0].v !== 0 ? 1 : 2
          const br = raws[take]
          if (!br) return raws[0].v !== 0 ? 0 : 0
          if (br.v === null) throw new Error(br.e || '公式错误')
          return br.v
        }
        const bad = raws.find((r) => r.v === null)
        if (bad) throw new Error(bad.e || '公式错误')
        return callFunc(name, raws.map((r) => r.v as number))
      }
      const v = vars[name]
      if (v === undefined || !Number.isFinite(v)) err(`变量 “${name}” 没有定义`)
      return v
    }
    if (t.t === 'lp') {
      pos++
      const v = parseExpr()
      if (peek().t !== 'rp') err('括号没配对')
      pos++
      // 括号后可以跟百分号
      let out = v
      while (peek().t === 'op' && (peek() as { v: string }).v === '%') {
        pos++
        out /= 100
      }
      return out
    }
    if (t.t === 'end') return err('公式不完整')
    return err('公式格式不对')
  }
  function callFunc(name: string, args: number[]): number {
    const num = (i: number) => {
      if (args.length <= i) err(`${name}() 的参数不够`)
      return args[i]
    }
    switch (name) {
      case 'ceil': {
        const v = num(0)
        return Math.ceil(v - 1e-9)
      }
      case 'floor': {
        const v = num(0)
        return Math.floor(v + 1e-9)
      }
      case 'round': {
        const v = num(0)
        const d = args.length > 1 ? Math.round(num(1)) : 0
        const f = Math.pow(10, d)
        return Math.round(v * f) / f
      }
      case 'roundup': {
        const v = num(0)
        const d = args.length > 1 ? Math.round(num(1)) : 0
        const f = Math.pow(10, d)
        return Math.ceil(v * f - 1e-9) / f
      }
      case 'rounddown': {
        const v = num(0)
        const d = args.length > 1 ? Math.round(num(1)) : 0
        const f = Math.pow(10, d)
        return Math.floor(v * f + 1e-9) / f
      }
      case 'trunc': {
        const v = num(0)
        return v < 0 ? Math.ceil(v) : Math.floor(v)
      }
      case 'int': {
        const v = num(0)
        return v < 0 ? Math.ceil(v) : Math.floor(v)
      }
      case 'sum':
        if (!args.length) err('sum() 至少需要一个数')
        return args.reduce((a, b) => a + b, 0)
      case 'avg': {
        if (!args.length) err('avg() 至少需要一个数')
        return args.reduce((a, b) => a + b, 0) / args.length
      }
      case 'pow':
        return Math.pow(num(0), num(1))
      case 'mod': {
        const a = num(0)
        const b = num(1)
        if (b === 0) err('mod 的除数不能为 0')
        return a - b * Math.floor(a / b)
      }
      case 'if':
        if (args.length < 2) err('if(条件, 成立时, 不成立时) 参数不够')
        return args[0] ? (args.length > 1 ? args[1] : 1) : args.length > 2 ? args[2] : 0
      case 'and':
        if (!args.length) err('and() 至少需要一个条件')
        return args.every((x) => x !== 0) ? 1 : 0
      case 'or':
        if (!args.length) err('or() 至少需要一个条件')
        return args.some((x) => x !== 0) ? 1 : 0
      case 'not':
        return num(0) === 0 ? 1 : 0
      case 'pi':
        return Math.PI
      case 'min':
        if (!args.length) err('min() 需要至少一个数')
        return Math.min(...args)
      case 'max':
        if (!args.length) err('max() 需要至少一个数')
        return Math.max(...args)
      case 'abs':
        return Math.abs(num(0))
      case 'sqrt': {
        const v = num(0)
        if (v < 0) err('sqrt 不能对负数开方')
        return Math.sqrt(v)
      }
    }
    return err(`未知函数 ${name}`)
  }
  try {
    const v = parseExpr()
    if (peek().t !== 'end') return { value: null, error: '公式里有多余的内容' }
    if (!Number.isFinite(v)) return { value: null, error: '结果不是有效数字' }
    return { value: Number(v.toFixed(6)), error: '' }
  } catch (e: any) {
    return { value: null, error: e?.message || '公式错误' }
  }
}

/** 批量求变量值：变量之间可以互相引用（多轮解析，顺序无关） */
export function evalVars(defs: { name: string; expr: string }[]): { values: Record<string, number>; errors: Record<string, string> } {
  const values: Record<string, number> = {}
  const errors: Record<string, string> = {}
  const pending = defs.filter((d) => (d.name || '').trim())
  for (let pass = 0; pass < 12 && pending.length; pass++) {
    let progressed = false
    for (let i = 0; i < pending.length; i++) {
      const d = pending[i]
      const name = d.name.trim()
      const r = evalFormula(d.expr, values)
      if (r.value !== null && !r.error) {
        values[name] = r.value
        pending.splice(i--, 1)
        progressed = true
      }
    }
    if (!progressed) break
  }
  // 剩下的报错
  for (const d of pending) {
    const name = d.name.trim()
    const r = evalFormula(d.expr, values)
    errors[name] = r.error || '算不出来'
  }
  return { values, errors }
}
