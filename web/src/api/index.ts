// 统一 API 客户端与数据类型

export interface Project {
  customer_id: number
  customer_name?: string
  id: number
  name: string
  site_address: string
  client: string
  contact: string
  contract_amount: number
  start_date: string
  status: string
  contract_type: string
  remark: string
  quotation_id: number
  quotation_no: string
  work_days?: number
  work_hours?: number
  work_date_count?: number
  first_work_date?: string
  last_work_date?: string
  created_at: string
  updated_at: string
}

export interface Worker {
  id: number
  name: string
  phone: string
  id_card: string
  internal_rate: number
  external_rate: number
  overtime_rate: number
  remark: string
  created_at: string
}

export type WorkMode = 'day' | 'hour' | 'piece'

export interface WorkLog {
  id: number
  project_id: number
  project_name: string
  worker_id: number
  worker_name: string
  work_date: string
  mode: WorkMode
  day_type: string
  quantity: number
  unit_price: number
  amount: number
  content: string
  remark: string
  settled_at: string
  created_at: string
}

export interface WorkLogGroup {
  month: string
  project_id: number
  project_name: string
  worker_id: number
  worker_name: string
  days: number
  overtime_hours: number
  overtime_count: number
  hour_qty: number
  piece_qty: number
  amount: number
  record_count: number
  last_date: string
}

export interface PriceCategory {
  id: number
  kind: string
  name: string
  created_at: string
}

export interface MaterialListItem {
  name: string
  unit: string
  qty: number
  price: number
  amount: number
}

export interface MaterialList {
  id: number
  quotation_id: number
  project_id: number
  title: string
  project_name: string
  client: string
  total: number
  item_count: number
  created_at: string
  items: MaterialListItem[]
}

export interface CalcRoom {
  id: number
  kind: string
  room: string
  params: string
  qty: number
  unit: string
  created_at: string
}

export interface CalcRuleItem {
  id?: number
  material_name: string
  unit: string
  basis?: 'area' | 'perimeter' | 'layout'
  piece_len?: number
  piece_spec?: string
  round_mode?: 'whole' | 'half'
  factor: number
  loss_rate: number
}

export interface CalcTemplateIt {
  name: string
  unit: string
  per: number
  memo?: string
}

export interface CalcTemplate {
  id: number
  name: string
  kind: string
  unit: string
  note: string
  items: CalcTemplateIt[]
  created_at?: string
}

export interface CalcBookRow {
  id?: number
  part: string
  name: string
  formula: string
  unit: string
  qty: number
  price: number
  memo: string
}

export interface CalcBook {
  id: number
  name: string
  remark: string
  vars: string
  rows: CalcBookRow[]
  created_at?: string
  updated_at?: string
}

export interface CalcRule {
  id: number
  name: string
  category: string
  note: string
  builtin: boolean
  items: CalcRuleItem[]
}

export interface MaterialRule {
  id: number
  labor_category: string
  labor_name: string
  material_id: number
  material_name: string
  material_spec: string
  material_unit: string
  material_price: number
  factor: number
  loss_rate: number
  remark: string
}

export interface PriceItem {
  id: number
  kind: 'material' | 'labor'
  category: string
  name: string
  spec: string
  unit: string
  /** 包工包料·同行价 */
  price: number
  /** 包工包料·客户价 */
  client_price: number
  /** 包工·同行价 */
  price_only: number
  /** 包工·客户价 */
  client_price_only: number
  remark: string
  created_at: string
}

export interface WageSettlement {
  id: number
  project_id: number
  project_name: string
  worker_id: number
  worker_name: string
  period_start: string
  period_end: string
  days: number
  overtime_hours: number
  overtime_count: number
  hour_qty: number
  piece_qty: number
  amount: number
  remark: string
  created_at: string
}

export interface Material {
  id: number
  project_id: number
  project_name: string
  in_date: string
  name: string
  spec: string
  unit: string
  quantity: number
  unit_price: number
  amount: number
  supplier: string
  remark: string
  created_at: string
}

