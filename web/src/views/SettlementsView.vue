<template>
  <div class="page">
    <div class="page-header">
      <div>
        <h2 class="page-title">结算单</h2>
        <div class="page-sub">对甲方结算：明细按报价单选，点工可按记工自动带工数</div>
      </div>
      <div style="display: flex; align-items: center; gap: 14px">
        <span class="form-tip" v-if="unsettledTotal > 0" style="margin: 0">
          未结合计：<b style="color: #f56c6c">¥ {{ money(unsettledTotal) }}</b>
        </span>
        <el-button type="primary" @click="openCreate">
          <el-icon><Plus /></el-icon>新建结算单
        </el-button>
      </div>
    </div>

    <div class="card">
      <template v-for="sec in settleSections" :key="sec.key">
      <div v-if="sec.groups.length" class="sec-head">
        <span>{{ sec.title }}</span>
        <el-tag size="small" :type="sec.key === 'done' ? 'info' : 'warning'" effect="plain">{{ sec.count }}</el-tag>
      </div>
      <div v-for="g in sec.groups" :key="sec.key + '|' + g.key" class="cust-group">
        <div class="cust-head" @click="toggleGroup(g.key)">
          <div class="cust-left">
            <el-icon class="cust-caret" :class="{ open: isGroupOpen(g.key) }"><ArrowRight /></el-icon>
            <b class="cust-name">{{ g.name }}</b>
            <el-tag size="small" effect="plain">{{ g.rows.length }} 笔</el-tag>
          </div>
          <div class="cust-right">
            <span v-if="g.unsettled > 0" class="cust-unsettled">未结 ¥{{ money(g.unsettled) }}</span>
            <span class="form-tip">合计 ¥{{ money(g.total) }}</span>
          </div>
        </div>
        <div v-show="isGroupOpen(g.key)" v-loading="loading">
      <div v-if="isMobile" class="m-list" v-loading="loading">
            <div v-for="row in g.rows" :key="row.id" class="m-card">
              <div class="m-card-head">
                <span class="m-card-title">{{ row.project_name || '未命名项目' }}</span>
                <el-tag size="small" :type="row.settled ? 'success' : 'info'" effect="plain">
                  {{ row.settled ? '已结' : '未结' }}
                </el-tag>
              </div>
              <div class="m-card-row"><span>编号</span><b>{{ row.settle_no }}</b></div>
              <div class="m-card-row" v-if="row.customer_name"><span>客户</span><b>{{ row.customer_name }}</b></div>
              <div class="m-card-row"><span>承包方式</span><b>{{ row.contract_type || '包工包料' }}</b></div>
              <div class="m-card-row"><span>期间</span><b>{{ row.period_start || '-' }} ~ {{ row.period_end || '-' }}</b></div>
              <div class="m-card-row"><span>应付</span><b class="money">¥ {{ money(row.payable) }}</b></div>
              <div class="m-card-row">
                <span>已收</span>
                <b class="money" :style="{ color: row.received < row.payable ? '#e6a23c' : '#67c23a' }">
                  ¥ {{ money(row.received) }}
                </b>
              </div>
              <div class="m-card-row" v-if="unsettledOf(row) > 0">
                <span>未结款</span><b class="money" style="color: #f56c6c">¥ {{ money(unsettledOf(row)) }}</b>
              </div>
              <div class="m-card-row" v-else>
                <span>未结款</span><b class="form-tip">已结清</b>
              </div>
              <div class="m-card-actions">
                <el-button size="small" @click="openView(row)">查看</el-button>
                <el-button size="small" :disabled="!!row.settled" @click="openEdit(row)">编辑</el-button>
                <el-button size="small" type="warning" plain :disabled="!!row.settled" @click="openReceived(row)">已收</el-button>
                <el-button size="small" type="primary" plain :disabled="!!row.settled" @click="settle(row)">
                  {{ row.settled ? '已结' : '标记已结' }}
                </el-button>
                <el-button size="small" type="success" plain @click="exportExcel(row)">导出</el-button>
                <el-button size="small" type="danger" plain @click="remove(row)">删除</el-button>
              </div>
            </div>
            <div v-if="!g.rows.length" class="m-empty">还没有结算单</div>
          </div>


          <el-table v-else :data="g.rows" v-loading="loading" empty-text="还没有结算单">
            <el-table-column prop="settle_no" label="结算编号" width="150" />
            <el-table-column prop="project_name" label="项目" min-width="170" show-overflow-tooltip />
            <el-table-column prop="customer_name" label="客户" width="130" show-overflow-tooltip />
            <el-table-column label="承包方式" width="110" align="center">
              <template #default="{ row }">
                <el-tag size="small" effect="plain">{{ row.contract_type || '包工包料' }}</el-tag>
              </template>
            </el-table-column>
            <el-table-column label="结算期间" width="195">
              <template #default="{ row }">{{ row.period_start || '-' }} 至 {{ row.period_end || '-' }}</template>
            </el-table-column>
            <el-table-column label="应付金额" width="120" align="right">
              <template #default="{ row }"><span class="money">{{ money(row.payable) }}</span></template>
            </el-table-column>
            <el-table-column label="已收金额" width="120" align="right">
              <template #default="{ row }">
                <span class="money" :style="{ color: row.received < row.payable ? '#e6a23c' : '' }">
                  {{ money(row.received) }}
                </span>
              </template>
            </el-table-column>
            <el-table-column label="未结款" width="120" align="right">
              <template #default="{ row }">
                <span v-if="unsettledOf(row) > 0" class="money" style="color: #f56c6c">{{ money(unsettledOf(row)) }}</span>
                <span v-else class="form-tip">已结清</span>
              </template>
            </el-table-column>
            <el-table-column label="状态" width="86" align="center">
              <template #default="{ row }">
                <el-tag size="small" :type="row.settled ? 'success' : 'info'" effect="plain">
                  {{ row.settled ? '已结' : '未结' }}
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column label="操作" width="400" align="right">
              <template #default="{ row }">
                <el-button link type="primary" @click="openView(row)">查看</el-button>
                <el-button link type="primary" :disabled="!!row.settled" @click="openEdit(row)">编辑</el-button>
                <el-button link :type="row.settled ? 'info' : 'warning'" :disabled="!!row.settled" @click="settle(row)">
                  {{ row.settled ? '已结' : '已结' }}
                </el-button>
                <el-button link type="warning" :disabled="!!row.settled" @click="openReceived(row)">已收</el-button>
                <el-button link type="success" @click="exportExcel(row)">导出 Excel</el-button>
                <el-button link type="danger" @click="remove(row)">删除</el-button>
              </template>
            </el-table-column>
          </el-table>

        </div>
      </div>
      </template>
      <div v-if="!list.length" class="m-empty">还没有结算单</div>
    </div>

    <PricePicker
      v-model="pickerOpen"
      :material-prices="materialPrices"
      :labor-prices="laborPrices"
      :projects="projects"
      :worker-rate="(w: any) => (priceBase === 'external' ? w.external_rate : w.internal_rate)"
      @add="onPicked"
      @manual="addItem"
      @update:model-value="(v: boolean) => { if (!v) replaceIndex = -1 }"
    />

    <el-dialog v-model="dialog" :title="editingId ? '编辑结算单' : '新建结算单'" width="960px" top="5vh">
      <el-form :model="form" label-width="90px">
        <el-form-item label="结算方式">
          <el-radio-group v-model="sourceMode" @change="onSourceModeChange">
            <el-radio-button value="manual">手工填写</el-radio-button>
            <el-radio-button value="quotation">按报价单</el-radio-button>
          </el-radio-group>
          <el-select
            v-if="sourceMode === 'quotation'"
            v-model="quotationId"
            placeholder="选择报价单（已完成的不显示）"
            filterable
            style="width: 320px; margin-left: 12px"
            @change="onQuotationChange"
          >
            <el-option
              v-for="q in availableQuotations"
              :key="q.id"
              :label="`${q.quote_no || q.id} · ${q.project_name || '未命名'} · ¥${money(q.total)}`"
              :value="q.id"
            />
          </el-select>
          <span v-if="sourceMode === 'quotation' && !availableQuotations.length" class="form-tip" style="margin-left: 10px">
            没有可用于结算的报价单
          </span>
        </el-form-item>

        <el-row :gutter="12">
          <el-col :span="12">
            <el-form-item label="项目">
              <el-radio-group v-model="projectMode" @change="onProjectModeChange">
                <el-radio-button value="existing">已有项目</el-radio-button>
                <el-radio-button value="custom">自定义</el-radio-button>
              </el-radio-group>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="承包方式">
              <el-radio-group v-model="form.contract_type" @change="onContractTypeChange">
                <el-radio-button value="包工包料">包工包料</el-radio-button>
                <el-radio-button value="包工">包工</el-radio-button>
                <el-radio-button value="点工">点工</el-radio-button>
              </el-radio-group>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item v-if="projectMode === 'existing'" label="选择项目" required>
              <el-select v-model="form.project_id" style="width: 100%" placeholder="选择工地" @change="onProjectChange">
                <el-option v-for="p in projects" :key="p.id" :label="p.name" :value="p.id" />
              </el-select>
            </el-form-item>
            <el-form-item v-else label="项目名称" required>
              <el-input v-model="form.project_name" placeholder="自定义项目名称" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="客户">
              <el-select
                v-model="customerPick"
                filterable
                clearable
                allow-create
                default-first-option
                placeholder="选择客户，或直接输入名称"
                style="width: 100%"
                @change="onCustomerChange"
              >
                <el-option v-for="c in customerOptions" :key="c.id" :label="c.name" :value="c.name" />
              </el-select>
              <div v-if="customerOutstanding > 0" class="bal-tip">
                <el-checkbox v-model="carryBalance" @change="onCarryBalanceChange">
                  带入客户历史结余（{{ customerUnsettled.length }} 张未结 ¥{{ money(customerOutstanding) }}）
                </el-checkbox>
              </div>
              <div v-else-if="customerPick" class="bal-tip muted">该客户没有未结余款</div>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="结算期间">
              <el-date-picker
                v-model="period"
                type="daterange"
                value-format="YYYY-MM-DD"
                start-placeholder="开始"
                end-placeholder="结束"
                style="width: 100%"
                @change="onPeriodChange"
              />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="扣款">
              <el-input-number v-model="form.deduction" :min="0" :precision="2" style="width: 100%" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="结算编号">
              <el-input v-model="form.settle_no" placeholder="自动生成" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="结算日期">
              <el-date-picker v-model="form.settle_date" type="date" value-format="YYYY-MM-DD" style="width: 100%" />
            </el-form-item>
          </el-col>
        </el-row>

        <div class="page-header" style="margin: 6px 0 10px">
          <strong style="font-size: 14px">结算明细</strong>
          <div style="display: flex; gap: 8px; align-items: center">
            <el-radio-group v-model="priceBase" size="small" @change="onPriceBaseChange">
              <el-radio-button value="external">对外单价</el-radio-button>
              <el-radio-button value="internal">内部单价</el-radio-button>
            </el-radio-group>
            <template v-if="form.contract_type === '点工'">
              <span class="form-tip">点工单价</span>
              <el-input-number v-model="dayRate" :min="0" :precision="2" size="small" style="width: 110px" />
              <el-button size="small" :disabled="projectMode !== 'existing' || !form.project_id" @click="fillDayTotal">
                按记工汇总
              </el-button>
              <el-button size="small" :disabled="projectMode !== 'existing' || !form.project_id" @click="fillDayDetail">
                按日期明细
              </el-button>
            </template>
            <el-button size="small" type="primary" plain @click="pickerOpen = true">
              <el-icon><Plus /></el-icon>添加一行
            </el-button>
            <el-button size="small" @click="addItem">手写一行</el-button>
          </div>
        </div>

        <!-- 手机端：逐条卡片编辑 -->
        <div v-if="isMobile" class="m-list item-cards">
          <div class="m-card item-card" v-for="(row, i) in form.items" :key="i">
            <div class="item-head">
              <span class="item-no">#{{ i + 1 }}</span>
              <el-button link type="danger" @click="form.items.splice(i, 1)">
                <el-icon><Delete /></el-icon>删除
              </el-button>
            </div>
            <div class="item-field">
              <label>名称</label>
              <div class="item-name-row">
                <el-input v-model="row.name" size="small" placeholder="名称（如：工时）" />
                <el-button v-if="form.contract_type !== '点工'" size="small" @click="openPickerFor(i)">
                  选价格
                </el-button>
              </div>
            </div>
            <div class="item-grid2">
              <div class="item-field">
                <label>备注</label>
                <el-input v-model="row.room" size="small" placeholder="客厅" />
              </div>
              <div class="item-field">
                <label>单位</label>
                <el-input v-model="row.unit" size="small" placeholder="㎡" />
              </div>
              <div class="item-field">
                <label>数量</label>
                <el-input-number v-model="row.quantity" size="small" :min="0" :precision="3" :controls="false" style="width: 100%" />
              </div>
              <div class="item-field">
                <label>单价</label>
                <el-input-number v-model="row.unit_price" size="small" :min="0" :precision="2" :controls="false" style="width: 100%" />
              </div>
            </div>
            <div class="item-grid2">
              <div class="item-field">
                <label>尺寸</label>
                <el-input v-model="row.size" size="small" placeholder="5*6 或 5+6" @change="onSizeChange(row)" />
              </div>
              <div class="item-field">
                <label>金额</label>
                <span class="money pos item-amount">¥ {{ money(row.quantity * row.unit_price) }}</span>
              </div>
            </div>
          </div>
          <div v-if="!form.items.length" class="m-empty">点工可自动带出，其它承包方式从施工价格选择</div>
        </div>

        <div v-else class="items-scroll">
          <el-table :data="form.items" size="small" border empty-text="点工可自动带出，其它承包方式从施工价格选择">
          <el-table-column label="序号" width="52" align="center">
            <template #default="{ $index }">{{ $index + 1 }}</template>
          </el-table-column>
          <el-table-column label="备注" width="95">
            <template #default="{ row }">
              <el-input v-model="row.room" size="small" placeholder="客厅" />
            </template>
          </el-table-column>
          <el-table-column label="名称" min-width="220">
            <template #default="{ row }">
              <el-cascader
                v-if="form.contract_type !== '点工' && row.path && row.path.length"
                v-model="row.path"
                :options="cascaderOptions"
                :props="{ expandTrigger: 'hover' }"
                :show-all-levels="false"
                size="small"
                clearable
                filterable
                style="width: 100%"
                placeholder="选择分类 / 条目"
                @change="(val: any) => onPickItem(row, val)"
              />
              <el-input v-else v-model="row.name" size="small" placeholder="名称（如：工时）" />
            </template>
          </el-table-column>
          <el-table-column label="尺寸" width="140">
            <template #default="{ row }">
              <el-input v-model="row.size" size="small" placeholder="5*6 或 5+6" @change="onSizeChange(row)" />
            </template>
          </el-table-column>
          <el-table-column label="单位" width="80">
            <template #default="{ row }">
              <el-input v-model="row.unit" size="small" placeholder="㎡" />
            </template>
          </el-table-column>
          <el-table-column label="数量" width="100">
            <template #default="{ row }">
              <el-input-number v-model="row.quantity" size="small" :min="0" :precision="3" :controls="false" style="width: 100%" />
            </template>
          </el-table-column>
          <el-table-column label="单价(元)" width="110">
            <template #default="{ row }">
              <el-input-number v-model="row.unit_price" size="small" :min="0" :precision="2" :controls="false" style="width: 100%" />
            </template>
          </el-table-column>
          <el-table-column label="金额(元)" width="110" align="right">
            <template #default="{ row }">
              <span class="money">{{ money(row.quantity * row.unit_price) }}</span>
            </template>
          </el-table-column>
          <el-table-column label="" width="48" align="center">
            <template #default="{ $index }">
              <el-button link type="danger" @click="form.items.splice($index, 1)">
                <el-icon><Delete /></el-icon>
              </el-button>
            </template>
          </el-table-column>
        </el-table>
        </div>

        <div class="table-footer">
          <span>明细合计：<span class="money">¥ {{ money(subtotal) }}</span></span>
          <span>扣款：<span class="money">¥ {{ money(form.deduction || 0) }}</span></span>
          <span>应付：<span class="money pos" style="font-size: 16px">¥ {{ money(payable) }}</span></span>
        </div>

        <el-form-item label="备注" style="margin-top: 10px">
          <el-input v-model="form.remark" type="textarea" :rows="2" />
        </el-form-item>
      </el-form>

      <template #footer>
        <el-button @click="dialog = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="save">保存</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="logEditDialog" title="修改已收记录" width="420px" append-to-body>
      <el-form label-width="80px">
        <el-form-item label="金额">
          <el-input-number v-model="logEditAmount" :precision="2" style="width: 100%" />
        </el-form-item>
        <el-form-item label="备注">
          <el-input v-model="logEditNote" />
        </el-form-item>
      </el-form>
      <div class="form-tip">改金额会同步调整这张结算单的已收金额（按差额）。</div>
      <template #footer>
        <el-button @click="logEditDialog = false">取消</el-button>
        <el-button type="primary" :loading="logSaving" @click="saveEditLog">保存</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="receivedDialog" :title="settleAfterReceived ? '登记已收并结清' : '登记已收金额'" width="420px">
      <el-alert
        v-if="settleAfterReceived"
        type="info"
        :closable="false"
        show-icon
        title="这张结算单还没登记已收，保存后会自动标记为已结"
        style="margin-bottom: 12px"
      />
      <el-form label-width="90px">
        <el-form-item label="应付金额">
          <span class="money">¥ {{ money(receivedRow?.payable) }}</span>
        </el-form-item>
        <el-form-item label="当前已收">
          <span class="money pos">¥ {{ money(receivedCurrent) }}</span>
        </el-form-item>
        <el-form-item label="本次收款">
          <el-input-number v-model="receivedValue" :precision="2" :step="100" style="width: 100%" />
        </el-form-item>
        <el-form-item label="">
          <span class="form-tip">
            每次填多少就加多少（可填负数冲减），累计后会显示在下面记录里
          </span>
        </el-form-item>
        <el-form-item label="备注">
          <el-input v-model="receivedNote" placeholder="如：现金 / 微信 / 补差额" />
        </el-form-item>
      </el-form>
      <el-divider content-position="left">已收记录</el-divider>
      <el-table :data="paymentLogs" size="small" border max-height="220" empty-text="还没有已收记录">
        <el-table-column prop="paid_at" label="时间" width="160" />
        <el-table-column label="金额" width="110" align="right">
          <template #default="{ row }">
            <span class="money" :class="row.amount < 0 ? 'warn' : 'pos'">{{ money(row.amount) }}</span>
          </template>
        </el-table-column>
        <el-table-column label="来源" width="90" align="center">
          <template #default="{ row }">
            <el-tag size="small" effect="plain">{{ sourceLabel(row.source) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="note" label="备注" show-overflow-tooltip />
        <el-table-column label="操作" width="110" align="right">
          <template #default="{ row }">
            <el-button link type="primary" :disabled="!!receivedRow?.settled" @click="openEditLog(row)">编辑</el-button>
            <el-button link type="danger" :disabled="!!receivedRow?.settled" @click="removeLog(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
      <template #footer>
        <el-button @click="receivedDialog = false">取消</el-button>
        <el-button type="primary" :loading="receivedSaving" @click="saveReceived">保存</el-button>
      </template>
    </el-dialog>

    <el-dialog
      v-model="viewDialog"
      :title="'结算单 · ' + (viewRow?.settle_no || '')"
      :width="isMobile ? '94%' : '760px'"
    >
      <!-- 手机端：信息竖排 + 明细卡片 -->
      <template v-if="isMobile">
        <div class="view-meta">
          <div class="view-meta-row"><span>项目</span><b>{{ viewRow?.project_name || '—' }}</b></div>
          <div class="view-meta-row"><span>客户</span><b>{{ viewRow?.customer_name || viewRow?.payee || '—' }}</b></div>
          <div class="view-meta-row"><span>承包方式</span><b>{{ viewRow?.contract_type || '包工包料' }}</b></div>
          <div class="view-meta-row"><span>期间</span><b>{{ viewRow?.period_start || '-' }} 至 {{ viewRow?.period_end || '-' }}</b></div>
          <div class="view-meta-row"><span>结算日期</span><b>{{ viewRow?.settle_date }}</b></div>
          <div class="view-meta-row"><span>扣款</span><b>¥ {{ money(viewRow?.deduction) }}</b></div>
          <div class="view-meta-row">
            <span>应付</span><b class="money pos">¥ {{ money(viewRow?.payable) }}</b>
          </div>
          <div class="view-meta-row">
            <span>已收</span><b class="money">¥ {{ money(viewRow?.received) }}</b>
          </div>
        </div>

        <div class="view-items">
          <div class="view-item" v-for="(it, i) in viewRow?.items || []" :key="i">
            <div class="view-item-main">
              <span class="view-item-name">
                <em v-if="it.room" class="view-room">{{ it.room }}</em>{{ it.name }}
              </span>
              <b class="money pos">¥ {{ money(it.amount) }}</b>
            </div>
            <div class="view-item-sub">
              <template v-if="it.spec">{{ it.spec }} · </template>{{ it.quantity }} {{ it.unit }} × ¥ {{ money(it.unit_price) }}
            </div>
          </div>
          <div v-if="!(viewRow?.items || []).length" class="m-empty">没有明细</div>
        </div>
      </template>

      <!-- 桌面端 -->
      <template v-else>
        <el-descriptions :column="2" border size="small">
          <el-descriptions-item label="项目">{{ viewRow?.project_name }}</el-descriptions-item>
          <el-descriptions-item label="承包方式">{{ viewRow?.contract_type || '包工包料' }}</el-descriptions-item>
          <el-descriptions-item label="期间">
            {{ viewRow?.period_start || '-' }} 至 {{ viewRow?.period_end || '-' }}
          </el-descriptions-item>
          <el-descriptions-item label="结算日期">{{ viewRow?.settle_date }}</el-descriptions-item>
          <el-descriptions-item label="客户">{{ viewRow?.customer_name || viewRow?.payee || '-' }}</el-descriptions-item>
          <el-descriptions-item label="扣款">¥ {{ money(viewRow?.deduction) }}</el-descriptions-item>
          <el-descriptions-item label="应付金额">
            <span class="money pos">¥ {{ money(viewRow?.payable) }}</span>
          </el-descriptions-item>
          <el-descriptions-item label="已收金额">
            <span class="money">¥ {{ money(viewRow?.received) }}</span>
          </el-descriptions-item>
        </el-descriptions>
        <el-table :data="viewRow?.items ?? []" size="small" border style="margin-top: 12px" max-height="320">
          <el-table-column prop="room" label="房间" width="90" show-overflow-tooltip />
          <el-table-column prop="name" label="名称" min-width="200" show-overflow-tooltip />
          <el-table-column prop="spec" label="尺寸" width="120" show-overflow-tooltip />
          <el-table-column prop="unit" label="单位" width="70" align="center" />
          <el-table-column prop="quantity" label="数量" width="100" align="right" />
          <el-table-column label="单价" width="110" align="right">
            <template #default="{ row }">{{ money(row.unit_price) }}</template>
          </el-table-column>
          <el-table-column label="金额" width="120" align="right">
            <template #default="{ row }"><span class="money">{{ money(row.amount) }}</span></template>
          </el-table-column>
        </el-table>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { api, type Customer, type PriceItem, type Project, type Quotation, type Settlement } from '../api'
import { money, monthStart, today } from '../utils/format'
import PricePicker, { type PickedRow } from '../components/PricePicker.vue'
import { useIsMobile } from '../composables/useIsMobile'

/** 未结款：未结清的单据 = 应付 − 已收 */
function unsettledOf(row: Settlement) {
  if (row.settled) return 0
  return Math.max(0, Number(row.payable || 0) - Number(row.received || 0))
}

const unsettledTotal = computed(() =>
  Number(list.value.reduce((sum, r) => sum + unsettledOf(r), 0).toFixed(2)),
)

// ---- 按客户折叠：未结清 / 已结清 两段 ----
const openGroups = ref<Record<string, boolean>>({})

function toggleGroup(key: string) {
  openGroups.value[key] = !isGroupOpen(key)
}

function isGroupOpen(key: string) {
  const v = openGroups.value[key]
  if (v !== undefined) return v
  const g = allGroups.value.find((x) => x.key === key)
  return !!g && g.unsettled > 0
}

function buildSettleGroups(rows: Settlement[]) {
  const map = new Map<string, Settlement[]>()
  for (const r of rows) {
    const name = (r.customer_name || r.payee || '').trim() || '未指定客户'
    if (!map.has(name)) map.set(name, [])
    map.get(name)!.push(r)
  }
  return [...map.entries()]
    .map(([name, list2]) => {
      const sorted = list2.slice().sort((a, b) => (b.settle_date || '').localeCompare(a.settle_date || '') || b.id - a.id)
      let unsettled = 0
      let total = 0
      for (const r of sorted) {
        unsettled += unsettledOf(r)
        total += Number(r.payable || 0)
      }
      return {
        key: name,
        name,
        rows: sorted,
        unsettled: Number(unsettled.toFixed(2)),
        total: Number(total.toFixed(2)),
      }
    })
    .sort((a, b) => {
      if (a.name === '未指定客户') return 1
      if (b.name === '未指定客户') return -1
      return a.name.localeCompare(b.name)
    })
}

const allGroups = computed(() => buildSettleGroups(list.value))

const settleSections = computed(() => {
  const open = list.value.filter((r) => !r.settled)
  const done = list.value.filter((r) => r.settled)
  const doneGroups = buildSettleGroups(done)
  for (const g of doneGroups) g.key = 'done|' + g.key
  for (const g of buildSettleGroups(open)) {
    if (openGroups.value[g.key] === undefined) openGroups.value[g.key] = true
  }
  return [
    { key: 'todo', title: '未结清', count: open.length, groups: buildSettleGroups(open) },
    { key: 'done', title: '已结清', count: done.length, groups: doneGroups },
  ]
})


const isMobile = useIsMobile()

interface Row {
  room: string
  name: string
  size: string
  unit: string
  mode: string
  path: string[]
  quantity: number
  unit_price: number
  total?: boolean // 点工「总工数」行：唯一带价的行
  carry?: boolean // 带入的历史未结行
}

const list = ref<Settlement[]>([])
const projects = ref<Project[]>([])
const materialPrices = ref<PriceItem[]>([])
const laborPrices = ref<PriceItem[]>([])
const loading = ref(false)
const saving = ref(false)
const dialog = ref(false)
const viewDialog = ref(false)
const viewRow = ref<Settlement | null>(null)
const editingId = ref<number | null>(null)
// 结算方式：手工 / 按报价单
const pickerOpen = ref(false)
const customerOptions = ref<Customer[]>([])
const workers = ref<{ id: number; name: string; internal_rate: number; external_rate: number }[]>([])
const customerPick = ref('')
const carryBalance = ref(false)
// 当前客户未结完的结算单（未结 = 应付 - 已收，排除正在编辑的这张）
const customerUnsettled = computed(() => {
  const name = (customerPick.value || '').trim()
  if (!name) return []
  return list.value.filter(
    (r) =>
      !r.settled &&
      (r.customer_name || r.payee || '').trim() === name &&
      r.id !== editingId.value &&
      unsettledOf(r) > 0,
  )
})
const customerOutstanding = computed(() =>
  Number(customerUnsettled.value.reduce((s, r) => s + unsettledOf(r), 0).toFixed(2)),
)

/** 勾选/取消「带入客户历史结余」：按未结单逐张带入（单名 + 未结金额） */
function onCarryBalanceChange(v: any) {
  const on = !!v
  form.items = form.items.filter((r) => !r.carry)
  if (!on) return
  const rows = customerUnsettled.value
  if (!rows.length) {
    carryBalance.value = false
    ElMessage.warning('该客户没有未结完的单子')
    return
  }
  const added: Row[] = rows.map((r) => {
    const row = emptyRow()
    row.name = (r.project_name || r.settle_no || `结算单#${r.id}`).trim()
    row.unit = '项'
    row.quantity = 1
    row.unit_price = Number(unsettledOf(r).toFixed(2))
    row.mode = ''
    row.path = []
    row.room = r.settle_date || ''
    row.carry = true
    return row
  })
  form.items.unshift(...added)
}

const sourceMode = ref<'manual' | 'quotation'>('manual')
const quotationId = ref<number | undefined>(undefined)
const availableQuotations = ref<Quotation[]>([])
const projectMode = ref<'existing' | 'custom'>('existing')
const dayRate = ref(0)
const priceBase = ref<'external' | 'internal'>('external')
const avgInternal = ref(0)
const avgExternal = ref(0)
const ratesFor = ref(0)
const period = ref<[string, string] | null>([monthStart(), today()])

const form = reactive<Partial<Settlement> & { items: Row[] }>({
  project_id: undefined,
  project_name: '',
  contract_type: '包工包料',
  settle_no: '',
  settle_date: today(),
  period_start: monthStart(),
  period_end: today(),
  payee: '',
  deduction: 0,
  remark: '',
  items: [],
})

// 三套价目：材料 / 包工包料 / 包工；第一级在级联里显示，名称只记「分类/条目」
const priceSources = computed(() => [
  { key: 'material', label: '材料', items: materialPrices.value },
  { key: 'labor', label: '施工', items: laborPrices.value },
])

function priceFor(p: PriceItem, mode: string): number {
  if (mode === 'material') return p.price
  const ext = priceBase.value === 'external'
  if (mode === 'only') return ext ? p.client_price_only || p.price_only || 0 : p.price_only || 0
  return ext ? p.client_price || p.price : p.price
}

interface CascadeNode {
  value: string
  label: string
  children?: CascadeNode[]
}

function catChildren(items: PriceItem[]): CascadeNode[] {
  const map = new Map<string, CascadeNode[]>()
  for (const p of items) {
    const cat = p.category || '未分类'
    if (!map.has(cat)) map.set(cat, [])
    // 只显示最后两级：分类 / 条目
    map.get(cat)!.push({
      value: p.name,
      label: `${cat} / ${p.name}${p.spec ? '（' + p.spec + '）' : ''}`,
    })
  }
  return [...map.entries()].map(([cat, children]) => ({ value: cat, label: cat, children }))
}

const cascaderOptions = computed<CascadeNode[]>(() => [
  { value: 'material', label: '材料', children: catChildren(materialPrices.value) },
  {
    value: 'labor',
    label: '施工',
    children: [
      { value: 'all', label: '包工包料', children: catChildren(laborPrices.value) },
      { value: 'only', label: '包工', children: catChildren(laborPrices.value) },
    ],
  },
])

const subtotal = computed(() =>
  Number(form.items.reduce((s, it) => s + Number(it.quantity || 0) * Number(it.unit_price || 0), 0).toFixed(2)),
)
const payable = computed(() => Number((subtotal.value - Number(form.deduction || 0)).toFixed(2)))

function emptyRow(): Row {
  return { room: '', name: '', size: '', unit: '', mode: '', path: [], quantity: 1, unit_price: 0 }
}

// 尺寸算式：5*6=30、5+6=11，结果直接填数量
function parseSize(input: string): number | null {
  if (!input) return null
  const expr = input.replace(/×/g, '*').replace(/÷/g, '/').replace(/\s+/g, '')
  if (!/^[0-9.+\-*/()]+$/.test(expr)) return null
  if (/[+\-*/.]$/.test(expr)) return null
  try {
    const v = Function('"use strict";return (' + expr + ')')()
    if (typeof v === 'number' && isFinite(v) && v > 0) return Math.round(v * 1000) / 1000
  } catch {
    /* ignore */
  }
  return null
}

function onSizeChange(row: Row) {
  const v = parseSize(row.size)
  if (v !== null) {
    row.quantity = v
    ElMessage.success(`尺寸计算：${row.size} = ${v}`)
  }
}

function onPickItem(row: Row, val: string[] | null) {
  if (!val || val.length < 2) {
    row.name = ''
    row.mode = ''
    return
  }
  if (val[0] === 'material') {
    if (val.length < 3) return
    const [, cat, name] = val
    const p = materialPrices.value.find((x) => (x.category || '未分类') === cat && x.name === name)
    if (!p) return
    row.name = `${cat}/${p.name}`
    row.unit = p.unit
    row.mode = 'material'
    row.unit_price = priceFor(p, 'material')
    return
  }
  if (val.length < 4) return
  const [, mode, cat, name] = val
  const p = laborPrices.value.find((x) => (x.category || '未分类') === cat && x.name === name)
  if (!p) return
  row.name = `${cat}/${p.name}`
  row.unit = p.unit
  row.mode = mode
  row.unit_price = priceFor(p, mode)
}

async function loadRates(id: number) {
  if (!id || ratesFor.value === id) return
  try {
    const rates = await api.projectWorkerRates(id)
    avgInternal.value = rates.avg_internal
    avgExternal.value = rates.avg_external
  } catch {
    avgInternal.value = 0
    avgExternal.value = 0
  }
  ratesFor.value = id
}

async function onProjectChange(id: number) {
  const p = projects.value.find((x) => x.id === id)
  if (!p) return
  // 清掉上一个工地的客户、明细等，再按新工地填
  clearAllContent(true)

  // 期间：项目开工日期 → 今天（没填开工日期则用本月 1 号）
  const start = p.first_work_date || p.start_date || monthStart()
  form.period_start = start
  form.period_end = today()
  period.value = [start, today()]

  // 客户：优先项目绑定的客户档案，其次项目里填的客户名
  const custName = (p.customer_name || p.client || '').trim()
  if (custName) {
    customerPick.value = custName
    form.payee = custName
    const hit = customerOptions.value.find((c) => c.name === custName)
    form.customer_id = hit ? hit.id : p.customer_id || 0
  }

  // 承包方式跟项目走，但点工单价要用工人均价，先拉数据
  await loadRates(id)
  if (p.contract_type) form.contract_type = p.contract_type
  applyDayRate()
  if (form.contract_type === '点工' && dayRate.value === 0) {
    ElMessage.info('该项目暂无记工工人，点工单价请手动填写')
  }
}

function applyDayRate() {
  if (form.contract_type !== '点工') return
  dayRate.value = priceBase.value === 'external' ? avgExternal.value : avgInternal.value
}

function onPriceBaseChange() {
  if (form.contract_type === '点工') {
    applyDayRate()
    // 只有「总工数 / 点工合计」行带价，明细行保持 0
    for (const it of form.items) {
      if (it.total) it.unit_price = dayRate.value
    }
    return
  }
  // 包工 / 包工包料 / 材料：按新口径重算已选条目
  for (const it of form.items) {
    if (!it.mode || !it.path || it.path.length < 3) continue
    if (it.mode === 'material') {
      const p = materialPrices.value.find((x) => (x.category || '未分类') === it.path[1] && x.name === it.path[2])
      if (p) it.unit_price = priceFor(p, 'material')
      continue
    }
    const p = laborPrices.value.find((x) => (x.category || '未分类') === it.path[2] && x.name === it.path[3])
    if (p) it.unit_price = priceFor(p, it.mode)
  }
}

async function onContractTypeChange() {
  if (form.contract_type !== '点工') return
  if (projectMode.value === 'existing' && form.project_id) {
    await loadRates(form.project_id)
  }
  applyDayRate()
}

function onPeriodChange(v: [string, string] | null) {
  form.period_start = v?.[0] ?? ''
  form.period_end = v?.[1] ?? ''
}

function genNo(): string {
  const d = new Date()
  const p = (x: number) => String(x).padStart(2, '0')
  return `JS${d.getFullYear()}${p(d.getMonth() + 1)}${p(d.getDate())}-${p(d.getHours())}${p(d.getMinutes())}`
}

// 点工：按记工汇总成一行
async function fillDayTotal() {
  if (!form.project_id) return
  try {
    const rows = await api.dailySummary(form.project_id, form.period_start, form.period_end)
    if (!rows.length) {
      ElMessage.info('该期间没有按天记工记录')
      return
    }
    const days = rows.reduce((s, r) => s + r.days, 0)
    const workers = Math.max(...rows.map((r) => r.workers))
    form.items = [
      {
        room: '',
        name: `点工合计（${workers} 人 / ${rows.length} 天）`,
        size: '',
        unit: '天',
        mode: '',
        path: [],
        quantity: Number(days.toFixed(2)),
        unit_price: dayRate.value,
        total: true,
      },
    ]
    ElMessage.success(`已汇总 ${days} 个工`)
  } catch (e: any) {
    ElMessage.error(e.message)
  }
}

// 点工：按日期逐条明细
async function fillDayDetail() {
  if (!form.project_id) return
  try {
    const rows = await api.dailySummary(form.project_id, form.period_start, form.period_end)
    if (!rows.length) {
      ElMessage.info('该期间没有按天记工记录')
      return
    }
    const total = Number(rows.reduce((s, r) => s + r.days, 0).toFixed(2))
    const totalWorkers = Math.max(...rows.map((r) => r.workers))
    form.items = [
      {
        room: '',
        name: `总工数（${totalWorkers} 人 / ${rows.length} 天）`,
        size: '',
        unit: '天',
        mode: '',
        path: [],
        quantity: total,
        unit_price: dayRate.value,
        total: true,
      },
      ...rows.map((r) => ({
        room: '',
        name: `${r.date}（${r.workers} 人）`,
        size: '',
        unit: '天',
        mode: '',
        path: [],
        quantity: r.days,
        unit_price: 0,
        total: false,
      })),
    ]
    ElMessage.success(`已按 ${rows.length} 天填入明细，总工数 ${total}`)
  } catch (e: any) {
    ElMessage.error(e.message)
  }
}

async function load() {
  loading.value = true
  try {
    list.value = await api.settlements()
  } catch (e: any) {
    ElMessage.error(e.message)
  } finally {
    loading.value = false
  }
}

/** 切换工地/报价单/结算方式/自定义时：清掉所有内容（含客户），避免上一个工地的客户残留 */
function clearAllContent(keepProject = false) {
  customerPick.value = ''
  form.payee = ''
  form.customer_id = 0
  carryBalance.value = false
  form.items = []
  form.deduction = 0
  form.remark = ''
  form.period_start = monthStart()
  form.period_end = today()
  period.value = [monthStart(), today()]
  form.contract_type = '包工包料'
  if (!keepProject) {
    form.project_id = undefined
    form.project_name = ''
  }
  ratesFor.value = 0
  avgInternal.value = 0
  avgExternal.value = 0
  dayRate.value = 0
}

async function onSourceModeChange(v: string | number | boolean | undefined) {
  // 切换「手工填写 / 按报价单」：先清空（含客户、明细、项目）
  clearAllContent()
  quotationId.value = undefined
  if (v !== 'quotation') return
  try {
    availableQuotations.value = await api.quotations(undefined, 0)
  } catch (e: any) {
    ElMessage.error(e.message)
  }
}

// 选中报价单：把抬头和明细带进结算单
async function onQuotationChange(id: number) {
  if (!id) return
  try {
    const q = await api.quotation(id)
    clearAllContent()
    projectMode.value = q.project_id ? 'existing' : 'custom'
    form.project_id = q.project_id || undefined
    form.project_name = q.project_name || ''
    form.contract_type = q.contract_type || form.contract_type
    form.payee = q.client || ''
    form.customer_id = q.customer_id || 0
    customerPick.value = q.client || ''
    if (q.project_id) ratesFor.value = 0
    form.items = (q.items || []).map((it) => ({
      room: it.room,
      name: it.name,
      size: it.spec,
      unit: it.unit,
      path: pathOfSettlement(it.name, it.price_mode),
      mode: it.price_mode || (it.name.includes('/') ? 'material' : ''),
      quantity: it.quantity,
      unit_price: it.unit_price,
    }))
    if (!form.settle_no) form.settle_no = genNo()
    ElMessage.success(`已带入报价单「${q.quote_no || q.id}」的 ${form.items.length} 条明细`)
  } catch (e: any) {
    ElMessage.error(e.message)
  }
}

async function openCreate() {
  editingId.value = null
  customerPick.value = ''
  sourceMode.value = 'manual'
  quotationId.value = undefined
  Object.assign(form, {
    id: undefined,
    project_id: projects.value[0]?.id,
    project_name: '',
    contract_type: projects.value[0]?.contract_type || '包工包料',
    settle_no: genNo(),
    settle_date: today(),
    period_start: monthStart(),
    period_end: today(),
    payee: '',
    deduction: 0,
    remark: '',
    items: [],
  })
  projectMode.value = 'existing'
  period.value = [monthStart(), today()]
  dayRate.value = 0
  ratesFor.value = 0
  avgInternal.value = 0
  avgExternal.value = 0
  dialog.value = true
  if (form.project_id) {
    await onProjectChange(form.project_id)
  }
}

// 由「分类/名称」反查级联路径（材料/包工包料/包工）
function pathOfSettlement(name: string, mode?: string): string[] {
  if (!name.includes('/')) return []
  const [cat, nm] = name.split('/')
  if (materialPrices.value.some((p) => (p.category || '未分类') === cat && p.name === nm)) {
    return ['material', cat, nm]
  }
  if (laborPrices.value.some((p) => (p.category || '未分类') === cat && p.name === nm)) {
    return ['labor', mode === 'only' ? 'only' : 'all', cat, nm]
  }
  return []
}

async function openEdit(row: Settlement) {
  sourceMode.value = 'manual'
  quotationId.value = undefined
  try {
    const x = await api.settlement(row.id)
    if (x.settled) {
      ElMessage.warning('该结算单已结清，不能再修改')
      return
    }
    editingId.value = x.id
    projectMode.value = x.project_id ? 'existing' : 'custom'
    Object.assign(form, {
      id: x.id,
      project_id: x.project_id || undefined,
      project_name: x.project_name,
      contract_type: x.contract_type || '包工包料',
      settle_no: x.settle_no,
      settle_date: x.settle_date,
      period_start: x.period_start,
      period_end: x.period_end,
      payee: x.payee,
      deduction: x.deduction,
      remark: x.remark,
      items: (x.items || []).map((it) => ({
        room: it.room,
        name: it.name,
        size: it.spec,
        unit: it.unit,
        path: pathOfSettlement(it.name, it.price_mode),
        mode: it.price_mode || (it.name.includes('/') ? 'material' : ''),
        quantity: it.quantity,
        unit_price: it.unit_price,
      })),
    })
    customerPick.value = x.payee || ''
    carryBalance.value = false
    period.value = [x.period_start, x.period_end]
    ratesFor.value = x.project_id || 0
    dialog.value = true
  } catch (e: any) {
    ElMessage.error(e.message)
  }
}

async function settle(row: Settlement) {
  // 实收还没改过（等于应付或为 0）：先弹实收框，保存后自动结清
  const rc = Number(row.received || 0)
  const pay = Number(row.payable || 0)
  if (rc <= 0 || Math.abs(rc - pay) < 0.005) {
    openReceivedForSettle(row)
    return
  }
  try {
    await ElMessageBox.confirm(
      `确定把结算单「${row.settle_no || row.id}」标记为已结？已结后不能再编辑。`,
      '结清确认',
      { type: 'warning', confirmButtonText: '已结', cancelButtonText: '取消' },
    )
  } catch {
    return
  }
  await doSettle(row.id)
}

async function doSettle(id: number) {
  try {
    await api.settleSettlement(id)
    ElMessage.success('已标记为已结')
    await load()
  } catch (e: any) {
    ElMessage.error(e.message)
  }
}

async function save() {
  if (projectMode.value === 'existing' && !form.project_id) {
    ElMessage.warning('请选择项目')
    return
  }
  if (projectMode.value === 'custom' && !form.project_name?.trim()) {
    ElMessage.warning('请填写项目名称')
    return
  }
  const items = form.items.filter((it) => it.name?.trim())
  if (!items.length) {
    ElMessage.warning('请至少添加一条结算明细')
    return
  }
  saving.value = true
  try {
    const payload = {
      ...form,
      project_id: projectMode.value === 'custom' ? 0 : form.project_id,
      project_name: projectMode.value === 'custom' ? form.project_name : '',
      work_amount: subtotal.value,
      material_amount: 0,
      payable: payable.value,
      items: items.map((it, i) => ({
        category: '记工',
        room: it.room,
        name: it.name,
        spec: it.size,
        unit: it.unit,
        price_mode: it.mode || '',
        quantity: it.quantity,
        unit_price: it.unit_price,
        amount: Number((Number(it.quantity || 0) * Number(it.unit_price || 0)).toFixed(2)),
        sort_order: i,
      })),
    }
    if (editingId.value) {
      await api.updateSettlement(editingId.value, payload)
      ElMessage.success('结算单已更新')
    } else {
      await api.createSettlement(payload)
      ElMessage.success('结算单已生成')
    }
    dialog.value = false
    await load()
  } catch (e: any) {
    ElMessage.error(e.message)
  } finally {
    saving.value = false
  }
}

// 切「已有项目 / 自定义」：内容全清（含客户），避免残留
function onProjectModeChange() {
  clearAllContent()
  applyDayRate()
}

// 客户：选已有带 customer_id，手输只存名字（写进 payee）
function onCustomerChange(v: string) {
  const name = (v || '').trim()
  form.payee = name
  const hit = customerOptions.value.find((c) => c.name === name)
  form.customer_id = hit ? hit.id : 0
  // 如果已经勾了「带入历史结余」，跟着新客户逐张刷新；没未结就取消
  if (carryBalance.value) {
    if (customerUnsettled.value.length) {
      onCarryBalanceChange(true)
    } else {
      carryBalance.value = false
      form.items = form.items.filter((r) => !r.carry)
    }
  }
}

const replaceIndex = ref(-1)

function openPickerFor(i: number) {
  replaceIndex.value = i
  pickerOpen.value = true
}

function onPicked(row: PickedRow) {
  if (replaceIndex.value >= 0) {
    const target = form.items[replaceIndex.value]
    if (target) {
      Object.assign(target, {
        room: row.room || target.room,
        name: row.name,
        size: row.size,
        unit: row.unit,
        mode: row.mode,
        path: row.path,
        quantity: row.quantity,
        unit_price: row.unit_price,
      })
    }
    replaceIndex.value = -1
    return
  }
  form.items.push({
    room: row.room,
    name: row.name,
    size: row.size,
    unit: row.unit,
    mode: row.mode,
    path: row.path,
    quantity: row.quantity,
    unit_price: row.unit_price,
  })
}

function addItem() {
  form.items.push(emptyRow())
}

const receivedDialog = ref(false)
const receivedRow = ref<Settlement | null>(null)
const receivedValue = ref(0)
const receivedNote = ref('')
const receivedCurrent = ref(0)
const paymentLogs = ref<{ id: number; amount: number; source: string; note: string; paid_at: string }[]>([])

function sourceLabel(src: string) {
  if (src === 'customer') return '客户已收'
  return '手动'
}

const logEditDialog = ref(false)
const logEditId = ref(0)
const logEditAmount = ref(0)
const logEditNote = ref('')
const logSaving = ref(false)

function openEditLog(row: { id: number; amount: number; note: string }) {
  logEditId.value = row.id
  logEditAmount.value = Number(row.amount || 0)
  logEditNote.value = row.note || ''
  logEditDialog.value = true
}

async function saveEditLog() {
  if (!receivedRow.value) return
  const sid = receivedRow.value.id
  logSaving.value = true
  try {
    await api.updateSettlementPayment(sid, logEditId.value, Number(logEditAmount.value || 0), logEditNote.value)
    ElMessage.success('记录已修改')
    logEditDialog.value = false
    await loadPaymentLogs(sid)
    await refreshOne(sid)
  } catch (e: any) {
    ElMessage.error(e.message)
  } finally {
    logSaving.value = false
  }
}

async function removeLog(row: { id: number; amount: number }) {
  if (!receivedRow.value) return
  const sid = receivedRow.value.id
  try {
    await ElMessageBox.confirm(`确定删除这条已收记录（¥${money(row.amount)}）？已收金额会同步减少。`, '删除记录', {
      type: 'warning',
    })
  } catch {
    return
  }
  try {
    await api.deleteSettlementPayment(sid, row.id)
    ElMessage.success('记录已删除')
    await loadPaymentLogs(sid)
    await refreshOne(sid)
  } catch (e: any) {
    ElMessage.error(e.message)
  }
}

// 刷新当前结算单与该记录行
async function refreshOne(id: number) {
  try {
    const fresh = await api.settlement(id)
    receivedCurrent.value = Number(fresh.received || 0)
    if (receivedRow.value) {
      receivedRow.value = { ...receivedRow.value, received: fresh.received }
    }
    await load()
  } catch {
    /* ignore */
  }
}

async function loadPaymentLogs(id: number) {
  try {
    paymentLogs.value = await api.settlementPayments(id)
  } catch {
    paymentLogs.value = []
  }
}
const receivedSaving = ref(false)

const settleAfterReceived = ref(false)

function openReceived(row: Settlement) {
  settleAfterReceived.value = false
  receivedRow.value = row
  receivedCurrent.value = Number(row.received || 0)
  receivedValue.value = 0
  receivedNote.value = ''
  paymentLogs.value = []
  loadPaymentLogs(row.id)
  receivedDialog.value = true
}

// 点「已结」但还没登记实收：预填应付金额，保存即结清
function openReceivedForSettle(row: Settlement) {
  settleAfterReceived.value = true
  receivedRow.value = row
  receivedCurrent.value = Number(row.received || 0)
  receivedValue.value = Math.max(0, Number((Number(row.payable || 0) - receivedCurrent.value).toFixed(2)))
  receivedNote.value = '结清登记'
  paymentLogs.value = []
  loadPaymentLogs(row.id)
  receivedDialog.value = true
}

async function saveReceived() {
  if (!receivedRow.value) return
  receivedSaving.value = true
  try {
    const id = receivedRow.value.id
    const add = Number(receivedValue.value || 0)
    if (Math.abs(add) < 0.005) {
      ElMessage.warning('本次收款不能为 0')
      receivedSaving.value = false
      return
    }
    const total = Number((receivedCurrent.value + add).toFixed(2))
    if (total < 0) {
      ElMessage.warning('冲减后已收金额不能为负')
      receivedSaving.value = false
      return
    }
    receivedNote.value = receivedNote.value || (add >= 0 ? '本次收款' : '冲减')
    await api.updateSettlementReceived(id, total, receivedNote.value)
    receivedDialog.value = false
    if (settleAfterReceived.value) {
      settleAfterReceived.value = false
      await doSettle(id)
    } else {
      ElMessage.success('已收金额已保存')
      await load()
    }
  } catch (e: any) {
    ElMessage.error(e.message)
  } finally {
    receivedSaving.value = false
  }
}

async function openView(row: Settlement) {
  try {
    viewRow.value = await api.settlement(row.id)
    viewDialog.value = true
  } catch (e: any) {
    ElMessage.error(e.message)
  }
}

async function remove(row: Settlement) {
  try {
    await ElMessageBox.confirm(`确定删除结算单「${row.settle_no || row.id}」？`, '删除确认', { type: 'warning' })
  } catch {
    return
  }
  try {
    await api.deleteSettlement(row.id)
    ElMessage.success('已删除')
    await load()
  } catch (e: any) {
    ElMessage.error(e.message)
  }
}

function exportExcel(row: Settlement) {
  window.open(`/api/settlements/${row.id}/excel`, '_blank')
}

onMounted(async () => {
  try {
    ;[projects.value, materialPrices.value, laborPrices.value, customerOptions.value, workers.value] = await Promise.all([
      api.projects(),
      api.priceItems('material'),
      api.priceItems('labor'),
      api.customers(),
      api.workers(),
    ])
  } catch {
    /* ignore */
  }
  await load()
})
</script>

<style scoped>
.bal-tip {
  margin-top: 6px;
  line-height: 1.6;
}

.detail-tools {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.auto-row {
  display: flex;
  align-items: center;
  gap: 8px;
}

.auto-row .form-tip {
  margin: 0;
}

.sec-head {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 10px 4px 6px;
  font-size: 13px;
  font-weight: 600;
  color: #606266;
  background: #fafafa;
  border-radius: 6px;
  margin-top: 6px;
}

.sec-head:first-child {
  margin-top: 0;
}

.cust-group {
  border-bottom: 1px solid #f0f2f5;
}

.cust-body {
  overflow-x: auto;
  padding-bottom: 4px;
}

.cust-group:last-child {
  border-bottom: none;
}

.cust-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 12px 4px;
  cursor: pointer;
  user-select: none;
}

.cust-left {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}

.cust-name {
  font-size: 14px;
  color: #303133;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.cust-caret {
  transition: transform .2s;
  color: #909399;
}

.cust-caret.open {
  transform: rotate(90deg);
}

.cust-right {
  display: flex;
  align-items: center;
  gap: 10px;
  flex: none;
  font-size: 13px;
}

.cust-unsettled {
  color: #f56c6c;
  font-weight: 600;
}

@media (max-width: 768px) {
  .cust-head {
    padding: 10px 2px;
  }
  .cust-right {
    flex-direction: column;
    align-items: flex-end;
    gap: 2px;
    font-size: 12px;
  }
}

.view-meta {
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding-bottom: 10px;
  border-bottom: 1px dashed #ebeef5;
  margin-bottom: 10px;
}

.view-meta-row {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 10px;
  font-size: 13px;
}

.view-meta-row span {
  color: #909399;
  flex: none;
}

.view-meta-row b {
  text-align: right;
  font-weight: 500;
}

.view-items {
  max-height: 52vh;
  overflow-y: auto;
}

.view-item {
  padding: 10px 2px;
  border-bottom: 1px dashed #ebeef5;
}

.view-item-main {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 10px;
}

.view-item-name {
  font-size: 14px;
  font-weight: 600;
  color: #303133;
}

.view-room {
  font-style: normal;
  font-size: 12px;
  font-weight: 400;
  color: #909399;
  margin-right: 6px;
  border: 1px solid #ebeef5;
  border-radius: 4px;
  padding: 0 4px;
}

.view-item-sub {
  margin-top: 3px;
  font-size: 12px;
  color: #909399;
}

.item-cards {
  margin-top: 4px;
}

.item-card {
  padding: 12px;
}

.item-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 8px;
}

.item-no {
  font-size: 12px;
  color: #909399;
}

.item-field {
  display: flex;
  flex-direction: column;
  gap: 4px;
  margin-bottom: 8px;
}

.item-field label {
  font-size: 12px;
  color: #909399;
}

.item-grid2 {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 0 10px;
}

.item-amount {
  font-size: 15px;
  line-height: 32px;
}

.items-scroll {
  width: 100%;
  overflow-x: auto;
}

@media (max-width: 768px) {
  .detail-tools {
    gap: 8px;
  }

  .detail-tools .el-button {
    flex: 1 1 40%;
    margin-left: 0;
  }

  .detail-tools .form-tip {
    flex: 1 1 100%;
    margin: 0;
    font-size: 12px;
  }

  .auto-row {
    flex: 1 1 100%;
  }

  .auto-row .form-tip {
    flex: 1;
    font-size: 12px;
  }

  .items-scroll .el-table {
    min-width: 860px;
  }
}
</style>
