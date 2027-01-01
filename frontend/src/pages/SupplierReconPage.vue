<template>
  <div class="business-workspace business-list page" :class="{ 'reimbursement-page': isReimbursement }">
    <WorkflowPageHeader :title="isReimbursement ? t('supplierRecon.travelTitle') : t('supplierRecon.title')" :description="isReimbursement ? t('supplierRecon.travelSubtitle') : t('supplierRecon.subtitle')">
      <template #actions><el-button v-if="!isReimbursement && canWrite" type="primary" @click="openManual">{{ t('supplierRecon.addManual') }}</el-button></template>
    </WorkflowPageHeader>

    <div :class="{ 'reimbursement-workspace': isReimbursement }">
      <div class="finance-navigation" :class="{ 'reimbursement-toolbar': isReimbursement }">
        <el-radio-group v-if="canReadRecon" :model-value="isReimbursement ? 'travel' : 'payables'" :aria-label="t('supplierRecon.title')" @update:model-value="switchSection">
          <el-radio-button value="payables">{{ t('supplierRecon.supplierPaymentsTab') }}</el-radio-button>
          <el-radio-button value="travel">{{ t('supplierRecon.travelTab') }}</el-radio-button>
        </el-radio-group>
        <el-radio-group v-if="!isReimbursement" :model-value="isContractReview ? 'contracts' : isDone ? 'done' : 'open'" :aria-label="t('supplierRecon.supplierPaymentsTab')" size="small" @update:model-value="switchTab">
          <el-radio-button v-if="canReviewContracts" value="contracts">{{ $t('workflowText.pendingContractReview') }}</el-radio-button>
          <el-radio-button value="open">{{ t('supplierRecon.tabOpen') }}</el-radio-button>
          <el-radio-button value="done">{{ t('supplierRecon.tabDone') }}</el-radio-button>
        </el-radio-group>
        <el-button v-if="isReimbursement" type="primary" class="reimbursement-create" @click="reimbursementPanel?.openCreate()">
          {{ t('reimbursementExpense.create') }}
        </el-button>
      </div>
      <TravelReimbursementPanel v-if="isReimbursement" ref="reimbursementPanel" />
    </div>
    <PurchaseContractReviewPanel v-if="!isReimbursement&&isContractReview" :order-id="String(route.query.order||'')" :initial-keyword="String(route.query.keyword||'')" @verified="reload"/>
    <div v-show="!isReimbursement&&!isContractReview" class="legacy-recon">

    <el-dialog v-model="manualOpen" :title="t('supplierRecon.addManual')" width="min(640px, 96vw)" top="4vh" class="finance-manual-dialog" :close-on-click-modal="false" destroy-on-close>
      <el-form label-position="top" size="small">
        <el-form-item :label="$t('supplierRecon.businessType')"><el-radio-group v-model="manualBusinessType" @change="resetManualSource"><el-radio-button value="MANUAL">{{ $t('workflowText.otherPayments') }}</el-radio-button><el-radio-button value="LOGISTICS">{{ $t('workflowText.historicalShippingPayment') }}</el-radio-button></el-radio-group></el-form-item>
        <el-form-item v-if="manualBusinessType==='LOGISTICS'" :label="$t('workflowText.linkHistoricalShippingOrder')" required>
          <el-select v-model="manualSourceId" filterable clearable :loading="historyOptionsLoading" :placeholder="$t('workflowText.searchOrSelectHistoricalShippingOrder')" style="width:100%" @change="applyHistoryOrder"><el-option v-for="item in historyOptions" :key="item.id" :value="item.id" :label="`${item.orderNo} · ${item.supplierName||$t('workflowText.forwarderMissing')}${item.contractNo?' · '+item.contractNo:''}`" /></el-select>
        </el-form-item>
        <p v-if="manualBusinessType==='LOGISTICS'" class="manual-source-hint">{{ $t('workflowText.oneAccountPerOrderRecordPaymentsDirectly') }}</p>
        <el-form-item :label="manualBusinessType==='LOGISTICS'?$t('workflowText.forwarderPayee'):t('supplierRecon.manualSupplier')" required>
          <el-select v-model="manualForm.supplierName" :disabled="manualBusinessType==='LOGISTICS' && !!selectedHistory?.supplierName" filterable allow-create default-first-option clearable :placeholder="t('supplierRecon.manualPickOrEnter')" style="width: 100%">
            <el-option v-for="name in manualSupplierOptions" :key="name" :label="name" :value="name" />
          </el-select>
        </el-form-item>
        <el-form-item v-if="manualBusinessType!=='LOGISTICS'" :label="t('supplierRecon.manualOrder')" required>
          <el-select v-model="manualForm.orderNo" filterable allow-create default-first-option clearable :placeholder="t('supplierRecon.manualPickOrEnter')" style="width: 100%" @change="applyManualOrder">
            <el-option v-for="item in manualOrderOptions" :key="item.poNo" :label="`${item.poNo} · ${item.supplierName}`" :value="item.poNo" />
          </el-select>
        </el-form-item>
        <div class="manual-grid">
          <el-form-item :label="manualBusinessType==='LOGISTICS'?$t('workflowText.totalShippingCost'):t('supplierRecon.manualTotal')" required><el-input v-model="manualForm.totalAmount" :readonly="manualBusinessType==='LOGISTICS' && !!selectedHistory && !selectedHistory.amountMissing"><template #prepend><el-select v-model="manualForm.currency" :disabled="manualBusinessType==='LOGISTICS'" filterable allow-create default-first-option :placeholder="t('supplierRecon.manualCurrencyHint')" style="width: 110px"><el-option v-for="c in ['CNY','USD','EUR','GBP','JPY','CAD','AUD','HKD']" :key="c" :value="c" /></el-select></template></el-input></el-form-item>
          <el-form-item :label="t('supplierRecon.manualPaid')"><el-input v-model="manualForm.paidAmount" /></el-form-item>
        </div>
        <div class="manual-grid">
        <el-form-item :label="t('supplierRecon.manualDate')"><el-date-picker v-model="manualForm.paidAt" type="date" value-format="YYYY-MM-DD" style="width: 100%" /></el-form-item>
        <el-form-item :label="t('supplierRecon.manualDueDate')"><el-date-picker v-model="manualForm.dueDate" type="date" value-format="YYYY-MM-DD" clearable style="width: 100%" /></el-form-item>
        </div>
        <el-form-item :label="t('supplierRecon.entryNote')"><el-input v-model="manualForm.note" /></el-form-item>
      </el-form>
      <template #footer><el-button @click="manualOpen = false">{{ t('common.cancel') }}</el-button><el-button type="primary" :loading="manualBusy" @click="saveManual">{{ t('common.save') }}</el-button></template>
    </el-dialog>

    <section class="business-list-panel panel">
      <el-radio-group v-if="!isDone" v-model="view" :aria-label="t('supplierRecon.dueDate')" class="due-filters" @change="reloadList">
        <el-radio-button value="">{{ t('supplierRecon.viewAll') }}</el-radio-button>
        <el-radio-button value="overdue">
          {{ t('supplierRecon.overdueCount') }} <strong class="due-count due-count-overdue">{{ dueCounts?.overdue ?? '—' }}</strong>
        </el-radio-button>
        <el-radio-button value="soon">
          {{ t('supplierRecon.dueSoonCount') }} <strong class="due-count">{{ dueCounts?.soon ?? '—' }}</strong>
        </el-radio-button>
        <el-radio-button value="unset">
          {{ t('supplierRecon.unsetCount') }} <strong class="due-count due-count-unset">{{ dueCounts?.unset ?? '—' }}</strong>
        </el-radio-button>
      </el-radio-group>
      <div class="business-list-toolbar filters">
        <div class="payment-search">
          <el-input
            v-model="keyword"
            clearable
            :aria-label="t('supplierRecon.search')"
            :placeholder="t('supplierRecon.search')"
            @keyup.enter="reloadList"
            @clear="reloadList"
          />
          <el-button type="primary" @click="reloadList">{{ t('common.query') }}</el-button>
        </div>
        <el-select v-model="businessType" :aria-label="t('supplierRecon.businessType')" :placeholder="t('supplierRecon.businessType')" class="business-filter" @change="reload">
          <el-option :label="t('supplierRecon.businessTypes.ALL')" value="" />
          <el-option :label="t('supplierRecon.businessTypes.PROCUREMENT')" value="PROCUREMENT" />
          <el-option :label="t('supplierRecon.businessTypes.LOGISTICS')" value="LOGISTICS" />
          <el-option :label="t('supplierRecon.businessTypes.MANUAL')" value="MANUAL" />
        </el-select>
      </div>

      <el-table v-loading="loading" :data="rows" @sort-change="listSort.change" class="business-list-table supplier-payments-table" @expand-change="onExpand">
        <!-- 展开看这张采购单付过哪几笔。明细按需加载：每行都预先拉一次，
             一页就是 20 次往返。 -->
        <el-table-column type="expand" width="44">
          <template #default="{ row }">
            <div class="entries">
              <el-table v-if="entriesOf(row).length" :data="paymentSort.rows(entriesOf(row))" @sort-change="paymentSort.change" size="small">
                <el-table-column sortable="custom" prop="paidAt" :label="t('supplierRecon.entryDate')" width="120">
                  <template #default="{ row: e }">{{ e.paidAt || '—' }}</template>
                </el-table-column>
                <el-table-column sortable="custom" prop="amount" :label="t('supplierRecon.entryAmount')" width="160" align="right">
                  <template #default="{ row: e }">
                    <span :class="{ negative: Number(e.amount) < 0 }">{{ e.currency }} {{ e.amount }}</span>
                    <div v-if="Number(e.feeAmount)" class="sub">
                      {{ t('supplierRecon.entryFee', { n: e.feeAmount }) }}
                    </div>
                  </template>
                </el-table-column>
                <el-table-column sortable="custom" prop="paymentNo" :label="t('supplierRecon.entrySource')" width="180">
                  <template #default="{ row: e }">
                    <span v-if="e.paymentNo">{{ e.paymentNo }}</span>
                    <span v-else class="sub">{{ t('supplierRecon.entryByHand') }}</span>
                    <!-- 这笔钱核销在发票上，只是那张发票有行指向本单。它算进
                         本单的已付，但冲掉它会同时影响这张发票关联的其它单。 -->
                    <div v-if="e.invoiceNo" class="sub warn-note">
                      {{ t('supplierRecon.entryViaInvoice', { no: e.invoiceNo }) }}
                    </div>
                  </template>
                </el-table-column>
                <el-table-column sortable="custom" prop="note" :label="t('supplierRecon.entryNote')" min-width="180">
                  <template #default="{ row: e }">
                    <span v-if="Number(e.reversalOf)">{{ t('supplierRecon.entryReversal') }} · {{ e.reverseReason }}</span>
                    <span v-else>{{ e.note || '—' }}</span>
                  </template>
                </el-table-column>
                <el-table-column sortable="custom" prop="allocatedBy" :label="t('supplierRecon.entryBy')" width="160">
                  <template #default="{ row: e }">{{ e.allocatedBy }}<div class="sub">{{ e.allocatedAt }}</div></template>
                </el-table-column>
              </el-table>
              <p v-else class="sub">{{ t('supplierRecon.entriesEmpty') }}</p>

              <!-- 凭证。发票页下线之后「留凭证」搬到了这儿——需求原话是
                   「供应商发票只是员工用来上传留凭证用的」，所以这里存的是
                   纸，不是有金额、参与运算的单据。一张单可以有好几份。 -->
              <div class="files">
                <div class="files-head">
                  <span class="files-title">{{ t('supplierRecon.files') }}</span>
                  <span class="sub">{{ t('supplierRecon.filesHint') }}</span>
                </div>
                <ul v-if="filesOf(row).length" class="file-list">
                  <li v-for="f in filesOf(row)" :key="f.id">
                    <a v-if="f.url" :href="f.url" target="_blank" rel="noopener" class="doc-link">{{ f.fileName }}</a>
                    <span v-else>{{ f.fileName }}</span>
                    <span v-if="f.note" class="sub"> · {{ f.note }}</span>
                    <span class="sub"> · {{ t('supplierRecon.fileBy', { name: f.uploadedByName, at: f.uploadedAt }) }}</span>
                    <el-button v-if="canWrite" link type="danger" size="small" @click="removeFile(row, f)">
                      {{ t('supplierRecon.fileRemove') }}
                    </el-button>
                  </li>
                </ul>
                <p v-else class="sub">{{ t('supplierRecon.filesEmpty') }}</p>
              </div>
            </div>
          </template>
        </el-table-column>
        <el-table-column sortable="custom" prop="businessType" :label="t('supplierRecon.businessType')" width="100">
          <template #default="{ row }"><el-tag size="small" effect="plain" :type="row.businessType === 'LOGISTICS' ? 'success' : row.businessType === 'MANUAL' ? 'info' : undefined">{{ t(`supplierRecon.businessTypes.${row.businessType || 'PROCUREMENT'}`) }}</el-tag></template>
        </el-table-column>
        <el-table-column sortable="custom" prop="order" :label="t('supplierRecon.order')" min-width="188">
          <template #default="{ row }">
            <!-- 只有真打得开采购订单页的人才给链接。本页的主要使用者是财务，
                 而财务没有 procurement:order:read——给所有人挂链接等于每一行
                 都放了一个点下去必然 403 的入口。 -->
            <template v-if="row.businessType==='LOGISTICS'"><span class="po-no">{{row.businessDocumentNo?t('shipping.logisticsContractNo'):$t('workflowText.shippingOrder')}}：{{row.businessDocumentNo||row.poNo}}</span> <el-tag v-if="row.businessDocumentNoGenerated" size="small" type="info">{{t('shipping.systemGenerated')}}</el-tag><div v-if="row.businessDocumentNo && row.businessDocumentNo!==row.poNo" class="sub">{{t('shipping.payableReference')}}：{{row.poNo}}</div></template>
            <router-link v-else-if="canOpenOrders" :to="`/purchase-orders?keyword=${row.poNo}`" class="doc-link">{{ row.poNo }}</router-link>
            <span v-else class="po-no">{{ row.poNo }}</span>
            <div class="sub">{{ row.supplierName }}</div>
            <div v-if="row.exportContractNo" class="sub">{{ t('supplierRecon.exportContract') }} {{ row.exportContractNo }}</div>
            <div v-if="row.businessType==='LOGISTICS'&&row.transportBatchNo" class="sub">{{t('shipping.transportBatch')}}：{{t('shipping.todoBatchTitle',{n:row.transportBatchNo})}}</div>
            <div v-if="['PROCUREMENT','LOGISTICS'].includes(row.businessType) && row.signedContractName && !row.requestedAt" class="sub finance-review">
              {{ t('supplierRecon.awaitingFinanceApproval') }} · {{ row.signedContractName }}
            </div>
          </template>
        </el-table-column>
        <el-table-column sortable="custom" prop="openAmount" :label="t('supplierRecon.openAmount')" width="130" align="right">
          <template #header><span class="payment-list-amount">{{ t('supplierRecon.openAmount') }}</span></template>
          <template #default="{ row }">
            <div class="payment-list-amount">
              <span class="num money" :class="{ over: Number(row.openAmount) < 0 }">
                {{ formatListPayment(row.openAmount, row.currency) }}
              </span>
              <div v-if="Number(row.openAmount) < 0" class="sub over">{{ t('supplierRecon.overpaid') }}</div>
              <div v-else class="sub">{{ t('supplierRecon.ofTotal', { total: formatListPayment(row.orderedAmount, row.currency) }) }}</div>
            </div>
          </template>
        </el-table-column>
        <el-table-column sortable="custom" prop="paid" :label="t('supplierRecon.paid')" width="122" align="right">
          <template #header><span class="payment-list-amount">{{ t('supplierRecon.paid') }}</span></template>
          <template #default="{ row }">
            <div class="payment-list-amount">
              <span class="num" :class="{ dim: Number(row.paidAmount) === 0 }">{{ formatListPayment(row.paidAmount, row.currency) }}</span>
              <!-- 这部分付款挂在发票上，采购单付款明细不会重复列出。 -->
              <div v-if="Number(row.invoicePaidAmount)" class="sub">
                {{ t('supplierRecon.viaInvoice', { n: formatListPayment(row.invoicePaidAmount, row.currency) }) }}
              </div>
            </div>
          </template>
        </el-table-column>
        <el-table-column sortable="custom" prop="orderStatus" :label="t('supplierRecon.orderStatus')" width="110">
          <template #default="{ row }">
            <el-tag
              size="small"
              effect="plain"
              :type="['PROCUREMENT','LOGISTICS'].includes(row.businessType) && row.signedContractName && !row.requestedAt ? 'warning' : row.orderStatus === 'CANCELLED' ? 'info' : undefined"
            >
              {{ ['PROCUREMENT','LOGISTICS'].includes(row.businessType) && row.signedContractName && !row.requestedAt
                ? t('supplierRecon.awaitingFinanceApproval')
                : t(`supplierRecon.orderStatuses.${row.orderStatus}`) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column sortable="custom" prop="dueDate" :label="t('supplierRecon.dueDate')" width="124">
          <template #default="{ row }">
            <!-- 没配账期不是「今天到期」，所以给一个标签而不是一个日子。 -->
            <el-tag v-if="row.dueUnset" size="small" type="warning" effect="light">
              {{ t('supplierRecon.unsetTag') }}
            </el-tag>
            <template v-else>
              <div class="payment-list-date">{{ row.dueDate }}</div>
              <!-- 已完成页只留日子，不留「逾期多少天」——那笔账已经了结了。 -->
              <div v-if="!isDone" class="sub" :class="{ overdue: row.overdueDays > 0 }">
                {{ dueLabel(row) }}
              </div>
            </template>
          </template>
        </el-table-column>
        <el-table-column sortable="custom" prop="buyer" :label="t('supplierRecon.buyer')" width="86">
          <template #default="{ row }">{{ row.buyerName || '—' }}</template>
        </el-table-column>
        <!-- 已完成视图多一列：为什么算完了、谁说的。 -->
        <el-table-column sortable="custom" prop="closedWhy" v-if="isDone" :label="t('supplierRecon.closedWhy')" min-width="180">
          <template #default="{ row }">
            <el-tag size="small" effect="plain">{{ t(`supplierRecon.closureCategories.${row.closedCategory || 'OTHER'}`) }}</el-tag>
            <div class="sub">{{ row.closedByName }}<template v-if="row.closedNote"> · {{ row.closedNote }}</template></div>
          </template>
        </el-table-column>
        <el-table-column :label="t('common.actions')" width="110" align="center">
          <template #default="{ row }">
            <el-button v-if="isDone || !canWrite" type="primary" plain @click="handleRowCommand(row, 'detail')">
              {{ t('supplierRecon.viewDetails') }}
            </el-button>
            <el-dropdown v-else trigger="click" @command="(command: string) => handleRowCommand(row, command)">
              <el-button type="primary" plain>{{ t('supplierRecon.moreActions') }}<span class="drop-arrow" aria-hidden="true">▼</span></el-button>
              <template #dropdown><el-dropdown-menu>
                <el-dropdown-item command="detail">{{ t('supplierRecon.viewDetails') }}</el-dropdown-item>
                <el-dropdown-item v-if="row.manuallyEntered && !Number(row.sourceBusinessId)" command="edit">{{ t('supplierRecon.editManual') }}</el-dropdown-item>
                <el-dropdown-item
                  v-if="['PROCUREMENT','LOGISTICS'].includes(row.businessType) && row.signedContractName && !row.requestedAt"
                  divided
                  command="approveFinance"
                >{{ t('supplierRecon.approveFinance') }}</el-dropdown-item>
                <el-dropdown-item v-else divided command="payment">{{ t('supplierRecon.addPayment') }}</el-dropdown-item>
                <el-dropdown-item command="upload">{{ t('supplierRecon.fileUpload') }}</el-dropdown-item>
                <el-dropdown-item command="close">{{ t('supplierRecon.close') }}</el-dropdown-item>
                <el-dropdown-item command="due">{{ t('supplierRecon.dueEdit') }}</el-dropdown-item>
              </el-dropdown-menu></template>
            </el-dropdown>
          </template>
        </el-table-column>
        <template #empty>{{ emptyText }}</template>
      </el-table>

      <input ref="fileInput" type="file" accept="application/pdf,image/*" style="display: none" @change="onFilePicked" />

      <el-pagination
        class="pager"
        layout="total, prev, pager, next"
        :total="total"
        :page-size="pageSize"
        :current-page="page"
        @current-change="(p: number) => { page = p; load() }"
      />
    </section>

    <el-dialog v-model="detailOpen" :title="t('supplierRecon.detailTitle')" width="min(860px, 96vw)">
      <template v-if="detailRow">
        <p class="close-target">{{ detailRow.poNo }} · {{ detailRow.supplierName }} <el-button v-if="detailRow.businessType==='LOGISTICS' && Number(detailRow.sourceBusinessId)>0 && auth.can('shipping:schedule:read')" link type="primary" @click="openLinkedLogistics(detailRow)">{{ $t('workflowText.viewLinkedShippingOrder') }}</el-button></p>
        <el-descriptions :column="3" border class="detail-summary">
          <el-descriptions-item :label="t('supplierRecon.manualTotal')">{{ detailRow.currency }} {{ detailRow.orderedAmount }}</el-descriptions-item>
          <el-descriptions-item :label="t('supplierRecon.manualPaid')">{{ detailRow.paidAmount }}</el-descriptions-item>
          <el-descriptions-item :label="t('supplierRecon.openAmount')">{{ detailRow.openAmount }}</el-descriptions-item>
          <el-descriptions-item :label="t('supplierRecon.dueDate')">{{ detailRow.dueDate || t('supplierRecon.unsetTag') }}</el-descriptions-item>
          <el-descriptions-item :label="t('supplierRecon.buyer')">{{ detailRow.buyerName || '—' }}</el-descriptions-item>
          <el-descriptions-item :label="t('supplierRecon.detailStatus')">{{ isDone ? t('supplierRecon.tabDone') : t('supplierRecon.tabOpen') }}</el-descriptions-item>
        </el-descriptions>
        <h3 class="detail-heading">{{ t('supplierRecon.detailHistory') }}</h3>
        <el-table v-loading="detailLoading" :data="detailPaymentSort.rows(entriesOf(detailRow))" @sort-change="detailPaymentSort.change" size="small">
          <el-table-column sortable="custom" :label="t('supplierRecon.entryDate')" prop="paidAt" width="120" />
          <el-table-column sortable="custom" prop="amount" :label="t('supplierRecon.entryAmount')" width="150"><template #default="{ row: e }">{{ e.currency }} {{ e.amount }}</template></el-table-column>
          <el-table-column sortable="custom" prop="note" :label="t('supplierRecon.entryNote')" min-width="180"><template #default="{ row: e }">{{ Number(e.reversalOf) ? `${t('supplierRecon.entryReversal')} · ${e.reverseReason}` : (e.note || '—') }}</template></el-table-column>
          <el-table-column sortable="custom" prop="allocatedBy" :label="t('supplierRecon.entryBy')" min-width="180"><template #default="{ row: e }">{{ e.allocatedBy || '—' }}<div class="sub">{{ e.allocatedAt }}</div></template></el-table-column>
          <el-table-column v-if="canWrite && !isDone" :label="t('common.actions')" width="90">
            <template #default="{ row: e }"><el-button v-if="!Number(e.reversalOf) && !reversedIds(detailRow).has(String(e.allocationId))" link type="danger" @click="reverseEntry(detailRow, e)">{{ t('supplierRecon.entryReverse') }}</el-button></template>
          </el-table-column>
          <template #empty>{{ t('supplierRecon.entriesEmpty') }}</template>
        </el-table>
      </template>
    </el-dialog>

    <el-dialog v-model="editOpen" :title="t('supplierRecon.editManual')" width="min(520px, 94vw)" destroy-on-close>
      <el-form label-position="top">
        <el-form-item :label="t('supplierRecon.manualSupplier')" required><el-input v-model="editForm.supplierName" /></el-form-item>
        <el-form-item :label="t('supplierRecon.manualOrder')" required><el-input v-model="editForm.orderNo" /></el-form-item>
        <el-form-item :label="t('supplierRecon.manualDueDate')"><el-date-picker v-model="editForm.dueDate" type="date" value-format="YYYY-MM-DD" clearable style="width:100%" /></el-form-item>
        <el-alert :closable="false" type="info" :title="t('supplierRecon.editManualHint')" />
      </el-form>
      <template #footer><el-button @click="editOpen=false">{{ t('common.cancel') }}</el-button><el-button type="primary" :loading="editBusy" @click="saveEdit">{{ t('common.save') }}</el-button></template>
    </el-dialog>

    <!-- 改应付到期日。这个日子决定这张单算不算逾期，所以理由必填，
         改动会连同旧值新值一起留痕。 -->
    <el-dialog v-model="dueOpen" :title="t('supplierRecon.dueEdit')" width="min(460px, 94vw)" destroy-on-close>
      <template v-if="dueRow">
        <p class="close-target">{{ dueRow.poNo }} · {{ dueRow.supplierName }}</p>
        <el-form label-position="top">
          <el-form-item :label="t('supplierRecon.dueDate')">
            <el-date-picker
              v-model="dueForm.dueDate"
              type="date"
              value-format="YYYY-MM-DD"
              clearable
              :placeholder="t('supplierRecon.dueEmpty')"
              style="width: 100%"
            />
          </el-form-item>
          <el-form-item :label="t('supplierRecon.dueWhy')">
            <el-input
              v-model="dueForm.reason"
              type="textarea"
              :rows="2"
              :placeholder="t('supplierRecon.dueWhyHint')"
            />
          </el-form-item>
        </el-form>
      </template>
      <template #footer>
        <el-button @click="dueOpen = false">{{ t('common.cancel') }}</el-button>
        <el-button type="primary" :loading="dueBusy" :disabled="!dueForm.reason.trim()" @click="submitDue">
          {{ t('common.save') }}
        </el-button>
      </template>
    </el-dialog>

    <!-- 确认核销完成。三个数并排亮着，员工看着差额自己拿主意——**系统不
         替他判断**：差 7000 也能确认完成，分毫不差也不会自动完成。 -->
    <el-dialog v-model="closeOpen" :title="t('supplierRecon.closeTitle')" width="min(520px, 94vw)" destroy-on-close>
      <template v-if="closing">
        <p class="close-target">{{ closing.poNo }} · {{ closing.supplierName }}</p>
        <div class="close-figures">
          <div><span class="sub">{{ t('supplierRecon.figOrdered') }}</span><span class="num">{{ closing.currency }} {{ closing.orderedAmount }}</span></div>
          <div><span class="sub">{{ t('supplierRecon.figPaid') }}</span><span class="num">{{ closing.paidAmount }}</span></div>
          <div><span class="sub">{{ t('supplierRecon.figOpen') }}</span><span class="num warn">{{ closing.openAmount }}</span></div>
        </div>
        <el-form label-position="top">
          <el-form-item :label="t('supplierRecon.closeWhat')">
            <el-radio-group v-model="closeForm.category">
              <el-radio v-for="k in CLOSURE_CATEGORIES" :key="k" :value="k">
                {{ t(`supplierRecon.closureCategories.${k}`) }}
              </el-radio>
            </el-radio-group>
          </el-form-item>
          <el-form-item :label="t('supplierRecon.closeNote')">
            <el-input v-model="closeForm.note" :placeholder="t('supplierRecon.closeNoteHint')" />
          </el-form-item>
        </el-form>
        <el-alert type="info" :closable="false" show-icon :title="t('supplierRecon.closeHint')" />
      </template>
      <template #footer>
        <el-button @click="closeOpen = false">{{ t('common.cancel') }}</el-button>
        <el-button type="primary" :loading="closingBusy" @click="submitClose">{{ t('supplierRecon.closeConfirm') }}</el-button>
      </template>
    </el-dialog>

    <!-- 记一笔付款：选中的采购单已经定了，员工只填「多少钱、哪天付的」。
         币种跟采购单走，不问——只有一个正确答案的问题只会制造错答案。 -->
    <el-dialog v-model="entryOpen" :title="t('supplierRecon.addPaymentTitle')" width="min(520px, 94vw)" destroy-on-close>
      <template v-if="entryRow">
        <p class="close-target">{{ entryRow.poNo }} · {{ entryRow.supplierName }}</p>
        <div class="close-figures">
          <div><span class="sub">{{ t('supplierRecon.figOrdered') }}</span><span class="num">{{ entryRow.currency }} {{ entryRow.orderedAmount }}</span></div>
          <div><span class="sub">{{ t('supplierRecon.figPaid') }}</span><span class="num">{{ entryRow.paidAmount }}</span></div>
          <div><span class="sub">{{ t('supplierRecon.figOpen') }}</span><span class="num warn">{{ entryRow.openAmount }}</span></div>
        </div>
        <el-form label-position="top">
          <el-form-item :label="t('supplierRecon.entryKind')">
            <el-radio-group v-model="entryForm.isRefund">
              <el-radio-button :value="false">{{ t('supplierRecon.kindPayment') }}</el-radio-button>
              <el-radio-button :value="true">{{ t('supplierRecon.kindRefund') }}</el-radio-button>
            </el-radio-group>
          </el-form-item>
          <el-form-item :label="t('supplierRecon.entryAmount')">
            <el-input v-model="entryForm.amount" :placeholder="t('supplierRecon.entryAmountHint')">
              <template #prepend>{{ entryRow.currency }}</template>
            </el-input>
          </el-form-item>
          <el-form-item :label="t('supplierRecon.entryDate')">
            <el-date-picker v-model="entryForm.paidAt" type="date" value-format="YYYY-MM-DD" style="width: 100%" />
          </el-form-item>
          <el-form-item :label="t('supplierRecon.entryNote')">
            <el-input v-model="entryForm.note" :placeholder="t('supplierRecon.entryNoteHint')" />
          </el-form-item>
        </el-form>
        <el-alert type="info" :closable="false" show-icon :title="t('supplierRecon.entryHint')" />
      </template>
      <template #footer>
        <el-button @click="entryOpen = false">{{ t('common.cancel') }}</el-button>
        <el-button type="primary" :loading="entryBusy" @click="submitEntry">{{ t('common.save') }}</el-button>
      </template>
    </el-dialog>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useTableSort } from '../lib/tableSort'
import { uiText } from '../i18n'
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { backfillRequest, get, patch, post } from '../api'
import { newIdempotencySession, withIdempotency } from '../lib/idempotency'
import { useAuthStore } from '../stores/auth'
import WorkflowPageHeader from '../components/WorkflowPageHeader.vue'
import TravelReimbursementPanel from '../components/TravelReimbursementPanel.vue'
import PurchaseContractReviewPanel from '../components/PurchaseContractReviewPanel.vue'

const listSort = useTableSort(() => { page.value = 1; void load() })
const paymentSort = useTableSort()
const detailPaymentSort = useTableSort()

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
// 和网关那行 s.perm("procurement:recon:write") 逐字一致。差一个字就是
// 「看得见按钮、点下去 403」，或者更糟，反过来。
const canWrite = auth.can('procurement:recon:write')
const canReadRecon = auth.can('procurement:recon:read')
const canReviewContracts=auth.can('procurement:recon:write')&&auth.can('procurement:order:read')
const isContractReview=computed(()=>route.query.view==='contracts')
const isReimbursement = computed(() => route.query.section === 'travel' || !canReadRecon)
const reimbursementPanel = ref<InstanceType<typeof TravelReimbursementPanel> | null>(null)
function switchSection(value: string | number | boolean | undefined) {
  void router.push({ path: route.path, query: value === 'travel' ? { section: 'travel' } : {} })
}
interface HistoryPayableOption {id:string;orderNo:string;supplierName:string;currency:string;amount:string;amountMissing:boolean;contractNo:string}
const manualBusinessType=ref('MANUAL'),manualSourceId=ref(''),historyOptions=ref<HistoryPayableOption[]>([]),historyOptionsLoading=ref(false)
const selectedHistory=computed(()=>historyOptions.value.find(item=>item.id===manualSourceId.value))
function resetManualSource(){manualSourceId.value='';Object.assign(manualForm,{supplierName:'',orderNo:'',currency:'CNY',totalAmount:'',paidAmount:'',paidAt:'',dueDate:'',note:''});if(manualBusinessType.value==='LOGISTICS')void loadHistoryOptions()}
function applyHistoryOrder(){const item=selectedHistory.value;Object.assign(manualForm,{supplierName:item?.supplierName||'',orderNo:item?.orderNo||'',currency:item?.currency||'USD',totalAmount:item&&!item.amountMissing?item.amount:'',paidAmount:'',paidAt:'',dueDate:'',note:''})}
const manualOpen = ref(false)
const manualBusy = ref(false)
const manualForm = reactive({ supplierName: '', orderNo: '', currency: 'CNY', totalAmount: '', paidAmount: '', paidAt: '', dueDate: '', note: '' })

async function openLinkedLogistics(row:Row){
 const result=await get<{handoff:{scheduleId:string}}>(`/shipping/contract-handoffs/${row.sourceBusinessId}`)
 if(Number(result.handoff.scheduleId)>0)await router.push(`/shipping/${result.handoff.scheduleId}`)
 else await router.push({path:'/shipping/orders',query:{handoff:row.sourceBusinessId}})
}
async function saveManual() {
  if(manualBusinessType.value==='LOGISTICS'&&!manualSourceId.value){ElMessage.warning(uiText('workflowText.selectHistoricalShippingOrder'));return}
  if (!manualForm.supplierName.trim() || !manualForm.orderNo.trim() || !manualForm.totalAmount.trim()) {
    ElMessage.warning(t('supplierRecon.manualRequired')); return
  }
  manualBusy.value = true
  try {
    await post('/supplier-recon/manual', {...manualForm,businessType:manualBusinessType.value,sourceBusinessId:manualBusinessType.value==='LOGISTICS'?manualSourceId.value:'0'})
    manualOpen.value = false
    Object.assign(manualForm, { supplierName: '', orderNo: '', currency: 'CNY', totalAmount: '', paidAmount: '', paidAt: '', dueDate: '', note: '' })
    ElMessage.success(t('supplierRecon.manualSaved'))
    reload()
  } finally { manualBusy.value = false }
}
// 采购订单页自己的门。财务通常没有，所以行上的单号对它是纯文本。
const canOpenOrders = auth.can('procurement:order:read')

interface Row {
  poId: string
  poNo: string
  supplierId: string
  supplierName: string
  currency: string
  orderStatus: string
  buyerName: string
  orderedDate: string
  expectedDate: string
  // 应付到期日 = 下单当天 + 供应商账期。空串 = 没配账期（dueUnset 为真），
  // 不是「今天到期」。
  dueDate: string
  overdueDays: number
  dueUnset: boolean
  orderedAmount: string
  paidAmount: string
  openAmount: string
  // paidAmount 里走「发票 → 付款单核销」那条老路进来的部分。
  invoicePaidAmount: string
  closedCategory: string
  closedNote: string
  closedByName: string
  closedAt: string
  manuallyEntered: boolean
  businessType: string
  sourceBusinessId: string
  exportContractNo: string
  businessDocumentNo: string
  transportBatchNo?: number
  businessDocumentNoGenerated?: boolean
  paymentTerms: string
  signedContractName: string
  requestedByName: string
  requestedAt: string
}

const manualSuggestionRows = ref<Row[]>([])
const manualSupplierOptions = computed(() => [...new Set(manualSuggestionRows.value.map((row) => row.supplierName).filter(Boolean))])
const manualOrderOptions = computed(() => {
  const supplier = manualForm.supplierName.trim()
  return supplier ? manualSuggestionRows.value.filter((row) => row.supplierName === supplier) : manualSuggestionRows.value
})

function applyManualOrder(orderNo: string) {
  const row = manualSuggestionRows.value.find((item) => item.poNo === orderNo)
  if (!row) return
  Object.assign(manualForm, {
    supplierName: row.supplierName,
    currency: row.currency,
    totalAmount: row.orderedAmount,
    paidAmount: row.paidAmount,
    dueDate: row.dueDate || '',
  })
}

interface Entry {
  allocationId: string
  paidAt: string
  amount: string
  // 只有改造前从付款单分配来的老行才可能非零。行上的「已付」不含它，
  // 所以这里单独标一行说明，否则明细加起来会比行上的已付少，页面不解释
  // 差在哪。手填行恒为 0。
  feeAmount: string
  currency: string
  note: string
  allocatedAt: string
  allocatedBy: string
  reversalOf: string
  reverseReason: string
  // 老行带着付款单号；手填行为空。
  paymentNo: string
  // 非空 = 这笔钱核销在发票上，只是那张发票有行指向本单。
  invoiceNo: string
}

const rows = ref<Row[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = 100
// 「已完成」是 ?view=done。用 query 而不是第二条路径：两个子页属于同一个
// 服务（供应商对账），菜单上只该有一项，而 route.path 不变高亮才不会掉。
const isDone = computed(() => route.query.view === 'done')

function switchTab(v: string | number | boolean | undefined) {
  const q: Record<string, string> = {}
  if (keyword.value) q.keyword = keyword.value
  if (v === 'done') q.view = 'done'
  if (v === 'contracts') q.view = 'contracts'
  void router.push({ path: route.path, query: q })
}

const emptyText = computed(() =>
  isDone.value ? t('supplierRecon.emptyDone') : t('supplierRecon.empty'),
)
const keyword = ref(String(route.query.keyword ?? ''))
const loading = ref(false)

const dueCounts = ref<{ overdue: number; soon: number; unset: number }>()
const view = ref<'' | 'overdue' | 'soon' | 'unset'>('')
const businessType = ref('')
let listRequest = 0
let metricsRequest = 0

const paymentWholeAmount = new Intl.NumberFormat('en-US')
function formatListPayment(value: string, currency: string) {
  const raw = value?.trim() || ''
  const parts = /^(-?)(\d+)(?:\.(\d+))?$/.exec(raw)
  if (!parts) return raw || '—'
  const fraction = parts[3] ?? ''
  // Format the decimal string exactly, even when the amount exceeds number precision.
  const cents = BigInt(parts[2]) * 100n + BigInt(fraction.slice(0, 2).padEnd(2, '0')) + (fraction[2] >= '5' ? 1n : 0n)
  const sign = cents ? parts[1] : ''
  const amount = `${sign}${paymentWholeAmount.format(cents / 100n)}.${String(cents % 100n).padStart(2, '0')}`
  return currency ? `${currency} ${amount}` : amount
}

function dueLabel(row: Row): string {
  if (isDone.value) return ''
  if (row.overdueDays > 0) return t('supplierRecon.overdueBy', { n: row.overdueDays })
  if (row.overdueDays === 0) return t('supplierRecon.dueToday')
  return t('supplierRecon.dueIn', { n: -row.overdueDays })
}

async function fetchPage(params: Record<string, string | number>) {
  return get<{ items: Row[]; total: string }>('/supplier-recon', params)
}

async function loadHistoryOptions(){
 historyOptionsLoading.value=true
 try{historyOptions.value=(await get<{items:HistoryPayableOption[]}>('/supplier-recon/historical-logistics')).items||[]}
 catch{historyOptions.value=[]}
 finally{historyOptionsLoading.value=false}
}
async function openManual() {
  manualBusinessType.value='MANUAL';resetManualSource();historyOptions.value=[]
  manualOpen.value = true
  try {
    const [open, done] = await Promise.all([
      fetchPage({ page: 1, page_size: 200 }),
      fetchPage({ page: 1, page_size: 200, view: 'done' }),
    ])
    manualSuggestionRows.value = [...(open.items ?? []), ...(done.items ?? [])]
  } catch {
    // 建议加载失败不影响手工录入；所有字段始终允许直接输入。
    manualSuggestionRows.value = [...rows.value]
  }
}

async function load() {
  const request = ++listRequest
  if (isReimbursement.value || isContractReview.value) return
  loading.value = true
  try {
    const d = await fetchPage({
      ...listSort.params(), page: page.value, page_size: pageSize,
      view: isDone.value ? 'done' : '',
      overdue: !isDone.value && view.value === 'overdue' ? '1' : '',
      unset: !isDone.value && view.value === 'unset' ? '1' : '',
      due_soon: !isDone.value && view.value === 'soon' ? '1' : '',
      keyword: keyword.value,
      business_type: businessType.value,
    })
    if (request !== listRequest) return
    rows.value = d.items ?? []
    total.value = Number(d.total ?? 0)
  } catch {
    if (request !== listRequest) return
    // 失败时必须清空，不能把上一次的数据留在表上。表头和操作列已经按
    // 当前页签渲染了——留着旧数据，就会在「已完成」页里列出从没确认过的
    // 单，每行挂着一个「撤销完成」按钮。错误提示由 api 层统一弹。
    rows.value = []
    total.value = 0
  } finally {
    if (request === listRequest) loading.value = false
  }
}

async function loadMetrics() {
  const request = ++metricsRequest
  dueCounts.value = undefined
  if (isDone.value || isReimbursement.value || isContractReview.value) return
  const params = { page: 1, page_size: 1, business_type: businessType.value }
  try {
    const [overdue, soon, unset] = await Promise.all([
      fetchPage({ ...params, overdue: '1' }),
      fetchPage({ ...params, due_soon: '1' }),
      fetchPage({ ...params, unset: '1' }),
    ])
    if (request !== metricsRequest) return
    dueCounts.value = {
      overdue: Number(overdue.total ?? 0),
      soon: Number(soon.total ?? 0),
      unset: Number(unset.total ?? 0),
    }
  } catch {
    // API errors are shown by the request layer. Unknown totals stay unset.
  }
}

// ── 改应付到期日 ──────────────────────────────────────────
//
// 到期日是建单时填的，之后会变：谈判改了付款条件，或者一开始就填错。
// 而采购单本身**已下单之后没有编辑入口**（表单只对草稿和被驳回的单开放），
// 所以这个门开在这里。
//
// 理由必填。它直接决定这张单算不算逾期——把日子往后推一个月，页面上的
// 「已逾期」就少一条，这件事不留痕就查不出来。
const dueOpen = ref(false)
const dueRow = ref<Row | null>(null)
const dueBusy = ref(false)
const dueForm = reactive({ dueDate: '', reason: '' })

function openDue(row: Row) {
  dueRow.value = row
  // 带出当前值，改的人看得见自己在改什么。清空也是合法的一次改动。
  dueForm.dueDate = row.dueDate || ''
  dueForm.reason = ''
  dueOpen.value = true
}

async function submitDue() {
  if (!dueRow.value || !dueForm.reason.trim()) return
  dueBusy.value = true
  try {
    await post(`/supplier-recon/${dueRow.value.poId}/due-date`, {
      dueDate: dueForm.dueDate || '',
      reason: dueForm.reason.trim(),
    })
    dueOpen.value = false
    ElMessage.success(t('supplierRecon.dueSaved'))
    // 用 load 不用 reload：改完还停在原来那一页。填完之后这一行可能不再
    // 属于当前筛子（比如刚从「只看未填」里填好），重拉一次自然就对了。
    await Promise.all([load(), loadMetrics()])
  } catch {
    // 错误提示由 api 层统一弹
  } finally {
    dueBusy.value = false
  }
}

// ── 记一笔付款 ────────────────────────────────────────────
//
// 选中的采购单已经定了，员工只填「多少钱、哪天付的」。**不连银行流水、
// 也不看发票**：流水那本账只用来存银行给的对账单，发票只是凭证。
const entryOpen = ref(false)
const entryBusy = ref(false)
const entryRow = ref<Row | null>(null)
const entryForm = ref({ amount: '', isRefund: false, paidAt: '', note: '' })
// 付款重复记一笔就是真金白银记两遍——网络抖一下重发，账上多一笔。
const payIdem = newIdempotencySession()
// 展开行的明细，按采购单缓存——展开一次拉一次，不预先拉。
const entries = ref<Record<string, Entry[]>>({})
const detailOpen = ref(false)
const detailLoading = ref(false)
const detailRow = ref<Row | null>(null)

function entriesOf(row: Row): Entry[] {
  return entries.value[String(row.poId)] ?? []
}

// 冲销记录点名它冲的是谁，被点名的那条就不该再有冲销按钮。
function reversedIds(row: Row): Set<string> {
  return new Set(entriesOf(row).filter((e) => Number(e.reversalOf)).map((e) => String(e.reversalOf)))
}

async function loadEntries(row: Row) {
  const d = await get<{ items: Entry[] }>(`/supplier-recon/${row.poId}/payments`)
  entries.value = { ...entries.value, [String(row.poId)]: d.items ?? [] }
}

async function openDetails(row: Row) {
  detailRow.value = row
  detailOpen.value = true
  detailLoading.value = true
  try { await loadEntries(row) } finally { detailLoading.value = false }
}

function handleRowCommand(row: Row, command: string) {
  if (command === 'detail') void openDetails(row)
  else if (command === 'approveFinance') void approveFinance(row)
  else if (command === 'payment') openEntry(row)
  else if (command === 'close') openClose(row)
  else if (command === 'reopen') void reopenRow(row)
  else if (command === 'due') openDue(row)
  else if (command === 'upload') pickFile(row)
  else if (command === 'edit') openEdit(row)
}

async function approveFinance(row: Row) {
  await ElMessageBox.confirm(
    row.businessType==='LOGISTICS'
      ? t('shipping.verifyContractConfirm',{contract:row.businessDocumentNo||t('shipping.contractNumberUnset'),sales:row.exportContractNo||'—',batch:row.transportBatchNo?t('shipping.todoBatchTitle',{n:row.transportBatchNo}):'—',file:row.signedContractName})
      : t('supplierRecon.approveFinanceConfirm', { no: row.poNo, file: row.signedContractName }),
    t('supplierRecon.approveFinance'),
    { type: 'warning' },
  )
  if (row.businessType === 'LOGISTICS') await post(`/shipping/contract-handoffs/${row.sourceBusinessId}/contract/verify`, {})
  else await post(`/purchase-orders/${row.poId}/contract/verify`, {})
  ElMessage.success(t('supplierRecon.financeApproved'))
  await reload()
}

const editOpen = ref(false)
const editBusy = ref(false)
const editRow = ref<Row | null>(null)
const editForm = reactive({ supplierName: '', orderNo: '', dueDate: '' })
function openEdit(row: Row) {
  editRow.value = row
  Object.assign(editForm, { supplierName: row.supplierName, orderNo: row.poNo, dueDate: row.dueDate || '' })
  editOpen.value = true
}
async function saveEdit() {
  if (!editRow.value || !editForm.supplierName.trim() || !editForm.orderNo.trim()) return
  editBusy.value = true
  try {
    await patch(`/supplier-recon/${editRow.value.poId}/manual`, editForm)
    editOpen.value = false
    ElMessage.success(t('supplierRecon.editManualSaved'))
    reload()
  } finally { editBusy.value = false }
}

function onExpand(row: Row, expanded: Row[]) {
  if (expanded.includes(row)) {
    void loadEntries(row)
    void loadFiles(row)
  }
}

// ── 凭证 ──────────────────────────────────────────────────
//
// 发票、水单、退款回执。供应商发票页下线之后「留凭证」搬到了这里。
// 三步直传和银行流水那份对账单同一套（lib/statementUpload 那三步漏一步
// 都不报错、纸只是悄悄没上去），只是这边一张单可以挂好几份。
interface ReconFile {
  id: string
  fileName: string
  note: string
  url: string
  uploadedByName: string
  uploadedAt: string
}

const files = ref<Record<string, ReconFile[]>>({})
const fileInput = ref<HTMLInputElement | null>(null)
const uploadingPO = ref('')
const pendingRow = ref<Row | null>(null)

function filesOf(row: Row): ReconFile[] {
  return files.value[String(row.poId)] ?? []
}

async function loadFiles(row: Row) {
  const d = await get<{ items: ReconFile[] }>(`/supplier-recon/${row.poId}/files`)
  files.value = { ...files.value, [String(row.poId)]: d.items ?? [] }
}

function pickFile(row: Row) {
  pendingRow.value = row
  fileInput.value?.click()
}

async function onFilePicked(e: Event) {
  const input = e.target as HTMLInputElement
  const file = input.files?.[0]
  const row = pendingRow.value
  // input 先清空：同一个文件连选两次，不清的话 change 不会再触发。
  input.value = ''
  if (!file || !row) return
  // 说明这张纸是什么。取消（value 为 null）也照传——备注是锦上添花，
  // 不该拦住上传本身。
  const { value } = await ElMessageBox.prompt(
    t('supplierRecon.fileNotePlaceholder'), t('supplierRecon.fileUpload'),
    { inputValue: file.name.replace(/\.[^.]+$/, '') },
  ).catch(() => ({ value: '' }))
  uploadingPO.value = String(row.poId)
  try {
    const signed = await post<{ key: string; uploadUrl: string }>(
      `/supplier-recon/${row.poId}/files/presign`, { fileName: file.name })
    const put = await fetch(signed.uploadUrl, { method: 'PUT', body: file })
    // fetch 对 4xx/5xx 不 reject，只把 ok 置 false。不显式检查的话，一个
    // 403 的直传会一路走到登记那一步，把一个根本不存在的 key 挂上去——
    // 列表里于是出现一个点开是 404 的链接，而页面写着「已上传」。
    if (!put.ok) throw new Error(`upload failed: ${put.status}`)
    const d = await post<{ items: ReconFile[] }>(`/supplier-recon/${row.poId}/files`, {
      key: signed.key, fileName: file.name, note: value ?? '',
    })
    files.value = { ...files.value, [String(row.poId)]: d.items ?? [] }
    ElMessage.success(t('supplierRecon.fileUploaded'))
  } catch {
    ElMessage.error(t('supplierRecon.fileFailed'))
  } finally {
    uploadingPO.value = ''
    pendingRow.value = null
  }
}

async function removeFile(row: Row, f: ReconFile) {
  await ElMessageBox.confirm(t('supplierRecon.fileRemoveWhy'), t('supplierRecon.fileRemove'), {
    type: 'warning',
  }).catch(() => 'cancel').then(async (r) => {
    if (r === 'cancel') return
    const d = await post<{ items: ReconFile[] }>(`/supplier-recon/files/${f.id}/remove`, {})
    files.value = { ...files.value, [String(row.poId)]: d.items ?? [] }
    ElMessage.success(t('supplierRecon.fileRemoved'))
  })
}

function openEntry(row: Row) {
  entryRow.value = row
  entryForm.value = { amount: '', isRefund: false, paidAt: '', note: '' }
  // 换新键：一次对话框就是一次意图。只在成功后 reset 是不够的——上一次
  // 提交如果响应丢在路上（键还留着），下一笔**真的是新的一笔**付款会被
  // 网关当成重放静默丢掉，而页面照样弹「已记下」。
  payIdem.reset()
  entryOpen.value = true
}

async function submitEntry() {
  if (!entryRow.value) return
  if (!entryForm.value.amount.trim()) {
    ElMessage.warning(t('supplierRecon.entryAmountRequired'))
    return
  }
  entryBusy.value = true
  try {
    await post(`/supplier-recon/${entryRow.value.poId}/payments`, {
      amount: entryForm.value.amount,
      isRefund: entryForm.value.isRefund,
      paidAt: entryForm.value.paidAt,
      note: entryForm.value.note,
    }, withIdempotency(payIdem))
    payIdem.reset()
    entryOpen.value = false
    ElMessage.success(t('supplierRecon.entrySaved'))
    await loadEntries(entryRow.value)
    reload()
  } catch { /* surfaced by the api layer */ } finally {
    entryBusy.value = false
  }
}

async function reverseEntry(row: Row, e: Entry) {
  // 冲销必须给理由，和撤销完成同一条纪律。
  const { value } = await ElMessageBox.prompt(
    t('supplierRecon.entryReverseWhy'), t('supplierRecon.entryReverse'),
    { inputPlaceholder: t('supplierRecon.entryReverseReason') },
  ).catch(() => ({ value: '' }))
  if (!value) return
  await post(`/supplier-recon/${row.poId}/payments/${e.allocationId}/reverse`, { reason: value })
  ElMessage.success(t('supplierRecon.entryReversed'))
  await loadEntries(row)
  reload()
}

// ── 确认核销完成 ──────────────────────────────────────────
const CLOSURE_CATEGORIES = ['SETTLED', 'LOSS', 'ROUNDING', 'CANCELLED', 'OTHER'] as const
const closeOpen = ref(false)
const closingBusy = ref(false)
const closing = ref<Row | null>(null)
const closeForm = ref({ category: 'SETTLED', note: '' })

function openClose(row: Row) {
  closing.value = row
  closeForm.value = { category: 'SETTLED', note: '' }
  closeOpen.value = true
}

async function submitClose() {
  if (!closing.value) return
  closingBusy.value = true
  try {
    await post(`/supplier-recon/${closing.value.poId}/close`, {
      category: closeForm.value.category, note: closeForm.value.note,
    })
    closeOpen.value = false
    ElMessage.success(t('supplierRecon.closed'))
    reload()
  } finally {
    closingBusy.value = false
  }
}

async function reopenRow(row: Row) {
  const { value } = await ElMessageBox.prompt(
    t('supplierRecon.reopenWhy', { no: row.poNo }), t('supplierRecon.reopen'),
    { inputPlaceholder: t('supplierRecon.reopenReason') },
  ).catch(() => ({ value: '' }))
  if (!value) return
  await post(`/supplier-recon/${row.poId}/reopen`, { reason: value })
  ElMessage.success(t('supplierRecon.reopened'))
  reload()
}

function reloadList() {
  page.value = 1
  void load()
}

function reload() {
  reloadList()
  void loadMetrics()
}

// 待核销 ⇄ 已完成是**同一个组件实例**——vue-router 原地复用，setup 和
// onMounted 都不会再跑一遍。不盯着它重新拉数据的话，切过去表头和按钮都
// 变了（isDone 是响应式的），表格里却还是上一页那批数据：对着一张从没
// 确认过的单点「撤销完成」。ReceivableDuePage 和 SourcingCasesListPage
// 都踩过同一个坑。
watch([isDone, isContractReview, isReimbursement, () => route.query.keyword], ([done, , , routeKeyword], [wasDone, , , oldKeyword]) => {
  if (routeKeyword !== oldKeyword) keyword.value = String(routeKeyword ?? '')
  if (done !== wasDone) {
    view.value = ''
    entries.value = {}
    files.value = {}
  }
  reload()
})
onMounted(reload)
</script>

<style scoped>
.page {
  display: flex;
  flex-direction: column;
  gap: 14px;
  width: 100%;
  max-width: 1680px;
  min-width: 0;
  margin: 0 auto;
}
.legacy-recon {
  display: flex;
  flex-direction: column;
  gap: 14px;
  min-width: 0;
}
:global(.finance-manual-dialog .el-dialog__body){max-height:calc(88vh - 120px);overflow-y:auto;padding:12px 20px}:global(.finance-manual-dialog .el-dialog__footer){border-top:1px solid #e5edf2;padding-top:12px}:global(.finance-manual-dialog .el-form-item){margin-bottom:14px}.manual-source-hint{font-size:12px;color:#6b7e8b;line-height:1.6;margin:0 0 14px}.manual-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 12px; }
@media (max-width: 640px) { .manual-grid { grid-template-columns: 1fr; } }
.finance-navigation {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 8px 16px;
  padding-bottom: 10px;
  border-bottom: 1px solid #dce8ed;
}
:global(.el-main.content:has(> .reimbursement-page)) {
  background: #fff;
  padding: 8px;
}
.page.reimbursement-page { max-width: none; gap: 6px; }
:global(.content.compact-module-lists > .page.reimbursement-page > .procurement-page-header) {
  min-height: 0;
  margin-bottom: 0;
  padding: 4px 12px;
}
.reimbursement-workspace { min-width: 0; }
.reimbursement-toolbar {
  margin-bottom: 6px;
  padding-bottom: 0;
  border-bottom: 0;
}
.reimbursement-create { margin-inline-start: auto; }
.due-filters {
  display: flex;
  gap: 6px;
  margin-bottom: 10px;
}
.due-filters :deep(.el-radio-button) {
  --el-radio-button-checked-bg-color: #eaf6fc;
  --el-radio-button-checked-border-color: #8ec5e1;
  --el-radio-button-checked-text-color: #155674;
}
.due-filters :deep(.el-radio-button__inner) {
  box-shadow: none;
  border: 1px solid var(--el-border-color);
  border-radius: 6px;
}
.due-filters :deep(.el-radio-button.is-active .el-radio-button__inner) {
  border-color: var(--el-radio-button-checked-border-color);
}
.due-count {
  margin-inline-start: 3px;
  font-weight: 700;
  font-variant-numeric: tabular-nums;
}
.due-count-overdue { color: #b42318; }
.due-count-unset { color: #8a540c; }
.panel {
  min-width: 0;
  padding: 14px 16px;
  border: 1px solid var(--el-border-color-lighter);
  border-color: #dceaf0;
  border-radius: 12px;
  background: #fff;
  box-shadow: 0 8px 26px rgba(25, 72, 91, .05);
}
.page :deep(.el-table) { --el-table-header-bg-color: #eef9fe; --el-table-header-text-color: #24323a; --el-table-row-hover-bg-color: #f0fbf6; }
.page :deep(.el-table th.el-table__cell) { border-bottom-color: #d9edf5; font-weight: 650; }
.filters {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  margin-bottom: 12px;
  flex-wrap: wrap;
}
.payment-search {
  display: flex;
  align-items: center;
  flex: 0 1 380px;
  min-width: 0;
  gap: 8px;
}
.business-filter { width: min(190px, 100%); }
.sub {
  font-size: 12px;
  color: var(--el-text-color-secondary);
}
.sub.over,
.num.over {
  color: var(--el-color-warning);
}
.negative {
  color: var(--el-color-danger);
}
.files {
  margin-top: 12px;
  padding-top: 10px;
  border-top: 1px solid var(--el-border-color-lighter);
}
.files-head {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
  margin-bottom: 6px;
}
.files-title {
  font-size: 13px;
  font-weight: 600;
}
.file-list {
  margin: 0;
  padding-left: 18px;
  line-height: 1.9;
}
.num {
  font-variant-numeric: tabular-nums;
}
.num.money {
  font-weight: 600;
}
.num.dim {
  color: var(--el-text-color-placeholder);
}
.payment-list-amount {
  display: block;
  text-align: right;
}
.payment-list-date {
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}
.supplier-payments-table .sub.overdue {
  color: #b42318;
}
.row-actions { display: flex; align-items: center; white-space: nowrap; }
.drop-arrow { margin-left: 7px; font-size: 10px; }
.detail-summary { margin-bottom: 18px; }
.detail-heading { margin: 0 0 10px; font-size: 15px; }
.po-no {
  font-variant-numeric: tabular-nums;
}
.doc-link {
  color: var(--el-color-primary);
  text-decoration: none;
}
.doc-link:hover {
  text-decoration: underline;
}
.pager {
  margin-top: 14px;
  justify-content: flex-end;
}
.close-target {
  margin: 0 0 10px;
  font-weight: 600;
}
.close-figures {
  display: flex;
  gap: 24px;
  margin-bottom: 14px;
}
.close-figures > div {
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.close-figures .warn {
  color: var(--el-color-warning);
}
@media (max-width: 768px) {
  .metrics { grid-template-columns: 1fr; }
  .metric + .metric { border-top: 1px solid #e5edf1; border-left: 0; }
  .panel { padding: 12px; }
  .filters { align-items: stretch; }
  .filters :deep(.el-input) { width: 100%; max-width: none !important; }
  .pager { justify-content: flex-start; overflow-x: auto; }
}
</style>