export interface Customer {
  id: number
  name: string
  category: string
  contact: string
  phone: string
  address: string
  remark: string
  settle_count: number
  open_count: number
  payable: number
  received: number
  outstanding: number
  open_payable: number
  open_received: number
  created_at: string
}

export interface QuotationItem {
  id?: number
  room: string
  name: string
  spec: string
  unit: string
  price_mode?: string
  calc_rule_id?: number
  size_rule_id?: number
  size_mats?: string
  quantity: number
  unit_price: number
  amount: number
  sort_order?: number
}

export interface Quotation {
  id: number
  project_id: number
  project_name: string
  room: string
  contract_type: string
  quote_type: string
  customer_id: number
  quote_no: string
  quote_date: string
  client: string
  title: string
  tax_rate: number
  subtotal: number
  tax_amount: number
  total: number
  remark: string
  completed: boolean
  abandoned?: boolean
  completed_at: string
  created_at: string
  items: QuotationItem[]
}

export interface SettlementItem {
  id?: number
  category: string
  room: string
  name: string
  spec: string
  unit: string
  price_mode?: string
  calc_rule_id?: number
  size_rule_id?: number
  size_mats?: string
  quantity: number
  unit_price: number
  amount: number
  sort_order?: number
}

export interface Settlement {
  id: number
  project_id: number
  project_name: string
  room: string
  customer_id: number
  customer_name: string
  settle_no: string
  settle_date: string
  period_start: string
  period_end: string
  payee: string
  contract_type: string
  title: string
  work_amount: number
  material_amount: number
  deduction: number
  payable: number
  received: number
  remark: string
  settled: boolean
  settled_at: string
  created_at: string
  items: SettlementItem[]
}

export interface Summary {
  project_count: number
  worker_count: number
  work_amount: number
  material_amount: number
  month_work: number
  month_material: number
}

const base = ''

async function request<T>(url: string, options: RequestInit = {}, redirectOn401 = true): Promise<T> {
  const res = await fetch(base + url, {
    credentials: 'same-origin',
    headers: { 'Content-Type': 'application/json' },
    ...options,
  })

  if (res.status === 401) {
    if (redirectOn401 && !location.pathname.startsWith('/login')) {
      location.href = '/login'
    }
    throw new Error('未登录或登录已过期')
  }

  const text = await res.text()
  const data = text ? JSON.parse(text) : null
  if (!res.ok) {
    throw new Error((data && data.error) || `请求失败 (${res.status})`)
  }
  return data as T
}

const get = <T>(url: string, redirectOn401 = true) => request<T>(url, {}, redirectOn401)
const post = <T>(url: string, body?: unknown) =>
  request<T>(url, { method: 'POST', body: JSON.stringify(body ?? {}) })
const put = <T>(url: string, body?: unknown) =>
  request<T>(url, { method: 'PUT', body: JSON.stringify(body ?? {}) })
const del = <T>(url: string) => request<T>(url, { method: 'DELETE' })

