<template>
  <div class="business-workspace business-list shipping-requirements-page">
    <WorkflowPageHeader v-if="!inquiryMode || !detailOpen" :title="mode === 'orders' ? t('shipping.ordersTitle') : t('shipping.executionInquiryTitle')" :description="mode === 'orders' ? t('shipping.ordersSubtitle') : t('shipping.d4Subtitle')"><template v-if="mode === 'orders' && auth.can('shipping:schedule:write')" #actions><el-button type="primary" @click="manualOrderId='';manualOpen=true">{{ $t('workflowText.recordHistoricalShippingOrder') }}</el-button></template></WorkflowPageHeader>
    <el-alert v-if="entryError" :title="entryError" type="error" :closable="false" class="entry-error"/>
    <ShippingScheduleDialog v-model="scheduleFormOpen" :handoff="detail || undefined" @saved="finishContractAction" />
    <ManualShippingOrderDialog v-model="manualOpen" :order-id="manualOrderId" :forwarders="forwarders" :carriers="carriers" @saved="manualSaved" />
    <el-dialog v-model="linkOpen" :title="$t('workflowText.linkContract')" width="520px" :close-on-click-modal="false">
      <p>{{ $t('workflowText.selectASalesContractOrMatchThe') }}</p>
      <ShippingContractNumberInput v-model="linkNumber" @selected="linkContractId=$event" style="width:100%" />
      <template #footer><el-button @click="linkOpen=false">{{ $t('masterDelete.close') }}</el-button><el-button type="primary" :loading="saving" @click="linkContract">{{ $t('workflowText.confirmLink') }}</el-button></template>
    </el-dialog>
    <section v-if="!inquiryMode" class="summary-strip">
      <div><strong>{{ activeCount }}</strong><span>{{ t('shipping.orderTotal') }}</span></div>
      <button type="button" @click="showOrderQueue('PENDING_APPROVAL')"><strong>{{ waitingCount }}</strong><span>{{ t('shipping.d4WaitingApproval') }}</span></button>
      <button type="button" @click="showOrderQueue('CONTRACT_AND_DELEGATED', 'PAYMENT_REQUESTED')"><strong>{{ awaitingScheduleCount }}</strong><span>{{ t('shipping.awaitingSchedule') }}</span></button>
    </section>
    <el-card v-if="!inquiryMode || !detailOpen" shadow="never" class="business-list-panel workbench">
      <el-radio-group v-if="mode === 'orders'" v-model="status" class="order-tabs" @change="contractStatus = ''; page = 1"><el-radio-button value="DRAFT">{{ t('shipping.orderTabs.draft') }}</el-radio-button><el-radio-button value="PENDING_APPROVAL">{{ t('shipping.orderTabs.approval') }}</el-radio-button><el-radio-button value="CONTRACT_AND_DELEGATED">{{ t('shipping.orderTabs.contractAndDelegated') }}</el-radio-button></el-radio-group>
      <div class="business-list-toolbar filters">
        <el-input v-model="keyword" :placeholder="t('shipping.executionInquirySearch')" clearable @keyup.enter="page = 1" />
        <el-select v-if="!inquiryMode && status === 'CONTRACT_AND_DELEGATED'" v-model="contractStatus" :placeholder="t('shipping.allStatuses')" :aria-label="t('common.status')" @change="page = 1">
          <el-option :label="t('shipping.allStatuses')" value="" />
          <el-option v-for="item in contractAndDelegatedStatuses" :key="item" :label="statusLabel(item)" :value="item" />
        </el-select>
        <el-select v-else-if="inquiryMode" v-model="status" :placeholder="t('common.status')" clearable @change="load()"><el-option v-for="item in statuses" :key="item" :label="statusLabel(item)" :value="item" /></el-select>
        <el-button @click="load()">{{ t('common.refresh') }}</el-button>
        <el-button v-if="handoffColumns.customized.value" link @click="handoffColumns.reset">{{ t('common.restoreColumnOrder') }}</el-button>
      </div>
      <el-table class="business-list-table" :data="pagedRows" @sort-change="listSort.change" v-loading="loading" @row-click="openRowDetail">
        <el-table-column :prop="column.key" :sortable="!['quoteProgress'].includes(column.key) ? 'custom' : false" v-for="column in handoffColumns.columns.value" :key="column.key" :min-width="column.minWidth" :width="column.width" :align="column.align" :show-overflow-tooltip="column.showOverflowTooltip">
          <template #header><ReorderableTableHeader :label="column.label" :hint="t('common.dragColumnHint')" :move-left-label="t('common.moveColumnLeft')" :move-right-label="t('common.moveColumnRight')" :can-move-left="handoffColumns.canMoveLeft(column.key)" :can-move-right="handoffColumns.canMoveRight(column.key)" @move-left="handoffColumns.moveBy(column.key,-1)" @move-right="handoffColumns.moveBy(column.key,1)" /></template>
          <template #default="{ row }">
            <div v-if="column.key==='contractNo'"><div class="contract-no">{{ row.manualOrderNo || row.contractNo }}</div><div v-if="!row.manualOrderNo" class="sub">{{ $t('workflowText.no') }} {{row.batchNo}} {{ $t('workflowText.batch') }}<span v-if="row.allocationStatus==='PENDING_ALLOCATION'"> {{ $t('workflowText.cargoPendingAllocation') }}</span></div><div v-if="row.manualOrderNo" class="sub">{{ $t('workflowText.salesContract') }}{{ row.contractNo || $t('shipping.unfilledTerm') }}</div><div v-if="row.manualOrderNo" class="sub">{{ $t('workflowText.historical') }} {{ Number(row.linkedContractId)>0 ? $t('workflowText.contractLinked') : (row.contractNo ? $t('workflowText.contractNotLinked') : $t('workflowText.salesContractNumberMissing')) }}</div></div>
            <span v-else-if="column.key==='customer'">{{ row.customerName || '—' }}</span>
            <span v-else-if="column.key==='route'">{{ row.portOfLoading || '—' }} → {{ row.portOfDischarge || '—' }}</span>
            <span v-else-if="column.key==='batchQuantity'">{{row.batchQuantity || "—"}}</span>
            <span v-else-if="column.key==='quoteProgress'">{{ progressLabel(row) }}</span>
            <template v-else-if="column.key==='parties'"><div>{{ row.finalForwarderName || t('shipping.d4NotConfirmed') }}</div><div class="sub">{{ row.actualCarrierName || row.carrierForwarder || '—' }}</div></template>
            <span v-else-if="column.key==='amount'" class="money">{{ row.amountMissing ? '—' : `${row.finalCurrency || row.currency} ${row.finalFreightAmount || row.freightAmount}` }}</span>
            <el-tag v-else-if="column.key==='status'" :type="rejectedDraft(row) ? 'danger' : statusType(row.status)" effect="plain">{{ orderStatusLabel(row) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column :label="t('common.actions')" width="125" fixed="right" align="center">
          <template #default="{row}">
            <span v-if="!inquiryMode && row.status==='DRAFT'" @click.stop>
              <el-dropdown trigger="click" @visible-change="(open:boolean)=>loadDraftActions(open,row)" @command="(action:string)=>runDraftAction(action,row)">
                <el-button type="primary" plain :disabled="saving">{{ t('orders.moreActions') }} ▾</el-button>
                <template #dropdown><el-dropdown-menu>
                  <el-dropdown-item command="view">{{ t('shipping.editDraft') }}</el-dropdown-item>
                  <el-dropdown-item v-if="auth.can('shipping:schedule:write')" command="submit" :disabled="menuDraft?.id!==row.id">{{ t('orders.submit') }}</el-dropdown-item>
                  <el-dropdown-item v-if="row.manualOrderNo && Number(row.linkedContractId)>0 && auth.can('export:contract:read')" command="contract">{{ $t('workflowText.viewSalesContract') }}</el-dropdown-item>
                  <el-dropdown-item v-if="row.manualOrderNo && !Number(row.linkedContractId) && auth.can('shipping:schedule:write')" command="link">{{ $t('workflowText.linkContract') }}</el-dropdown-item>
                  <el-dropdown-item v-if="row.manualOrderNo && auth.can('shipping:schedule:write')" command="editManual">{{ $t('workflowText.completeDetails') }}</el-dropdown-item>
                  <el-dropdown-item v-if="menuDraft?.canWithdrawDraft && menuDraft.id===row.id" command="withdraw" divided>{{ t('orders.withdrawDraft') }}</el-dropdown-item>
                </el-dropdown-menu></template>
              </el-dropdown>
            </span>
            <span v-else-if="!inquiryMode && row.status==='PENDING_APPROVAL'" @click.stop>
              <el-dropdown trigger="click" @visible-change="(open:boolean)=>loadApprovalActions(open,row)" @command="(action:string)=>runApprovalAction(action,row)">
                <el-button type="primary" plain :disabled="saving">{{ t('orders.moreActions') }} ▾</el-button>
                <template #dropdown><el-dropdown-menu>
                  <el-dropdown-item command="view">{{ t('shipping.approvalDetails') }}</el-dropdown-item>
                  <template v-if="menuApproval && menuApproval.order.id===row.id">
                    <el-dropdown-item v-if="menuApproval.taskId" command="approve">{{ t('todos.approve') }}</el-dropdown-item>
                    <el-dropdown-item v-if="menuApproval.taskId" command="reject">{{ t('todos.reject') }}</el-dropdown-item>
                    <el-dropdown-item v-if="menuApproval.order.canWithdrawApproval && auth.can('shipping:schedule:write')" command="withdraw" divided>{{ t('orders.withdrawApproval') }}</el-dropdown-item>
                  </template>
                </el-dropdown-menu></template>
              </el-dropdown>
            </span>
            <el-button v-else type="primary" plain @click.stop="handleRowAction(row)">{{ nextLabel(row) }}</el-button>
          </template>
        </el-table-column>
        <template #empty>{{ t('shipping.executionInquiryEmpty') }}</template>
      </el-table>
      <el-pagination class="pager" layout="total, sizes, prev, pager, next" :total="filteredRows.length" :page-size="pageSize" :current-page="page" :page-sizes="[20, 50, 100]" @current-change="page = $event" @size-change="pageSize = $event; page = 1" />
    </el-card>

    <article v-if="mode==='inquiry' && detailOpen && detail" class="quote-workspace">
      <section class="inquiry-detail-hero">
        <div class="inquiry-detail-title">
          <h2>{{ detail.contractNo }} · {{ t('shipping.todoBatchTitle',{n:detail.batchNo}) }}</h2>
          <el-button size="small" @click="backToInquiries">← {{ t('inquiryWorkspace.detail.back') }}</el-button>
        </div>
        <dl class="inquiry-detail-summary">
          <div><dt>{{ t('shipping.customer') }}</dt><dd>{{ detail.customerName || '—' }}</dd></div>
          <div><dt>{{ t('shipping.route') }}</dt><dd>{{ detail.portOfLoading || '—' }} → {{ detail.portOfDischarge || '—' }}</dd></div>
          <div><dt>{{ t('shipping.inquiryQuantity') }}</dt><dd>{{ batchQuantity || '—' }}</dd></div>
          <div><dt>{{ t('shipping.contractDeliveryDate') }}</dt><dd>{{ detail.contractDeliveryDate || t('shipping.unfilledTerm') }}</dd></div>
          <div><dt>{{ t('shipping.contractIncoterm') }}</dt><dd>{{ detail.contractIncoterm || t('shipping.unfilledTerm') }}</dd></div>
          <div><dt>{{ t('shipping.quoteProgress') }}</dt><dd>{{ progressLabel(detail) }}</dd></div>
          <div><dt>{{t(detail.compareQuotes?'shipping.negStateASSIGNED':'shipping.myPendingNegotiations')}}</dt><dd>{{tasks.filter(n=>n.status==='ASSIGNED' && (detail?.compareQuotes || n.assigneeId===auth.employeeId)).length}}</dd></div>
        </dl>
      </section>
      <div>
        <el-alert v-if="detail.status==='RETURNED'" type="warning" :closable="false" :title="detail.returnReason || t('shipping.d4Returned')"/>
        <el-alert v-if="detail.allocationStatus==='PENDING_ALLOCATION'" type="warning" :closable="false" :title="$t('workflowText.batchQuantitiesPendingConfirmationCargoDetailsAre')"/>
        <template v-if="quoteEditorOpen">
          <h3>{{t(editingOptionId?'shipping.editQuote':'shipping.addForwarderQuote')}}</h3>
          <el-form size="small" label-position="top" class="shipping-quote-entry" @submit.prevent>
            <div class="form-grid">
            <el-form-item :label="t('shipping.d4Forwarder')" required :error="quoteError('forwarder')"><el-select :model-value="form.finalForwarderId||undefined" @update:model-value="form.finalForwarderId=Number($event||0)" :placeholder="t('shipping.inquiryChooseForwarder')" filterable @change="selectForwarder"><el-option v-for="item in forwarders" :key="item.id" :label="item.name" :value="Number(item.id)" /></el-select></el-form-item>
              <el-form-item :label="t('shipping.quoteCurrency')" required :error="quoteError('currency')"><el-select v-model="form.finalCurrency"><el-option v-for="c in currencies" :key="c" :value="c"/></el-select></el-form-item>
            <el-form-item :label="`${t('shipping.d4Carrier')}（${t('shipping.carrierLater')}）`"><el-select :model-value="form.actualCarrierId||undefined" @update:model-value="form.actualCarrierId=Number($event||0)" :placeholder="t('shipping.inquiryCarrierOptional')" clearable filterable @change="selectCarrier"><el-option v-for="item in carriers" :key="item.id" :label="item.name" :value="Number(item.id)" /></el-select></el-form-item>
              <el-form-item :label="t('shipping.offerNote')" class="quote-note"><el-input v-model="quoteNote" type="textarea" :autosize="{minRows:1,maxRows:5}"/></el-form-item>
            </div>
            <h3>{{t('shipping.transportQuoteLines')}}</h3>
            <div class="batch-grid-scroll"><table class="batch-grid freight-entry-table">
              <colgroup><col class="check-col"><col><col class="qty-col"><col class="freight-col"><col class="laycan-col"></colgroup>
              <thead><tr>
              <th>{{t('shipping.quoteSelect')}}</th><th>{{t('shipping.specProduct')}}</th><th>{{t('shipping.cargoQuantity')}}</th><th>{{t('shipping.lineFreight')}}</th><th>{{t('shipping.laycan')}}</th>
            </tr></thead><tbody><tr v-for="line in editorLines" :key="line.item.contractItemId">
              <td class="batch-check"><el-checkbox v-model="line.checked" :disabled="!!editingOptionId || line.item.quoteClosed" :aria-label="line.item.specification"/></td>
              <td>{{line.item.productName}}<div class="sub">{{line.item.specification}}</div><div v-if="line.item.remark" class="sub">{{t('shipping.cargoDescription')}} · {{line.item.remark}}</div>
                <el-input v-model="line.supplement" class="cargo-description-input" :disabled="!line.checked" size="small" :placeholder="t('shipping.addCargoDescription')" :aria-label="t('shipping.addCargoDescription')"/>
              </td><td>{{number(line.item.quantity)}} {{line.item.uomCode}}</td>
              <td><el-form-item :error="lineError(line,'amount')"><el-input v-model="line.amount" :disabled="!line.checked" :aria-label="t('shipping.lineFreight')"><template #append>{{form.finalCurrency}}</template></el-input></el-form-item></td>
              <td><el-form-item :error="lineError(line,'laycan')"><el-date-picker v-model="line.dates" :disabled="!line.checked" type="daterange" value-format="YYYY-MM-DD" :start-placeholder="t('shipping.laycanStart')" :end-placeholder="t('shipping.laycanEnd')"/></el-form-item></td>
            </tr></tbody></table></div>
            <p v-if="!editorLines.length">{{t('shipping.noCargoDetails')}}</p>
            <div class="entry-actions"><el-button :disabled="saving" @click="quoteEditorOpen=false">{{t('shipping.backToQuotes')}}</el-button><el-button type="primary" :loading="saving" @click="saveDraft">{{t('shipping.saveQuote')}}</el-button></div>
          </el-form>
        </template>
        <template v-else>
          <div class="batch-tools">
            <el-tabs v-model="batchTab" class="batch-tabs">
              <el-tab-pane :label="t(detail.compareQuotes?'shipping.compareQuotes':'shipping.myQuotes')+' ('+requoteOptions.length+')'" name="quotes"/>
              <el-tab-pane :label="t('shipping.negTasks')+' ('+tasks.filter(n=>n.status!=='CANCELLED').length+')'" name="negotiations"/>
            </el-tabs>
            <div v-if="batchTab==='quotes'" class="batch-actions">
              <el-button v-if="requoteOptions.length" type="primary" plain @click="quoteDetailsOpen = true">{{ t('shipping.viewQuoteDetails') }}</el-button>
              <el-button v-if="requoteOptions.length" @click="exportVisibleQuotes">{{t('inquiryProducts.exportExcel')}}</el-button>
              <el-button v-if="canManageCandidates && detail.negotiationStatus!=='CLOSED'" type="primary" @click="clearCandidateForm();quoteEditorOpen=true">{{t('shipping.addForwarderQuote')}}</el-button>
            </div>
          </div>
          <section v-if="batchTab==='negotiations'">
            <p v-if="!tasks.length">{{t(detail.canOpenOrder?'shipping.legacyDraft':'shipping.noNegTasks')}}</p>
            <ShippingNegotiationTable v-if="tasks.length" :key="detail.id" :delegate="canManageOthers || (detail.compareQuotes && auth.can('shipping:negotiation:delegate'))" :tasks="tasks" :cargo="detail.cargoItems || []" :spec-label="specLabel" :editable="canManageCandidates" :manager="!!canSelectQuote" :handoff="detail.id" @updated="reloadNegotiations" @generated="afterGenerate"/>
            <el-button v-if="detail.canOpenOrder" @click="router.push({path:'/shipping/orders',query:{handoff:detail.id}})">{{t('shipping.openSelectedOrder')}}</el-button>
          </section>
          <template v-else>
            <div v-if="detail.canOpenOrder" class="selection-toolbar">

              <el-button v-if="detail.canOpenOrder" size="small" @click="router.push({path:'/shipping/orders',query:{handoff:detail.id}})">{{t(detail.status==='DRAFT'?'shipping.openQuoteDraft':'shipping.openSelectedOrder')}}</el-button>
            </div>
            <div v-if="canSelectQuote" class="selection-toolbar">
              <span aria-live="polite">{{t('shipping.checkedSpecs',{n:checkedOffers.length})}}</span>
              <el-button type="primary" size="small" :disabled="!checkedOffers.length || saving" @click="assignOpen=true">{{t('shipping.confirmAssign')}}</el-button>
            </div>
            <el-dialog v-model="assignOpen" :title="t('shipping.confirmAssign')" width="min(1000px, 94vw)" append-to-body :close-on-click-modal="false" :close-on-press-escape="!saving" :show-close="!saving">
              <el-table :data="checkedOffersSort.rows(checkedOffers)" @sort-change="checkedOffersSort.change" row-key="id" size="small" border max-height="440">
                <el-table-column :label="t('shipping.specProduct')" min-width="190"><template #default="{row}">{{specLabel(row.contractItemId)}}</template></el-table-column>
                <el-table-column sortable="custom" prop="forwarderName" :label="t('shipping.d4Forwarder')" min-width="140"><template #default="{row}">{{row.forwarderName}}<div>{{row.currency}} {{row.freightAmount}}</div></template></el-table-column>
                <el-table-column sortable="custom" :label="t('shipping.negOwner')" prop="createdByName" min-width="120"/>
                <el-table-column :label="t('shipping.dispatchRequirement')" min-width="190"><template #default="{row}">
                  <el-input v-model="instructions[row.id]" :disabled="saving" :aria-label="specLabel(row.contractItemId)" />
                  <span v-if="dispatchErrors[row.id]" role="alert" class="dispatch-error">{{dispatchErrors[row.id]}}</span>
                </template></el-table-column>
              </el-table>
              <template #footer><el-button :disabled="saving" @click="assignOpen=false">{{t('shipping.backToChecks')}}</el-button><el-button type="primary" :loading="saving" :disabled="!checkedOffers.length" @click="dispatchQuotes">{{t('shipping.dispatchCount',{n:checkedOffers.length})}}</el-button></template>
            </el-dialog>
            <el-dialog v-model="quoteDetailsOpen" :title="t('shipping.viewQuoteDetails')" width="min(1000px, 94vw)" append-to-body>
              <el-table :data="requoteOptionsSort.rows(requoteOptions)" @sort-change="requoteOptionsSort.change" row-key="id" size="small" border max-height="480" class="quote-details-table">
                <el-table-column :label="t('shipping.specProduct')" min-width="150">
                  <template #default="{ row }">{{ quoteSpecLabel(row) }}</template>
                </el-table-column>
                <el-table-column sortable="custom" :label="t('shipping.d4Forwarder')" prop="forwarderName" min-width="130" />
                <el-table-column sortable="custom" prop="freightAmount" :label="t('shipping.originalQuote')" min-width="120">
                  <template #default="{ row }"><strong>{{ quoteAmount(row) }}</strong></template>
                </el-table-column>
                <el-table-column sortable="custom" prop="laycan" :label="t('shipping.laycan')" min-width="170">
                  <template #default="{ row }">{{ laycanText(row) }}</template>
                </el-table-column>
                <el-table-column sortable="custom" :label="t('shipping.d4Carrier')" prop="actualCarrierName" min-width="115" />
                <el-table-column sortable="custom" prop="remark" :label="t('shipping.offerNote')" min-width="155">
                  <template #default="{ row }">{{ quoteNoteText(row.serviceOption, row.remark) }}</template>
                </el-table-column>
                <el-table-column sortable="custom" v-if="detail.compareQuotes" :label="t('shipping.quoteAuthor')" prop="createdByName" min-width="115" />
              </el-table>
            </el-dialog>
            <el-dialog :model-value="!!previewQuote" @close="previewQuote=null" :title="t('shipping.originalQuote')" width="min(580px, 94vw)" append-to-body>
              <el-descriptions v-if="previewQuote" :column="1" border size="small">
                <el-descriptions-item :label="t('shipping.specProduct')">{{quoteSpecLabel(previewQuote)}}</el-descriptions-item>
                <el-descriptions-item :label="t('shipping.d4Forwarder')">{{previewQuote.forwarderName}}</el-descriptions-item>
                <el-descriptions-item :label="t('shipping.originalQuote')">{{ quoteAmount(previewQuote) }}</el-descriptions-item>
                <el-descriptions-item :label="t('shipping.laycan')">{{laycanText(previewQuote)}}</el-descriptions-item>
                <el-descriptions-item v-if="previewQuote.actualCarrierName" :label="t('shipping.d4Carrier')">{{previewQuote.actualCarrierName}}</el-descriptions-item>
                <el-descriptions-item v-if="quoteNoteText(previewQuote.serviceOption,previewQuote.remark)" :label="t('shipping.offerNote')">{{quoteNoteText(previewQuote.serviceOption,previewQuote.remark)}}</el-descriptions-item>
              </el-descriptions>
            </el-dialog>
            <div v-if="quoteGroups.unmatched.length" class="unmatched-notice">
              {{ t('shipping.unmatchedQuoteHint', { count: quoteGroups.unmatched.length }) }}
              <strong v-if="quoteGroups.unmatched.length === 1">
                {{ quoteGroups.unmatched[0].forwarderName }} · {{ quoteAmount(quoteGroups.unmatched[0]) }}
              </strong>
            </div>
            <div class="batch-grid-scroll">
              <table class="batch-grid freight-compare-table">
                <thead><tr>
                  <th v-if="canSelectQuote" class="spec-check"><el-checkbox :model-value="eligibleLines.length>0 && checkedOffers.length===eligibleLines.length" :indeterminate="checkedOffers.length>0 && checkedOffers.length<eligibleLines.length" :disabled="!eligibleLines.length" @change="checkedItemIds=$event ? eligibleLines.map(l=>l.item.contractItemId) : []">{{t('shipping.selectFreight')}}</el-checkbox></th>
                  <th>{{t('shipping.specProduct')}}</th><th>{{t('shipping.cargoQuantity')}}</th><th>{{t('inquiryWorkspace.quotes.shippingQuote')}}</th><th>{{t('common.actions')}}</th>
                </tr></thead>
                <tbody><tr v-for="line in compareLines" :key="line.item.contractItemId">
                  <td v-if="canSelectQuote" class="spec-check"><el-checkbox :model-value="!!line.task || !!line.item.quoteClosed || checkedItemIds.includes(line.item.contractItemId)" :disabled="!!line.task || !!line.item.quoteClosed || !line.selected" :aria-label="specLabel(line.item.contractItemId)" @change="toggleSpec(line.item.contractItemId,!!$event)"/></td>
                  <td><strong>{{line.item.productName}}</strong><div class="sub">{{line.item.specification}}</div><div v-if="line.item.remark || line.item.cargoSupplement" class="sub">{{t('shipping.cargoDescription')}} · {{[line.item.remark,line.item.cargoSupplement].filter(Boolean).join(' · ')}}</div></td>
                  <td class="batch-qty">{{number(line.item.quantity)}} {{line.item.uomCode}}</td>
                  <td class="batch-offers">
                    <el-select v-if="line.offers.length" :placeholder="t('shipping.availableOffers', { count: line.offers.length })" :model-value="line.selected?.id" :aria-label="line.item.specification" popper-class="shipping-offer-menu" @update:model-value="chosenByItem[line.item.contractItemId]=$event">
                      <template v-if="line.selected" #label><strong>{{ quoteAmount(line.selected) }}</strong>　{{line.selected.forwarderName}}
                        <div class="sub">{{t('shipping.laycan')}} · {{laycanText(line.selected)}} <span v-if="detail.compareQuotes"> · {{line.selected.createdByName}}</span></div>
                      </template>
                      <el-option v-for="o in line.offers" :key="o.id" :value="o.id" :label="quoteAmount(o) + ' · ' + o.forwarderName">
                        <strong>{{ quoteAmount(o) }}</strong>　{{o.forwarderName}}
                        <div>{{t('shipping.laycan')}} · {{laycanText(o)}} <span v-if="detail.compareQuotes"> · {{o.createdByName}}</span></div>
                        <div v-if="o.actualCarrierName">{{t('shipping.d4Carrier')}} · {{o.actualCarrierName}}</div>
                        <div v-if="quoteNoteText(o.serviceOption,o.remark)">{{t('shipping.contractRemark')}} · {{quoteNoteText(o.serviceOption,o.remark)}}</div>
                      </el-option>
                    </el-select>
                    <span v-else>—</span>
                  </td>
                  <td>
                    <template v-if="line.item.quoteClosed"><el-button v-if="Number(line.item.draftHandoffId)>0" link type="primary" @click="router.push({path:'/shipping/orders',query:{handoff:line.item.draftHandoffId}})">{{t('shipping.openQuoteDraft')}}</el-button><span v-else>{{t('shipping.negStateGENERATED')}}</span></template>
                    <el-dropdown v-if="line.selected" trigger="click"><el-button link>{{t('orders.moreActions')}} ▾</el-button><template #dropdown><el-dropdown-menu>
                      <el-dropdown-item @click="previewQuote=line.selected">{{t('shipping.viewOffer')}}</el-dropdown-item>
                      <el-dropdown-item v-if="canManageCandidates && !line.task && !line.item.quoteClosed && (canManageOthers || line.selected.createdBy===auth.employeeId)" @click="editOption(line.selected!)">{{t('common.edit')}}</el-dropdown-item>
                      <el-dropdown-item v-if="canManageCandidates && !line.task && !line.item.quoteClosed && (canManageOthers || line.selected.createdBy===auth.employeeId)" @click="removeOption(line.selected!)">{{t('common.delete')}}</el-dropdown-item>
                    </el-dropdown-menu></template></el-dropdown>
                  </td>
                </tr>
                </tbody>
              </table>
            </div>
          </template>
        </template>
      </div>
    </article>

    <el-dialog v-if="compactOrderDetail && detail" v-model="detailOpen"
      :width="pendingApproval ? 'min(1120px, calc(100vw - 32px))' : 'min(1400px, calc(100vw - 32px))'"
      top="5vh" :close-on-click-modal="false" :close-on-press-escape="!saving" :show-close="!saving"
      destroy-on-close class="freight-draft-dialog">
      <template #header="{ titleId, titleClass }">
        <div class="freight-draft-header">
          <span :id="titleId" :class="titleClass">{{ detail.manualOrderNo || (detail.contractNo+' · '+t('shipping.todoBatchTitle',{n:detail.batchNo})) }}</span>
          <el-tag size="small" :type="rejectedDraft(detail) ? 'danger' : statusType(detail.status)">{{ orderStatusLabel(detail) }}</el-tag>
        </div>
      </template>
      <el-alert v-if="rejectedDraft(detail)" :title="detail.returnReason" type="warning" :closable="false" class="return-reason" />
      <el-descriptions border :column="3" size="small">
        <el-descriptions-item v-if="pendingApproval" :label="t('shipping.draftCustomer')">{{ detail.customerName || '—' }}</el-descriptions-item>
        <el-descriptions-item :label="t('shipping.d4Forwarder')">{{ detail.finalForwarderName || '—' }}</el-descriptions-item>
        <el-descriptions-item :label="t(Number(detail.inquiryParentId)>0?'shipping.agreedAmount':'shipping.d4Amount')">{{ detail.amountMissing ? '—' : draftMoney(detail.finalCurrency,detail.finalFreightAmount) }}</el-descriptions-item>
        <el-descriptions-item v-if="detail.negotiationAssignee" :label="t('shipping.negOwner')">{{ detail.negotiationAssignee || '—' }}</el-descriptions-item>
        <el-descriptions-item :label="t('shipping.draftRoute')">{{ [detail.portOfLoading, detail.portOfDischarge].filter(Boolean).join(' → ') || '—' }}</el-descriptions-item>
        <el-descriptions-item v-if="pendingApproval || (detail.laycanStart && detail.laycanEnd)" :label="t('shipping.laycan')">{{ laycanText(detail) }}</el-descriptions-item>
        <el-descriptions-item v-if="pendingApproval || detail.actualCarrierName" :label="t('shipping.d4Carrier')">{{ detail.actualCarrierName || '—' }}</el-descriptions-item>
        <el-descriptions-item v-if="pendingApproval" :label="t('todos.submitter')">{{ detail.operatorName || '—' }}</el-descriptions-item>
        <el-descriptions-item v-if="pendingApproval" :label="t('todos.submittedAt')">{{ approvalTime(detail.updatedAt) }}</el-descriptions-item>
        <el-descriptions-item v-if="detail.paymentTerms" :label="t('shipping.d4PaymentTerms')">{{ detail.paymentTerms }}</el-descriptions-item>
        <el-descriptions-item v-if="detail.finalEtd" :label="t('shipping.d4Etd')">{{ detail.finalEtd }}</el-descriptions-item>
        <el-descriptions-item v-if="detail.finalEta" :label="t('shipping.d4Eta')">{{ detail.finalEta }}</el-descriptions-item>
        <el-descriptions-item v-if="quoteNoteText(detail.finalServiceOption,detail.remark)" :label="t('shipping.offerNote')" :span="3"><span class="draft-note">{{ quoteNoteText(detail.finalServiceOption,detail.remark) }}</span></el-descriptions-item>
        <el-descriptions-item :label="t('shipping.contractDeliveryDate')">{{ detail.contractDeliveryDate || t('shipping.unfilledTerm') }}</el-descriptions-item>
        <el-descriptions-item :label="t('shipping.contractIncoterm')">{{ detail.contractIncoterm || t('shipping.unfilledTerm') }}</el-descriptions-item>
        <el-descriptions-item v-if="detail.sourceSalesRemark" :label="t('inquiryWorkspace.detail.salesRemark')" :span="3"><span class="draft-note">{{ detail.sourceSalesRemark }}</span></el-descriptions-item>
        <el-descriptions-item v-if="!Number(detail.inquiryParentId) && detail.negotiationRemark" :label="t('shipping.negRemark')" :span="3"><span class="draft-note">{{ detail.negotiationRemark }}</span></el-descriptions-item>
      </el-descriptions>
      <p v-if="!pendingApproval || detail.manualOrderNo" class="draft-source">{{ t('supplierRecon.exportContract') }}：{{ detail.contractNo || '—' }}<template v-if="!pendingApproval">　{{ t('shipping.draftCustomer') }}：{{ detail.customerName || '—' }}</template><span v-if="detail.manualOrderNo"> · {{ Number(detail.linkedContractId)>0 ? $t('workflowText.linked') : $t('workflowText.pendingLink') }}</span></p>
      <el-alert v-if="detail.allocationStatus==='PENDING_ALLOCATION'" :title="t('shipping.draftAllocationHint')" type="warning" :closable="false"/>
      <el-table :data="detail.cargoItems" size="small" :max-height="pendingApproval ? 'min(34vh, 320px)' : undefined" class="draft-cargo-table">
        <el-table-column :label="t('shipping.specProduct')" min-width="215">
          <template #default="{ row }">
            <strong>{{ row.productName }}</strong>
            <div class="sub">{{ [row.productCode, row.specification].filter(Boolean).join(' · ') }}</div>
          </template>
        </el-table-column>
        <el-table-column :label="t('shipping.cargoQuantity')" width="100" align="right">
          <template #default="{ row }">{{ number(row.quantity) }} {{ row.uomCode }}</template>
        </el-table-column>
        <el-table-column v-if="Number(detail.inquiryParentId)>0" :label="t('shipping.originalQuote')" width="150" align="right">
          <template #default>{{ draftMoney(detail.originalFreightCurrency, detail.originalFreightAmount) }}</template>
        </el-table-column>
        <el-table-column v-if="Number(detail.inquiryParentId)>0" :label="t('shipping.agreedAmount')" width="150" align="right">
          <template #default><strong>{{ draftMoney(detail.finalCurrency, detail.finalFreightAmount) }}</strong></template>
        </el-table-column>
        <el-table-column :label="t('shipping.contractRemark')" min-width="275">
          <template #default="{ row }">
            <div v-if="row.remark" class="draft-note">{{ t('shipping.draftContractRemark') }}：{{ row.remark }}</div>
            <div v-if="row.cargoSupplement" class="draft-note">{{ t('shipping.addCargoDescription') }}：{{ row.cargoSupplement }}</div>
            <div v-if="Number(detail.inquiryParentId)>0 && detail.negotiationRemark" class="draft-note">{{ t('shipping.negRemark') }}：{{ detail.negotiationRemark }}</div>
            <span v-if="!row.remark && !row.cargoSupplement && !(Number(detail.inquiryParentId)>0 && detail.negotiationRemark)">—</span>
          </template>
        </el-table-column>
      </el-table>
    </el-dialog>
    <el-dialog v-else-if="!inquiryMode && detail && contractAndDelegatedStatuses.includes(detail.status)" v-model="detailOpen"
      width="min(1540px, 96vw)" top="4vh" destroy-on-close :close-on-click-modal="false"
      :show-close="!saving" :close-on-press-escape="!saving" class="contract-work-dialog">
      <template #header="{ titleId }">
        <div class="contract-head" :class="{'schedule-head':preparingSchedule}">
          <span :id="titleId">{{ contractActionTitle }}</span>
          <span>{{ detail.manualOrderNo || detail.contractNo }} · {{ t('shipping.todoBatchTitle',{n:detail.batchNo}) }}</span>
          <small>{{ statusLabel(detail.status) }}</small>
        </div>
      </template>
      <div class="contract-body" :class="{'schedule-body':preparingSchedule}">
        <div class="contract-sections">
          <section class="sheet-section sheet-route">
            <h3>{{ t('shipping.transportGroup') }}</h3>
            <dl class="contract-facts">
              <div v-for="field in transportFields" :key="field[0]"><dt>{{ field[0] }}</dt><dd>{{ field[1] }}</dd></div>
            </dl>
            <el-button v-if="detail.manualOrderNo && !Number(detail.linkedContractId) && auth.can('shipping:schedule:write')" link @click="linkNumber=detail.contractNo;linkContractId='0';linkOpen=true">{{ $t('workflowText.linkContract') }}</el-button>
          </section>
          <section class="sheet-section sheet-contract">
            <h3>{{ t('shipping.forwarderGroup') }}</h3>
            <dl class="contract-facts">
              <div v-for="field in forwarderFields" :key="field[0]"><dt>{{ field[0] }}</dt><dd>{{ field[1] }}</dd></div>
            </dl>
            <dl v-if="canUploadSigned || detail.forwarderContractNo || detail.signedContractName" class="contract-facts contract-number-line">
              <div>
                <dt>{{ t('shipping.logisticsContractNo') }}</dt>
                <dd v-if="!canUploadSigned">{{ detail.forwarderContractNo || '—' }}</dd>
                <dd v-else class="contract-number-edit"><el-input v-model="form.forwarderContractNo" :aria-label="t('shipping.logisticsContractNo')" maxlength="80" :placeholder="t('shipping.contractNoPlaceholder')" size="small"/></dd>
              </div>
            </dl>
            <div v-if="detail.signedContractName || canUploadSigned" class="signed-file">
              <span class="signed-file-label">{{ t('shipping.signedFileLabel') }}</span>
              <div class="attachment-controls">
                <span v-if="detail.signedContractName" class="attachment-name" :title="detail.signedContractName">
                  <a v-if="detail.signedContractUrl" :href="detail.signedContractUrl" download @click.prevent="canPreviewSigned ? previewSigned=!previewSigned : downloadSignedContract()">{{ detail.signedContractName }}</a>
                  <template v-else>{{ detail.signedContractName }}</template>
                </span>
                <span v-if="detail.signedContractUploadedAt" class="attachment-time">
                  {{ t('contracts.uploadedAt') }}
                  <time :datetime="detail.signedContractUploadedAt">{{ shortUploadTime(detail.signedContractUploadedAt) }}</time>
                </span>
                <el-upload v-if="canUploadSigned" :auto-upload="false" :limit="1" :on-change="pickContract" :on-remove="() => contractFile=null" :disabled="saving">
                  <el-button size="small" :disabled="saving">{{ t(detail.signedContractName ? 'shipping.replaceContractFile' : 'shipping.d4ChooseContract') }}</el-button>
                </el-upload>
              </div>
            </div>
            <p v-if="actionError" role="alert" class="contract-error">{{ actionError }}</p>
            <p v-if="detail.status==='CONTRACT_VERIFIED'">{{ t('shipping.d4VerifiedBy',{name:detail.contractVerifiedByName || '—',at:detail.contractVerifiedAt || '—'}) }}</p>
            <div v-if="previewSigned && detail.signedContractUrl">
              <iframe v-if="canPreviewSigned" :src="detail.signedContractUrl" sandbox="" class="contract-preview" :title="detail.signedContractName"/>
              <el-button link @click="downloadSignedContract">{{ t('common.download') }}</el-button>
            </div>
          </section>
          <section class="sheet-section sheet-wide">
            <h3>{{ t('shipping.cargoDetails') }}</h3>
            <p v-if="detail.allocationStatus==='PENDING_ALLOCATION'">{{ t('shipping.draftAllocationHint') }}</p>
            <div class="contract-cargo"><table><thead><tr><th v-for="key in ['cargoProduct','cargoSpecification','cargoQuantity','contractRemark']" :key="key">{{ t('shipping.'+key) }}</th></tr></thead>
              <tbody><tr v-for="item in detail.cargoItems" :key="item.id"><td>{{ item.productName }} <small>{{ item.productCode }}</small></td><td>{{ item.specification || '—' }}</td><td>{{ number(item.quantity) }} {{ item.uomCode }}</td><td>{{ [item.remark,item.cargoSupplement].filter(Boolean).join(' · ') || '—' }}</td></tr></tbody></table>
              <small v-if="!detail.cargoItems?.length">{{ t('shipping.noCargoDetails') }}</small>
            </div>
          </section>
          <section class="sheet-section sheet-wide" v-if="Number(detail.scheduleId)>0">
            <h3>{{ t('shipping.scheduleGroup') }}</h3>
            <div v-loading="scheduleLoading">
              <dl v-if="scheduleInfo" class="contract-facts">
                <div v-for="field in scheduleFields" :key="field[0]"><dt>{{ field[0] }}</dt><dd>{{ field[1] || '—' }}</dd></div>
              </dl>
              <el-button v-else-if="!scheduleLoading" link @click="loadScheduleInfo(detail.scheduleId)">{{ t('common.refresh') }}</el-button>
            </div>
          </section>
          <ShippingPurchaseDeliverySummary v-if="preparingSchedule && auth.can('procurement:order:read')" :key="detail.id" :handoff-id="detail.id" hide-empty/>
        </div>
      </div>
      <template #footer>
        <div class="contract-footer" :class="{'schedule-footer':preparingSchedule}"><small>{{ detail.status==='APPROVED' ? t('shipping.afterSignedUpload') : '' }}</small>
          <el-button text :disabled="saving" @click="detailOpen=false">{{ t('common.close') }}</el-button>
          <el-button v-if="canUploadSigned && (detail.status==='APPROVED' || contractFile)" type="primary" :loading="saving" :disabled="!contractFile" @click="uploadContract">{{ t('shipping.d4Upload') }}</el-button>
          <el-button v-else-if="detail.status==='CONTRACT_UPLOADED' && auth.can('procurement:recon:write')" type="primary" :loading="saving" @click="verifyContract">{{ t('supplierRecon.approveFinance') }}</el-button>
          <el-button v-else-if="detail.status==='CONTRACT_VERIFIED' && auth.can('shipping:schedule:write')" type="primary" :loading="saving" @click="requestPayment">{{ t('shipping.d4RequestPayment') }}</el-button>
          <el-button v-else-if="detail.status==='PAYMENT_REQUESTED' && !Number(detail.scheduleId) && auth.can('shipping:schedule:write')" type="primary" @click="scheduleFormOpen=true">{{ t('shipping.createFromHandoff') }}</el-button>
        </div>
      </template>
    </el-dialog>
    <el-dialog v-else-if="!inquiryMode && detail" v-model="detailOpen" fullscreen :title="`${mode === 'inquiry' ? t('shipping.executionInquiryTitle') : t('shipping.ordersTitle')} · ${detail?.manualOrderNo || detail?.contractNo || ''}${detail && !detail.manualOrderNo ? ' · '+t('shipping.todoBatchTitle',{n:detail.batchNo}) : ''}`" destroy-on-close class="shipping-fullscreen-detail" :class="{'shipping-inquiry-dialog':mode==='inquiry'}">
      <div class="detail-content" :class="{'is-inquiry':mode==='inquiry'}">
      <template v-if="detail">
        <div v-if="detail.manualOrderNo" class="submit-selection"><span>{{ detail.manualOrderNo }} {{ $t('workflowText.salesContractNoLabel') }}{{ detail.contractNo || $t('shipping.unfilledTerm') }}（{{ Number(detail.linkedContractId)>0 ? $t('workflowText.linked') : $t('workflowText.pendingLink') }}）</span><el-button v-if="Number(detail.linkedContractId)>0 && auth.can('export:contract:read')" @click="router.push({path:'/contracts',query:{id:detail.linkedContractId}})">{{ $t('workflowText.viewSalesContract') }}</el-button><el-button v-if="auth.can('shipping:schedule:write') && !Number(detail.linkedContractId)" @click="linkNumber=detail.contractNo;linkContractId='0';linkOpen=true">{{ $t('workflowText.linkContract') }}</el-button><el-button v-if="auth.can('shipping:schedule:write') && ['DRAFT','RETURNED'].includes(detail.status)" @click="manualOrderId=detail.id;detailOpen=false;manualOpen=true">{{ $t('workflowText.completeDetails') }}</el-button></div>
        <div class="detail-hero"><div><span>{{ detail.customerName }} · {{detail.manualOrderNo ? $t('workflowText.historicalEntry') : t('shipping.todoBatchTitle',{n:detail.batchNo})}}</span><strong>{{ detail.portOfLoading || '—' }} → {{ detail.portOfDischarge || '—' }}</strong></div><div v-if="mode==='inquiry'" class="batch-total"><span>{{t('shipping.inquiryQuantity')}}</span><strong>{{batchQuantity||'—'}}</strong></div><el-tag :type="statusType(detail.status)" effect="plain">{{ statusLabel(detail.status) }}</el-tag></div>
        <p v-if="mode==='orders'" class="draft-source">{{ t('supplierRecon.exportContract') }}：{{ detail.contractNo || '—' }}　{{t('shipping.contractDeliveryDate')}}：{{detail.contractDeliveryDate || t('shipping.unfilledTerm')}}　{{t('shipping.contractIncoterm')}}：{{detail.contractIncoterm || t('shipping.unfilledTerm')}}</p>
        <p v-if="mode==='inquiry'" class="inquiry-next">{{progressLabel(detail)}}</p>
        <el-alert v-if="mode==='inquiry'&&detail.status==='RETURNED'" type="warning" :closable="false" class="return-reason" :title="detail.returnReason || t('shipping.d4Returned')"/>
        <section v-if="mode==='orders'&&detail.sourceSalesRemark?.trim()" class="source-sales-remark"><strong>{{ t('inquiryWorkspace.detail.salesRemark') }}</strong><p>{{ detail.sourceSalesRemark }}</p></section>
        <el-alert v-if="detail.allocationStatus==='PENDING_ALLOCATION'" :title="$t('workflowText.batchQuantitiesArePendingTheListCovers')" type="warning" :closable="false"/>
        <template v-if="mode==='orders'">
        <PresaleReference :json="detail.presaleReferencesJson"/>
        <section v-if="!detail.manualOrderNo && !detail.presaleReferencesJson" class="reference-card">
          <div class="section-title">{{ t('shipping.d4PresalesReference') }}<span>{{ t('shipping.d4ReferenceOnly') }}</span></div>
          <el-descriptions :column="2" size="small">
            <el-descriptions-item :label="t('shipping.d4Forwarder')">{{ detail.carrierForwarder || '—' }}</el-descriptions-item><el-descriptions-item :label="t('shipping.d4Plan')">{{ detail.serviceOptionName || '—' }}</el-descriptions-item>
            <el-descriptions-item :label="t('shipping.d4Amount')">{{ detail.currency }} {{ detail.freightAmount }}</el-descriptions-item><el-descriptions-item :label="t('shipping.d4Dates')">{{ detail.estimatedDeparture || '—' }} / {{ detail.estimatedArrival || '—' }}</el-descriptions-item>
          </el-descriptions>
        </section>
        <section class="cargo-card">
          <div class="section-title">{{ t('shipping.cargoDetails') }}<span>{{ t('shipping.cargoDetailsHint', { count: detail.cargoItems?.length || 0 }) }}</span></div>
          <el-table :data="cargoSort.rows(detail.cargoItems || [])" @sort-change="cargoSort.change" size="small">
            <el-table-column sortable="custom" prop="productName" :label="t('shipping.cargoProduct')" min-width="155"><template #default="{ row }"><strong>{{ row.productName }}</strong><div class="sub">{{ row.productCode || '—' }}</div></template></el-table-column>
            <el-table-column sortable="custom" prop="specification" :label="t('shipping.cargoSpecification')" min-width="190"><template #default="{ row }">{{ row.specification || '—' }}</template></el-table-column>
            <el-table-column sortable="custom" prop="quantity" :label="t('shipping.cargoQuantity')" width="120" align="right"><template #default="{ row }"><span class="money">{{ row.quantity }} {{ row.uomCode }}</span></template></el-table-column>
            <el-table-column sortable="custom" prop="remark" :label="t('shipping.contractRemark')" min-width="120"><template #default="{ row }">{{ [row.remark,row.cargoSupplement].filter(Boolean).join(' · ') || '—' }}</template></el-table-column>
            <template #empty>{{ t('shipping.noCargoDetails') }}</template>
          </el-table>
        </section>
        </template>
        <ShippingPurchaseRemarks v-if="mode==='orders' && detail" :key="detail.id" :handoff-id="detail.id"/>
        <ShippingHistoricalPurchases v-if="mode==='orders' && detail" :key="detail.id" :handoff-id="detail.id"/>
        <ShippingPurchaseDeliverySummary v-if="mode==='orders' && detail && auth.can('procurement:order:read')" :key="detail.id" :handoff-id="detail.id"/>
        <section v-if="mode === 'orders'" class="stage-card is-current">
          <div class="section-title"><b>1</b>{{ t('shipping.selectedPlan') }}<span>{{ t('shipping.selectedPlanHint') }}</span></div>
          <el-descriptions :column="2" border size="small">
            <el-descriptions-item :label="t('shipping.d4Forwarder')">{{ detail.finalForwarderName || '—' }}</el-descriptions-item>
            <el-descriptions-item :label="t('shipping.d4Carrier')">{{ detail.actualCarrierName || t('shipping.carrierLater') }}</el-descriptions-item>
            <el-descriptions-item :label="t('shipping.d4Amount')">{{ detail.finalCurrency }} {{ detail.finalFreightAmount }}</el-descriptions-item>
            <el-descriptions-item v-if="detail.laycanStart && detail.laycanEnd" :label="t('shipping.laycan')">{{ laycanText(detail) }}</el-descriptions-item>
            <el-descriptions-item v-if="detail.finalEtd" :label="t('shipping.d4Etd')">{{ detail.finalEtd || '—' }}</el-descriptions-item>
            <el-descriptions-item v-if="detail.finalEta" :label="t('shipping.d4Eta')">{{ detail.finalEta || '—' }}</el-descriptions-item>
            <el-descriptions-item v-if="detail.paymentTerms" :label="t('shipping.d4PaymentTerms')">{{ detail.paymentTerms || '—' }}</el-descriptions-item>
            <el-descriptions-item v-if="detail.negotiationRemark" :label="t('shipping.negRemark')">{{detail.negotiationRemark}}</el-descriptions-item>
            <el-descriptions-item :label="t('shipping.offerNote')"><span class="quote-note-text">{{quoteNoteText(detail.finalServiceOption,detail.remark)||'—'}}</span></el-descriptions-item>
          </el-descriptions>

          <p v-if="detail.status === 'PENDING_APPROVAL'" class="stage-note">{{ t('shipping.d4ApprovalHint') }}</p>
        </section>
        <section v-if="mode === 'orders'" class="stage-card" :class="{ 'is-current': ['APPROVED','CONTRACT_UPLOADED'].includes(detail.status) }">
          <div class="section-title"><b>2</b>{{ t('shipping.d4SignedContract') }}</div><p class="stage-note">{{t('supplierRecon.exportContract')}}：{{detail.contractNo}}　{{t('shipping.transportBatch')}}：{{t('shipping.todoBatchTitle',{n:detail.batchNo})}}</p><p v-if="detail.forwarderContractNo" class="stage-note">{{t('shipping.logisticsContractNo')}}：{{detail.forwarderContractNo}} <el-tag v-if="detail.forwarderContractNoGenerated" size="small" type="info">{{t('shipping.systemGenerated')}}</el-tag></p>
          <div v-if="detail.signedContractName" class="file-row"><a v-if="detail.signedContractUrl" :href="detail.signedContractUrl" target="_blank">{{ detail.signedContractName }}</a><span v-else>{{ detail.signedContractName }}</span><span>{{ detail.signedContractUploadedAt }}</span></div>
          <template v-if="['APPROVED','CONTRACT_UPLOADED'].includes(detail.status) && auth.can('shipping:schedule:write')"><el-form label-position="top"><el-form-item :label="t('shipping.optionalLogisticsContractNo')" style="max-width:420px"><el-input v-model="form.forwarderContractNo" maxlength="80" :placeholder="t('shipping.contractNoPlaceholder')" /></el-form-item></el-form><el-upload :auto-upload="false" :limit="1" :on-change="pickContract" :on-remove="() => contractFile = null"><el-button>{{ t('shipping.d4ChooseContract') }}</el-button></el-upload><div class="stage-actions"><el-button type="primary" :loading="saving" @click="uploadContract">{{ t('shipping.d4SaveContract') }}</el-button></div></template><p v-else-if="!detail.signedContractName" class="stage-note">{{ t('shipping.d4AfterApproval') }}</p>
          <el-alert v-if="detail.status === 'CONTRACT_UPLOADED'" type="warning" :closable="false" :title="t('shipping.awaitingFinance')" /><div v-if="detail.status === 'CONTRACT_UPLOADED' && auth.can('procurement:recon:write')" class="stage-actions"><el-button type="primary" :loading="saving" @click="verifyContract">{{ t('supplierRecon.approveFinance') }}</el-button></div>
          <div v-if="['PAYMENT_REQUESTED','SCHEDULED'].includes(detail.status)" class="submit-selection"><span>{{ t('shipping.delegatedHint') }}</span><el-button v-if="Number(detail.scheduleId || 0) > 0 || auth.can('shipping:schedule:write')" type="primary" @click="createSchedule">{{ Number(detail.scheduleId || 0) > 0 ? t('shipping.viewFormalSchedule') : t('shipping.createFromHandoff') }}</el-button></div>
        </section>
      </template>
      </div>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { useTableSort } from '../lib/tableSort'
import { uiText } from '../i18n'
import {shippingHandoffStage} from '../lib/shippingTodoEntry'
import ShippingNegotiationTable from '../components/ShippingNegotiationTable.vue'
import {type ShippingNegotiation} from '../lib/shippingInquiryView'
import {groupFreightQuotes,isActiveNegotiation,cargoQuantityTotals,inquiryStatusKey,quoteNoteText,quoteFieldErrors,quoteProgressKey} from '../lib/shippingInquiryView'
import {fulfillmentNumber as number} from '../lib/fulfillmentOverview'
import ShippingPurchaseDeliverySummary from '../components/ShippingPurchaseDeliverySummary.vue'
import ShippingPurchaseRemarks from '../components/ShippingPurchaseRemarks.vue'
import ShippingHistoricalPurchases from '../components/ShippingHistoricalPurchases.vue'
import PresaleReference from '../components/PresaleReference.vue'
import { computed, onMounted, onUnmounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox, type UploadFile } from 'element-plus'
import { del, get, post, quietErrors } from '../api'
import ShippingContractNumberInput from '../components/ShippingContractNumberInput.vue'
import ShippingScheduleDialog, { type ContractShippingHandoff } from '../components/ShippingScheduleDialog.vue'
import type { ShippingSchedule } from '../shipping'
import ManualShippingOrderDialog from '../components/ManualShippingOrderDialog.vue'
import { useAuthStore } from '../stores/auth'
import WorkflowPageHeader from '../components/WorkflowPageHeader.vue'
import ReorderableTableHeader from '../components/ReorderableTableHeader.vue'
import { getActionableApproval } from '../lib/approvalAction'
import { useTableColumnOrder, type TableColumnDefinition } from '../composables/useTableColumnOrder'
const listSort = useTableSort(() => { page.value = 1 })
const checkedOffersSort = useTableSort()
const requoteOptionsSort = useTableSort()
const cargoSort = useTableSort()

const entryError = ref('')
const props=withDefaults(defineProps<{mode?:'inquiry'|'orders'}>(),{mode:'inquiry'}); const mode=computed(()=>props.mode)
interface CargoItem { cargoSupplement?:string; quoteClosed?:boolean;draftHandoffId?:string; id:string;contractItemId:string;lineNo:number;productCode:string;productName:string;specification:string;quantity:string;uomCode:string;remark:string }
interface Handoff extends LaycanDates, ContractShippingHandoff {contractExpectedArrival?:string;operatorName?:string;contractDeliveryDate?:string;contractIncoterm?:string;originalFreightCurrency?:string;originalFreightAmount?:string;negotiationAssignee?:string;canWithdrawDraft?:boolean;canWithdrawApproval?:boolean;updatedAt:string;inquiryParentId?:string;negotiationStatus?:string; negotiationRemark?:string;visibleQuoteCount:number;compareQuotes:boolean;canOpenOrder:boolean;batchQuantity:string;presaleReferencesJson?:string;allocationStatus?:string; linkedContractId?:string; manualOrderNo?:string;amountMissing?:boolean; id:string;contractNo:string;customerName:string;batchNo:number;carrierForwarder:string;serviceOptionName:string;currency:string;freightAmount:string;portOfLoading:string;portOfDischarge:string;estimatedDeparture:string;estimatedArrival:string;remark:string;sourceSalesRemark:string;status:string;scheduleId:string;finalForwarderId:string;finalForwarderName:string;actualCarrierId:string;actualCarrierName:string;finalServiceOption:string;finalCurrency:string;finalFreightAmount:string;finalEtd:string;finalEta:string;paymentTerms:string;forwarderContractNo:string;forwarderContractNoGenerated?:boolean;returnReason:string;signedContractName:string;signedContractUrl:string;signedContractUploadedAt:string;contractVerifiedAt:string;contractVerifiedByName:string;paymentRequestedAt:string;cargoItems:CargoItem[] }
interface Party { id:string;name:string }
interface LaycanDates { laycanStart?:string; laycanEnd?:string }
function laycanText(value:LaycanDates){return value.laycanStart&&value.laycanEnd?`${value.laycanStart} – ${value.laycanEnd}`:'—'}
interface RequoteOption extends LaycanDates { contractItemId:string; id:string;handoffId:string;forwarderId:string;forwarderName:string;actualCarrierId:string;actualCarrierName:string;serviceOption:string;currency:string;freightAmount:string;remark:string;createdBy:string;createdByName:string;createdAt:string;updatedAt:string }
const linkOpen=ref(false),linkNumber=ref(''),linkContractId=ref('0')
async function linkContract(){if(!detail.value||saving.value)return;saving.value=true;try{await post(`/shipping/manual-orders/${detail.value.id}/link-contract`,{contract_id:linkContractId.value,contract_no:linkNumber.value});ElMessage.success(uiText('workflowText.linkedUsingSalesContractNumber'));linkOpen.value=false;if(detailOpen.value)await refreshDetail();else await load()}finally{saving.value=false}}
const auth=useAuthStore(),manualOpen=ref(false),manualOrderId=ref('')
async function manualSaved(scheduleId:string){detailOpen.value=false;if(Number(scheduleId)>0){await router.push(`/shipping/${scheduleId}`);return}await load()}
const { t }=useI18n(), route=useRoute(), router=useRouter(); const loading=ref(false),saving=ref(false),detailOpen=ref(false); const visibleHandoffs=ref<Handoff[]>([]),detail=ref<Handoff|null>(null),forwarders=ref<Party[]>([]),carriers=ref<Party[]>([]),requoteOptions=ref<RequoteOption[]>([]); const keyword=ref(''),status=ref(mode.value==='orders'?'DRAFT':''),page=ref(1),pageSize=ref(100),contractFile=ref<File|null>(null),editingOptionId=ref(0)
const handoffColumnDefaults=computed<TableColumnDefinition[]>(()=>{const columns:TableColumnDefinition[]=[
 {key:'contractNo',label:t('shipping.contractNo'),width:170},
 {key:'customer',label:t('shipping.customer'),minWidth:145,showOverflowTooltip:true},
 {key:'route',label:t('shipping.route'),minWidth:185,showOverflowTooltip:true},
 {key:'parties',label:t('shipping.d4FinalParties'),minWidth:200},
 {key:'amount',label:t('shipping.d4Amount'),width:140,align:'right'},
 {key:'status',label:t('common.status'),width:145,align:'center'},
];if(mode.value==='orders')return columns
 return [...columns.slice(0,3),{key:'batchQuantity',label:t('shipping.inquiryQuantity'),width:135},{key:'quoteProgress',label:t('shipping.quoteProgress'),minWidth:155}]
})
const handoffColumns=useTableColumnOrder(computed(()=>mode.value==='orders'?'shipping-order-list':'shipping-inquiry-list'),handoffColumnDefaults)
const contractAndDelegatedStatuses=['APPROVED','CONTRACT_UPLOADED','CONTRACT_VERIFIED','PAYMENT_REQUESTED','SCHEDULED']
const contractStatus = ref('')
const orderStatuses = new Set(['DRAFT', 'PENDING_APPROVAL', ...contractAndDelegatedStatuses])
const allOrders = computed(() => visibleHandoffs.value.filter(row => orderStatuses.has(row.status)))
const rows = computed(() => {
  if (mode.value === 'inquiry') return visibleHandoffs.value.filter(row => !status.value || row.status === status.value)
  if (status.value === 'CONTRACT_AND_DELEGATED') {
    return allOrders.value.filter(row => contractAndDelegatedStatuses.includes(row.status) && (!contractStatus.value || row.status === contractStatus.value))
  }
  return visibleHandoffs.value.filter(row => row.status === status.value)
})
function showOrderQueue(tab: string, filter = '') {
  keyword.value = ''
  status.value = tab
  contractStatus.value = filter
  page.value = 1
}
const statuses=computed(()=>mode.value==='orders'?['DRAFT','PENDING_APPROVAL','CONTRACT_AND_DELEGATED']:['WAITING_REQUOTE','RETURNED']), currencies=['USD','CNY','EUR','GBP','CAD','AUD','HKD']
const form=reactive({finalForwarderId:0,finalForwarderName:'',actualCarrierId:0,actualCarrierName:'',finalServiceOption:'',finalCurrency:'USD',finalFreightAmount:'',laycan:null as [string,string] | null,forwarderContractNo:'',remark:''})
const canEdit=computed(()=>['WAITING_REQUOTE','RETURNED','DRAFT'].includes(detail.value?.status||'')), canManageCandidates=computed(()=>mode.value==='inquiry'&&auth.can('shipping:schedule:write')&&['WAITING_REQUOTE','RETURNED'].includes(detail.value?.status||'')), filteredRows=computed(()=>{const k=keyword.value.trim().toLowerCase();return k?rows.value.filter(r=>[r.manualOrderNo,r.contractNo,r.customerName,r.finalForwarderName,r.actualCarrierName,r.portOfLoading,r.portOfDischarge].some(v=>String(v||'').toLowerCase().includes(k))):rows.value}), pagedRows=computed(()=>listSort.rows(filteredRows.value, {
 contractNo: row => row.manualOrderNo || row.contractNo,
 customer: row => row.customerName,
 route: row => [row.portOfLoading, row.portOfDischarge].filter(Boolean).join(' '),
 parties: row => row.finalForwarderName || row.actualCarrierName || row.carrierForwarder,
 amount: row => row.amountMissing ? '' : row.finalFreightAmount || row.freightAmount,
}).slice((page.value-1)*pageSize.value,page.value*pageSize.value)), activeCount=computed(()=>allOrders.value.length),waitingCount=computed(()=>allOrders.value.filter(r=>r.status==='PENDING_APPROVAL').length),awaitingScheduleCount=computed(()=>allOrders.value.filter(r=>r.status==='PAYMENT_REQUESTED').length)
const canManageOthers=ref(false)
const canSelectQuote=computed(()=>canManageCandidates.value && detail.value?.compareQuotes && auth.can('shipping:quote:select'))
function progressLabel(row:Handoff){
 if(row.negotiationStatus==='CLOSED')return t('shipping.quoteClosed')
 if(isActiveNegotiation(row.negotiationStatus))return t(`shipping.negState${row.negotiationStatus}`)
 const open=['WAITING_REQUOTE','RETURNED'].includes(row.status)
 const state=quoteProgressKey(open,row.compareQuotes,row.visibleQuoteCount)
 const count = row.visibleQuoteCount || 0
 if (row.compareQuotes && !open) return t('shipping.closedQuoteCount',{n:count})
 return t(state,{n:count})
}
const quoteNote=computed({get:()=>quoteNoteText(form.finalServiceOption,form.remark),set:(value:string)=>{form.finalServiceOption='';form.remark=value}})
const tasks=ref<ShippingNegotiation[]>([])
const activeTask=computed(()=>tasks.value.find(n=>isActiveNegotiation(n.status)))
const assignOpen=ref(false), previewQuote=ref<RequoteOption|null>(null)
const instructions=ref<Record<string,string>>({}),dispatchErrors=ref<Record<string,string>>({})
const batchTab=ref('quotes')
const quoteDetailsOpen = ref(false)
async function reloadNegotiations(){
  const id=detail.value?.id
  if(!id)return
  const result=await get<{tasks:ShippingNegotiation[]}>(`/shipping/contract-handoffs/${id}/negotiations`)
  if(detail.value?.id===id){
    tasks.value=result.tasks||[]
    const phase=detail.value.negotiationStatus==='CLOSED'?'CLOSED':activeTask.value?.status||tasks.value.find(n=>n.status!=='CANCELLED')?.status||''
    detail.value.negotiationStatus=phase
    const row=rows.value.find(r=>r.id===id)
    if(row)row.negotiationStatus=phase
  }
}
async function dispatchQuotes(){
  const batch=detail.value?.id
  if(!batch || saving.value || !canSelectQuote.value)return
  const submitted=[...checkedOffers.value]
  saving.value=true
  try{
    for(const quote of submitted){
      try{
        await post(`/shipping/contract-handoffs/${batch}/negotiations`,{action:'assign',option_id:quote.id,instruction:instructions.value[quote.id]?.trim()||''},quietErrors)
        if(detail.value?.id!==batch)return
        toggleSpec(quote.contractItemId,false)
        delete dispatchErrors.value[quote.id]
      }catch(error){
        if(detail.value?.id!==batch)return
        dispatchErrors.value[quote.id]=error instanceof Error?error.message:t('shipping.dispatchError')
      }
    }
    await reloadNegotiations()
    if(detail.value?.id===batch && !checkedOffers.value.length){
      assignOpen.value=false
      batchTab.value='negotiations'
    }
  }finally{saving.value=false}
}
async function afterGenerate(){
  const batch = detail.value?.id
  await refreshDetail()
  const updated = detail.value
  if (!updated || updated.id !== batch) return
  if (updated.negotiationStatus === 'CLOSED' || updated.status === 'DRAFT') {
    backToInquiries()
    return
  }
  batchTab.value='negotiations'
}
const chosenByItem=ref<Record<string,string>>({})
const checkedItemIds=ref<string[]>([])
const eligibleLines=computed(()=>compareLines.value.filter(line=>line.selected && !line.task && !line.item.quoteClosed))
const checkedOffers=computed(()=>eligibleLines.value.flatMap(line=>checkedItemIds.value.includes(line.item.contractItemId) && line.selected ? [line.selected] : []))
function toggleSpec(id:string,checked:boolean){
  checkedItemIds.value=checkedItemIds.value.filter(item=>item!==id)
  if(checked)checkedItemIds.value.push(id)
}
function specLabel(id:string){
 const row=detail.value?.cargoItems?.find(c=>String(c.contractItemId)===String(id))
 return row?[row.productName,row.specification].filter(Boolean).join(' · '):t('shipping.legacyFreight')
}
const quoteGroups = computed(() => groupFreightQuotes(detail.value?.cargoItems ?? [], requoteOptions.value))

function quoteSpecLabel(quote: RequoteOption) {
  if (!quote.contractItemId || String(quote.contractItemId) === '0') return t('shipping.legacyFreight')
  if (!quoteGroups.value.byItem.has(String(quote.contractItemId))) return t('shipping.quoteSpecNeedsReview')
  return specLabel(quote.contractItemId)
}

function quoteAmount(quote: RequoteOption) {
  return quote.currency + ' ' + quote.freightAmount
}

const compareLines=computed(()=>(detail.value?.cargoItems||[]).map(item=>{
 const offers = quoteGroups.value.byItem.get(String(item.contractItemId)) ?? []
 const task=tasks.value.find(n=>isActiveNegotiation(n.status) && n.original.contractItemId===item.contractItemId)
 const selected=offers.find(o=>o.id===(chosenByItem.value[item.contractItemId]||task?.original.id))||(offers.length===1?offers[0]:undefined)
 return {item,offers,selected,task}
}))
type EditorLine={item:CargoItem;supplement:string;checked:boolean;amount:string;dates:[string,string]|null}
const editorLines=ref<EditorLine[]>([])
function initLines(option?:RequoteOption){
 editorLines.value=(detail.value?.cargoItems||[]).filter(c=>!option||c.contractItemId===option.contractItemId).map(item=>({
   item,supplement:item.cargoSupplement || '',checked:!!option,amount:option?.freightAmount||'',dates:option?.laycanStart&&option.laycanEnd?[option.laycanStart,option.laycanEnd]:null
 }))
}
function lineError(line:EditorLine,field:'laycan'|'amount'){
 if(!quoteSaveAttempted.value||!line.checked)return ''
 const key=quoteFieldErrors({...form,finalFreightAmount:line.amount,laycan:line.dates})[field]
 return key?t(key):''
}
async function exportVisibleQuotes(){
  if(!detail.value)return
  const {utils,writeFile}=await import('xlsx')
  const fields=[t('shipping.specProduct'),t('shipping.d4Forwarder'),t('shipping.d4Amount'),t('shipping.laycan'),t('shipping.d4Carrier'),t('shipping.contractRemark')]
  if(detail.value.compareQuotes)fields.push(t('shipping.quoteAuthor'))
  const data=requoteOptions.value.map(o=>{
    const values=[quoteSpecLabel(o),o.forwarderName,quoteAmount(o),laycanText(o),o.actualCarrierName,quoteNoteText(o.serviceOption,o.remark)]
    if(detail.value?.compareQuotes)values.push(o.createdByName)
    return values
  })
  const workbook=utils.book_new()
  utils.book_append_sheet(workbook,utils.aoa_to_sheet([fields,...data]),'Quotes')
  writeFile(workbook,detail.value.contractNo+'-'+detail.value.batchNo+'.xlsx')
}
const quoteEditorOpen=ref(false)
const quoteSaveAttempted = ref(false)
const quoteErrors = computed(() => quoteFieldErrors(form))
function quoteError(field: keyof typeof quoteErrors.value) {
  const key = quoteErrors.value[field]
  return quoteSaveAttempted.value && key ? t(key) : ''
}
watch(detailOpen, open => {
  if (!open) {
    quoteEditorOpen.value = false
    quoteDetailsOpen.value = false
  }
})
const batchQuantity=computed(()=>cargoQuantityTotals(detail.value?.cargoItems||[]).map(row=>`${number(row.quantity)} ${row.unit}`).join(' / '))
function statusLabel(v:string){
 if(mode.value==='orders' && v==='PAYMENT_REQUESTED')return t('shipping.awaitingSchedule')
 if(mode.value==='orders' && v==='CONTRACT_VERIFIED')return t('shipping.awaitingPaymentRequest')
 return v==='CONTRACT_AND_DELEGATED'?t('shipping.orderTabs.contractAndDelegated'):t(inquiryStatusKey(v))} function statusType(v:string){if(v==='RETURNED')return 'danger';if(v==='WAITING_REQUOTE'||v==='DRAFT'||v==='PENDING_APPROVAL'||v==='CONTRACT_UPLOADED')return 'warning';if(v==='PAYMENT_REQUESTED')return 'success';return 'info'} function nextLabel(r:Handoff){if(mode.value==='inquiry' && isActiveNegotiation(r.negotiationStatus))return t('shipping.negTasks');if(mode.value==='inquiry')return t(r.compareQuotes?'shipping.compareQuotes':r.visibleQuoteCount?'shipping.viewMyQuotes':'shipping.d4Start');if(r.status==='RETURNED')return t('shipping.todoRetryInquiry');if(r.status==='WAITING_REQUOTE')return t('shipping.d4Start');if(r.status==='DRAFT')return t('shipping.editDraft');if(r.status==='PENDING_APPROVAL')return t('shipping.approvalDetails');if(r.status==='APPROVED')return t('shipping.d4Upload');if(['PAYMENT_REQUESTED','SCHEDULED'].includes(r.status))return Number(r.scheduleId||0)>0?t('shipping.viewFormalSchedule'):t('shipping.createFromHandoff');return t('shipping.d4View')}
function handleRowAction(r:Handoff){if(mode.value==='inquiry'){openRowDetail(r);return}void openDetail(r)}
const inquiryMode=computed(()=>mode.value==='inquiry')
function backToInquiries(){
  const {handoff,...query}=route.query
  detailOpen.value=false
  if(handoff) void router.replace({path:route.path,query})
}
function openRowDetail(row:Handoff){
  if(inquiryMode.value) void router.push({path:route.path,query:{...route.query,handoff:row.id}})
  else void openDetail(row)
}
function clearCandidateForm(){initLines();quoteSaveAttempted.value=false;editingOptionId.value=0;Object.assign(form,{finalForwarderId:0,finalForwarderName:'',actualCarrierId:0,actualCarrierName:'',finalServiceOption:'',finalCurrency:detail.value?.currency||'USD',finalFreightAmount:'',laycan:null,remark:''})}
function fillForm(r:Handoff){form.forwarderContractNo=r.forwarderContractNo||''}
async function load(resetPage = true) {
  loading.value = true
  try {
    const result = await get<{ handoffs: Handoff[] }>('/shipping/contract-handoffs', { view: mode.value })
    visibleHandoffs.value = result.handoffs ?? []
    page.value = resetPage ? 1 : Math.min(page.value, Math.max(1, Math.ceil(filteredRows.value.length / pageSize.value)))
  } finally {
    loading.value = false
  }
}
async function loadParties(){if(!auth.can('masterdata:supplier:read'))return;const [f,c]=await Promise.all([get<{suppliers:Party[]}>('/suppliers',{page_size:200,status:'ACTIVE',business_type:'FORWARDER'}),get<{suppliers:Party[]}>('/suppliers',{page_size:200,status:'ACTIVE',business_type:'CARRIER'})]);forwarders.value=f.suppliers??[];carriers.value=c.suppliers??[]}
async function loadOptions(){if(!detail.value){requoteOptions.value=[];return}const id=detail.value.id;const d=await get<{options:RequoteOption[];canManageOthers:boolean}>(`/shipping/contract-handoffs/${id}/requote-options`);if(detail.value?.id!==id)return;canManageOthers.value=d.canManageOthers===true;requoteOptions.value=d.options??[]}
let detailRequest=0,routeRequest=0
async function openDetail(r:Handoff,loaded?:Handoff){
 instructions.value={};dispatchErrors.value={};quoteDetailsOpen.value=false;previewQuote.value=null;checkedItemIds.value=[];chosenByItem.value={};batchTab.value='quotes';tasks.value=[];assignOpen.value=false
 previewSigned.value=false;actionError.value='';scheduleInfo.value=undefined
 const request=++detailRequest
 canManageOthers.value=false;detail.value=null;detailOpen.value=true;contractFile.value=null;requoteOptions.value=[]
 try{
  const handoff=loaded||(await get<{handoff:Handoff}>(`/shipping/contract-handoffs/${r.id}`,{view:mode.value},quietErrors)).handoff
  if(request!==detailRequest)return
  detail.value=handoff
  if(mode.value==='orders' && Number(handoff.scheduleId)>0)void loadScheduleInfo(handoff.scheduleId)
  if(canManageCandidates.value)clearCandidateForm();else fillForm(handoff)
  if(mode.value==='inquiry'){
    await Promise.all([loadOptions(),reloadNegotiations()])
    if(request===detailRequest && activeTask.value)batchTab.value='negotiations'
  }
 }catch{
  if(request!==detailRequest)return
  detailOpen.value=false;detail.value=null;entryError.value=t('shipping.todoOpenError')
 }
} function selectForwarder(id:number){form.finalForwarderName=forwarders.value.find(x=>Number(x.id)===Number(id))?.name||''} function selectCarrier(id:number){form.actualCarrierName=carriers.value.find(x=>Number(x.id)===Number(id))?.name||''} async function refreshDetail(){if(!detail.value)return;await openDetail(detail.value);await load()}
const menuApproval = ref<{ order: Handoff; taskId: string } | null>(null)
let approvalMenuRequest = 0
async function loadApprovalActions(open: boolean, row: Handoff) {
  if (!open) return
  const request = ++approvalMenuRequest
  menuApproval.value = null
  const [order, approval] = await Promise.allSettled([
    get<{handoff:Handoff}>(`/shipping/contract-handoffs/${row.id}`, { view: 'orders' }, quietErrors),
    getActionableApproval('SHIPPING_REQUOTE', row.id),
  ])
  if (request !== approvalMenuRequest || order.status !== 'fulfilled') return
  const handoff = order.value.handoff
  if (handoff.status !== 'PENDING_APPROVAL') return
  menuApproval.value = {
    order: handoff,
    taskId: approval.status === 'fulfilled' ? approval.value?.taskId || '' : '',
  }
}

async function runApprovalAction(action: string, row: Handoff) {
  if (action === 'view') {
    await openDetail(row)
    return
  }
  const approval = menuApproval.value
  if (!approval || approval.order.id !== row.id || saving.value) return
  if (action === 'withdraw' && approval.order.canWithdrawApproval && auth.can('shipping:schedule:write')) {
    await withdrawDraft('PENDING_APPROVAL', approval.order)
  }
  if (approval.taskId && (action === 'approve' || action === 'reject')) {
    await actOnApproval(approval.order, approval.taskId, action === 'approve' ? 'APPROVE' : 'REJECT')
  }
}

async function actOnApproval(row: Handoff, taskId: string, action: 'APPROVE' | 'REJECT') {
  saving.value = true
  try {
    let comment = ''
    if (action === 'APPROVE') {
      await ElMessageBox.confirm(t('orders.approveConfirm', { no: row.manualOrderNo || row.contractNo }), t('todos.approve'), { confirmButtonText: t('todos.approve'), cancelButtonText: t('common.cancel') })
    } else {
      const result = await ElMessageBox.prompt(t('orders.rejectReasonHint'), t('todos.reject'), {
        inputType: 'textarea', inputValidator: value => Boolean(value?.trim()) || t('todos.commentRequired'),
        confirmButtonText: t('todos.reject'), cancelButtonText: t('common.cancel'),
      })
      comment = result.value.trim()
    }
    await post(`/approvals/tasks/${taskId}/act`, { action, comment }, quietErrors)
    ElMessage.success(t('todos.acted'))
    await refreshApprovalList(row.id)
  } catch (error) {
    await handleApprovalError(error, row.id)
  } finally {
    saving.value = false
  }
}

async function refreshApprovalList(orderId: string) {
  ++approvalMenuRequest
  menuApproval.value = null
  detailOpen.value = false
  await load(false)
  // The approval service publishes the decision before shipping updates its list.
  for (let attempt = 0; attempt < 5 && rows.value.some(row => row.id === orderId && row.status === 'PENDING_APPROVAL'); attempt++) {
    await new Promise(resolve => setTimeout(resolve, 500))
    await load(false)
  }
}

async function handleApprovalError(error: unknown, orderId: string) {
  if (error === 'cancel' || error === 'close') return
  const { code, message } = (error ?? {}) as { code?: string; message?: string }
  if (['AP_INSTANCE_FINISHED', 'AP_TASK_ALREADY_ACTED', 'AP_TASK_NOT_CURRENT', 'AP_WITHDRAW_FINISHED', 'SHIPPING_NEGOTIATION_CHANGED'].includes(code ?? '')) {
    ElMessage.warning(t('shipping.approvalAlreadyChanged'))
    await refreshApprovalList(orderId)
    return
  }
  ElMessage.error(message || t('common.requestFailed'))
}
function requotePayload(){return {option_id:editingOptionId.value,final_forwarder_id:form.finalForwarderId,final_forwarder_name:form.finalForwarderName,actual_carrier_id:form.actualCarrierId,actual_carrier_name:form.actualCarrierName,final_service_option:form.finalServiceOption,final_currency:form.finalCurrency,final_freight_amount:form.finalFreightAmount,laycan_start:form.laycan?.[0],laycan_end:form.laycan?.[1],remark:form.remark}}
function editOption(option:RequoteOption){initLines(option);quoteSaveAttempted.value=false;editingOptionId.value=Number(option.id);Object.assign(form,{finalForwarderId:Number(option.forwarderId),finalForwarderName:option.forwarderName,actualCarrierId:Number(option.actualCarrierId||0),actualCarrierName:option.actualCarrierName||'',finalServiceOption:option.serviceOption,finalCurrency:option.currency,finalFreightAmount:option.freightAmount,laycan:option.laycanStart&&option.laycanEnd?[option.laycanStart,option.laycanEnd]:null,remark:option.remark||''});quoteEditorOpen.value=true}
async function saveDraft(){
  if (saving.value) return
  quoteSaveAttempted.value = true
  const lines=editorLines.value.filter(l=>l.checked)
  if(!lines.length){ElMessage.warning(t('shipping.selectSpecFirst'));return}
  if(quoteError('forwarder')||quoteError('currency')||lines.some(l=>lineError(l,'amount')||lineError(l,'laycan')))return
  saving.value=true;try{await post(`/shipping/contract-handoffs/${detail.value?.id}/draft`,{...requotePayload(),lines:lines.map(l=>({contract_item_id:l.item.contractItemId,...(l.supplement !== (l.item.cargoSupplement || '') ? {cargo_supplement:l.supplement,previous_cargo_supplement:l.item.cargoSupplement || ''} : {}),amount:l.amount,laycan_start:l.dates?.[0],laycan_end:l.dates?.[1]}))});ElMessage.success(t(editingOptionId.value?'shipping.candidateUpdated':'shipping.candidateSaved'));await loadOptions();quoteEditorOpen.value=false;clearCandidateForm();await refreshDetail()}finally{saving.value=false}}
async function removeOption(option:RequoteOption){try{await ElMessageBox.confirm(t('shipping.deleteQuoteConfirm',{name:option.forwarderName,amount:option.currency+' '+option.freightAmount}),t('common.delete'),{type:'warning'})}catch{return}await del(`/shipping/contract-handoffs/${detail.value?.id}/requote-options/${option.id}`);ElMessage.success(t('shipping.candidateDeleted'));await loadOptions();if(editingOptionId.value===Number(option.id))clearCandidateForm();await refreshDetail()}

const pendingApproval = computed(() => detail.value?.status === 'PENDING_APPROVAL')
const compactOrderDetail = computed(() => !inquiryMode.value && (pendingApproval.value || detail.value?.status === 'DRAFT'))
function rejectedDraft(row: Handoff) {
  return row.status === 'DRAFT' && Boolean(row.returnReason)
}
function orderStatusLabel(row: Handoff) {
  return rejectedDraft(row) ? t('todos.doc.REJECTED') : statusLabel(row.status)
}
function approvalTime(value: string) {
  const date = new Date(value)
  return Number.isNaN(date.getTime()) ? '—' : date.toLocaleString()
}
function draftMoney(currency?:string,amount?:string){
  return amount ? currency+' '+Number(amount).toLocaleString(undefined,{minimumFractionDigits:2,maximumFractionDigits:2}) : '—'
}
const menuDraft=ref<Handoff|null>(null)
let menuRequest=0
async function loadDraftActions(open:boolean,row:Handoff){
  if(!open || !auth.can('shipping:schedule:write'))return
  const request=++menuRequest
  menuDraft.value=null
  const {handoff}=await get<{handoff:Handoff}>(`/shipping/contract-handoffs/${row.id}`,{view:'orders'})
  if(request===menuRequest && handoff.status==='DRAFT')menuDraft.value=handoff
}
async function runDraftAction(action:string,row:Handoff){
  if(action==='view'){await openDetail(row);return}
  if(row.manualOrderNo && action==='contract'){await router.push({path:'/contracts',query:{id:row.linkedContractId}});return}
  if(row.manualOrderNo && action==='link'){detail.value=row;linkNumber.value=row.contractNo;linkContractId.value='0';linkOpen.value=true;return}
  if(row.manualOrderNo && action==='editManual'){manualOrderId.value=row.id;manualOpen.value=true;return}
  const draft=menuDraft.value
  if(!draft || draft.id!==row.id || saving.value)return
  if(action==='withdraw' && draft.canWithdrawDraft)await withdrawDraft('DRAFT',draft)
  if(action==='submit')await submitDraftRow(draft)
}
async function submitDraftRow(row:Handoff){
  if(saving.value)return
  saving.value=true
  try{
    await post(`/shipping/contract-handoffs/${row.id}/requote`,{})
    ElMessage.success(t('shipping.d4Submitted'))
    status.value='PENDING_APPROVAL'
    if(detailOpen.value && detail.value?.id===row.id)await refreshDetail()
    else await load()
  }finally{saving.value=false}
}
async function withdrawDraft(expected:'DRAFT'|'PENDING_APPROVAL',row=detail.value){
  if(!row || saving.value || row.status!==expected)return
  const draft=expected==='DRAFT'
  const label=t(draft?'orders.withdrawDraft':'orders.withdrawApproval')
  saving.value=true
  try{
    await ElMessageBox.confirm(t(draft?'shipping.returnToNegotiationHint':'shipping.returnToDraftHint'),label,{confirmButtonText:label,cancelButtonText:t('common.cancel')})
    await post(`/shipping/contract-handoffs/${row.id}/withdraw`,{expected_status:expected,expected_revision:row.updatedAt},quietErrors)
    if(draft){
      await router.push({path:'/shipping/requirements',query:{handoff:row.inquiryParentId}})
    }else{
      ElMessage.success(t('shipping.approvalWithdrawn'))
      await refreshApprovalList(row.id)
    }
  }catch(error){
    await handleApprovalError(error, row.id)
  }finally{saving.value=false}
}
const scheduleFormOpen=ref(false), previewSigned=ref(false), actionError=ref('')
const scheduleInfo=ref<ShippingSchedule>(), scheduleLoading=ref(false)
const preparingSchedule=computed(()=>detail.value?.status==='PAYMENT_REQUESTED' && !Number(detail.value.scheduleId))
const canPreviewSigned=computed(()=>/[.](pdf|png|jpe?g|webp)$/i.test(detail.value?.signedContractName || ''))
function shortUploadTime(value:string){
 const match=value.match(/^(\d{4}-\d\d-\d\d)[ T](\d\d:\d\d)/)
 return match ? match[1]+' '+match[2] : value
}
const canUploadSigned=computed(()=>!!detail.value && ['APPROVED','CONTRACT_UPLOADED'].includes(detail.value.status) && auth.can('shipping:schedule:write'))
const contractActionTitle=computed(()=>t('shipping.'+({APPROVED:'d4Upload',CONTRACT_UPLOADED:'d4SignedContract',CONTRACT_VERIFIED:'d4RequestPayment',PAYMENT_REQUESTED:'createFromHandoff',SCHEDULED:'viewFormalSchedule'}[detail.value?.status as string] || 'ordersTitle')))
const transportFields=computed(()=>{
 const h=detail.value
 if(!h)return []
 return [
  [t('shipping.route'),[h.portOfLoading || '—',h.portOfDischarge || '—'].join(' → ')],
  [t('shipping.customer'),h.customerName],
  [t('shipping.inquiryQuantity'),h.batchQuantity || batchQuantity.value],
  [t('shipping.laycan'),[h.laycanStart,h.laycanEnd].filter(Boolean).join(' – ')],
  [t('shipping.contractDeliveryDate'),h.contractDeliveryDate],
  [t('shipping.expectedContractArrival'),h.contractExpectedArrival],
  [t('shipping.contractIncoterm'),h.contractIncoterm],
  [t('shipping.d4Plan'),h.finalServiceOption],
  [t('shipping.d4Etd'),h.finalEtd],[t('shipping.d4Eta'),h.finalEta],
  [t('supplierRecon.exportContract'),h.manualOrderNo ? h.contractNo : ''],
  [t('shipping.remark'),h.remark],
 ].filter(([,value])=>value?.trim())
})
const forwarderFields=computed(()=>{
 const h=detail.value
 if(!h)return []
 const financeStage=['CONTRACT_UPLOADED','CONTRACT_VERIFIED'].includes(h.status)
 return [
  [t('shipping.d4Forwarder'),h.finalForwarderName],
  [t('shipping.d4Carrier'),h.actualCarrierName],
  [t('shipping.d4Amount'),h.amountMissing ? '—' : draftMoney(h.finalCurrency,h.finalFreightAmount)],
  [t('shipping.d4PaymentTerms'),financeStage ? h.paymentTerms : ''],
  [t('shipping.negRemark'),h.negotiationRemark],
 ].filter(([,value])=>value?.trim())
})
const scheduleFields=computed(()=>{
 const s=scheduleInfo.value
 return s?[[t('shipping.scheduleNo'),s.scheduleNo],[t('shipping.vessel'),s.vesselName],[t('shipping.voyage'),s.voyageNo],
 [t('shipping.d4Etd'),s.etd],[t('shipping.d4Eta'),s.eta],[t('shipping.responsible'),s.responsibleName],[t('shipping.bookingLabel'),s.bookingNo],[t('shipping.blLabel'),s.billOfLadingNo],[t('shipping.actualDepartureLabel'),s.atd],[t('shipping.actualArrivalLabel'),s.ata]]:[]
})
async function loadScheduleInfo(id:string){
 const request=detailRequest
 scheduleLoading.value=true
 try{
  const data=await get<{schedule:ShippingSchedule}>(`/shipping/schedules/${id}`)
  if(request===detailRequest)scheduleInfo.value=data.schedule
 }catch{ /* API displays the error; refresh retries this schedule. */ }
 finally{if(request===detailRequest)scheduleLoading.value=false}
}
async function downloadSignedContract(){
 const row=detail.value
 if(!row?.signedContractUrl)return
 try{
  const response=await fetch(row.signedContractUrl)
  if(!response.ok)throw new Error(t('common.requestFailed'))
  const url=URL.createObjectURL(await response.blob())
  const link=document.createElement('a')
  link.href=url
  link.download=row.signedContractName
  link.click()
  setTimeout(()=>URL.revokeObjectURL(url),60000)
 }catch{actionError.value=t('common.requestFailed')}
}
function pickContract(file:UploadFile){contractFile.value=file.raw??null;actionError.value=''}
async function finishContractAction(){
 detailOpen.value=false
 await load(false)
}
async function uploadContract(){
 const file=contractFile.value, row=detail.value
 if(!row || !file || saving.value)return
 saving.value=true;actionError.value=''
 try{
  const path=`/shipping/contract-handoffs/${row.id}/contract`
  const signed=await post<{fileKey:string;uploadUrl:string}>(path+'/presign',{file_name:file.name})
  const response=await fetch(signed.uploadUrl,{method:'PUT',body:file})
  if(!response.ok)throw new Error(t('shipping.d4UploadFailed'))
  await post(path,{file_key:signed.fileKey,file_name:file.name,contract_no:form.forwarderContractNo.trim()})
  ElMessage.success(t('shipping.d4ContractSaved'))
  await finishContractAction()
 }catch(error){actionError.value=(error as Error)?.message || t('shipping.d4UploadFailed')}
 finally{saving.value=false}
}
async function confirmContractAction(payment:boolean){
 const row=detail.value
 if(!row || saving.value)return
 const title=t(payment?'shipping.d4RequestPayment':'supplierRecon.approveFinance')
 saving.value=true
 try{
  await ElMessageBox.confirm(payment ? [row.manualOrderNo || row.contractNo,row.finalForwarderName,draftMoney(row.finalCurrency,row.finalFreightAmount)].join(' · ') : t('supplierRecon.approveFinanceConfirm',{no:row.contractNo,file:row.signedContractName}),title,{confirmButtonText:title,type:'warning'})
  await post(`/shipping/contract-handoffs/${row.id}/${payment?'payment-request':'contract/verify'}`,{})
  ElMessage.success(t(payment?'shipping.d4PaymentSubmitted':'supplierRecon.financeApproved'))
  await finishContractAction()
 }catch(error){if(error!=='cancel' && error!=='close')actionError.value=(error as Error)?.message || t('common.requestFailed')}
 finally{saving.value=false}
}
function verifyContract(){return confirmContractAction(false)}
function requestPayment(){return confirmContractAction(true)}
function createSchedule(){scheduleFormOpen.value=true}
async function openRoutedHandoff(request:number){
 entryError.value=''
 const id=String(route.query.handoff??'')
 if(!id)return
 if(!/^[1-9]\d*$/.test(id)){entryError.value=t('shipping.todoInvalidBatch');return}
 try{
  // Resolve this exact transport batch afresh. The task/list snapshot may be stale.
  const d=await get<{handoff:Handoff}>(`/shipping/contract-handoffs/${id}`,{view:mode.value},quietErrors)
  if(request!==routeRequest)return
  if(String(d.handoff.id)!==id)throw new Error('Mismatched handoff')
  if(mode.value==='inquiry'){await load();if(request===routeRequest)await openDetail(d.handoff,d.handoff);return}
  const stage=shippingHandoffStage(d.handoff.status)
  if(!stage){entryError.value=t('shipping.todoUnknownStage');return}
  if(route.path!==stage.path){
    const target=stage.path==='/shipping/requirements' && Number(d.handoff.inquiryParentId)>0?d.handoff.inquiryParentId:id
    await router.replace({path:stage.path,query:{...route.query,handoff:target}});return
  }
  contractStatus.value='';status.value=stage.filter;keyword.value=d.handoff.contractNo;page.value=1
  await load()
  if(request!==routeRequest)return
  await openDetail(d.handoff,d.handoff)
 }catch{
  if(request===routeRequest)entryError.value=t('shipping.todoOpenError')
 }
}
watch(()=>[props.mode,route.query.handoff] as const,async([nextMode],[previousMode])=>{
 const request=++routeRequest
 ++detailRequest;detailOpen.value=false;detail.value=null
 if(nextMode!==previousMode){visibleHandoffs.value=[];contractStatus.value='';keyword.value='';status.value=nextMode==='orders'?'DRAFT':''}
 await load()
 if(request===routeRequest)await openRoutedHandoff(request)
})
onMounted(async()=>{const request=++routeRequest;await Promise.all([load(),loadParties()]);if(request===routeRequest)await openRoutedHandoff(request)})
onUnmounted(()=>{++routeRequest;++detailRequest})
</script>

<style scoped>
.contract-head,.contract-footer,.contract-file{display:flex;align-items:center;flex-wrap:wrap;gap:10px 18px;font-size:14px;font-weight:400}
.contract-head{padding-right:32px}.contract-head span:first-child{font-size:17px}.contract-head small{margin-left:auto;color:#866531}
.contract-body{max-height:65vh;overflow:auto;font-size:14px;color:#405361}.contract-facts{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:7px 20px;margin:8px 0 18px}
.contract-facts div,.contract-file label{display:flex;align-items:baseline;gap:12px;min-width:0}.contract-facts dt,.contract-body small,.contract-footer small{color:#687985}.contract-facts dt{flex:none}.contract-facts dd{margin:0;overflow-wrap:anywhere}
.contract-file{margin:12px 0}.contract-file .el-input{width:190px}.contract-file :deep(.el-upload-list){margin:0}.contract-file a,.contract-body summary{color:#167ba6;cursor:pointer}
.contract-cargo{overflow:auto;margin:18px 0 12px;max-height:23vh}.contract-cargo table{width:100%;border-collapse:collapse;text-align:left}.contract-cargo td,.contract-cargo th{padding:4px 12px 4px 0;font-weight:400}.contract-cargo th{color:#697b85;font-size:13px}
.contract-body summary{font-size:13px}.contract-body details[open] summary{margin-bottom:12px}.contract-footer{justify-content:flex-end}.contract-footer small{margin-right:auto}.contract-preview{width:100%;height:32vh;border:0}.contract-error{color:var(--el-color-danger)}
.contract-body{max-height:calc(92dvh - 132px);overflow-y:auto;overscroll-behavior:contain;padding-right:5px}
.contract-sections{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:12px}
.sheet-section,.contract-sections>.purchase-delivery-summary{min-width:0;padding:6px 0;background:transparent}
.sheet-section .contract-facts>div{display:grid;grid-template-columns:auto minmax(0,1fr);align-items:baseline;column-gap:8px}
.sheet-section .contract-facts dt{font-size:13px;align-self:center}
.sheet-section .contract-facts dd{min-width:0;padding:4px 8px;border:1px solid #d4e1e8;border-radius:4px;background:#f7fafc;line-height:1.45;white-space:pre-line}
.sheet-wide,.contract-sections>.purchase-delivery-summary{grid-column:1/-1}
.sheet-section h3{margin:0 0 10px;font-size:15px;font-weight:500;color:#29495e}
.sheet-section .contract-facts{grid-template-columns:repeat(2,minmax(0,1fr));margin:0;gap:7px 16px}
.sheet-section dd{white-space:pre-line}.sheet-section .contract-file{margin:10px 0 0}
.sheet-wide .contract-facts{grid-template-columns:repeat(3,minmax(0,1fr))}
.contract-sections>.purchase-delivery-summary{margin:0}
.contract-sections .contract-cargo{margin:0;max-height:none}
@media(max-width:900px){.contract-sections{grid-template-columns:minmax(0,1fr)}}
@media(max-width:580px){.sheet-section .contract-facts{grid-template-columns:minmax(0,1fr)}}
.schedule-head{gap:8px 16px;min-height:30px}
.schedule-head span:nth-child(2){color:#526778;font-size:14px}
.schedule-head small{margin-left:auto;padding:2px 9px;border-radius:4px;background:#fff5df;color:#805c23;font-size:12px}
.schedule-body>.contract-facts{grid-template-columns:1.1fr 1.1fr 1fr;gap:10px 24px;margin:3px 0 18px}
.schedule-body>.contract-facts div{gap:12px}.schedule-body>.contract-facts dt{font-size:13px}
.schedule-cargo-title{font-size:14px;font-weight:400;color:#344f60;margin-bottom:7px}
.schedule-body .contract-cargo{border:1px solid #dce6eb;border-radius:6px;margin:0 0 14px}
.schedule-body th{background:#f1f6f8}
.schedule-body .contract-cargo :is(td,th){padding:8px 12px;vertical-align:top}
.schedule-body .contract-cargo tr+tr td{border-top:1px solid #e6edf0}
.schedule-body .contract-cargo :is(td,th):nth-child(3){text-align:right;white-space:nowrap}
.sheet-route,.sheet-contract{--field-label:6.2rem}
.sheet-route .contract-facts>div,.sheet-contract .contract-facts>div,.signed-file{grid-template-columns:var(--field-label) minmax(0,1fr);column-gap:8px}
.sheet-section .contract-number-line,.signed-file{margin-top:8px}
.sheet-section dd.contract-number-edit{padding:0;border:0;background:transparent}
.contract-number-edit :deep(.el-input__wrapper){min-height:28px;box-sizing:border-box}
.signed-file{display:grid;align-items:center}
.signed-file-label,.attachment-time{color:#687985;font-size:13px}
.attachment-controls,.attachment-time{display:flex;align-items:center;gap:8px;min-width:0}
.attachment-name,.attachment-time time{padding:4px 8px;border:1px solid #d4e1e8;border-radius:4px;background:#f7fafc;line-height:1.45}
.attachment-name{min-width:0;overflow-wrap:anywhere}
.attachment-time{flex:none;white-space:nowrap}
.attachment-time time{color:#405664}
.attachment-controls>:last-child{max-width:100%}
@media(min-width:901px) and (max-width:1240px){.contract-sections{grid-template-columns:minmax(0,1fr)}}
@media(max-width:600px){.attachment-controls{flex-wrap:wrap}}

.schedule-footer{border-top:1px solid #e2e9ed;padding-top:12px}
.signed-file a{color:#167ba6;overflow-wrap:anywhere;text-decoration:none}.signed-file a:hover{text-decoration:underline}

@media(max-width:720px){.schedule-body>.contract-facts{grid-template-columns:repeat(2,minmax(0,1fr))}}
@media(max-width:720px){.contract-facts{grid-template-columns:1fr 1fr}.contract-cargo table{min-width:520px}}

.freight-draft-header{display:flex;align-items:center;gap:10px}
.freight-draft-header{flex-wrap:wrap;margin-right:32px}
.freight-draft-dialog .draft-cargo-table{margin-top:8px}
.draft-cargo-table{font-variant-numeric:tabular-nums}
.draft-cargo-table .draft-note + .draft-note{margin-top:3px}
.draft-note{white-space:pre-wrap;overflow-wrap:anywhere}
.draft-source{font-size:13px;color:#586878;margin:14px 0 6px}

.quote-table-heading{display:flex;align-items:center;justify-content:space-between;gap:12px;margin-bottom:8px}.quote-table-heading .section-title{margin-bottom:0}.quote-comparison{font-size:13px}.quote-comparison :deep(.el-table__cell){padding:7px 0}.quote-comparison :deep(.cell){line-height:20px;white-space:nowrap}.quote-comparison :deep(.selected-quote){--el-table-tr-bg-color:#edf9ff;--el-table-row-hover-bg-color:#e5f5ff}.quote-comparison :deep(.el-radio){margin-right:0;height:22px}.quote-comparison :deep(.el-radio__label){padding:0}.quote-amount{font-weight:600;color:#087f6f;font-variant-numeric:tabular-nums}.selection-help{display:block;margin-top:3px;font-size:12px;font-weight:400}.sr-only{position:absolute;width:1px;height:1px;overflow:hidden;clip-path:inset(50%)}.quote-comparison :deep(.el-button.is-link){padding:0;height:auto}.quote-editor-content .stage-actions{gap:8px}.quote-editor-content{padding-top:8px!important}.quote-comparison :deep(.quote-money-column .cell){padding-right:24px}.is-inquiry .quote-selection-footer{background:transparent;border:0;border-radius:0;padding:8px 0 0;margin-top:6px;min-height:28px}.quote-selection-footer>span{min-width:0}.quote-selection-footer>.el-button{flex-shrink:0}
.entry-error{margin-bottom:14px}
.detail-content{width:100%;box-sizing:border-box;padding:8px 16px 24px}.detail-content .form-grid{grid-template-columns:repeat(2,minmax(0,1fr));gap:0 24px}.detail-content .candidate-editor{padding:20px 24px}.detail-content .section-title{flex-wrap:wrap}.detail-content .candidate-main{overflow-wrap:anywhere}.detail-content .candidate-side{gap:12px;margin-left:24px}.detail-content :deep(.el-table){--el-table-header-bg-color:#eef9fe;--el-table-header-text-color:#24323a;--el-table-row-hover-bg-color:#f0fbf6}.detail-content .submit-selection{padding:16px 20px}@media(max-width:700px){.detail-content{padding:0 0 16px}.detail-content .form-grid{grid-template-columns:1fr}.detail-content .candidate-editor{padding:16px}.detail-content .candidate-side{margin-left:0}}
.order-tabs{margin-bottom:14px}
.shipping-requirements-page{color:#141817}.summary-strip{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:12px;margin-bottom:16px}.summary-strip>button{font:inherit;cursor:pointer}.summary-strip>button:hover{border-color:var(--el-color-primary)}.summary-strip>div,.summary-strip>button{display:flex;align-items:baseline;gap:10px;padding:14px 18px;border:1px solid #d7e9ef;border-radius:12px;background:#fff}.summary-strip strong{font-size:24px;color:#0b84bd}.summary-strip span{color:#627482}.workbench{border-color:#d7e9ef}.filters{display:flex;gap:10px;margin-bottom:14px}.filters :deep(.el-input){width:320px}.filters :deep(.el-select){width:190px}.shipping-requirements-page :deep(.el-table){--el-table-header-bg-color:#eef9fe;--el-table-header-text-color:#24323a;--el-table-row-hover-bg-color:#f0fbf6}.shipping-requirements-page :deep(.el-table th.el-table__cell){border-bottom-color:#d9edf5;font-weight:650}.contract-no{color:#159fdc;font-weight:650}.sub,.stage-note{margin-top:3px;color:#697a87;font-size:12px}.money{font-variant-numeric:tabular-nums}.pager{justify-content:flex-end;margin-top:14px}.detail-hero{display:flex;align-items:center;justify-content:space-between;padding:14px 16px;margin-bottom:14px;border-radius:12px;background:linear-gradient(100deg,#edf9ff,#f0fcf6)}.detail-hero div{display:flex;flex-direction:column;gap:5px}.detail-hero strong{font-size:18px;color:#173a4d}.reference-card,.cargo-card,.stage-card{padding:16px;margin-bottom:14px;border:1px solid #dfe9ed;border-radius:12px;background:#fff}.reference-card{background:#f8fbfc}.cargo-card{padding-bottom:8px}.cargo-card :deep(.el-table){border:1px solid #e2edf1;border-radius:8px}.stage-card.is-current{border-left:4px solid #43bdf4;box-shadow:0 7px 20px rgba(42,107,133,.07)}.section-title{display:flex;align-items:center;gap:8px;margin-bottom:14px;font-size:16px;font-weight:650;color:#193d50}.section-title b{display:inline-grid;place-items:center;width:24px;height:24px;border-radius:50%;background:#e7f7ff;color:#0589c5}.section-title span{font-size:12px;font-weight:400;color:#788995}.candidate-list{display:grid;gap:9px}.candidate-option{display:flex;align-items:flex-start;gap:10px;padding:12px 14px;border:1px solid #dce8ed;border-radius:10px;background:#fff;cursor:pointer;transition:.15s ease}.candidate-option:hover,.candidate-option.selected{border-color:#45bdf3;background:#f0faff}.candidate-option :deep(.el-radio){margin-top:2px;margin-right:0}.candidate-main{display:flex;min-width:0;flex:1;flex-direction:column;gap:3px}.candidate-main strong{color:#173a4d}.candidate-main span{color:#405664}.candidate-main small{color:#73838e}.candidate-side{display:flex;align-items:flex-end;flex-direction:column;gap:8px;white-space:nowrap}.candidate-side>strong{color:#087f6f;font-variant-numeric:tabular-nums}.candidate-editor{padding:14px;margin-top:14px;border-radius:10px;background:#f7fbfd}.editor-title{margin-bottom:12px;color:#173a4d;font-weight:650}.submit-selection{display:flex;align-items:center;justify-content:space-between;gap:16px;padding:13px 14px;margin-top:14px;border:1px solid #cfeaf5;border-radius:10px;background:linear-gradient(90deg,#f2fbff,#f3fcf8);color:#5f7280}.form-grid{display:grid;grid-template-columns:1fr 1fr;gap:0 14px}.form-grid :deep(.el-select){width:100%}.stage-actions{display:flex;justify-content:flex-end;margin-top:10px}.file-row{display:flex;justify-content:space-between;gap:12px;padding:10px 12px;margin-bottom:10px;border-radius:8px;background:#f3f8fa}.file-row span{color:#788995;font-size:12px}.success-line{color:#1a9b63}.payment-grid{display:grid;grid-template-columns:repeat(3,1fr);gap:10px}.payment-grid span{display:flex;flex-direction:column;gap:5px;padding:10px;border-radius:8px;background:#f3f8fa;color:#6b7b87;font-size:12px}.payment-grid strong{font-size:16px;color:#173a4d}@media(max-width:700px){.summary-strip,.form-grid,.payment-grid{grid-template-columns:1fr}.filters{flex-direction:column}.filters :deep(.el-input),.filters :deep(.el-select){width:100%}.candidate-option,.submit-selection{align-items:stretch;flex-direction:column}.candidate-side{align-items:flex-start}.pager{justify-content:flex-start;overflow-x:auto}}
.source-sales-remark{margin-bottom:14px;padding:13px 16px;border:1px solid #cfe3ea;border-radius:10px;background:#f4fafc;color:#17485d}.source-sales-remark p{margin:6px 0 0;white-space:pre-wrap;overflow-wrap:anywhere;color:#334e5c}
</style>

<style scoped>
.detail-content.is-inquiry{max-width:1400px;margin:0 auto;padding:0 16px 18px;font-size:13px;line-height:1.4;--el-font-size-base:13px;--el-component-size:28px}.is-inquiry .detail-hero{padding:8px 12px;margin-bottom:5px;gap:16px;border-radius:6px}.is-inquiry .detail-hero>div:first-child{flex:1}.is-inquiry .detail-hero span{font-size:12px}.is-inquiry .detail-hero strong{font-size:16px}.is-inquiry .detail-hero .batch-total{min-width:130px}.inquiry-next{margin:0 0 8px;font-size:12px;line-height:1.4;color:#536f7e}.return-reason{margin:0 0 8px}.is-inquiry .stage-card{border-radius:6px;padding:10px 12px;margin-bottom:0;box-shadow:none}.is-inquiry .section-title{font-size:14px;margin-bottom:6px;gap:10px}.is-inquiry .section-title span{font-size:12px}.is-inquiry .candidate-empty{margin:0 0 6px;font-size:12px;color:#71818b}.is-inquiry .candidate-editor{margin-top:6px;padding:8px 10px}.is-inquiry .editor-title{font-size:13px;margin-bottom:8px}.is-inquiry .form-grid{grid-template-columns:repeat(3,minmax(0,1fr));gap:0 12px}.is-inquiry :deep(.el-form-item){margin-bottom:8px}.is-inquiry :deep(.el-form-item__label){font-size:12px;line-height:18px;margin-bottom:4px}.is-inquiry :deep(.el-input),.is-inquiry :deep(.el-select){font-size:13px}.is-inquiry :deep(.el-input__wrapper),.is-inquiry :deep(.el-select__wrapper){min-height:28px}.is-inquiry :deep(.el-button){font-size:12px;height:28px;padding:6px 11px}.is-inquiry :deep(.el-alert__title){font-size:12px;line-height:18px}.is-inquiry .stage-actions{margin-top:0}.is-inquiry .submit-selection{font-size:12px;line-height:1.4;padding:8px 10px;margin-top:8px;border-radius:5px}.is-inquiry .candidate-option{font-size:13px;line-height:1.4;padding:8px 10px;gap:8px;border-radius:5px}.is-inquiry .candidate-main{gap:2px}.is-inquiry .candidate-main small{font-size:12px}.is-inquiry .candidate-side{margin-left:10px;gap:4px}.is-inquiry .candidate-list{gap:6px}.is-inquiry .quote-note{grid-column:1/-1}.quote-note-text{white-space:pre-wrap;overflow-wrap:anywhere}
:global(.shipping-inquiry-dialog .el-dialog__title){font-size:16px;line-height:22px}:global(.shipping-inquiry-dialog .el-dialog__header){padding-bottom:8px}
@media(max-width:1050px){.is-inquiry .form-grid{grid-template-columns:repeat(2,minmax(0,1fr))}.is-inquiry .detail-hero{flex-wrap:wrap}}
@media(max-width:650px){.detail-content.is-inquiry{padding:0 0 16px}.is-inquiry .form-grid{grid-template-columns:1fr}.is-inquiry .detail-hero .batch-total{min-width:0}.is-inquiry .section-title span{width:100%}}

</style>

<style scoped>
.inquiry-detail-hero {
  display: grid;
  gap: 8px;
  padding: 13px 16px;
  border: 1px solid #143f5a;
  border-radius: 10px;
  background: linear-gradient(120deg, #143f5a, #176b87);
  color: #fff;
}
.inquiry-detail-title { display: flex; align-items: center; flex-wrap: wrap; gap: 8px 12px; }
.inquiry-detail-title h2 { margin: 0; font-size: 22px; line-height: 1.25; overflow-wrap: anywhere; }
.inquiry-detail-title .el-button { margin-left: auto; }
.inquiry-detail-source { margin: 0; color: #d2e8f1; font-size: 12px; overflow-wrap: anywhere; }
.inquiry-detail-summary { display: flex; align-items: baseline; flex-wrap: wrap; gap: 6px 24px; margin: 0; }
.inquiry-detail-summary div { display: flex; align-items: baseline; flex-wrap: wrap; gap: 3px 7px; min-width: 0; }
.inquiry-detail-summary dt { color: #d2e8f1; font-size: 12px; }
.inquiry-detail-summary dd { margin: 0; font-size: 13px; font-weight: 600; overflow-wrap: anywhere; }

.quote-workspace { min-width:0; }
.quote-workspace .quote-table-heading { border-bottom:1px solid #d9e6ed; margin:0 0 8px; padding:8px 0; }
.quote-workspace h3 { font-size:16px; margin:10px 0; color:#17485d; }
.quote-workspace .selection-toolbar { display:flex; align-items:center; flex-wrap:wrap; gap:12px; padding:6px 10px; background:#f4f8fa; }
.quote-workspace .selection-help { display:none; }
.quote-workspace .form-grid { grid-template-columns:repeat(auto-fit,minmax(min(100%,250px),1fr)); }
.quote-workspace .quote-note { grid-column:1/-1; }
</style>

<style scoped>
.batch-tools,.batch-actions{display:flex;align-items:center;gap:10px;flex-wrap:wrap}
.batch-tools{justify-content:space-between;border-bottom:1px solid #dce7ee}
.batch-tabs :deep(.el-tabs__header){margin:0}
.batch-tabs :deep(.el-tabs__nav-wrap::after){display:none}
.unmatched-notice{display:flex;align-items:center;gap:8px;flex-wrap:wrap;padding:8px 12px;background:var(--el-color-info-light-9);color:var(--el-text-color-regular);font-size:13px}
.batch-grid-scroll{overflow:auto}
.batch-grid{width:100%;border-collapse:collapse;font-size:14px}
.batch-grid td,.batch-grid th{border:1px solid #dce7ee;padding:8px 10px}
.batch-grid th{background:#eef9fd;color:#23465a}
.dispatch-error{color:var(--el-color-danger)}
.batch-grid .spec-check{width:80px;text-align:center}
.batch-check,.batch-qty{text-align:center;white-space:nowrap}
.batch-offers{width:46%;min-width:300px}
.freight-compare-table{font-size:13px}
.freight-compare-table td,.freight-compare-table th{padding:6px 8px}
.freight-compare-table .sub{font-size:12px}
.freight-compare-table :deep(.el-button),.freight-compare-table :deep(.el-checkbox__label),.freight-compare-table :deep(.el-select__wrapper){font-size:13px}
.batch-offers :deep(.el-select__wrapper){min-height:44px}
.batch-offers :deep(.el-select__placeholder){white-space:normal}
:global(.shipping-offer-menu .el-select-dropdown__item){height:auto;line-height:20px;padding-top:7px;padding-bottom:7px;white-space:normal;overflow-wrap:anywhere}
</style>

<style scoped>
.shipping-quote-entry .form-grid{grid-template-columns:repeat(auto-fit,minmax(min(100%,240px),1fr));gap:6px 14px}
.shipping-quote-entry :deep(.el-form-item){margin:0}
.shipping-quote-entry :deep(.el-form-item__label){font-size:13px;line-height:18px;margin-bottom:3px}
.shipping-quote-entry :deep(.el-form-item__error){position:static;width:100%}
.shipping-quote-entry h3{margin:8px 0 4px;font-size:14px}
.shipping-quote-entry .batch-grid{font-size:13px}
.shipping-quote-entry .batch-grid td,.shipping-quote-entry .batch-grid th{padding:4px 8px}
.cargo-description-input:not(.is-disabled) {
  --el-input-bg-color: #eef9fd;
  --el-input-border-color: #87bdcf;
}
.cargo-description-input :deep(.el-input__inner::placeholder) {
  color: #17647c;
  -webkit-text-fill-color: currentColor;
  font-weight: 600;
}
.cargo-description-input.is-disabled :deep(.el-input__inner::placeholder) {
  color: #4f6e7d;
}
@media(min-width:1100px){
  .shipping-quote-entry .form-grid{grid-template-columns:minmax(0,1fr) minmax(110px,.5fr) minmax(0,1.1fr) minmax(0,1.35fr)}
  .shipping-quote-entry .quote-note{grid-column:auto}
}
.shipping-quote-entry .batch-grid :deep(.el-form-item){margin:0}
.freight-entry-table{table-layout:fixed;min-width:900px}
.freight-entry-table .check-col{width:56px}
.freight-entry-table .qty-col{width:88px}
.freight-entry-table .freight-col{width:17%}
.freight-entry-table .laycan-col{width:26%}
.freight-entry-table td:nth-child(2){overflow-wrap:anywhere}
.shipping-quote-entry .batch-grid :deep(.el-date-editor){width:100%;min-width:0;max-width:100%}
.entry-actions{display:flex;justify-content:space-between;gap:12px;margin:8px 0 0}
</style>