export const api = {
  login: (username: string, password: string) =>
    post<{ username: string }>('/api/login', { username, password }),
  logout: () => post<{ status: string }>('/api/logout'),
  me: () => get<{ username: string }>('/api/me', false),
  initStatus: () => get<{ first_time: boolean }>('/api/init-status', false),
  version: () => get<{ version: string; os: string; arch: string }>('/api/version'),
  changelog: () => get<{ version: string; content: string }>('/api/changelog'),
  updateCheck: (channel?: 'stable' | 'beta') =>
    get<{
      current: string
      latest: string
      has_update: boolean
      notes: string
      release_at: string
      source: string
      platform: string
      package: { url: string; size: number; sha256: string }
      channel?: string
    }>(`/api/update/check${channel === 'beta' ? '?channel=beta' : ''}`),
  updateApply: (channel?: 'stable' | 'beta') =>
    post<{ status: string; version: string; message: string }>(
      `/api/update/apply${channel === 'beta' ? '?channel=beta' : ''}`,
      {},
    ),
  changePassword: (old_password: string, new_password: string) =>
    post<{ status: string }>('/api/password', { old_password, new_password }),

  summary: () => get<Summary>('/api/summary'),

  projectWorklogWorkers: (id: number) =>
    get<{ id: number; name: string; internal_rate: number; external_rate: number; days: number; hours: number }[]>(
      `/api/projects/${id}/worklog-workers`,
    ),
  projects: (params: Record<string, string> = {}) => {
    const qs = new URLSearchParams(params).toString()
    return get<Project[]>(`/api/projects${qs ? `?${qs}` : ''}`)
  },
  createProject: (p: Partial<Project>) => post<Project>('/api/projects', p),
  updateProject: (id: number, p: Partial<Project>) => put<{ status: string }>(`/api/projects/${id}`, p),
  deleteProject: (id: number) => del<{ status: string }>(`/api/projects/${id}`),
  projectWorkerRates: (id: number) =>
    get<{ count: number; avg_internal: number; avg_external: number }>(`/api/projects/${id}/worker-rates`),

  workers: (q = '') => get<Worker[]>(`/api/workers${q ? `?q=${encodeURIComponent(q)}` : ''}`),
  createWorker: (w: Partial<Worker>) => post<Worker>('/api/workers', w),
  updateWorker: (id: number, w: Partial<Worker>) => put<{ status: string }>(`/api/workers/${id}`, w),
  deleteWorker: (id: number) => del<{ status: string }>(`/api/workers/${id}`),

  worklogs: (params: Record<string, string> = {}) => {
    const qs = new URLSearchParams(params).toString()
    return get<WorkLog[]>(`/api/worklogs${qs ? `?${qs}` : ''}`)
  },
  createWorkLog: (w: Partial<WorkLog>) => post<WorkLog>('/api/worklogs', w),
  batchWorkLogs: (payload: {
    project_id: number
    worker_ids: number[]
    dates: string[]
    mode: string
    day_type?: string
    quantity?: number
    hours?: number
    unit_price: number
    content: string
    remark?: string
  }) => post<{ created: number }>('/api/worklogs/batch', payload),
  settleWorkLog: (project_id: number, worker_id: number) =>
    post<WageSettlement>('/api/worklogs/settle', { project_id, worker_id }),
  settleWorkLogThrough: (project_id: number, worker_id: number, through: string) =>
    post<WageSettlement>('/api/worklogs/settle', { project_id, worker_id, through }),
  wageSettlements: (params: Record<string, string> = {}) => {
    const qs = new URLSearchParams(params).toString()
    return get<WageSettlement[]>(`/api/wage-settlements${qs ? `?${qs}` : ''}`)
  },
  groupedWorkLogs: (params: Record<string, string> = {}) => {
    const qs = new URLSearchParams(params).toString()
    return get<WorkLogGroup[]>(`/api/worklogs/grouped${qs ? `?${qs}` : ''}`)
  },
  updateWorkLog: (id: number, w: Partial<WorkLog>) => put<{ status: string }>(`/api/worklogs/${id}`, w),
  deleteWorkLog: (id: number) => del<{ status: string }>(`/api/worklogs/${id}`),

  priceCategories: (kind: string) =>
    get<PriceCategory[]>(`/api/price-categories?kind=${encodeURIComponent(kind)}`),
  createPriceCategory: (kind: string, name: string) =>
    post<{ id: number; kind: string; name: string }>('/api/price-categories', { kind, name }),
  renamePriceCategory: (id: number, name: string) =>
    put<{ status: string; kind: string; name: string }>(`/api/price-categories/${id}`, { name }),

  settings: () => get<Record<string, string>>('/api/settings'),
  saveSettings: (kv: Record<string, string>) => put<{ status: string }>('/api/settings', kv),

  materialLists: () => get<MaterialList[]>('/api/material-lists'),
  materialList: (id: number) => get<MaterialList>(`/api/material-lists/${id}`),
  deleteMaterialList: (id: number) => del<{ status: string }>(`/api/material-lists/${id}`),

  calcRooms: () => get<CalcRoom[]>('/api/calc-rooms'),
  createCalcRoom: (r: Partial<CalcRoom>) => post<CalcRoom>('/api/calc-rooms', r),
  deleteCalcRoom: (id: number) => del<{ status: string }>(`/api/calc-rooms/${id}`),

  calcTemplates: () => get<CalcTemplate[]>('/api/calc-templates'),
  createCalcTemplate: (t: Partial<CalcTemplate>) => post<CalcTemplate>('/api/calc-templates', t),
  deleteCalcTemplate: (id: number) => del<{ status: string }>(`/api/calc-templates/${id}`),
  importCalcTemplate: async (form: FormData) => {
    const res = await fetch(base + '/api/calc-templates/import', {
      method: 'POST',
      body: form,
      credentials: 'same-origin',
    })
    if (!res.ok) {
      let msg = '导入失败'
      try {
        const j = await res.json()
        msg = j.error || msg
      } catch {
        /* ignore */
      }
      throw new Error(msg)
    }
    return (await res.json()) as CalcTemplate
  },

  calcBooks: () => get<CalcBook[]>('/api/calc-books'),
  calcBook: (id: number) => get<CalcBook>(`/api/calc-books/${id}`),
  createCalcBook: (b: Partial<CalcBook>) => post<CalcBook>('/api/calc-books', b),
  saveCalcBook: (id: number, b: Partial<CalcBook>) => put<{ status: string }>(`/api/calc-books/${id}`, b),
  deleteCalcBook: (id: number) => del<{ status: string }>(`/api/calc-books/${id}`),
  calcBookXlsx: (id: number) => `/api/calc-books/${id}/xlsx`,

  calcRules: () => get<CalcRule[]>('/api/calc-rules'),
  createCalcRule: (r: Partial<CalcRule>) => post<{ status: string; id: number }>('/api/calc-rules', r),
  updateCalcRule: (id: number, r: Partial<CalcRule>) => put<{ status: string }>(`/api/calc-rules/${id}`, r),
  deleteCalcRule: (id: number) => del<{ status: string }>(`/api/calc-rules/${id}`),

  materialRules: (laborCategory = '', laborName = '') => {
    const qs = new URLSearchParams()
    if (laborCategory) qs.set('labor_category', laborCategory)
    if (laborName) qs.set('labor_name', laborName)
    const q = qs.toString()
    return get<MaterialRule[]>(`/api/material-rules${q ? `?${q}` : ''}`)
  },
  createMaterialRule: (r: Partial<MaterialRule>) => post<{ status: string }>('/api/material-rules', r),
  deleteMaterialRule: (id: number) => del<{ status: string }>(`/api/material-rules/${id}`),

  priceItems: (kind = '', q = '', category = '') => {
    const p = new URLSearchParams({ kind })
    if (q) p.set('q', q)
    if (category) p.set('category', category)
    return get<PriceItem[]>(`/api/price-items?${p.toString()}`)
  },
  createPriceItem: (x: Partial<PriceItem>) => post<PriceItem>('/api/price-items', x),
  updatePriceItem: (id: number, x: Partial<PriceItem>) => put<{ status: string }>(`/api/price-items/${id}`, x),
  deletePriceItem: (id: number) => del<{ status: string }>(`/api/price-items/${id}`),

  materials: (params: Record<string, string> = {}) => {
    const qs = new URLSearchParams(params).toString()
    return get<Material[]>(`/api/materials${qs ? `?${qs}` : ''}`)
  },
  createMaterial: (m: Partial<Material>) => post<Material>('/api/materials', m),
  updateMaterial: (id: number, m: Partial<Material>) => put<{ status: string }>(`/api/materials/${id}`, m),
  deleteMaterial: (id: number) => del<{ status: string }>(`/api/materials/${id}`),

  customers: () => get<Customer[]>('/api/customers'),
  createCustomer: (c: Partial<Customer>) => post<Customer>('/api/customers', c),
  updateCustomer: (id: number, c: Partial<Customer>) => put<Customer>(`/api/customers/${id}`, c),
  deleteCustomer: (id: number) => del<{ status: string }>(`/api/customers/${id}`),
  receivePayment: (id: number, amount: number, note = '') =>
    post<{ status: string; amount: number; allocations: { settle_no: string; amount: number }[]; outstanding: number }>(
      `/api/customers/${id}/receive`,
      { amount, note },
    ),
  customerPayments: (id: number) =>
    get<{ id: number; amount: number; note: string; paid_at: string }[]>(`/api/customers/${id}/payments`),

  quotations: (projectId?: number, completed?: 0 | 1) => {
    const qs = new URLSearchParams()
    if (projectId) qs.set('project_id', String(projectId))
    if (completed !== undefined) qs.set('completed', String(completed))
    const q = qs.toString()
    return get<Quotation[]>(`/api/quotations${q ? `?${q}` : ''}`)
  },
  completeQuotation: (id: number) => post<Quotation>(`/api/quotations/${id}/complete`, {}),
  abandonQuotation: (id: number, abandoned: boolean) =>
    post<Quotation>(`/api/quotations/${id}/abandon`, { abandoned }),
  acceptQuotation: (id: number) =>
    post<{
      status: string
      project_id: number
      project_name: string
      client: string
      materials?: { name: string; unit: string; qty: number; price: number; amount: number }[]
    }>(
      `/api/quotations/${id}/accept`,
      {},
    ),
  quotation: (id: number) => get<Quotation>(`/api/quotations/${id}`),
  quotationMaterials: (id: number) =>
    get<{
      quotation_id: number
      project_name: string
      client: string
      items: { name: string; unit: string; qty: number; price: number; amount: number }[]
    }>(`/api/quotations/${id}/materials`),
  createQuotation: (q: Partial<Quotation>) => post<Quotation>('/api/quotations', q),
  updateQuotation: (id: number, q: Partial<Quotation>) => put<{ status: string }>(`/api/quotations/${id}`, q),
  deleteQuotation: (id: number) => del<{ status: string }>(`/api/quotations/${id}`),

  settlements: (projectId?: number) =>
    get<Settlement[]>(`/api/settlements${projectId ? `?project_id=${projectId}` : ''}`),
  settlement: (id: number) => get<Settlement>(`/api/settlements/${id}`),
  dailySummary: (projectId: number, from = '', to = '') => {
    const p = new URLSearchParams({ project_id: String(projectId) })
    if (from) p.set('from', from)
    if (to) p.set('to', to)
    return get<{ date: string; workers: number; days: number }[]>(`/api/worklogs/daily?${p.toString()}`)
  },
  previewSettlement: (payload: { project_id: number; period_start: string; period_end: string; deduction: number }) =>
    post<{ items: SettlementItem[]; work_amount: number; material_amount: number; deduction: number; payable: number }>(
      '/api/settlements/preview',
      payload,
    ),
  createSettlement: (s: Partial<Settlement>) => post<Settlement>('/api/settlements', s),
  updateSettlement: (id: number, s: Partial<Settlement>) => put<Settlement>(`/api/settlements/${id}`, s),
  settleSettlement: (id: number) => post<Settlement>(`/api/settlements/${id}/settle`, {}),
  deleteSettlement: (id: number) => del<{ status: string }>(`/api/settlements/${id}`),
  updateSettlementReceived: (id: number, received: number, note = '') =>
    put<{ status: string; received: number }>(`/api/settlements/${id}/received`, { received, note }),
  updateSettlementPayment: (sid: number, pid: number, amount: number, note: string) =>
    put<{ status: string; delta: number }>(`/api/settlements/${sid}/payments/${pid}`, { amount, note }),
  deleteSettlementPayment: (sid: number, pid: number) =>
    del<{ status: string }>(`/api/settlements/${sid}/payments/${pid}`),
  settlementPayments: (id: number) =>
    get<{ id: number; amount: number; source: string; note: string; paid_at: string }[]>(
      `/api/settlements/${id}/payments`,
    ),
}

export function downloadUrl(path: string) {
  return base + path
}
