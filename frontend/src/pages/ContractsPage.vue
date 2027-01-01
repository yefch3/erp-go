<template>
  <div class="business-workspace business-list contracts-page">
    <WorkflowPageHeader :title="t('contracts.title')" :description="t('contracts.listSubtitle')">
      <template #actions><ContractOperationButton v-if="canWrite" :label="$t('workflowText.newContract')" :description="$t('workflowText.enterCustomerOrderDetailsAfterSupervisorApproval')" type="primary" @click="entryHistory=false;entryOpen=true"/><ContractOperationButton v-if="canWrite" :label="$t('workflowText.recordHistoricalContract')" :description="$t('workflowText.enterOriginalDetailsAndAttachTheContract')" @click="entryHistory=true;entryOpen=true"/></template>
    </WorkflowPageHeader>

    <el-card class="business-list-panel" shadow="never">
      <div class="business-list-toolbar filters">
        <el-input
          v-model="keyword"
          :placeholder="t('contracts.searchPlaceholder')"
          clearable
          style="width: 240px"
          @keyup.enter="reload"
          @clear="reload"
        />
        <el-select v-model="status" :placeholder="t('contracts.allStatus')" clearable style="width: 170px" @change="reload">
          <el-option v-for="s in STATUSES" :key="s" :value="s" :label="contractStatusLabel(s)" />
        </el-select>
        <el-select v-model="ownerFilter" clearable filterable :placeholder="t('contracts.responsibleSales')" style="width: 220px" @change="reload"><el-option v-for="e in filterOwners" :key="e.id" :value="e.id" :label="e.name"/></el-select>
        <el-button @click="reload">{{ t('common.query') }}</el-button>
        <el-button v-if="contractColumns.customized.value" link @click="contractColumns.reset">{{ t('common.restoreColumnOrder') }}</el-button>
      </div>

      <el-table :data="contracts" @sort-change="listSort.change" v-loading="loading" class="business-list-table contract-list-table">
        <el-table-column :prop="column.key" sortable="custom" v-for="column in contractColumns.columns.value" :key="column.key" :min-width="column.minWidth" :width="column.width" :align="column.align" :class-name="column.key==='amount'?'contract-list-amount':''" :show-overflow-tooltip="column.showOverflowTooltip">
          <template #header><ReorderableTableHeader :label="column.label" :hint="t('common.dragColumnHint')" :move-left-label="t('common.moveColumnLeft')" :move-right-label="t('common.moveColumnRight')" :can-move-left="contractColumns.canMoveLeft(column.key)" :can-move-right="contractColumns.canMoveRight(column.key)" @move-left="contractColumns.moveBy(column.key,-1)" @move-right="contractColumns.moveBy(column.key,1)" /></template>
          <template #default="{row}">
            <el-button v-if="column.key==='contractNo'" link type="primary" @click="openDetail(row.id)">{{row.contractNo}}</el-button>
            <span v-else-if="column.key==='externalNo'">{{row.externalContractNo||'—'}}</span>
            <span v-else-if="column.key==='customer'">{{contractCustomerName(row)}}</span>
            <template v-else-if="column.key==='amount'"><span class="list-number">{{ formatListAmount(row.totalAmount) }}</span> <span class="list-currency">{{ row.currency }}</span><small v-if="isPendingContractChange(row)" class="list-version-note">{{t('contracts.changeAmountVersion',{version:row.versionNo})}}</small></template>
            <span v-else-if="column.key==='owner'">{{ row.salesEmployee || '—' }}</span>
            <el-tag v-else-if="column.key==='status'" size="small" :type="statusType(row.status)">{{isPendingContractChange(row)?t('contracts.changeState',{status:contractStatusLabel(row.status)}):contractStatusLabel(row.status)}}</el-tag>
            <span v-else-if="column.key==='updatedAt'" class="list-time">{{ formatListTime(row.updatedAt) }}</span>
          </template>
        </el-table-column>
        <el-table-column :label="t('common.actions')" width="110" fixed="right" align="center"><template #default="{row}"><el-button link type="primary" @click="openDetail(row.id)">{{t(['DRAFT','PENDING_APPROVAL','PENDING_SIGN'].includes(row.status)?'contracts.continue':'contracts.view')}}</el-button></template></el-table-column>
      </el-table>

      <el-pagination
        class="pager"
        layout="total, prev, pager, next"
        :total="total"
        :page-size="pageSize"
        :current-page="page"
        @current-change="(p: number) => { page = p; load() }"
      />
    </el-card>

    <el-dialog v-model="supplementOpen" :title="t('contracts.editExisting')" width="min(520px,94vw)">
      <el-alert :title="t('contracts.editExistingHint')" type="info" :closable="false" class="alert" />
      <el-form label-position="top">
        <el-form-item :label="$t('contracts.externalContractNo')"><el-input v-model="supplementForm.externalContractNo" /></el-form-item>
        <el-form-item :label="$t('workflowText.paymentDueDate')"><el-date-picker v-model="supplementForm.due" type="date" value-format="YYYY-MM-DD" style="width:100%" /></el-form-item>
      </el-form>
      <template #footer><el-button @click="supplementOpen=false">{{ $t('masterDelete.close') }}</el-button><el-button type="primary" @click="saveSupplement">{{ $t('common.save') }}</el-button></template>
    </el-dialog>
    <ContractEntryDialog v-model="entryOpen" :history="entryHistory" @saved="entrySaved"/>
    <!-- Fast correction for a signed contract imported from outside ERP.
         Financial lines and execution openings intentionally stay read-only. -->
    <el-dialog v-model="existingEditOpen" :title="t('contracts.editExisting')" width="min(860px,94vw)" class="contract-basic-edit-dialog">
      <el-alert :title="t('contracts.editExistingHint')" type="info" :closable="false" show-icon class="alert" />
      <el-form label-position="top" class="basic-edit-form">
        <div class="edit-form-section">
          <div class="edit-form-title">{{ $t('workflowText.contractDetails') }}</div>
          <div class="edit-form-grid">
            <el-form-item :label="t('contracts.externalContractNo')">
              <el-input v-model="existingEditForm.externalContractNo" clearable :placeholder="t('contracts.externalContractNoHint')" />
            </el-form-item>
            <el-form-item :label="$t('workflowText.paymentDueDate')">
              <el-date-picker v-model="existingEditForm.receivableDueDate" type="date" value-format="YYYY-MM-DD" clearable style="width:100%" />
            </el-form-item>
            <el-form-item :label="t('contracts.signedDate')" required>
              <el-date-picker v-model="existingEditForm.signedDate" type="date" value-format="YYYY-MM-DD" :placeholder="t('contracts.signedDate')" style="width:100%" />
            </el-form-item>
            <el-form-item :label="t('contracts.effectiveDate')" required>
              <el-date-picker v-model="existingEditForm.effectiveDate" type="date" value-format="YYYY-MM-DD" :placeholder="t('contracts.effectiveDate')" style="width:100%" />
            </el-form-item>
            <el-form-item :label="t('contracts.deliveryDate')">
              <el-date-picker v-model="existingEditForm.deliveryDate" type="date" value-format="YYYY-MM-DD" clearable :placeholder="t('contracts.deliveryDate')" style="width:100%" />
            </el-form-item>
          </div>
        </div>

        <div class="edit-form-section">
          <div class="edit-form-title">{{ $t('workflowText.contractingPartyDetails') }}</div>
          <div class="edit-form-grid">
            <el-form-item :label="t('contracts.buyer')">
              <el-input v-model="existingEditForm.buyerName" />
            </el-form-item>
            <el-form-item :label="t('contracts.seller')">
              <el-input v-model="existingEditForm.sellerName" />
            </el-form-item>
            <el-form-item :label="t('contracts.buyerAddress')">
              <el-input v-model="existingEditForm.buyerAddress" />
            </el-form-item>
            <el-form-item :label="t('contracts.sellerAddress')">
              <el-input v-model="existingEditForm.sellerAddress" />
            </el-form-item>
          </div>
        </div>

        <div class="edit-form-section">
          <div class="edit-form-title">{{ $t('workflowText.deliveryAndPayment') }}</div>
          <div class="edit-form-grid">
            <el-form-item :label="t('contracts.incoterm')">
              <el-select v-model="existingEditForm.incoterm" filterable allow-create default-first-option style="width:100%">
                <el-option v-for="i in INCOTERMS" :key="i" :value="i" :label="i" />
              </el-select>
            </el-form-item>
            <el-form-item :label="t('contracts.paymentMethod')">
              <el-select v-model="existingEditForm.paymentMethod" filterable allow-create default-first-option clearable style="width:100%">
                <el-option v-for="o in paymentOptions" :key="o.code" :value="o.code" :label="o.label" />
              </el-select>
            </el-form-item>
            <el-form-item :label="t('contracts.portOfLoading')">
              <el-select v-model="existingEditForm.portOfLoading" filterable allow-create default-first-option clearable remote :remote-method="searchContractPorts" style="width:100%" :placeholder="t('contracts.pickOrEnterPol')">
                <el-option v-for="p in contractPorts" :key="`edit-pol-${p.id}`" :value="portContractValue(p)" :label="portOptionLabel(p)" />
              </el-select>
            </el-form-item>
            <el-form-item :label="t('contracts.portOfDischarge')">
              <el-select v-model="existingEditForm.portOfDischarge" filterable allow-create default-first-option clearable remote :remote-method="searchContractPorts" style="width:100%" :placeholder="t('contracts.pickOrEnterPod')">
                <el-option v-for="p in contractPorts" :key="`edit-pod-${p.id}`" :value="portContractValue(p)" :label="portOptionLabel(p)" />
              </el-select>
            </el-form-item>
          </div>
        </div>
        <el-form-item :label="t('contracts.terms')">
          <el-input v-model="existingEditForm.terms" type="textarea" :rows="4" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="existingEditOpen = false">{{ t('common.cancel') }}</el-button>
        <el-button type="primary" :loading="saving" @click="saveExistingEdit">{{ t('common.save') }}</el-button>
      </template>
    </el-dialog>



    <!-- Detail: terms, lines, version history -->
    <el-drawer v-model="detailOpen" size="min(1140px,100vw)" class="contract-workspace">
      <template #header="{ titleId }">
        <div class="contract-drawer-heading">
          <span :id="titleId" class="contract-drawer-title">{{ detail?.contract.contractNo ?? '' }}</span>
          <div v-if="detail" class="detail-statuses">
            <el-tag :type="statusType(detail.contract.status)">
              {{versionPresentation?.phase==='finance'?t('contracts.changeFinanceState'):versionPresentation?t('contracts.changeState',{status:contractStatusLabel(detail.contract.status)}):contractStatusLabel(detail.contract.status)}}
            </el-tag>
            <span v-if="detail.contract.entrySource!=='HISTORICAL_RECORD'" class="version-chip">
              v{{ detail.version.versionNo }} · {{ t(`contracts.versionStatuses.${detail.version.status}`) }}
            </span>
            <span v-if="isInForce && detail.contract.entrySource!=='HISTORICAL_RECORD'" class="in-force">{{ t('contracts.inForce') }}</span>
          </div>
        </div>
      </template>
      <div v-if="detail" v-loading="loadingDetail" class="contract-detail">
        <el-alert v-if="editable && missingContractParties(detail.version).length" type="warning" :closable="false" show-icon style="margin-bottom:14px">
          <template #title>{{ $t('workflowText.completeBeforeSubmitting') }}{{missingContractParties(detail.version).join('、')}}</template>
          <el-button v-if="canEditDraft" link type="primary" @click="openTerms">{{ $t('workflowText.completePartyDetails') }}</el-button>
        </el-alert>
        <div class="detail-head">
          <div v-if="detail.contract.entrySource!=='HISTORICAL_RECORD'" class="contract-overview">
            <div class="overview-customer"><span>{{ $t('workflowText.contractCustomer') }}</span><strong>{{detail.version.buyerName}}</strong></div>
            <div><span>{{ $t('workflowText.contractAmount') }} {{detail.version.currency}}</span><strong>{{formatDetailDecimal(detail.version.totalAmount)}}</strong></div>
            <div><span>{{ $t('inquiryWorkspace.quotes.deliveryDate') }}</span><strong>{{detail.version.deliveryDate||$t('workflowText.pendingEntry')}}</strong></div>
          </div>
          <div v-if="['EXISTING_CONTRACT','HISTORICAL_RECORD'].includes(detail.contract.entrySource||'')" class="detail-actions">
            <template v-if="myConfirmationTask"><ContractOperationButton :label="$t('workflowText.agree')" :description="$t('workflowText.approveTheRequestTerminationStopsRemainingFulfillment')" type="success" @click="confirmContract('APPROVE')"/><ContractOperationButton :label="$t('workflowText.returnForRevision')" :description="$t('workflowText.returnToTheSalesOwnerWithInstructions')" type="warning" @click="confirmContract('RETURN')"/></template>
            <ContractOperationButton v-if="canTransfer" :label="t('ownership.transfer')" :description="$t('workflowText.transferResponsibilityWithinYourTeamTheReason')" @click="openTransfer"/>
            <template v-if="canWrite && isMine && detail.contract.entrySource!=='HISTORICAL_RECORD'">
            <template v-if="['EXECUTING','EFFECTIVE'].includes(detail.contract.status)"><ContractOperationButton :label="t('contracts.modifyInfo')" :description="$t('workflowText.addTheOriginalNumberOrDueDate')" @click="detail.contract.entrySource==='EXISTING_CONTRACT'?openExistingEdit(detail.contract.id):openSupplement()"/></template>
            <ContractOperationButton v-if="editable" :label="t('contracts.editDraft')" :description="$t('workflowText.editDraftTermsProductsQuantitiesAndPrices')" @click="openTerms"/>
            <ContractOperationButton v-if="editable" :label="$t('workflowText.submitToSupervisor')" :description="$t('workflowText.checkDetailsBeforeSubmittingSignAfterApproval')" type="primary" @click="submit(detail.contract)"/>
            <el-tooltip
              v-if="detail.contract.status === 'PENDING_SIGN'"
              :disabled="hasSignedCopy"
              :content="t('contracts.signNeedsCopy')"
              placement="bottom"
            >
              <span>
                <ContractOperationButton :label="$t('workflowText.startFulfillment')" :description="$t('workflowText.afterBothPartiesSignFinanceMustClear')" type="success" :disabled="!hasSignedCopy" :unavailable="$t('workflowText.uploadTheCustomerSignedCopyOfThis')" @click="sign(detail.contract)"/>
              </span>
            </el-tooltip>

            </template>
            <span v-else-if="canWrite && !isMine" class="not-mine">{{ t('contracts.notOwner') }}</span>
          </div>
          <div v-if="!['EXISTING_CONTRACT','HISTORICAL_RECORD'].includes(detail.contract.entrySource||'')" id="contract-management-actions" class="detail-actions">
        <ContractWorkflowPanel :contract="detail.contract" :version-status="detail.version.status" :compact="true" :show-records="detailTab==='records'" :can-edit="canWrite && isMine" @records="workflowRecords=$event" :has-primary="!!myConfirmationTask || canEditDraft || (canWrite && isMine && detail.contract.status==='PENDING_SIGN')" @changed="entrySaved(detail.contract.id)" @change="openChange" @deleted="detailOpen=false;load()">
          <template #primary>
            <el-button v-if="myConfirmationTask" type="primary" @click="confirmContract('APPROVE')">{{ $t('workflowText.agree') }}</el-button>
            <template v-else-if="canEditDraft || (canWrite && isMine)">
              <el-button v-if="canEditDraft" type="primary" @click="submit(detail.contract)">{{ $t('workflowText.submitToSupervisor') }}</el-button>
              <el-button v-else-if="detail.contract.status==='PENDING_SIGN'" type="primary" @click="hasSignedCopy?sign(detail.contract):openSignedCopySection()">{{hasSignedCopy?$t('workflowText.startFulfillment'):$t('workflowText.uploadSignedCopy')}}</el-button>
            </template>
          </template>
          <template #management>
            <el-dropdown-item v-if="myConfirmationTask" @click="confirmContract('RETURN')"><span class="management-icon" aria-hidden="true">↶</span><span class="management-label">{{ $t('workflowText.returnForRevision') }}</span></el-dropdown-item>
            <el-dropdown-item :disabled="!canEditDraft" @click="openTerms"><span class="management-icon" aria-hidden="true">✎</span><div class="management-item"><span class="management-label">{{ $t('orders.edit') }}</span><small v-if="!editable">{{ $t('workflowText.onlyEditableDraftsOrReturnedVersions') }}</small><small v-else-if="!canEditDraft">{{ $t('workflowText.onlyTheSalesOwnerOrSuperAdmin') }}</small></div></el-dropdown-item>
            <el-dropdown-item :disabled="!canWrite || !isMine || !['EXECUTING','EFFECTIVE'].includes(detail.contract.status)" @click="openSupplement"><span class="management-icon" aria-hidden="true">＋</span><div class="management-item"><span class="management-label">{{ $t('workflowText.completeContractDetails') }}</span><small>{{!canWrite||!isMine?$t('workflowText.onlyTheSalesOwnerCanDoThis'):!['EXECUTING','EFFECTIVE'].includes(detail.contract.status)?$t('workflowText.canBeAddedAfterExecutionStarts'):$t('workflowText.originalNumberPaymentDueDateEtc')}}</small></div></el-dropdown-item>
            <el-dropdown-item :disabled="!canTransfer" @click="openTransfer"><span class="management-icon" aria-hidden="true">⇄</span><div class="management-item"><span class="management-label">{{ $t('ownership.transfer') }}</span><small v-if="!canTransfer">{{ $t('workflowText.ownerTransferPermissionRequired') }}</small></div></el-dropdown-item>
          </template>
        </ContractWorkflowPanel>
          </div>
        </div>

        <section v-if="versionPresentation" class="contract-change-summary" :aria-label="$t('workflowText.contractAmendmentVersion')">
          <strong>{{t('contracts.sameContractChange',{contract:detail.contract.contractNo})}}</strong>
          <div v-if="versionPresentation.phase==='pending'" class="contract-change-versions">
            <span>{{t('contracts.originalSignedVersion',{version:versionPresentation.signed.versionNo})}} · {{formatDetailDecimal(versionPresentation.signed.totalAmount)}} {{versionPresentation.signed.currency}}</span>
            <span>{{t('contracts.pendingChangeVersion',{version:versionPresentation.latest.versionNo})}} · {{t(`contracts.versionStatuses.${versionPresentation.latest.status}`)}} · {{formatDetailDecimal(versionPresentation.latest.totalAmount)}} {{versionPresentation.latest.currency}}</span>
          </div>
          <p>{{t(versionPresentation.phase==='pending'?'contracts.changeProcessHint':'contracts.changeFinanceHint')}}</p>
          <small>{{t('contracts.viewingVersion',{version:detail.version.versionNo})}}</small>
        </section>
        <el-alert v-if="detail.contract.entrySource==='HISTORICAL_RECORD'" :title="$t('workflowText.historicalContractSeeTheOriginalAttachmentFor')" type="info" :closable="false" show-icon/>

        <ContractWorkflowPanel v-if="detail.contract.entrySource==='EXISTING_CONTRACT'" :contract="detail.contract" :version-status="detail.version.status" :compact="true" :show-records="detailTab==='records'" :can-edit="canWrite && isMine" @changed="entrySaved(detail.contract.id)" @change="openChange" @deleted="detailOpen=false;load()"/>
        <div v-if="detail.contract.entrySource!=='HISTORICAL_RECORD'" class="tab-refresh"><el-button text :aria-label="$t('workflowText.refreshContract')" :title="$t('workflowText.refreshContract')" :loading="loadingDetail" @click="openDetail(detail.contract.id)">↻</el-button></div>
        <el-tabs v-if="detail.contract.entrySource!=='HISTORICAL_RECORD'" v-model="detailTab" class="contract-tabs">
          <el-tab-pane :label="$t('workflowText.productDetails', { p0: detail.items.length })" name="items"/>
          <el-tab-pane :label="$t('workflowText.contractDocuments')" name="terms"/>
          <el-tab-pane :label="$t('workflowText.deliveryPlan')" name="shipping"/>
          <el-tab-pane :label="auth.can('export:receipt:read')?$t('workflowText.collectionProgress'):$t('workflowText.settlementStatusLabel')" name="receipts"/>
          <el-tab-pane :label="$t('workflowText.approvalAndHistory')" name="records"/>
        </el-tabs>
        <el-table v-if="detailTab==='records' && workflowRecords.length && detail.contract.entrySource!=='EXISTING_CONTRACT'" :data="workflowRecords" size="small" max-height="280"><el-table-column prop="label" :label="$t('dailyPrice.actions')" width="140"/><el-table-column prop="reason" :label="$t('workflowText.reasonReviewNotes')" min-width="200"/><el-table-column prop="actor" :label="$t('receivableDue.entryBy')" width="110"/><el-table-column prop="at" :label="$t('counterpartyMail.time')" width="200"/></el-table>
        <ContractHandoffPlan v-if="detailTab==='shipping' && !showDeliveryProgress && detail.contract.entrySource==='STANDARD'" :contract-id="detail.contract.id" :version-id="detail.version.id" :items="detail.items" :can-edit="canWrite && isMine && !detail.contract.conditionConfirmedAt && ['DRAFT','REJECTED','PENDING_SIGN','EXECUTING'].includes(detail.contract.status)"/>
        <el-alert v-if="detailTab==='shipping' && !showDeliveryProgress" :title="$t('workflowText.recordRequestedBatchesAndNotesHereLogistics')" type="info" :closable="false" show-icon/>
        <el-alert v-if="detailTab==='shipping' && showDeliveryProgress" :title="$t('workflowText.readOnlyDeliveryProgressLogisticsManagesShipments')" type="info" :closable="false" show-icon/>
        <el-alert v-if="detailTab==='shipping'&&showDeliveryProgress&&!detail.shipmentProgressAvailable" :title="$t('workflowText.shipmentTotalsUnavailableRefreshToAvoidIncomplete')" type="warning" :closable="false"/>
        <el-alert v-if="detailTab==='shipping'&&showDeliveryProgress&&vesselsLoadFailed" :title="$t('workflowText.shippingProgressUnavailableRefreshTheContract')" type="warning" :closable="false"/>
        <el-empty v-if="detailTab==='shipping'&&showDeliveryProgress&&!vesselsLoadFailed&&!vessels.length&&!formalSchedules.length&&!detail.shipments?.length" :description="$t('workflowText.awaitingLogisticsSchedulingOrShipment')"/>
        <section v-if="showDeliveryProgress && formalSchedules.length" v-show="showDetailTab('shipping')" class="detail-section">
          <div class="detail-section-summary"><span class="section-summary-title">{{ $t('workflowText.shippingProgress') }}</span><span class="section-summary-meta">{{formalSchedules.length}} {{ $t('workflowText.batchesManagedByLogisticsReadOnly') }}</span></div>
          <div class="detail-section-body"><el-table :data="formalSchedulesSort.rows(formalSchedules)" @sort-change="formalSchedulesSort.change" size="small">
            <el-table-column sortable="custom" prop="batchNo" :label="$t('purchaseFulfillment.batch')" width="93"><template #default="{row}">{{ $t('workflowText.no') }} {{row.batchNo}} {{ $t('workflowText.batch') }}</template></el-table-column>
            <el-table-column sortable="custom" prop="vesselName" :label="$t('workflowText.scheduleVesselAndVoyage')" min-width="210"><template #default="{row}">{{row.scheduleNo}}<div class="sub">{{row.vesselName||'—'}} / {{row.voyageNo||'—'}}</div></template></el-table-column>
            <el-table-column :label="$t('workflowText.cargoInThisBatch')" min-width="250"><template #default="{row}">{{row.cargoItems.map((item:FormalShippingCargo)=>`${item.productName} ${item.specification} ${formatDetailDecimal(item.quantity)} ${item.uomCode}`).join('；')||'—'}}</template></el-table-column>
            <el-table-column sortable="custom" prop="carrierForwarder" :label="$t('workflowText.forwarderRoute')" min-width="180"><template #default="{row}">{{row.carrierForwarder||'—'}}<div class="sub">{{row.portOfLoading}} → {{row.portOfDischarge}}</div></template></el-table-column>
            <el-table-column sortable="custom" prop="bookingNo" :label="$t('workflowText.bookingBLNo')" min-width="170"><template #default="{row}">{{row.bookingNo||'—'}}<div class="sub">{{row.billOfLadingNo||'—'}}</div></template></el-table-column>
            <el-table-column sortable="custom" prop="etd" :label="$t('workflowText.estimatedDepartureArrival')" width="185"><template #default="{row}">{{row.etd||'—'}} → {{row.eta||'—'}}</template></el-table-column>
            <el-table-column sortable="custom" prop="atd" :label="$t('workflowText.actualDepartureArrival')" width="185"><template #default="{row}">{{row.atd||'—'}} → {{row.ata||'—'}}</template></el-table-column>
            <el-table-column sortable="custom" prop="status" :label="$t('workflowText.batchStatus')" width="100" fixed="right"><template #default="{row}">{{shippingStatusLabel(row,t)}}</template></el-table-column>
          </el-table></div>
        </section>
        <section v-if="detailTab==='receipts'&&!auth.can('export:receipt:read')" class="detail-section"><div class="detail-section-summary"><span class="section-summary-title">{{ $t('workflowText.settlementStatus') }}</span></div><div class="detail-section-body"><el-tag :type="detail.receiptSettlementStatus==='SETTLED'?'success':'info'">{{detail.receiptSettlementStatus==='SETTLED'?$t('workflowText.fullySettled'):detail.receiptSettlementStatus==='PENDING'?$t('workflowText.outstanding'):$t('workflowText.statusUnavailable')}}</el-tag><p class="sub">{{ $t('workflowText.financeConfirmsFinalSettlementStatusIsRead') }}</p></div></section>
        <el-empty v-if="detailTab==='receipts'&&auth.can('export:receipt:read')&&!receiptProgress" :description="$t('workflowText.noReceiptsYet')"/>
        <section v-show="showDetailTab('terms')" class="basic-info-panel">
          <div class="basic-info-heading">
            <span class="basic-info-title">{{ $t('workflowText.contractOverview') }}</span>
            <span class="basic-info-hint">{{detail.contract.entrySource==='HISTORICAL_RECORD'?$t('workflowText.originalContractOverview'):$t('workflowText.signingDeliveryAndFulfillment')}}</span>
          </div>
        <el-descriptions :column="2" border size="small" class="desc">
              <el-descriptions-item v-if="detail.contract.entrySource==='HISTORICAL_RECORD'" :label="$t('receivableDue.manualTotal')">{{formatDetailDecimal(detail.version.totalAmount)}} {{detail.version.currency}}</el-descriptions-item>
          <el-descriptions-item v-if="detail.contract.entrySource==='HISTORICAL_RECORD'" :label="$t('contracts.signedDate')">{{detail.contract.signedAt?.slice(0,10)}}</el-descriptions-item>
          <el-descriptions-item v-if="detail.contract.entrySource!=='HISTORICAL_RECORD'" :label="$t('customerArchive.contacts')">{{(detail.version.customerContact??acceptedOffer?.contact)||'—'}}</el-descriptions-item>
          <el-descriptions-item :label="$t('contracts.externalContractNo')">{{detail.contract.externalContractNo||'—'}}</el-descriptions-item>
          <el-descriptions-item :label="t('contracts.buyer')">
            {{ detail.version.buyerName }}
            <div class="sub">{{ detail.version.buyerAddress || '—' }}</div>
          </el-descriptions-item>
          <el-descriptions-item :label="t('contracts.seller')">
            {{ detail.version.sellerName }}
            <div class="sub">{{ detail.version.sellerAddress || '—' }}</div>
          </el-descriptions-item>
          <el-descriptions-item v-if="detail.contract.entrySource!=='HISTORICAL_RECORD'" :label="t('contracts.incoterm')">{{ detail.version.incoterm }}</el-descriptions-item>
          <el-descriptions-item v-if="detail.contract.entrySource!=='HISTORICAL_RECORD'" :label="t('contracts.paymentMethod')">{{ detail.version.paymentMethod || '—' }}</el-descriptions-item>
          <el-descriptions-item v-if="detail.contract.entrySource!=='HISTORICAL_RECORD'" :label="t('contracts.portOfLoading')">{{ detail.version.portOfLoading || '—' }}</el-descriptions-item>
          <el-descriptions-item v-if="detail.contract.entrySource!=='HISTORICAL_RECORD'" :label="t('contracts.portOfDischarge')">{{ detail.version.portOfDischarge || '—' }}</el-descriptions-item>
          <el-descriptions-item v-if="detail.contract.entrySource!=='HISTORICAL_RECORD'" :label="t('contracts.receivableDue')">
            <span :class="{ missing: !detail.contract.receivableDueDate }">
              {{ detail.contract.receivableDueDate || t('contracts.notSet') }}
            </span>
          </el-descriptions-item>
          <el-descriptions-item v-if="detail.contract.entrySource!=='HISTORICAL_RECORD'" :label="t('contracts.deliveryDate')">
            <span :class="{ missing: !detail.version.deliveryDate }">{{ detail.version.deliveryDate || t('contracts.notSet') }}</span>
          </el-descriptions-item>
          <el-descriptions-item v-if="detail.contract.entrySource!=='HISTORICAL_RECORD'" :label="t('contracts.fromQuote')">{{ detail.contract.quoteNo || '—' }}</el-descriptions-item>
          <el-descriptions-item :label="t('contracts.owner')">{{ detail.contract.salesEmployee || '—' }}</el-descriptions-item>
          <el-descriptions-item :label="t('contracts.contractSource')">
            <el-tag size="small" effect="plain">{{ ['EXISTING_CONTRACT','HISTORICAL_RECORD'].includes(detail.contract.entrySource)?$t('workflowText.historicalContract'):detail.contract.quoteNo?$t('workflowText.fromCustomerQuotation'):$t('workflowText.manuallyCreatedContract') }}</el-tag>
          </el-descriptions-item>
          <el-descriptions-item v-if="detail.contract.signatureSource" :label="t('contracts.signedVia')">
            <el-tag size="small" :type="detail.contract.signatureSource === 'PLATFORM' ? 'success' : 'warning'" effect="plain">
              {{ t(`contracts.fileSources.${detail.contract.signatureSource}`) }}
            </el-tag>
          </el-descriptions-item>
          <el-descriptions-item v-if="detail.contract.status === 'EXECUTING' && detail.contract.entrySource!=='HISTORICAL_RECORD'" :label="t('contracts.conditionConfirmation')">
            <el-tag :type="detail.contract.conditionConfirmedAt ? 'success' : 'warning'" effect="light">
              {{ detail.contract.conditionConfirmedAt ? t('contracts.conditionReady') : t('contracts.conditionWaiting') }}
            </el-tag>
          </el-descriptions-item>
          <el-descriptions-item :label="t('contracts.terms')" :span="2">
            <div class="terms">{{ detail.version.terms || '—' }}</div>
          </el-descriptions-item>
          <el-descriptions-item v-if="detail.version.changeReason" :label="t('contracts.changeReason')" :span="2">
            {{ detail.version.changeReason }}
          </el-descriptions-item>
        </el-descriptions>
        </section>

        <section ref="contractFilesSection" v-show="showDetailTab('terms')" class="detail-section contract-files-section" tabindex="-1" aria-labelledby="contract-files-heading">
          <div class="detail-section-summary">
            <span id="contract-files-heading" class="section-summary-title">{{ t('contracts.files') }} ({{ files.length }})</span>
            <span class="section-summary-meta">{{ $t('workflowText.draftsSignedCopiesAndSupportingDocuments') }}</span>
          </div>
          <div class="detail-section-body">
        <div v-if="canWrite && isMine && detail.contract.status!=='COMPLETED'" class="upload-bar">
          <el-select v-model="uploadKind" size="small" style="width: 150px">
            <el-option v-for="k in FILE_KINDS" :key="k" :value="k" :label="t(`contracts.fileKinds.${k}`)" />
          </el-select>
          <input ref="fileInput" type="file" hidden @change="upload" />
          <el-button size="small" :loading="uploading" @click="fileInput?.click()">{{ t('contracts.upload') }}</el-button>
          <span class="hint">{{t('contractRepair.signatureHint')}}</span>
        </div>
        <el-table :data="filesSort.rows(files)" @sort-change="filesSort.change" size="small" max-height="320" stripe>
          <el-table-column sortable="custom" prop="kind" :label="t('contracts.fileKind')" width="170">
            <template #default="{ row }">
              <el-tag size="small" :type="row.kind === 'SIGNED' ? 'success' : 'info'" effect="plain">
                {{ row.kind==='STALE_SIGNED'?t('contractRepair.staleSigned'):t(`contracts.fileKinds.${row.kind}`) }}
              </el-tag>
              <!-- A scan somebody uploaded and an envelope the platform sent
                   back are not equal evidence, so they never look equal. -->
              <el-tag
                v-if="row.kind === 'SIGNED'"
                size="small"
                class="src-tag"
                :type="row.source === 'PLATFORM' ? 'success' : 'warning'"
                effect="dark"
              >
                {{ t(`contracts.fileSources.${row.source || 'MANUAL'}`) }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column sortable="custom" prop="fileName" :label="t('contracts.fileName')" min-width="220">
            <template #default="{ row }">
              <a v-if="row.downloadUrl" :href="row.downloadUrl" target="_blank" class="doc-link">{{ row.fileName }}</a>
              <span v-else>{{ row.fileName }}</span>
            </template>
          </el-table-column>
          <el-table-column sortable="custom" prop="versionNo" :label="t('contracts.version')" width="88" align="center">
            <template #default="{ row }">v{{ row.versionNo }}</template>
          </el-table-column>
          <el-table-column sortable="custom" prop="sizeBytes" :label="t('contracts.fileSize')" width="90" align="right">
            <template #default="{ row }">{{ humanSize(row.sizeBytes) }}</template>
          </el-table-column>
          <el-table-column sortable="custom" prop="uploadedAt" :label="t('contracts.uploadedAt')" width="130">
            <template #default="{ row }">{{ formatTime(row.uploadedAt) }}</template>
          </el-table-column>
          <el-table-column sortable="custom" prop="uploaderName" :label="t('contracts.uploader')" width="90">
            <template #default="{ row }">{{ row.uploaderName || '—' }}</template>
          </el-table-column>
          <el-table-column v-if="canWrite && isMine && detail.contract.status!=='COMPLETED'" width="70">
            <template #default="{ row }">
              <el-button v-if="row.kind!=='SIGNED'||!detail.contract.currentVersionId||detail.contract.currentVersionId==='0'" link type="danger" @click="removeFile(row)">{{ t('common.delete') }}</el-button>
            </template>
          </el-table-column>
          <template #empty>{{ t('contracts.noFiles') }}</template>
        </el-table>
          </div>
        </section>

        <section data-contract-items v-show="showDetailTab('items')" v-if="detail.contract.entrySource!=='HISTORICAL_RECORD'" class="detail-section">
          <div class="detail-section-summary">
            <span class="section-summary-title">{{ t('contracts.items') }}</span>
            <span class="section-summary-meta">{{ detail.items.length }} {{ $t('workflowText.items') }} {{ formatDetailDecimal(detail.version.totalAmount) }} {{ detail.version.currency }}</span>
          </div>
        <div class="detail-section-body">
        <div class="items-toolbar"><el-input v-model="itemSearch" size="small" clearable :placeholder="$t('workflowText.searchProductSpecificationCodeOrNotes')" :aria-label="$t('workflowText.searchContractProducts')"/><span>{{filteredContractItems.length}} / {{detail.items.length}} {{ $t('workflowText.items') }} {{detail.version.currency}}</span></div>
        <el-table :data="pagedContractItems" @sort-change="pagedContractItemsSort.change" max-height="clamp(220px, calc(100vh - 330px), 600px)" size="small" border stripe class="contract-items-table" row-key="lineNo">
          <el-table-column sortable="custom" prop="lineNo" label="#" width="66" fixed/>
          <el-table-column sortable="custom" prop="productName" :label="t('inquiryWorkspace.offer.productDescription')" min-width="400">
            <template #default="{ row }">
              <ComparisonSpecification :product-name="row.productName" :text="formatProductDescription(row.productName,[{key:'specification',label:t('inquiryProducts.fields.specification'),value:row.spec},{key:'remarks',label:t('inquiryProducts.fields.remarks'),value:row.remark}])" hide-name/>
            </template>
          </el-table-column>
          <el-table-column v-if="detail.items.some(i=>i.productCode)" prop="productCode" :label="$t('workflowText.productCode')" min-width="110" show-overflow-tooltip/>
          <el-table-column v-if="detail.items.some(i=>i.hsCode)" prop="hsCode" :label="t('contracts.hsCode')" width="105"/>
          <el-table-column sortable="custom" prop="qty" :label="t('contracts.qty')" width="100" align="right"><template #default="{row}">{{formatDetailDecimal(row.qty)}}</template></el-table-column>
          <el-table-column sortable="custom" prop="uomCode" :label="$t('contractRepair.unit')" width="83"/>
          <el-table-column sortable="custom" prop="unitPrice" :label="t('contracts.unitPrice')" width="115" align="right"><template #default="{row}">{{formatDetailDecimal(row.unitPrice)}}</template></el-table-column>
          <el-table-column sortable="custom" prop="amount" :label="t('contracts.lineAmount')" width="125" align="right"><template #default="{row}">{{formatDetailDecimal(row.amount)}}</template></el-table-column>
        </el-table>
        <div class="contract-items-footer">
          <el-pagination v-model:current-page="itemPage" v-model:page-size="itemPageSize" :page-sizes="[25,50,100,200]" :total="filteredContractItems.length" :layout="filteredContractItems.length > itemPageSize ? 'total, sizes, prev, pager, next' : 'total, sizes'" size="small" class="items-pagination"/>
          <div class="totals">
            <span class="total-label">{{ t('contracts.contractTotal') }}</span>
            <strong class="total-value">{{ formatDetailDecimal(detail.version.totalAmount) }} {{ detail.version.currency }}</strong>
            <span v-if="detail.version.fx.baseCurrency && detail.version.fx.baseCurrency !== detail.version.currency" class="sub">≈ {{ formatDetailDecimal(detail.version.baseAmount) }} {{ detail.version.fx.baseCurrency }}</span>
          </div>
        </div>
        <el-alert
          v-if="detail.contract.entrySource === 'EXISTING_CONTRACT' && detail.contract.filePending"
          :title="t('contracts.filePendingWarning')" type="warning" :closable="false" show-icon class="alert"
        />
        <details :key="detail.version.id" class="snapshot">
          <summary>
            {{ t('contracts.fxDetails') }}
            <span class="hint">1 {{ detail.version.fx.baseCurrency }} = {{ formatDetailDecimal(detail.version.fx.rate) }} {{ detail.version.currency }}</span>
          </summary>
          <div class="snapshot-exact">
            {{ t('contracts.fxSnapshot') }}
            · 1 {{ detail.version.fx.baseCurrency }} = {{ detail.version.fx.rate }} {{ detail.version.currency }}
            · {{ detail.version.fx.source }} · {{ formatTime(detail.version.fx.rateAt) }}
            <span class="hint">{{ $t('workflowText.theEffectiveExchangeRateIsFixedAt') }}</span>
          </div>
        </details>
        </div>
        </section>

        <section v-show="showDetailTab('terms')" v-if="acceptedOffer?.transports.length" class="detail-section">
          <div class="detail-section-summary">
            <span class="section-summary-title">{{ $t('workflowText.presalesShippingOptions') }}</span>
            <span class="section-summary-meta">{{ acceptedOffer.transports.length }} {{ $t('workflowText.optionsQuotationHistoryLogisticsArrangesShipment') }}</span>
          </div>
          <div class="detail-section-body">
          <el-table :data="acceptedOffer.transports" max-height="300" stripe>
            <el-table-column prop="title" :label="$t('sourcingDetail.option')" min-width="120"/>
            <el-table-column :label="$t('workflowText.customerCharge')" min-width="150"><template #default="{row}">{{row.currency}} {{formatDetailDecimal(row.price)}}</template></el-table-column>
            <el-table-column :label="$t('workflowText.customerSelection')" width="110"><template #default="{row}"><el-tag :type="row.accepted?'success':'info'" effect="light">{{row.accepted?$t('workflowText.accepted'):$t('workflowText.noCandidateSelected')}}</el-tag></template></el-table-column>
            <el-table-column :label="$t('workflowText.applicableQuantity')" min-width="220"><template #default="{row}"><span class="cargo-summary">{{allocatedProducts(row.quantities)||'—'}}</span></template></el-table-column>
          </el-table>
          </div>
        </section>

        <template v-if="transfers.length">
          <section v-show="showDetailTab('records')" class="detail-section">
            <div class="detail-section-summary">
              <span class="section-summary-title">{{ t('ownership.history') }}</span>
              <span class="section-summary-meta">{{ transfers.length }} {{ $t('workflowText.recordsLabel') }} {{ t('ownership.historyHint') }}</span>
            </div>
            <div class="detail-section-body">
          <el-table :data="transfersSort.rows(transfers)" @sort-change="transfersSort.change" size="small">
            <el-table-column sortable="custom" prop="transferredAt" :label="t('ownership.at')" width="130">
              <template #default="{ row }">{{ formatTime(row.transferredAt) }}</template>
            </el-table-column>
            <el-table-column sortable="custom" prop="fromEmployee" :label="t('ownership.from')" width="100">
              <template #default="{ row }">{{ row.fromEmployee }}</template>
            </el-table-column>
            <el-table-column sortable="custom" prop="toEmployee" :label="t('ownership.to')" width="100">
              <template #default="{ row }">{{ row.toEmployee }}</template>
            </el-table-column>
            <el-table-column sortable="custom" prop="transferredByName" :label="t('ownership.by')" width="110">
              <template #default="{ row }">{{ row.transferredByName }}</template>
            </el-table-column>
            <el-table-column sortable="custom" prop="reason" :label="t('ownership.reason')" min-width="180">
              <template #default="{ row }"><span class="sub">{{ row.reason || '—' }}</span></template>
            </el-table-column>
          </el-table>
            </div>
          </section>
        </template>

        <!-- What has physically left the warehouse. Kept beside the contract
             rather than inside it: an approved version is frozen because it
             records what was agreed, and shipping keeps moving afterwards. -->
        <template v-if="showDeliveryProgress && detail.shipmentProgressAvailable && detail.shipments?.length">
          <section v-show="showDetailTab('shipping')" class="detail-section">
            <div class="detail-section-summary">
              <span class="section-summary-title">{{ t('contracts.shipping') }}</span>
              <span class="section-summary-meta">{{ detail.shipments.length }} {{ $t('workflowText.itemsShippedQuantitiesReflectActualDeparturesAdvance') }}</span>
            </div>
            <div class="detail-section-body">
          <el-alert v-if="overShipped" type="warning" :closable="false" show-icon class="alert">
            {{ t('contracts.overShipped') }}
          </el-alert>
          <el-table :data="shipmentsSort.rows(detail.shipments)" @sort-change="shipmentsSort.change" size="small" max-height="360">
            <el-table-column sortable="custom" prop="productName" :label="t('contracts.product')" min-width="200">
              <template #default="{ row }">{{ row.productName }}</template>
            </el-table-column>
            <el-table-column sortable="custom" prop="qty" :label="t('contracts.sold')" width="120" align="right">
              <template #default="{ row }"><span class="num">{{ formatDetailDecimal(row.qty) }}</span></template>
            </el-table-column>
            <el-table-column sortable="custom" prop="shippedQty" :label="t('contracts.shipped')" width="120" align="right">
              <template #default="{ row }">
                <span class="num" :class="{ dim: Number(row.shippedQty) === 0 }">
                  {{ formatDetailDecimal(row.shippedQty) }}
                </span>
              </template>
            </el-table-column>
            <el-table-column sortable="custom" prop="remainingQty" :label="t('contracts.toShip')" width="140" align="right">
              <template #default="{ row }">
                <span class="num" :class="remainClass(row.remainingQty)">
                  {{ formatDetailDecimal(row.remainingQty) }}
                </span>
                <div v-if="Number(row.remainingQty) < 0" class="sub over">
                  {{ t('contracts.overShippedBy', { n: formatDetailDecimal(String(row.remainingQty).replace(/^-/, '')) }) }}
                </div>
              </template>
            </el-table-column>
          </el-table>
            </div>
          </section>
        </template>

        <!-- Which boat the goods are on. "Where is my customer's order" is the
             most-asked question on an export desk, and the answer lives on a
             different document, so it is fetched and shown here rather than
             leaving sales to ring the forwarder. -->
        <template v-if="showDeliveryProgress && vessels.length">
          <section v-show="showDetailTab('shipping')" class="detail-section">
            <div class="detail-section-summary">
              <span class="section-summary-title">{{ t('contracts.vessels') }}</span>
              <span class="section-summary-meta">{{ vessels.length }} {{ $t('workflowText.schedules') }}</span>
            </div>
            <div class="detail-section-body">
          <el-table :data="vesselsSort.rows(vessels)" @sort-change="vesselsSort.change" size="small">
            <el-table-column sortable="custom" prop="vesselName" :label="t('contracts.vessel')" min-width="190">
              <template #default="{ row }">
                <div>{{ row.vesselName || '—' }}</div>
                <div class="sub">{{ row.shipmentNo }}{{ row.voyageNo ? ` · ${row.voyageNo}` : '' }}</div>
              </template>
            </el-table-column>
            <el-table-column sortable="custom" prop="blNo" :label="t('contracts.blNo')" min-width="150">
              <template #default="{ row }">
                <div>{{ row.blNo || '—' }}</div>
                <div class="sub">{{ row.portOfDischarge }}</div>
              </template>
            </el-table-column>
            <el-table-column sortable="custom" prop="etd" :label="t('contracts.schedule')" width="180">
              <template #default="{ row }">{{ row.etd || '—' }} → {{ row.eta || '—' }}</template>
            </el-table-column>
            <el-table-column sortable="custom" prop="qty" :label="t('contracts.shipped')" width="110" align="right">
              <template #default="{ row }"><span class="num">{{ formatDetailDecimal(row.qty) }}</span></template>
            </el-table-column>
            <el-table-column sortable="custom" prop="status" :label="t('common.status')" width="100">
              <template #default="{ row }">
                <el-tag size="small" effect="plain" :type="row.status === 'ARRIVED' ? 'success' : 'warning'">
                  {{ t(`shipments.statuses.${row.status}`) }}
                </el-tag>
              </template>
            </el-table-column>
          </el-table>
            </div>
          </section>
        </template>

        <!-- Collection. The salesperson's question is not "did finance file
             it" but "has my customer paid", so the answer belongs on the
             contract, not only in the finance queue. -->
        <template v-if="receiptProgress && auth.can('export:receipt:read')">
          <section v-show="showDetailTab('receipts')" class="detail-section">
            <div class="detail-section-summary">
              <span class="section-summary-title">{{ t('contracts.receipts') }}</span>
              <span class="section-summary-meta">{{ $t('receivableDue.figReceived') }} {{ formatDetailDecimal(receiptProgress.receivedAmount) }} {{ $t('workflowText.contract') }} {{ formatDetailDecimal(receiptProgress.totalAmount) }} {{ receiptProgress.currency }}</span>
            </div>
            <div class="detail-section-body">
          <div class="recv">
            <span>{{ t('contracts.contracted') }} <b class="num">{{ formatDetailDecimal(receiptProgress.totalAmount) }}</b></span>
            <span>{{ t('contracts.received') }} <b class="num">{{ formatDetailDecimal(receiptProgress.receivedAmount) }}</b></span>
            <span>
              {{ t('contracts.stillOwed') }}
              <b class="num" :class="Number(receiptProgress.openAmount) > 0 ? 'over' : ''">
                {{ formatDetailDecimal(receiptProgress.openAmount) }}
              </b>
            </span>
            <span class="sub">{{ receiptProgress.currency }}</span>
          </div>
          <el-table v-if="receipts.length" :data="receiptsSort.rows(receipts)" @sort-change="receiptsSort.change" size="small">
            <el-table-column sortable="custom" prop="valueDate" :label="t('contracts.paidOn')" width="110">
              <template #default="{ row }">{{ row.valueDate }}</template>
            </el-table-column>
            <el-table-column sortable="custom" prop="bankRef" :label="t('contracts.bankRef')" min-width="150">
              <template #default="{ row }">
                <div>{{ row.bankRef }}</div>
                <div class="sub">{{ row.counterparty }}</div>
              </template>
            </el-table-column>
            <el-table-column sortable="custom" prop="amount" :label="t('contracts.paidAmount')" width="120" align="right">
              <template #default="{ row }">
                <span class="num" :class="Number(row.amount) < 0 ? 'over' : ''">{{ formatDetailDecimal(row.amount) }}</span>
                <div v-if="Number(row.feeAmount) !== 0" class="sub">
                  {{ t('contracts.plusFee', { n: formatDetailDecimal(row.feeAmount) }) }}
                </div>
              </template>
            </el-table-column>
            <el-table-column sortable="custom" prop="allocatedByName" :label="t('contracts.paidBy')" width="90">
              <template #default="{ row }"><span class="sub">{{ row.allocatedByName }}</span></template>
            </el-table-column>
          </el-table>
            </div>
          </section>
        </template>

        <section v-show="showDetailTab('records')" v-if="canSeeApproval && approvals.length" class="detail-section approval-panel">
          <div class="detail-section-summary">
            <span class="section-summary-title">{{ $t('contracts.approval') }}</span>
            <span class="section-summary-meta">{{ approvals.length }} {{ $t('workflowText.roundsSupervisorFeedback') }}</span>
          </div>
          <div class="detail-section-body approval-body">
          <div class="approval-history">
            <div v-for="(inst,i) in approvals" :key="inst.instance.id" class="approval-round">
              <div class="round-head">
                <div class="round-title">
                  <strong>{{ t('contracts.round', {n:i+1}) }}</strong>
                  <el-tag size="small" :type="instanceTagType(inst.instance.status)" effect="light">{{ t(`todos.doc.${inst.instance.status}`) }}</el-tag>
                </div>
                <div class="round-submission">
                  <span>{{ $t('inquiryWorkspace.offer.submittedBy') }} {{inst.instance.submitterName}}</span>
                  <time>{{formatTime(inst.instance.submittedAt)}}</time>
                </div>
              </div>
              <div v-for="task in inst.tasks" :key="task.id" class="approval-entry" :class="'status-'+task.status.toLowerCase()">
                <span class="approval-marker">{{task.status==='APPROVED'?'✓':task.status==='RETURNED'||task.status==='REJECTED'?'!':'·'}}</span>
                <div class="approval-content">
                  <div class="approval-entry-head">
                    <strong>{{approvalStep(task.nodeName)}}</strong>
                    <el-tag size="small" :type="task.status==='APPROVED'?'success':task.status==='RETURNED'||task.status==='REJECTED'?'danger':'info'" effect="light">{{t(`todos.task.${task.status}`)}}</el-tag>
                    <time>{{task.actedAt?formatTime(task.actedAt):$t('workflowText.pending')}}</time>
                  </div>
                  <div class="approval-person">{{ $t('workflowText.approver') }}{{employeeName(task.assigneeId)}}</div>
                  <div v-if="task.comment" class="approval-comment"><span>{{ $t('workflowText.reviewComments') }}</span>{{task.comment}}</div>
                </div>
              </div>
            </div>
          </div>
          </div>
        </section>

        <section v-show="showDetailTab('records')" class="detail-section">
          <div class="detail-section-summary">
            <span class="section-summary-title">{{ t('contracts.versions') }}</span>
            <span class="section-summary-meta">{{ detail.versions.length }} {{ $t('workflowText.versionsViewSavedHistory') }}</span>
          </div>
          <div class="detail-section-body">
        <el-table :data="versionsSort.rows(detail.versions)" @sort-change="versionsSort.change" size="small" @row-click="(row: VersionRow) => openDetail(detail!.contract.id, row.id)">
          <el-table-column sortable="custom" prop="versionNo" :label="t('contracts.version')" width="88">
            <template #default="{ row }">v{{ row.versionNo }}</template>
          </el-table-column>
          <el-table-column sortable="custom" prop="status" :label="t('common.status')" width="110">
            <template #default="{ row }">
              <el-tag size="small" :type="versionTagType(row.status)">
                {{ t(`contracts.versionStatuses.${row.status}`) }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column sortable="custom" prop="totalAmount" :label="t('contracts.amount')" width="140" align="right">
              <template #default="{ row }">{{ formatDetailDecimal(row.totalAmount) }} {{ row.currency }}</template>
          </el-table-column>
          <el-table-column sortable="custom" prop="deliveryDate" :label="t('contracts.deliveryDate')" width="110">
            <template #default="{ row }">{{ row.deliveryDate || '—' }}</template>
          </el-table-column>
          <el-table-column sortable="custom" prop="changeReason" :label="t('contracts.changeReason')" min-width="180">
            <template #default="{ row }"><span class="sub">{{ row.changeReason || '—' }}</span></template>
          </el-table-column>
        </el-table>
          </div>
        </section>
      </div>
    </el-drawer>

    <!-- Edit the working draft: terms and lines -->
    <el-dialog v-model="termsOpen" :title="t('contracts.editDraft')" class="contract-draft-editor" width="min(1040px,96vw)" top="3vh">
      <template #header="{titleId}">
        <div class="draft-heading"><h2 :id="titleId">{{ t('contracts.editDraft') }}</h2><span>{{detail?.contract.contractNo}}</span></div>
      </template>
      <ContractPartiesFields class="draft-parties" :model-value="termsForm" @update:model-value="Object.assign(termsForm,$event)" />
      <el-form label-position="top" size="small" class="draft-fields">
        <div class="draft-grid">
          <el-form-item :label="$t('customerArchive.contacts')" class="draft-contact">
            <div class="draft-choice">
              <el-input v-model="termsForm.customerContact" :placeholder="$t('workflowText.selectOrEnterCustomerContact')"
                @click="draftContactMenu?.handleOpen()" @input="draftContactMenu?.handleClose()" @keydown.esc="draftContactMenu?.handleClose()" />
              <el-dropdown v-if="draftContactNames.length" ref="draftContactMenu" trigger="click" placement="bottom-start"
                :show-arrow="false" :popper-options="draftChoicePopper" @command="termsForm.customerContact = $event">
                <button type="button" :aria-label="$t('workflowText.selectCustomerContact')"><span aria-hidden="true">▾</span></button>
                <template #dropdown><el-dropdown-menu>
                  <el-dropdown-item v-for="name in draftContactNames" :key="name" :command="name">{{ name }}</el-dropdown-item>
                </el-dropdown-menu></template>
              </el-dropdown>
            </div>
          </el-form-item>
          <el-form-item :label="$t('contracts.externalContractNo')"><el-input v-model="termsForm.externalContractNo"/></el-form-item>


          <el-form-item :label="t('contracts.portOfLoading')">
            <el-input v-model="termsForm.portOfLoading" />
          </el-form-item>
          <el-form-item :label="t('contracts.portOfDischarge')">
            <el-input v-model="termsForm.portOfDischarge" />
          </el-form-item>
          <el-form-item :label="t('contracts.deliveryDate')" required>
            <el-date-picker v-model="termsForm.deliveryDate" type="date" value-format="YYYY-MM-DD" style="width: 100%" />
          </el-form-item>
          <el-form-item :label="t('contracts.receivableDue')">
            <el-date-picker v-model="termsForm.receivableDueDate" type="date" value-format="YYYY-MM-DD"
                            clearable :placeholder="t('contracts.receivableDueHint')" style="width: 100%" />
          </el-form-item>
          <el-form-item class="draft-trade" :label="t('contracts.incoterm')">
            <div class="draft-choice">
              <el-input v-model="termsForm.incoterm" @click="draftTradeMenu?.handleOpen()" @input="draftTradeMenu?.handleClose()"
                @keydown.esc="draftTradeMenu?.handleClose()" :placeholder="t('contracts.draftTradeHint')" />
              <el-dropdown ref="draftTradeMenu" trigger="click" placement="bottom-start" :show-arrow="false" :popper-options="draftChoicePopper" @command="termsForm.incoterm = $event">
                <button type="button" :aria-label="t('contracts.incoterm')"><span aria-hidden="true">▾</span></button>
                <template #dropdown><el-dropdown-menu>
                  <el-dropdown-item v-for="term in draftIncoterms" :key="term" :command="term">{{ term }}</el-dropdown-item>
                </el-dropdown-menu></template>
              </el-dropdown>
            </div>
          </el-form-item>
          <el-form-item class="draft-payment" :label="t('contracts.paymentMethod')">
            <div class="draft-choice">
              <el-input class="payment-preview" :model-value="draftPaymentText.replace(/\s*\r?\n\s*/g, ' ')" readonly
                tabindex="-1" aria-hidden="true" :placeholder="t('contracts.draftPaymentHint')" />
              <el-input class="payment-editor" type="textarea" :autosize="{minRows:1,maxRows:5}"
                @click="draftPaymentMenu?.handleOpen()" @input="draftPaymentMenu?.handleClose()" @keydown.esc="draftPaymentMenu?.handleClose()"
                :model-value="draftPaymentText" @update:model-value="termsForm.paymentMethod = $event"
                :aria-label="t('contracts.paymentMethod')" :placeholder="t('contracts.draftPaymentHint')" />
              <el-dropdown v-if="paymentOptions.length" ref="draftPaymentMenu" trigger="click" placement="bottom-start" :show-arrow="false" :popper-options="draftChoicePopper" @command="termsForm.paymentMethod = $event">
                <button type="button" :aria-label="t('contracts.paymentPresets')"><span aria-hidden="true">▾</span></button>
                <template #dropdown><el-dropdown-menu>
                  <el-dropdown-item v-for="o in paymentOptions" :key="o.code" :command="o.code">{{ o.label }}</el-dropdown-item>
                </el-dropdown-menu></template>
              </el-dropdown>
            </div>
          </el-form-item>
        </div>
        <el-form-item :label="t('contracts.terms')">
          <el-input v-model="termsForm.terms" type="textarea" :autosize="{minRows:1,maxRows:5}" />
        </el-form-item>
      </el-form>

      <div class="draft-lines-title">
        <strong>{{ t('contracts.items') }}</strong>
        <el-button size="small" @click="termsForm.items.push({ productId: '', spec: '', qty: '', unitPrice: '' })">
          {{ t('contracts.addItem') }}
        </el-button>
      </div>
      <ColumnFillRegion :rows="termsForm.items" :set-cell="setDraftCell" :fields="[{key:'spec',column:0},{key:'qty',column:1},{key:'uomCode',column:1},{key:'unitPrice',column:2}]">
      <el-table :data="termsForm.items" size="small" class="draft-items">
        <el-table-column :label="t('inquiryWorkspace.list.productDetails')" class-name="draft-product" min-width="220">
          <template #default="{ row }">
            <div class="draft-product-line">
              <span class="draft-inline-field draft-name">
                <span aria-hidden="true">{{ row.productName || t('contractRepair.productPlaceholder') }}</span>
                <el-autocomplete data-column-fill-field="productName" v-model="row.productName"
                  :fetch-suggestions="suggestContractProducts" :placeholder="t('contractRepair.productPlaceholder')"
                  @input="row.productId='0';row.skuId='0';row.productCode=''"
                  @select="selectContractProduct(row,$event)" />
              </span><span class="draft-spec-label">{{ locale.startsWith('zh') ? '，' : ', ' }}{{ t('contracts.spec') }}{{ locale.startsWith('zh') ? '：' : ': ' }}</span><span class="draft-inline-field draft-spec">
                <span aria-hidden="true">{{ row.spec || '—' }}</span>
                <el-input data-column-fill-field="spec" v-model="row.spec" type="textarea" resize="none"
                  :autosize="{minRows:1}" placeholder="—" :aria-label="t('contracts.spec')" />
              </span>
            </div>
          </template>
        </el-table-column>
        <el-table-column :label="t('contracts.qty') + ' / ' + t('contractRepair.unit')" width="154">
          <template #default="{row}">
            <div class="draft-quantity">
              <el-input data-column-fill-field="qty" v-model="row.qty" :aria-label="t('contracts.qty')" />
              <el-input data-column-fill-field="uomCode" v-model="row.uomCode" :aria-label="t('contractRepair.unit')" :disabled="!!row.productId && row.productId!=='0'" />
            </div>
          </template>
        </el-table-column>
        <el-table-column :label="t('contracts.unitPrice') + ' (' + detail?.version.currency + ')'" width="138" align="right">
          <template #default="{row}">
            <el-input data-column-fill-field="unitPrice" :model-value="editingPrice === row ? priceText : displayDraftPrice(row.unitPrice)"
              @focus="editingPrice=row; priceText=displayDraftPrice(row.unitPrice)" @blur="editingPrice=null"
              @update:model-value="priceText=$event; row.unitPrice=$event" />
          </template>
        </el-table-column>
        <el-table-column :label="t('contracts.lineAmount') + ' (' + detail?.version.currency + ')'" width="140" align="right">
          <template #default="{ row }">{{ lineAmount(row) }}</template>
        </el-table-column>
        <el-table-column width="60">
          <template #default="{ $index }">
            <el-button link type="danger" @click="termsForm.items.splice($index, 1)">
              {{ t('common.delete') }}
            </el-button>
          </template>
        </el-table-column>
      </el-table>
      </ColumnFillRegion>
      <div class="items-foot">
        <div class="totals">
          <span class="hint">{{ t('contracts.totalPreview') }}</span>
          <strong>{{ previewTotal(termsForm.items) }} {{ detail?.version.currency }}</strong>
        </div>
      </div>
      <template #footer>
        <el-button @click="termsOpen = false">{{ t('common.cancel') }}</el-button>
        <el-button type="primary" :loading="saving" @click="saveTerms">{{ t('common.save') }}</el-button>
      </template>
    </el-dialog>

    <!-- Open a change version -->
    <el-dialog v-model="changeOpen" :title="t('contracts.change')" width="min(820px,94vw)">
      <el-alert :title="t(detail?.contract.entrySource==='STANDARD'?'contracts.changeProcessHint':'contracts.changeHint')" type="warning" :closable="false" show-icon class="alert" />
      <el-form label-width="110px">
        <el-form-item :label="t('contracts.changeReason')" required>
          <el-input v-model="changeForm.reason" type="textarea" :rows="2" :placeholder="t('contracts.changeReasonHint')" />
        </el-form-item>
        <el-form-item :label="t('contracts.deliveryDate')">
          <el-date-picker v-model="changeForm.deliveryDate" type="date" value-format="YYYY-MM-DD" style="width: 220px" />
        </el-form-item>
      </el-form>
      <el-divider content-position="left">
        {{ t('contracts.items') }}
        <span class="hint">{{ t('contracts.changeItemsHint') }}</span>
      </el-divider>
      <ColumnFillRegion :rows="changeForm.items" :fields="[{key:'spec',column:1},{key:'qty',column:2},{key:'unitPrice',column:3}]">
      <el-table :data="changeForm.items" size="small">
        <el-table-column :label="t('contracts.product')" min-width="220">
          <template #default="{ row }">
            <el-autocomplete v-model="row.productName" :fetch-suggestions="suggestContractProducts" :placeholder="t('contractRepair.productPlaceholder')" style="width:100%" @input="row.productId='0';row.skuId='0';row.productCode=''" @select="selectContractProduct(row,$event)"/>
          </template>
        </el-table-column>
        <el-table-column :label="t('contracts.spec')" width="150">
          <template #default="{ row }"><el-input v-model="row.spec" /></template>
        </el-table-column>
        <el-table-column :label="t('contracts.qty')" width="110">
          <template #default="{ row }"><el-input v-model="row.qty" /></template>
        </el-table-column>
        <el-table-column :label="t('contractRepair.unit')" width="90"><template #default="{row}"><el-input v-model="row.uomCode" :disabled="!!row.productId && row.productId!=='0'"/></template></el-table-column>
        <el-table-column :label="t('contracts.unitPrice')" width="110">
          <template #default="{ row }"><el-input v-model="row.unitPrice" /></template>
        </el-table-column>
        <el-table-column width="60">
          <template #default="{ $index }">
            <el-button link type="danger" @click="changeForm.items.splice($index, 1)">{{ t('common.delete') }}</el-button>
          </template>
        </el-table-column>
      </el-table>
      </ColumnFillRegion>
      <div class="items-foot">
        <el-button @click="changeForm.items.push({ productId: '', spec: '', qty: '', unitPrice: '' })">
          {{ t('contracts.addItem') }}
        </el-button>
      </div>
      <template #footer>
        <el-button @click="changeOpen = false">{{ t('common.cancel') }}</el-button>
        <el-button type="primary" :loading="saving" @click="saveChange">{{ t('common.save') }}</el-button>
      </template>
    </el-dialog>

    <!-- Hand the deal over. The dialog names both documents on purpose: the
         quotation moves with the contract, and the person doing it should
         see that before they confirm rather than discover it afterwards. -->
    <el-dialog v-model="transferOpen" :title="t('ownership.transfer')" width="520">
      <el-alert type="warning" :closable="false" show-icon class="transfer-note">
        {{ t('ownership.warning') }}
      </el-alert>
      <el-form label-width="110px" class="transfer-form">
        <el-form-item :label="t('ownership.moving')">
          <div>
            <div>{{ detail?.contract.contractNo }}</div>
            <div v-if="detail?.contract.quoteNo" class="sub">{{ detail.contract.quoteNo }}</div>
          </div>
        </el-form-item>
        <el-form-item :label="t('ownership.currentOwner')">
          {{ detail?.contract.salesEmployee || '—' }}
        </el-form-item>
        <el-form-item :label="t('ownership.to')">
          <el-select v-model="transferForm.toEmployeeId" filterable style="width: 100%">
            <el-option
              v-for="e in transferTargets"
              :key="e.id"
              :value="e.id"
              :label="e.name"
            />
          </el-select>
        </el-form-item>
        <el-form-item :label="t('ownership.reason')">
          <el-input v-model="transferForm.reason" type="textarea" :rows="2" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="transferOpen = false">{{ t('common.cancel') }}</el-button>
        <el-button type="primary" :loading="saving" @click="saveTransfer">{{ t('ownership.confirm') }}</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { useTableSort } from '../lib/tableSort'
import { approvalStep } from '../lib/presetLabels'
import { uiText } from '../i18n'
import ComparisonSpecification from '../components/ComparisonSpecification.vue'
import {formatProductDescription} from '../lib/productDescription'
import ColumnFillRegion from '../components/ColumnFillRegion.vue'
import ContractHandoffPlan from '../components/ContractHandoffPlan.vue'
import { shippingStatusLabel } from '../shipping'
import ContractEntryDialog from '../components/ContractEntryDialog.vue'
import ContractPartiesFields from '../components/ContractPartiesFields.vue'
import {missingContractParties} from '../lib/contractParties'
import ContractOperationButton from '../components/ContractOperationButton.vue'
import ContractWorkflowPanel from '../components/ContractWorkflowPanel.vue'
import {contractItemPayload} from '../lib/contractItem'
import {parseContractOfferSnapshot} from '../lib/contractOfferSnapshot'
import {isPendingContractChange,contractVersionPresentation} from '../lib/contractVersionPresentation'
import {editableContractLine,contractLineAmount,contractTotal,type ContractEditLine} from '../lib/contractEditing'
import { computed, h, nextTick, onMounted, onUnmounted, reactive, ref, watch } from 'vue'
import { ElMessage, ElMessageBox, type DropdownInstance } from 'element-plus'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import { del, get, post, put, quietErrors } from '../api'
import { newIdempotencySession, withIdempotency } from '../lib/idempotency'

// 防重键：合同重复一张不是删一行的事——它会往下游派生采购需求。
const listSort = useTableSort(() => { page.value = 1; void load() })
const formalSchedulesSort = useTableSort()
const filesSort = useTableSort()
const pagedContractItemsSort = useTableSort(() => { itemPage.value = 1 })
const transfersSort = useTableSort()
const shipmentsSort = useTableSort()
const vesselsSort = useTableSort()
const receiptsSort = useTableSort()
const versionsSort = useTableSort()

const createIdem = newIdempotencySession()
const entryOpen=ref(false),entryHistory=ref(false)
async function entrySaved(id:string){await load();await openDetail(id)}
import { CURRENCIES } from '../constants'
import { onLive } from '../live'
import { useAuthStore } from '../stores/auth'
import { getActionableApproval } from '../lib/approvalAction'
import { customerDisplayName, customerOptionLabel } from '../lib/customerDisplay'
import WorkflowPageHeader from '../components/WorkflowPageHeader.vue'
import ReorderableTableHeader from '../components/ReorderableTableHeader.vue'
import { useTableColumnOrder, type TableColumnDefinition } from '../composables/useTableColumnOrder'

interface Fx { rate: string; rateAt: string; source: string; baseCurrency: string }
interface Contract {
 updatedAt:string
  id: string
  contractNo: string
  quoteNo: string
  customerId: string
  customerName: string
  currentVersionId: string
  status: string
  currency: string
  totalAmount: string
  versionNo: number
  salesEmployee: string
  salesEmployeeId: string
  signatureSource: string
  signedAt: string
  effectiveAt: string
  conditionConfirmedAt: string
  conditionConfirmationNote: string
  conditionConfirmedByName: string
  receivableDueDate: string
  externalContractNo: string
  entrySource: string
  openingReceivedAmount: string
  filePending: boolean
}
interface Version {
  customerContact?: string
  id: string
  versionNo: number
  buyerName: string
  buyerAddress: string
  sellerName: string
  sellerAddress: string
  currency: string
  incoterm: string
  portOfLoading: string
  portOfDischarge: string
  paymentMethod: string
  deliveryDate: string
  terms: string
  totalAmount: string
  baseAmount: string
  fx: Fx
  changeReason: string
  status: string
}
type VersionRow = Pick<Version, 'id' | 'versionNo' | 'status' | 'currency' | 'totalAmount' | 'deliveryDate' | 'changeReason'>
interface Item {
 id:string
  skuId?: string
  remark?: string
  lineNo: number
  productId: string
  productCode: string
  productName: string
  spec: string
  qty: string
  uomCode: string
  unitPrice: string
  amount: string
  hsCode: string
  openingProcuredQty: string
  openingArrivedQty: string
  openingShippedQty: string
}
interface ReceiptProgress {
  currency: string
  totalAmount: string
  receivedAmount: string
  openAmount: string
}
interface ContractReceipt {
  allocationId: string
  bankRef: string
  valueDate: string
  counterparty: string
  amount: string
  feeAmount: string
  allocatedByName: string
}
interface Vessel {
  shipmentNo: string
  vesselName: string
  voyageNo: string
  blNo: string
  portOfDischarge: string
  etd: string
  eta: string
  status: string
  qty: string
}
interface FormalShippingCargo {productName:string;specification:string;quantity:string;uomCode:string}
interface FormalShippingSchedule {id:string;scheduleNo:string;batchNo:number;vesselName:string;voyageNo:string;carrierForwarder:string;bookingNo:string;billOfLadingNo:string;portOfLoading:string;portOfDischarge:string;etd:string;eta:string;atd:string;ata:string;status:string;cargoItems:FormalShippingCargo[]}
interface Shipment {
  productId: string
  productName: string
  uomCode: string
  qty: string
  shippedQty: string
  remainingQty: string
}
interface Detail {
  canDelegateDraft?: boolean
 receiptSettlementStatus?:string
 shipmentProgressAvailable?:boolean
 acceptedOfferJson?:string
  contract: Contract
  version: Version
  items: Item[]
  versions: VersionRow[]
  shipments: Shipment[]
}
interface ApprovalTask {
  id: string
  nodeSeq: number
  nodeName: string
  assigneeId: string
  status: string
  comment: string
  actedAt: string
}
interface ApprovalInstance {
  id: string
  status: string
  currentSeq: number
  submitterName: string
  submittedAt: string
}
interface ApprovalRound { instance: ApprovalInstance; tasks: ApprovalTask[] }
interface ContractFile {
  id: string
  kind: string
  fileName: string
  versionNo: number
  sizeBytes: string
  uploadedAt: string
  uploaderName: string
  downloadUrl: string
  source: string
}
interface Transfer {
  id: string
  bizType: string
  bizNo: string
  fromEmployee: string
  toEmployee: string
  reason: string
  transferredByName: string
  transferredAt: string
}
interface Quote { id: string; quoteNo: string; customerName: string; currency: string; totalAmount: string }
interface Product { id: string; code: string; name: string; uomCode?: string }
interface ContractPort { id: string; unlocode: string; nameZh: string; nameEn: string; countryCode: string }
interface OptionItem { code: string; label: string }
type ChangeLine = ContractEditLine

const STATUSES = ['DRAFT','CANCELLED','PAUSED','TERMINATING','TERMINATED','PENDING_APPROVAL', 'PENDING_SIGN', 'EXECUTING', 'COMPLETED']
const ownerFilter=ref('')
const filterOwners=ref<{id:string;name:string}[]>([])
function contractStatusLabel(s:string){return ({PAUSED:uiText('suppliers.certificateStatus.SUSPENDED'),TERMINATING:uiText('workflowText.terminationPending'),TERMINATED:uiText('workflowText.terminated'),DELETED:uiText('bankTransactions.viewDeleted')} as Record<string,string>)[s]||t(`contracts.statuses.${s}`)}
const INCOTERMS = ['FOB', 'CIF', 'CFR', 'EXW', 'DDP']
// DRAFT is what we sent out, SIGNED is what came back with a signature on it.
const FILE_KINDS = ['DRAFT', 'SIGNED', 'OTHER']

const { t, locale } = useI18n()
// 直接下单那张明细表上的「删除」用的就是它，而这一行一直没定义——那颗按钮
// 在浏览器里会当场炸掉。类型检查一开就抓住了，说明那个弹窗少有人点到底。
const common = (k: string) => t(`common.${k}`)
const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const canWrite = auth.can('export:contract:write')
const contractColumnDefaults=computed<TableColumnDefinition[]>(()=>[
  {key:'contractNo',label:t('contracts.systemContractNo'),minWidth:185,showOverflowTooltip:true},
  {key:'externalNo',label:t('contracts.externalContractNo'),minWidth:155,showOverflowTooltip:true},
  {key:'customer',label:t('contracts.customer'),minWidth:155,showOverflowTooltip:true},
  {key:'amount',label:t('contracts.amount'),width:160,align:'right',showOverflowTooltip:true},
  {key:'owner',label:t('contracts.owner'),minWidth:135,showOverflowTooltip:true},
  {key:'status',label:t('common.status'),minWidth:115},
  {key:'updatedAt',label:t('contracts.updatedAt'),minWidth:175},
])
const contractColumns=useTableColumnOrder('sales-contract-list',contractColumnDefaults)

const contracts = ref<Contract[]>([])
const products = ref<Product[]>([])
const paymentOptions = ref<OptionItem[]>([])
const detail = ref<Detail | null>(null)
// Signing starts finance review; execution tasks begin only after finance release.
const showDeliveryProgress = computed(() => !!detail.value?.contract.conditionConfirmedAt || ['EFFECTIVE','COMPLETED'].includes(detail.value?.contract.status ?? ''))
const workflowRecords=ref<{label:string;reason:string;actor:string;at:string}[]>([])
const detailTab=ref('items'),itemSearch=ref(''),itemPage=ref(1),itemPageSize=ref(100)
const showDetailTab=(tab:string)=>detail.value?.contract.entrySource==='HISTORICAL_RECORD'||detailTab.value===tab
const filteredContractItems=computed(()=>{const q=itemSearch.value.trim().toLocaleLowerCase();return (detail.value?.items||[]).filter(i=>!q||[i.productName,i.spec,i.productCode,i.hsCode,i.remark].some(v=>v?.toLocaleLowerCase().includes(q)))})
const pagedContractItems=computed(()=>pagedContractItemsSort.rows(filteredContractItems.value).slice((itemPage.value-1)*itemPageSize.value,itemPage.value*itemPageSize.value))
watch([itemSearch,itemPageSize],()=>{itemPage.value=1})
watch(()=>detail.value?.contract.id,()=>{detailTab.value='items';itemSearch.value='';itemPage.value=1;workflowRecords.value=[]})
watch(()=>filteredContractItems.value.length, n=>{itemPage.value=Math.min(itemPage.value,Math.max(1,Math.ceil(n/itemPageSize.value)))})


// Shipping more than the contract now says was sold means the contract was
// reduced after goods had already left. No rule gets that right on its own,
// so it is shown rather than clamped to zero and forgotten.
const overShipped = computed(() =>
  (detail.value?.shipments ?? []).some((s) => Number(s.remainingQty) < 0),
)

function remainClass(v: string): string {
  const n = Number(v)
  if (n < 0) return 'over'
  if (n === 0) return 'done'
  return ''
}

const total = ref(0)
const page = ref(1)
const pageSize = 100
const keyword = ref('')
const status = ref('')
const loading = ref(false)
const loadingDetail = ref(false)
const saving = ref(false)
const detailOpen = ref(false)
const directOpen = ref(false)
const existingEditOpen = ref(false)
const customers = ref<{ id: string; code: string; name: string; shortName?: string }[]>([])
function contractCustomerName(row: Contract) {
  const customer = customers.value.find(item => String(item.id) === String(row.customerId))
    ?? customers.value.find(item => item.name.trim() === row.customerName?.trim())
  return customer ? customerDisplayName(customer) : (row.customerName || '—')
}
const contractPorts = ref<ContractPort[]>([])
const canReadPorts = auth.can('masterdata:port:read')

// A number means a selected Product Master row; a string means the exact
// product wording typed from the paper contract.  Keeping those types
// distinct also lets a legitimate product name such as "304" stay manual.
interface DirectLine {
  productId?: number | string
  catalogProductId?: number
  uomCode: string
  spec: string
  qty: string
  unitPrice: string
  openingProcuredQty: string
  openingArrivedQty: string
  openingShippedQty: string
}
const directForm = reactive({
  customerId: undefined as number | undefined,
  salesEmployeeId: undefined as number | undefined,
  procurementEmployeeId: undefined as number | undefined,
  supplierId: undefined as number | undefined,
  externalContractNo: '',
  currency: 'USD',
  signedDate: '',
  effectiveDate: '',
  deliveryDate: '',
  // 应收到期日：这份合同的钱什么时候该收回来。**员工填**，可留空。
  // 不再从客户主数据的账期推——同一个客户这一单谈 60 天、下一单要求预付，
  // 都是常事。
  receivableDueDate: '',
  incoterm: 'FOB',
  paymentMethod: '',
  portOfLoading: '',
  portOfDischarge: '',
  terms: '',
  partiallyExecuted: false,
  openingReceivedAmount: '0',
  filePending: false,
  items: [] as DirectLine[],
})
const existingEditForm = reactive({
  id: '', externalContractNo: '', signedDate: '', effectiveDate: '', deliveryDate: '', receivableDueDate: '',
  buyerName: '', buyerAddress: '', sellerName: '', sellerAddress: '',
  incoterm: '', paymentMethod: '', portOfLoading: '', portOfDischarge: '', terms: '',
})
const contractOwners = ref<{ id: string; name: string; status: string }[]>([])
const directSuppliers = ref<{ id: string; code: string; name: string; nameZh: string; nameEn: string }[]>([])
const canPickContractOwner = auth.can('iam:employee:read')
const directFileInput = ref<HTMLInputElement | null>(null)
const directFile = ref<File | null>(null)

// Recomputed as the user types. The server prices it again and is the
// authority; this is so nobody signs off a total they have not seen.
const directTotal = computed(() =>
  directForm.items.reduce((sum, r) => sum + Number(lineAmount(r)), 0).toFixed(2),
)

function addDirectLine() {
	directForm.items.push({
		productId: undefined, catalogProductId: undefined, uomCode: '', spec: '', qty: '', unitPrice: '',
    openingProcuredQty: '0', openingArrivedQty: '0', openingShippedQty: '0',
  })
}

async function openDirect() {
  Object.assign(directForm, {
    customerId: undefined, salesEmployeeId: Number(auth.employeeId), externalContractNo: '',
    procurementEmployeeId: undefined, supplierId: undefined,
    currency: 'USD', signedDate: '', effectiveDate: '', deliveryDate: '', receivableDueDate: '', incoterm: 'FOB',
    paymentMethod: '', portOfLoading: '', portOfDischarge: '', terms: '', partiallyExecuted: false,
    openingReceivedAmount: '0', filePending: false, items: [],
  })
  directFile.value = null
  if (directFileInput.value) directFileInput.value.value = ''
  addDirectLine()
  await Promise.all([searchCustomers(''), searchProducts(''), searchContractPorts(''), loadContractOwners(), loadDirectSuppliers()])
  directOpen.value = true
}

function canCorrectExisting(row: Contract): boolean {
  return canWrite && row.entrySource === 'EXISTING_CONTRACT' && row.status !== 'CANCELLED'
}

function businessDate(value: string): string {
  return value ? value.slice(0, 10) : ''
}

async function openExistingEdit(id: string) {
  const data = await get<Detail>(`/contracts/${id}`)
  const c = data.contract
  const v = data.version
  Object.assign(existingEditForm, {
    id: c.id, externalContractNo: c.externalContractNo || '',
    signedDate: businessDate(c.signedAt), effectiveDate: businessDate(c.effectiveAt),
    deliveryDate: v.deliveryDate || '', receivableDueDate: c.receivableDueDate || '',
    buyerName: v.buyerName, buyerAddress: v.buyerAddress, sellerName: v.sellerName, sellerAddress: v.sellerAddress,
    incoterm: v.incoterm, paymentMethod: v.paymentMethod, portOfLoading: v.portOfLoading,
    portOfDischarge: v.portOfDischarge, terms: v.terms,
  })
  await searchContractPorts('')
  existingEditOpen.value = true
}

async function saveExistingEdit() {
  if (!existingEditForm.signedDate || !existingEditForm.effectiveDate) {
    ElMessage.warning(t('contracts.contractDatesRequired'))
    return
  }
  saving.value = true
  try {
    await put(`/contracts/${existingEditForm.id}`, {
      externalContractNo: existingEditForm.externalContractNo.trim(),
      signedDate: existingEditForm.signedDate,
      effectiveDate: existingEditForm.effectiveDate,
      terms: {
        buyerName: existingEditForm.buyerName, buyerAddress: existingEditForm.buyerAddress,
        sellerName: existingEditForm.sellerName, sellerAddress: existingEditForm.sellerAddress,
        incoterm: existingEditForm.incoterm, paymentMethod: existingEditForm.paymentMethod,
        portOfLoading: existingEditForm.portOfLoading, portOfDischarge: existingEditForm.portOfDischarge,
        deliveryDate: existingEditForm.deliveryDate, receivableDueDate: existingEditForm.receivableDueDate,
        terms: existingEditForm.terms,
      },
    })
    ElMessage.success(t('contracts.existingUpdated'))
    existingEditOpen.value = false
    await load()
    if (detailOpen.value && detail.value?.contract.id === existingEditForm.id) await openDetail(existingEditForm.id)
  } finally {
    saving.value = false
  }
}

async function searchCustomers(keyword: string) {
  customers.value = (await get<{ customers: typeof customers.value }>('/customers', { keyword, page_size: 50 })).customers ?? []
}

async function searchProducts(keyword: string) {
  if (!auth.can('product:product:read')) {
    products.value = []
    return
  }
  products.value = (await get<{ products: Product[] }>('/products', { keyword, page_size: 50, status: 'ACTIVE' })).products ?? []
}

async function searchContractPorts(keyword: string) {
  if (!canReadPorts) {
    contractPorts.value = []
    return
  }
  contractPorts.value = (await get<{ ports: ContractPort[] }>('/ports', {
    keyword, page: 1, page_size: 100, status: 'ACTIVE',
  })).ports ?? []
}

function portContractValue(port: ContractPort): string {
  return (locale.value === 'zh' ? port.nameZh || port.nameEn : port.nameEn || port.nameZh) || port.unlocode
}

function portOptionLabel(port: ContractPort): string {
  return [port.unlocode, port.nameZh || port.nameEn, port.countryCode].filter(Boolean).join(' · ')
}

function catalogDirectProduct(row: DirectLine): Product | undefined {
  if (!row.catalogProductId) return undefined
  return products.value.find((p) => Number(p.id) === row.catalogProductId)
}

function isCatalogDirectProduct(row: DirectLine): boolean {
  return Boolean(row.catalogProductId)
}

function syncDirectProductUnit(row: DirectLine) {
  const product = typeof row.productId === 'number'
    ? products.value.find((p) => Number(p.id) === row.productId)
    : undefined
  row.catalogProductId = product ? Number(product.id) : undefined
  row.uomCode = product?.uomCode ?? ''
}

async function loadContractOwners() {
  const mine = { id: String(auth.employeeId), name: auth.employeeName, status: 'ACTIVE' }
  if (!canPickContractOwner) {
    contractOwners.value = [mine]
    return
  }
  const data = await get<{ employees: { id: string; name: string; status: string }[] }>('/employees', { page_size: 200, status: 'ACTIVE' })
  contractOwners.value = data.employees?.length ? data.employees : [mine]
}

async function loadDirectSuppliers() {
  const data = await get<{ suppliers: typeof directSuppliers.value }>('/suppliers', { page_size: 200, status: 'ACTIVE' })
  directSuppliers.value = data.suppliers ?? []
}

function pickDirectFile(event: Event) {
  const input = event.target as HTMLInputElement
  directFile.value = input.files?.[0] ?? null
  if (directFile.value) directForm.filePending = false
}

async function uploadExistingContractFile(contractId: string, versionId: string, file: File) {
  const signed = await post<{ fileKey: string; uploadUrl: string }>(`/contracts/${contractId}/files/presign`, {
    fileName: file.name, contentType: file.type || 'application/pdf',
  })
  const putResult = await fetch(signed.uploadUrl, { method: 'PUT', body: file })
  if (!putResult.ok) throw new Error(`upload failed: ${putResult.status}`)
  await post(`/contracts/${contractId}/files`, {
    fileKey: signed.fileKey, fileName: file.name, contentType: file.type || 'application/pdf',
    sizeBytes: String(file.size), kind: 'SIGNED', contractVersionId: versionId,
  })
}

async function createDirect() {
  if (!directForm.customerId) {
    ElMessage.warning(t('contracts.customerRequired'))
    return
  }
  if (!directForm.salesEmployeeId) {
    ElMessage.warning(t('contracts.ownerRequired'))
    return
  }

  if (!directForm.signedDate || !directForm.effectiveDate) {
    ElMessage.warning(t('contracts.contractDatesRequired'))
    return
  }
  if (!directFile.value) {
    ElMessage.warning(t('contracts.fileOrLaterRequired'))
    return
  }
  const items = directForm.items.filter((r) => r.productId || r.qty || r.unitPrice)
  if (!items.length || items.some((r) => !String(r.productId ?? '').trim() || Number(r.qty) <= 0 || Number(r.unitPrice) < 0)) {
    ElMessage.warning(t('contracts.linesRequired'))
    return
  }
  if (items.some((r) => !r.uomCode.trim())) {
    ElMessage.warning(t('contracts.uomRequired'))
    return
  }
  for (const row of items) {
    const total = Number(row.qty)
    const openings = directForm.partiallyExecuted
      ? [row.openingProcuredQty,row.openingArrivedQty, row.openingShippedQty].map(Number)
      : [0, 0, 0]
    if (openings.some((value) => !Number.isFinite(value) || value < 0 || value > total)) {
      ElMessage.warning(t('contracts.openingQtyInvalid'))
      return
    }
  }
  const openingReceived = directForm.partiallyExecuted ? Number(directForm.openingReceivedAmount || 0) : 0
  if (!Number.isFinite(openingReceived) || openingReceived < 0 || openingReceived > Number(directTotal.value)) {
    ElMessage.warning(t('contracts.openingReceivedInvalid'))
    return
  }
  try {
    await ElMessageBox.confirm(t('contracts.executeConfirm'), t('contracts.createDirect'), { type: 'warning' })
  } catch {
    return
  }
  saving.value = true
  try {
    const sourceFile=directFile.value!
    const signed=await post<{fileKey:string;uploadUrl:string}>('/contracts/existing/files/presign',{fileName:sourceFile.name,contentType:sourceFile.type||'application/pdf'})
    const uploaded=await fetch(signed.uploadUrl,{method:'PUT',headers:{'Content-Type':sourceFile.type||'application/pdf'},body:sourceFile})
    if(!uploaded.ok)throw new Error(uiText('workflowText.signedFileUploadFailedRetry'))
    const data = await post<Detail>('/contracts/existing', {
      signedFileKey:signed.fileKey,signedFileName:sourceFile.name,
      customerId: directForm.customerId!,
      salesEmployeeId: directForm.salesEmployeeId,
      procurementEmployeeId: directForm.procurementEmployeeId,
      supplierId: directForm.supplierId,
      externalContractNo: directForm.externalContractNo.trim(),
      currency: directForm.currency,
      signedDate: directForm.signedDate,
      effectiveDate: directForm.effectiveDate,
      openingReceivedAmount: String(openingReceived),
      terms: {
        incoterm: directForm.incoterm,
        paymentMethod: directForm.paymentMethod,
        portOfLoading: directForm.portOfLoading,
        portOfDischarge: directForm.portOfDischarge,
        deliveryDate: directForm.deliveryDate,
        receivableDueDate: directForm.receivableDueDate,
        terms: directForm.terms,
      },
      items: items.map((r) => {
        const catalog = catalogDirectProduct(r)
        return {
          productId: r.catalogProductId ? String(r.catalogProductId) : '0',
          productName: catalog ? '' : String(r.productId).trim(),
          uomCode: r.uomCode.trim().toUpperCase(),
          spec: r.spec,
          qty: r.qty,
          unitPrice: r.unitPrice || '0',
          openingProcuredQty: directForm.partiallyExecuted ? r.openingProcuredQty || '0' : '0',
          openingArrivedQty: directForm.partiallyExecuted ? r.openingArrivedQty || '0' : '0',
          openingShippedQty: directForm.partiallyExecuted ? r.openingShippedQty || '0' : '0',
        }
      }),
    }, withIdempotency(createIdem))
    createIdem.reset()
    ElMessage.success(t('contracts.existingImported'))
    directOpen.value = false
    load()
    openDetail(data.contract.id)
  } finally {
    saving.value = false
  }
}
const acceptedOffer=computed(()=>parseContractOfferSnapshot(detail.value?.acceptedOfferJson))
function allocatedProducts(quantities:Record<string,string>){return Object.entries(quantities||{}).map(([id,qty])=>{const line=acceptedOffer.value?.lines.find(l=>l.id===id);return `${line?.product||id}: ${qty} ${line?.unit||''}`}).join('；')}
const myConfirmationTask=ref(''),myConfirmationOverride=ref(false),supplementOpen=ref(false),supplementForm=reactive({externalContractNo:'',due:''})
async function loadMyConfirmation(id:string){
 myConfirmationTask.value='';myConfirmationOverride.value=false
 const action=await getActionableApproval('CONTRACT',id);myConfirmationTask.value=action?.taskId||'';myConfirmationOverride.value=Boolean(action?.override)
}
async function confirmContract(action:'APPROVE'|'RETURN'){
 if(!detail.value||!myConfirmationTask.value)return
 let comment='';if(!myConfirmationOverride.value&&action==='RETURN'){const r=await ElMessageBox.prompt(uiText('workflowText.describeRequiredChanges'),uiText('workflowText.returnForRevision'),{inputValidator:v=>!!v?.trim()||uiText('workflowText.enterReasonForReturn')});comment=r.value.trim()}else if(!myConfirmationOverride.value){await ElMessageBox.confirm(detail.value.contract.status==='TERMINATING'?uiText('workflowText.terminateThisContractRemainingFulfillmentStopsResolve'):uiText('workflowText.approveThisContractForSigning'),uiText('workflowText.supervisorApproval'))}
 await post(`/approvals/tasks/${myConfirmationTask.value}/act`,{action,comment});myConfirmationTask.value='';myConfirmationOverride.value=false;ElMessage.success(action==='RETURN'?uiText('workflowText.returnedToSalesOwner'):uiText('workflowText.approvedUpdatingStatus'));const id=detail.value.contract.id;for(let i=0;i<8;i++){await openDetail(id);if(!['PENDING_APPROVAL','TERMINATING'].includes(detail.value?.contract.status||''))break;await new Promise(r=>setTimeout(r,500))}await load()
}
function openSupplement(){if(!detail.value)return;supplementForm.externalContractNo=detail.value.contract.externalContractNo||'';supplementForm.due=detail.value.contract.receivableDueDate||'';supplementOpen.value=true}
async function saveSupplement(){if(!detail.value)return;await put(`/contracts/${detail.value.contract.id}`,{externalContractNo:supplementForm.externalContractNo,terms:{receivableDueDate:supplementForm.due}});supplementOpen.value=false;await openDetail(detail.value.contract.id);await load()}
const termsOpen = ref(false)
const changeOpen = ref(false)

const termsForm = reactive({
  customerContact:'',
  buyerName: '', buyerAddress: '', sellerName: '', sellerAddress: '',
  incoterm: 'FOB', portOfLoading: '', portOfDischarge: '', paymentMethod: '',
  externalContractNo:'', deliveryDate: '', receivableDueDate: '', terms: '', items: [] as ChangeLine[],
})
const changeForm = reactive({ reason: '', deliveryDate: '', items: [] as ChangeLine[] })
const approvals = ref<ApprovalRound[]>([])
const employees = ref<Record<string, string>>({})
const canSeeApproval = auth.can('export:contract:read')
const canTransfer = auth.can('export:ownership:transfer')
// Being able to open a contract and being able to change it are different
// questions: approvers and supervisors read documents they do not own.
const isMine = computed(() => auth.owns(detail.value?.contract.salesEmployeeId ?? ''))
const transfers = ref<Transfer[]>([])
const vessels = ref<Vessel[]>([])
const formalSchedules = ref<FormalShippingSchedule[]>([])
const vesselsLoadFailed = ref(false)
const receipts = ref<ContractReceipt[]>([])
const receiptProgress = ref<ReceiptProgress | null>(null)
const transferOpen = ref(false)
const transferForm = reactive({ toEmployeeId: '', reason: '' })
const staff = ref<{ id: string; name: string; status: string }[]>([])
// Never offer the person who already holds it, and never offer somebody who
// has left: both are refused by the service, and an option that always
// errors is worse than no option.
const transferTargets = computed(() =>
  staff.value.filter(
    (e) => e.status === 'ACTIVE' && e.id !== detail.value?.contract.salesEmployeeId,
  ),
)
const files = ref<ContractFile[]>([])
// Signing by hand asserts the customer agreed; this is the thing being
// asserted. Scoped to the version on screen, because a scan of v1 is not
// evidence for the v2 that replaced it.
const hasSignedCopy = computed(() =>
  files.value.some((f) => f.kind === 'SIGNED' && f.versionNo === detail.value?.version.versionNo),
)
const contractFilesSection = ref<HTMLElement | null>(null)
const fileInput = ref<HTMLInputElement | null>(null)
const uploadKind = ref('SIGNED')
const uploading = ref(false)

async function openSignedCopySection() {
  uploadKind.value = 'SIGNED'
  detailTab.value = 'terms'
  await nextTick()
  contractFilesSection.value?.focus({ preventScroll: true })
  contractFilesSection.value?.scrollIntoView({ block: 'start' })
}

// Only the newest version can be worked on, and only while it is a draft.
// An older version opened from the history is always read-only.
const editable = computed(
  () => detail.value?.version.status === 'DRAFT' && detail.value.version.id === detail.value.versions[0]?.id,
)
const canEditDraft = computed(() => canWrite && editable.value && (isMine.value || detail.value?.canDelegateDraft === true))
const changeable = computed(
  () => ['EFFECTIVE', 'EXECUTING'].includes(detail.value?.contract.status ?? '') &&
    detail.value?.version.status === 'APPROVED',
)
// A rejected contract is precisely what voiding is for; a draft nobody
// submitted and an unsigned one can go too. Anything that has ever been in
// force needs a termination, which is a different act.
const cancellable = computed(
  () => ['DRAFT', 'REJECTED', 'PENDING_SIGN'].includes(detail.value?.contract.status ?? '') &&
    detail.value?.contract.currentVersionId === '0',
)
const isInForce = computed(() => detail.value?.contract.currentVersionId === detail.value?.version.id)
const versionPresentation=computed(()=>detail.value?contractVersionPresentation(detail.value.contract,detail.value.versions):null)

let listGeneration = 0
async function load() {
  const generation = ++listGeneration

  loading.value = true
  try {
    const data = await get<{ contracts: Contract[]; owners: {id:string;name:string}[]; meta: { total: string } }>('/contracts', {
      ...listSort.params(), page: page.value, page_size: pageSize, keyword: keyword.value, status: status.value, sales_employee_id: ownerFilter.value,
    })
    if (generation !== listGeneration) return;
    contracts.value = data.contracts ?? []
    filterOwners.value = data.owners ?? []
    total.value = Number(data.meta.total)
  } catch {
    // The API interceptor already reports the error. Keep the last loaded rows.
  } finally {
    if (generation === listGeneration) loading.value = false
  }
}

function reload() {
  page.value = 1
  load()
}

// Fetch first, open second. A link from elsewhere (an approval todo, a
// bookmark) can point at a contract that no longer exists, and opening the
// drawer before knowing that leaves it wedged half-open when we close it
// again in the same frame.
async function openDetail(id: string, versionId?: string) {
  loadingDetail.value = true
  try {
    detail.value = await get<Detail>(`/contracts/${id}`, versionId ? { version_id: versionId } : undefined)
    detailOpen.value = true
    await Promise.all([loadMyConfirmation(id), loadFiles(id), loadApprovals(id), loadTransfers(id), loadVessels(id), loadReceipts(id)])
  } catch {
    // The interceptor has already told the user why.
    detail.value = null
    detailOpen.value = false
  } finally {
    loadingDetail.value = false
  }
}

// Deep link: /contracts?id=4 opens that contract, which is how an approval
// todo hands over to the document it is about.
watch(
  () => route.query.id,
  (id) => {
    if (typeof id === 'string' && id) openDetail(id)
  },
  { immediate: true },
)

// Drop the query when the drawer closes, so a refresh does not reopen it.
watch(detailOpen, (open) => {
  if (!open && route.query.id) router.replace({ path: route.path })
})

// Use the whole field as the positioning anchor while keeping its text editable.
const draftChoicePopper = {
  modifiers: [{
    name: 'fieldWidth', enabled: true, phase: 'beforeWrite' as const,
    fn({ state }: { state: { rects: { reference: { width: number } }; styles: { popper: Record<string, string> } } }) {
      state.styles.popper.width = state.rects.reference.width + 'px'
      state.styles.popper.boxSizing = 'border-box'
    },
  }],
}
const draftContactMenu = ref<DropdownInstance>()
const draftContactNames = ref<string[]>([])
watch(() => termsOpen.value ? detail.value?.contract.customerId : undefined, async (id, _, onCleanup) => {
  draftContactNames.value = []
  if (!id) return
  let active = true
  onCleanup(() => { active = false })
  try {
    const result = await get<{ contacts?: { name: string }[] }>(`/customers/${id}/contacts`, undefined, quietErrors)
    if (active) draftContactNames.value = [...new Set((result.contacts ?? []).map(contact => contact.name.trim()).filter(Boolean))]
  } catch {
    // Drafts can still use a manually entered contact when the directory is unavailable.
  }
})
const draftTradeMenu = ref<DropdownInstance>()
const draftPaymentMenu = ref<DropdownInstance>()
const draftPaymentText = computed(() =>
  paymentOptions.value.find(option => option.code === termsForm.paymentMethod)?.label ?? termsForm.paymentMethod ?? ''
)
const draftIncoterms = [...INCOTERMS, 'FCA', 'FAS', 'CPT', 'CIP', 'DAP', 'DPU']
const editingPrice = ref<ChangeLine | null>(null)
const priceText = ref('')
function displayDraftPrice(value: string) {
  return value && Number.isFinite(Number(value)) ? Number(value).toFixed(2) : value
}
function setDraftCell(target: object, key: string, value: unknown) {
  const row = target as ChangeLine
  if (key === 'uomCode' && row.productId && row.productId !== '0') return
  if (key === 'spec' || key === 'qty' || key === 'uomCode' || key === 'unitPrice') row[key] = String(value ?? '')
}
async function suggestContractProducts(query:string,done:(rows:(Product & {value:string})[])=>void){
  try{await searchProducts(query);done(products.value.map(p=>({...p,value:p.name})))}catch{done([])}
}
function selectContractProduct(row:ChangeLine,product:Product){
  row.productId=String(product.id);row.productName=product.name;row.skuId='0';row.productCode=product.code
  if(product.uomCode)row.uomCode=product.uomCode
}
function openTerms() {
  const v = detail.value!.version
  Object.assign(termsForm, {
    customerContact:v.customerContact??acceptedOffer.value?.contact??'',
    externalContractNo:detail.value!.contract.externalContractNo||'',
    buyerName: v.buyerName, buyerAddress: v.buyerAddress,
    sellerName: v.sellerName, sellerAddress: v.sellerAddress,
    incoterm: v.incoterm, portOfLoading: v.portOfLoading, portOfDischarge: v.portOfDischarge,
    paymentMethod: v.paymentMethod, deliveryDate: v.deliveryDate, terms: v.terms,
    // 到期日在合同主表上，不在版本上——版本审批后冻结，而到期日要能改。
    receivableDueDate: detail.value!.contract.receivableDueDate || '',
    items: toLines(detail.value!.items),
  })
  termsOpen.value = true
}

async function saveTerms() {
  if (termsForm.items.length === 0) {
    ElMessage.warning(t('contracts.itemsRequired'))
    return
  }
  const { items, externalContractNo, ...terms } = termsForm
  saving.value = true
  try {
    await put(`/contracts/${detail.value!.contract.id}`, { terms, items: JSON.stringify(items)===JSON.stringify(toLines(detail.value!.items))?[]:items.map(contractItemPayload), externalContractNo })
    ElMessage.success(t('contracts.updated'))
    termsOpen.value = false
    await openDetail(detail.value!.contract.id)
    load()
  } catch {
    // The API interceptor displays the error; retain the form for retry.
  } finally {
    saving.value = false
  }
}

function openChange() {
  changeForm.reason = ''
  changeForm.deliveryDate = detail.value!.version.deliveryDate
  // Prefilled with the lines in force, so a change starts from what is
  // actually being executed rather than a blank sheet.
  changeForm.items = toLines(detail.value!.items)
  changeOpen.value = true
}

// ---------------------------------------------------------------- approval

// Every round this contract has been through, newest last. A rejected round
// stays visible: "who turned it down and what did they say" is the first
// thing anyone asks.
async function loadApprovals(contractId: string) {
  approvals.value = []
  if (!canSeeApproval) return
  const result = await get<{ rounds: ApprovalRound[] }>(`/contracts/${contractId}/approvals`)
  approvals.value = (result.rounds ?? []).sort((a,b)=>Number(a.instance.id)-Number(b.instance.id))
}

// el-steps counts completed steps; a finished round has them all behind it.
function activeStep(round: ApprovalRound): number {
  if (round.instance.status !== 'RUNNING') return round.tasks.length
  return round.tasks.filter((task) => task.status !== 'PENDING').length
}

function stepStatus(taskStatus: string): 'wait' | 'process' | 'finish' | 'error' | 'success' {
  return ({
    APPROVED: 'success', REJECTED: 'error', RETURNED: 'error',
    PENDING: 'process', SKIPPED: 'finish', CANCELLED: 'wait',
  } as const)[taskStatus] ?? 'wait'
}

function instanceTagType(status: string): 'success' | 'danger' | 'warning' | 'info' {
  return ({ APPROVED: 'success', REJECTED: 'danger', RETURNED: 'warning', RUNNING: 'warning' } as const)[status] ?? 'info'
}

// The approval service stores assignees as ids only; it has no business
// knowing anyone's name. The directory fills them in here.
function employeeName(id: string): string {
  return employees.value[id] ?? `#${id}`
}

// ---------------------------------------------------------------- ownership

// Reading shipments is its own permission. Somebody who lacks it should
// still get the rest of the drawer rather than an empty one, so a refusal
// here is swallowed and the section simply does not appear.
// Reading collection is gated on the contract permission, but the finance
// data can still be absent for a contract with no version; a failure here
// hides the section rather than breaking the drawer.
async function loadReceipts(contractId: string) {
if(detail.value?.contract.entrySource==='HISTORICAL_RECORD'||!auth.can('export:receipt:read')){receiptProgress.value=null;receipts.value=[];return}
  try {
    const d = await get<{ progress: ReceiptProgress; receipts: ContractReceipt[] }>(
      `/contracts/${contractId}/receipts`,
    )
    receiptProgress.value = d.progress?.currency ? d.progress : null
    receipts.value = d.receipts ?? []
  } catch {
    receiptProgress.value = null
    receipts.value = []
  }
}

async function loadVessels(contractId: string) {
  vessels.value = []
  formalSchedules.value = []
  vesselsLoadFailed.value = false
  try {
    const data = await get<{ vessels: Vessel[]; schedules: FormalShippingSchedule[] }>(`/contracts/${contractId}/vessels`)
    vessels.value = data.vessels ?? []
    formalSchedules.value = data.schedules ?? []
  } catch {
    vessels.value = []
    formalSchedules.value = []
    vesselsLoadFailed.value = true
  }
}

async function loadTransfers(contractId: string) {
  transfers.value =
    (await get<{ transfers: Transfer[] }>('/ownership/transfers', {
      biz_type: 'CONTRACT',
      biz_id: contractId,
    })).transfers ?? []
}

async function openTransfer() {
  transferForm.toEmployeeId = ''
  transferForm.reason = ''
  if (!staff.value.length) {
    staff.value =
      (await get<{ employees: { id: string; name: string; status: string }[] }>('/employees', {
        page_size: 200,
      })).employees ?? []
  }
  transferOpen.value = true
}

async function saveTransfer() {
  if (!detail.value) return
  saving.value = true
  try {
    const resp = await post<{ transfers: Transfer[] }>('/ownership/transfer', {
      biz_type: 'CONTRACT',
      biz_id: detail.value.contract.id,
      to_employee_id: transferForm.toEmployeeId,
      reason: transferForm.reason,
    })
    ElMessage.success(t('ownership.done', { count: resp.transfers?.length ?? 0 }))
    transferOpen.value = false
    // The contract may now be outside the caller's own scope, so re-reading
    // it can legitimately fail; the list is what has to stay truthful.
    await load()
    await openDetail(detail.value.contract.id)
  } finally {
    saving.value = false
  }
}

// ---------------------------------------------------------------- files

async function loadFiles(contractId: string) {
  files.value = (await get<{ files: ContractFile[] }>(`/contracts/${contractId}/files`)).files ?? []
}

// Three steps on purpose: ask for a signed URL, PUT the bytes straight to
// object storage, then tell the server what landed. The file never travels
// through the gateway, so a 30 MB scan is not a 30 MB request body.
async function upload(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file || !detail.value) return
  const contractId = detail.value.contract.id
  uploading.value = true
  try {
    const signed = await post<{ fileKey: string; uploadUrl: string }>(
      `/contracts/${contractId}/files/presign`,
      { fileName: file.name, contentType: file.type },
    )
    const put = await fetch(signed.uploadUrl, { method: 'PUT', body: file })
    if (!put.ok) throw new Error(`upload failed: ${put.status}`)
    await post(`/contracts/${contractId}/files`, {
      fileKey: signed.fileKey,
      fileName: file.name,
      contentType: file.type,
      sizeBytes: String(file.size),
      kind: uploadKind.value,
      contractVersionId: detail.value.version.id,
    })
    ElMessage.success(t('contracts.uploaded'))
    await loadFiles(contractId)
  } catch {
    ElMessage.error(t('contracts.uploadFailed'))
  } finally {
    uploading.value = false
    input.value = ''
  }
}

async function removeFile(row: ContractFile) {
  await ElMessageBox.confirm(t('contracts.removeFileConfirm', { name: row.fileName }), t('common.delete'), {
    type: 'warning',
  })
  await del(`/contract-files/${row.id}`)
  ElMessage.success(t('contracts.fileRemoved'))
  await loadFiles(detail.value!.contract.id)
}

function humanSize(bytes: string): string {
  const n = Number(bytes)
  if (!Number.isFinite(n) || n <= 0) return '—'
  if (n < 1024) return `${n} B`
  if (n < 1024 * 1024) return `${(n / 1024).toFixed(0)} KB`
  return `${(n / 1024 / 1024).toFixed(1)} MB`
}

function toLines(items: Item[]): ChangeLine[] {
  return items.map((i) => ({
    ...editableContractLine(i), qty: trimZeros(i.qty),
  }))
}

// Preview only. The server recomputes every amount and its numbers are the
// ones stored; this just keeps the editor oriented while typing.
// Used by both the change form and the direct-creation form: neither cares
// about anything but the two numbers.
function lineAmount(row: { qty: string; unitPrice: string }): string { return contractLineAmount(row) }

function remainingQty(total: string, completed: string): string {
  const left = Math.max(0, Number(total || 0) - Number(completed || 0))
  return trimZeros(left.toFixed(4))
}

function moneyValue(value: string): string {
  const number = Number(value || 0)
  return Number.isFinite(number) ? number.toFixed(2) : '0.00'
}

function remainingMoney(total: string, received: string): string {
  return Math.max(0, Number(total || 0) - Number(received || 0)).toFixed(2)
}

function previewTotal(lines: ChangeLine[]): string { return contractTotal(lines) }

async function saveChange() {
  if (!changeForm.reason.trim()) {
    ElMessage.warning(t('contracts.changeReasonRequired'))
    return
  }
  saving.value = true
  try {
    await post(`/contracts/${detail.value!.contract.id}/change`, {
      changeReason: changeForm.reason,
      terms: { deliveryDate: changeForm.deliveryDate },
      items: JSON.stringify(changeForm.items)===JSON.stringify(toLines(detail.value!.items))?[]:changeForm.items.map(contractItemPayload),
    })
    ElMessage.success(t('contracts.changeCreated'))
    changeOpen.value = false
    await openDetail(detail.value!.contract.id)
    load()
  } finally {
    saving.value = false
  }
}

const submitting=ref(false)
async function submit(row: { id: string }) {
  if(submitting.value)return
  submitting.value=true
  try{
    const current=await get<Detail>(`/contracts/${row.id}`)
    const missing=missingContractParties(current.version)
    if(missing.length||!current.version.deliveryDate){
      detail.value=current;detailOpen.value=true
      ElMessage.warning(missing.length?uiText('workflowText.completeBeforeSubmittingLabel', { p0: missing.join('、') }):t('contractRepair.deliveryRequired'))
      openTerms();return
    }
    const v=current.version
    const fields=[[uiText('workflowText.buyerCompanyName'),v.buyerName],[uiText('workflowText.buyerAddress'),v.buyerAddress],[uiText('workflowText.sellerCompanyName'),v.sellerName],[uiText('workflowText.sellerAddress'),v.sellerAddress]]
    try{await ElMessageBox.confirm(h('div',fields.map(([label,value])=>h('p',{style:'margin:10px 0;white-space:pre-wrap;overflow-wrap:anywhere'},[h('strong',`${label}：`),value]))),uiText('workflowText.verifyBothPartiesBeforeSubmitting'),{confirmButtonText:uiText('workflowText.confirmAndSendToSupervisor'),cancelButtonText:uiText('inquiryWorkspace.offer.returnToReview'),customStyle:{width:'600px',maxWidth:'94vw'}})}catch{return}
    await post(`/contracts/${row.id}/submit`)
    ElMessage.success(t('contracts.submitted'))
    if(detailOpen.value)await openDetail(row.id)
    await load()
  }catch{/* API errors are displayed by the interceptor; keep the draft open. */}
  finally{submitting.value=false}
}

async function sign(row: { id: string }) {
 try {
  await ElMessageBox.confirm(uiText('workflowText.confirmBothSignaturesAndUploadFinanceWill'),uiText('workflowText.startFulfillment'),{confirmButtonText:uiText('workflowText.startFulfillment'),cancelButtonText:uiText('inquiryWorkspace.offer.returnToReview')})
  await post(`/contracts/${row.id}/sign`, {})
  ElMessage.success(uiText('workflowText.fulfillmentStarted'))
  if (detailOpen.value) await openDetail(row.id)
  await load()
 } catch { /* Keep the contract open for correction or retry. */ }
}
async function cancel(row: { id: string }) {
  await ElMessageBox.confirm(t('contracts.cancelConfirm'), t('contracts.cancel'), { type: 'warning' })
  await post(`/contracts/${row.id}/cancel`)
  ElMessage.success(t('contracts.cancelled'))
  if (detailOpen.value) await openDetail(row.id)
  load()
}

function statusType(s: string): 'success' | 'danger' | 'warning' | 'info' | 'primary' {
  return ({
    EFFECTIVE: 'success', EXECUTING: 'success', COMPLETED: 'info',
    CANCELLED: 'danger', REJECTED: 'danger', PENDING_APPROVAL: 'warning', PENDING_SIGN: 'primary',
  } as const)[s] ?? 'info'
}

function versionTagType(s: string): 'success' | 'warning' | 'info' | 'danger' {
  return ({ APPROVED: 'success', PENDING_APPROVAL: 'warning', REJECTED: 'danger' } as const)[s] ?? 'info'
}

// Quantities come back as NUMERIC(18,4); trailing zeros are noise to a reader.
function trimZeros(n: string): string {
  return n.includes('.') ? n.replace(/0+$/, '').replace(/\.$/, '') : n
}

function formatTime(iso: string): string {
  return iso ? iso.replace('T', ' ').slice(0, 16) : ''
}

function formatListAmount(value: string): string {
  // Group the decimal string directly so large contract amounts keep their precision.
  const match = /^(\-?)(\d+)(?:\.(\d+))?$/.exec(value)
  if (!match) return value || '—'
  return `${match[1]}${match[2].replace(/\B(?=(\d{3})+(?!\d))/g, ',')}.${(match[3] || '').padEnd(2, '0')}`
}

function formatDetailDecimal(value: string | number | null | undefined): string {
  const raw = String(value ?? '').trim()
  const parts = /^(-?)(\d+)(?:\.(\d+))?$/.exec(raw)
  if (!parts) return raw || '—'

  const [, sign, integer, fraction = ''] = parts
  const cents = BigInt(integer + fraction.padEnd(2, '0').slice(0, 2)) + (Number(fraction[2] ?? '0') >= 5 ? 1n : 0n)
  const digits = cents.toString().padStart(3, '0')
  return formatListAmount(`${sign}${digits.slice(0, -2)}.${digits.slice(-2)}`)
}

function formatListTime(value: string): string {
  if (!value) return '—'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return '—'
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())} ${pad(date.getHours())}:${pad(date.getMinutes())}`
}

onMounted(() => {
  const requests = [load(), loadContractOwners()]
  if (auth.can('masterdata:customer:read')) requests.push(searchCustomers(''))
  // Approval reads the contract's product snapshot; catalog access is optional.
  if (auth.can('product:product:read')) {
    requests.push(get<{ products: Product[] }>('/products', { page_size: 200 }).then((data) => {
      products.value = data.products ?? []
    }))
  }
  requests.push(get<{ options: OptionItem[] }>('/options', { category: 'PAYMENT_METHOD' }).then((data) => {
    paymentOptions.value = data.options ?? []
  }))
  // Names for the approval timeline. Skipped when the user cannot read the
  // directory: the timeline then shows ids, which is worse than names but
  // better than hiding who a contract is waiting on.
  if (auth.can('iam:employee:read')) {
    requests.push(get<{ employees: { id: string; name: string }[] }>('/employees', { page_size: 200 }).then((staff) => {
      employees.value = Object.fromEntries((staff.employees ?? []).map((e) => [e.id, e.name]))
    }))
  }
  void Promise.allSettled(requests)
})

// An approver acted on something this person submitted. Only doc.changed is
// watched: todo.changed means their own approval queue moved, which this page
// says nothing about, and reloading on it would be noise.
//
// The re-read goes through the normal API rather than trusting the event's
// contents, so the data scope is applied exactly as it is everywhere else.
const stopListening = onLive((event) => {
  if (event.type !== 'doc.changed') return
  load()
  // Leave the drawer alone while a form is open over it: swapping the values
  // underneath somebody who is halfway through editing is worse than making
  // them close the dialog to see the update.
  const editing = termsOpen.value || changeOpen.value || transferOpen.value
  const current = detail.value?.contract.id
  if (detailOpen.value && current && !editing && event.subject === `CONTRACT:${current}`) {
    openDetail(current)
  }
})
onUnmounted(stopListening)
</script>

<style scoped>
.contract-drawer-title{
  color:#183f54;
  font-size:18px;
  font-weight:600;
  letter-spacing:.1px;
}
.contract-detail{
  --detail-title:#183f54;
  --detail-text:#294655;
  --detail-muted:#728795;
  --detail-border:#dce7ed;
  --detail-soft:#f6fafc;
  color:var(--detail-text);
  font-size:13px;
  line-height:1.45;
}
.contract-detail :deep(.el-descriptions__body){
  overflow:hidden;
  border-radius:9px;
}
.basic-info-panel{margin-bottom:12px;padding:16px;border:1px solid var(--detail-border);border-radius:10px;background:#fff}
.basic-info-heading{display:flex;align-items:baseline;flex-wrap:wrap;gap:4px 8px;margin-bottom:6px}
.basic-info-title{color:var(--detail-title);font-size:13px;font-weight:600}
.basic-info-hint{color:var(--detail-muted);font-size:11px;font-weight:400}
.contract-detail :deep(.el-descriptions__table){
  border-color:var(--detail-border);
}
.contract-detail :deep(.el-descriptions__label.el-descriptions__cell){
  width:132px;
  padding:10px 12px;
  background:#f4f8fa;
  color:#607785;
  font-size:14px;
  font-weight:400;
}
.contract-detail :deep(.el-descriptions__content.el-descriptions__cell){
  padding:10px 14px;
  color:var(--detail-text);
  font-size:15px;
  font-weight:500;
  line-height:1.55;
}
.contract-detail :deep(.el-table th.el-table__cell){
  background:#f6f9fb;
  color:#506775;
}
.contract-detail :deep(.el-table td.el-table__cell){
  color:#334e5e;
}
.contract-detail :deep(.el-table th.el-table__cell),
.contract-detail :deep(.el-table td.el-table__cell){
  padding:3px 0!important;
  font-size:12px;
  font-variant-numeric:tabular-nums;
}
.contract-detail :deep(.el-table .cell){
  padding-inline:8px;
  line-height:16px;
}
.contract-detail :deep(.el-table__empty-block){
  min-height:44px;
}
.contract-detail :deep(.el-table__empty-text){
  line-height:22px;
  font-size:12px;
}
.contract-detail :deep(.el-divider__text){
  color:var(--detail-title);
  font-size:16px;
  font-weight:600;
}
.product-name{color:#203f51;font-size:12px;font-weight:500}
.product-spec{
  margin-top:2px;
  max-width:520px;
  color:var(--detail-muted);
  font-size:12px;
  font-weight:400;
  line-height:1.4;
  display:-webkit-box;
  -webkit-line-clamp:3;
  -webkit-box-orient:vertical;
  overflow:hidden;
}
.detail-section{margin:12px 0;border:1px solid var(--detail-border);border-radius:10px;background:#fff;overflow:hidden}
.detail-section-summary{display:flex;align-items:center;gap:12px;min-height:54px;padding:0 17px;cursor:pointer;list-style:none;background:var(--detail-soft);transition:background-color .18s ease}
.detail-section-summary::-webkit-details-marker{display:none}
.detail-section-summary::before{content:'›';flex:0 0 auto;color:#6d8593;font-size:20px;line-height:1;transform:rotate(0);transition:transform .18s ease}
.detail-section[open]>.detail-section-summary::before{transform:rotate(90deg)}
.detail-section-summary:hover{background:#eef6f9}
.section-summary-title{color:var(--detail-title);font-size:16px;font-weight:600}
.section-summary-meta{margin-left:auto;color:var(--detail-muted);font-size:13px;font-weight:400;text-align:right}
.detail-section-body{padding:14px 16px 16px;border-top:1px solid #e8eef2}
.approval-panel{margin-top:14px}
.approval-body{padding-top:6px;padding-bottom:8px}
.approval-history{max-height:440px;overflow:auto}
.approval-panel .approval-round{margin:0;padding:0 0 4px}
.approval-panel .approval-round+.approval-round{margin-top:6px;padding-top:6px;border-top:1px solid #e3eaf0}
.round-head{display:flex;align-items:center;justify-content:space-between;gap:10px;padding:4px 0 5px;border-bottom:1px solid #e8eef2}
.round-title,.round-submission{display:flex;align-items:center;gap:6px}
.round-title strong{color:#24485b;font-size:12px;font-weight:600}
.round-submission{color:#718391;font-size:11px}
.round-submission time{font-variant-numeric:tabular-nums}
.approval-entry{display:grid;grid-template-columns:18px minmax(0,1fr);gap:7px;padding:5px 0 3px}
.approval-marker{display:grid;place-items:center;width:18px;height:18px;border-radius:50%;background:#eaf4f7;color:#17728a;font-size:12px;font-weight:600}
.status-approved .approval-marker{background:#edf8e9;color:#4e982f}
.status-returned .approval-marker,.status-rejected .approval-marker{background:#fff0ed;color:#d75a48}
.approval-entry-head{display:flex;align-items:center;gap:6px;flex-wrap:wrap;color:#34556a;font-size:12px}
.approval-entry-head strong{font-weight:600}
.approval-entry-head time{margin-left:auto;color:#718391;font-size:11px;font-variant-numeric:tabular-nums}
.approval-person{margin-top:2px;color:#718391;font-size:11px}
.approval-comment{display:grid;grid-template-columns:52px minmax(0,1fr);gap:6px;margin:4px 0 0;padding:5px 7px;background:#fff7f3;color:#7e4331;border-radius:6px;font-size:12px;white-space:pre-wrap;overflow-wrap:anywhere}
.approval-comment span{color:#a56a58}
.cargo-summary{display:block;max-height:76px;overflow:auto;line-height:1.6}
.detail-head{padding:16px 18px;border:1px solid var(--detail-border);border-radius:10px;background:#f3f8fa}
.detail-statuses{display:flex;align-items:center;gap:10px;flex-wrap:wrap}
.contract-change-summary{margin:0 0 14px;padding:12px 16px;border:1px solid #e2c27c;border-radius:8px;background:#fffaf0;color:#685024}
.contract-change-versions{display:flex;flex-wrap:wrap;gap:8px 24px;margin-top:8px;font-variant-numeric:tabular-nums}
.contract-change-summary p{margin:8px 0;line-height:1.6}
.contract-change-summary small,.list-version-note{display:block;color:#786441;font-size:12px;line-height:1.5}
.detail-statuses .version-chip,.detail-statuses .in-force{margin-left:0}
.detail-actions{display:flex;align-items:center;gap:8px;flex-wrap:wrap}
.detail-actions :deep(.el-button+.el-button){margin-left:0}
.detail-actions :deep(.el-button){min-height:34px;padding:7px 14px;font-size:14px}
.basic-edit-form{max-height:min(68vh,680px);padding-right:4px;overflow:auto}
.edit-form-section{margin-bottom:18px;padding:15px 16px 2px;border:1px solid #e1e9ee;border-radius:9px;background:#fafcfd}
.edit-form-title{margin-bottom:13px;color:#274b5d;font-size:15px;font-weight:600}
.edit-form-grid{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));column-gap:18px}
.basic-edit-form :deep(.el-form-item__label){color:#5c7180;font-size:13px;font-weight:500}
.basic-edit-form :deep(.el-form-item){margin-bottom:16px}
@media(max-width:600px){.detail-section-summary{align-items:flex-start;flex-wrap:wrap;gap:6px;padding:10px 12px}.section-summary-meta{width:100%;margin-left:30px;text-align:left}.detail-section-body{padding:10px 12px}.round-head,.round-submission{align-items:flex-start;flex-direction:column}.round-head{gap:6px}.approval-entry-head time{width:100%;margin-left:0}.approval-comment{grid-template-columns:1fr}}
@media(max-width:720px){.edit-form-grid{grid-template-columns:1fr}.contract-drawer-title{font-size:18px}.contract-detail :deep(.el-descriptions__label.el-descriptions__cell){width:104px}.contract-detail :deep(.el-descriptions__content.el-descriptions__cell){font-size:14px}}
.recv {
  display: flex;
  flex-wrap:wrap;
  gap: 4px 16px;
  align-items: baseline;
  margin-bottom: 6px;
  font-size: 12px;
}
.not-mine {
  font-size: 12px;
  color: var(--el-text-color-secondary);
}
.src-tag {
  margin-left: 6px;
}
.contracts-page :deep(.el-card) { border-color:#dceaf0; border-radius:12px; box-shadow:0 10px 28px rgb(20 24 23 / 5%); }
.contracts-page :deep(.el-table) { --el-table-header-bg-color:#eef9fe; --el-table-header-text-color:#24323a; --el-table-row-hover-bg-color:#f0fbf6; }
.contracts-page :deep(.el-table th.el-table__cell) { height:48px; border-bottom-color:#d9edf5; font-weight:650; }
.contracts-page :deep(.el-table td.el-table__cell) { padding:13px 0; border-bottom-color:#e7eff3; color:#141817; }
.filters {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
  margin-bottom: 14px;
}
.filters > :deep(.el-input),.filters > :deep(.el-select){max-width:100%}
.contract-list-table :deep(.cell){white-space:nowrap;line-height:24px;padding-left:14px;padding-right:14px}
.contract-list-table :deep(td.el-table__cell){height:56px;box-sizing:border-box;padding:12px 0}
.contract-list-table :deep(.contract-list-amount .cell){padding-right:24px}
.contract-list-table :deep(.el-tag){min-width:56px;height:24px;font-size:12px}
.list-number,.list-time{font-variant-numeric:tabular-nums}
.list-currency{margin-left:4px;color:#687c89;font-size:12px}
.list-time{color:#607582;font-size:13px}
.pager {
  margin-top: 14px;
  justify-content: flex-end;
}
.grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  column-gap: 16px;
}
.sub {
  color: var(--detail-muted, var(--el-text-color-secondary));
  font-size: 12px;
  font-weight: 400;
}
.hint {
  margin-left: 8px;
  font-weight: 400;
  font-size: 12px;
  color: var(--el-text-color-secondary);
}
.alert {
  margin-bottom: 16px;
}
.detail-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 16px;
  flex-wrap: wrap;
  gap: 10px;
}
.version-chip {
  margin-left: 10px;
  font-size: 13px;
  color: var(--el-text-color-regular);
}
.in-force {
  margin-left: 8px;
  padding: 1px 8px;
  border-radius: 10px;
  font-size: 12px;
  background: var(--el-color-success-light-9);
  color: var(--el-color-success);
}
.desc {
  margin-bottom:0;
}
.terms {
  white-space: pre-wrap;
}
.missing {
  color: var(--el-color-warning);
}
.totals {
  display: flex;
  align-items: baseline;
  justify-content: flex-end;
  gap: 8px;
  margin-top: 12px;
}
.total-label{color:#5d7280;font-size:13px;font-weight:500}
.totals .total-value{color:#153f55;font-size:20px;font-weight:600;letter-spacing:.1px}
.snapshot {
  margin-top: 12px;
  padding: 8px 12px;
  border-radius: 6px;
  background: var(--el-fill-color-light);
  color:#536b79;
  font-size:12px;
  font-weight:400;
}
.items-foot {
  margin-top: 10px;
}
.num {
  font-variant-numeric: tabular-nums;
}
.num.dim {
  color: var(--el-text-color-placeholder);
}
.num.done {
  color: var(--el-color-success);
}
.num.over,
.sub.over {
  color: var(--el-color-danger);
  font-weight: 600;
}
.grow {
  flex: 1;
}
.head-form {
  margin-bottom: 4px;
}
.side-title {
  display: flex;
  align-items: baseline;
  gap: 10px;
  margin: 14px 0 8px;
  font-size: 13px;
  font-weight: 600;
  color: var(--el-text-color-regular);
}
.total-row {
  margin-top: 10px;
  text-align: right;
  font-size: 13px;
}
.total-row .money {
  margin-left: 8px;
  font-size: 16px;
  font-weight: 600;
}
.management-item small{display:block;font-size:12px;color:#64748b}.tab-refresh{float:right;position:relative;z-index:1;margin-top:8px}.contract-tabs{padding-right:40px}

:global(.contract-draft-editor.el-dialog){padding:0;overflow:hidden;border-radius:8px}
:global(.contract-draft-editor .el-dialog__header){padding:12px 20px;margin:0;background:linear-gradient(110deg,#153e59,#166980)}
:global(.contract-draft-editor .el-dialog__headerbtn .el-icon){color:white}
:global(.contract-draft-editor .el-dialog__body){max-height:calc(94vh - 112px);overflow:auto;padding:12px 20px}
:global(.contract-draft-editor .el-dialog__footer){border-top:1px solid #dce5ea;padding:9px 20px}
.draft-heading{display:flex;align-items:baseline;gap:12px;color:white}.draft-heading h2{font-size:18px;margin:0}.draft-heading span{font-size:13px}
.draft-parties.contract-parties{margin:0 0 10px;padding:0;border:0;border-bottom:1px solid #dce5ea;background:transparent}
.draft-parties :deep(header){margin-bottom:8px}.draft-parties :deep(.el-form-item),.draft-fields :deep(.el-form-item){margin-bottom:8px}
.draft-parties :deep(.el-form-item__label),.draft-fields :deep(.el-form-item__label){margin-bottom:3px;font-size:13px;line-height:18px}
.draft-grid{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:0 18px}
.draft-choice{position:relative;width:100%}
.draft-choice :deep(.el-input__wrapper),.draft-choice :deep(textarea){padding-right:32px}
.draft-choice :deep(.el-dropdown){position:absolute;inset:0;pointer-events:none}
.draft-choice button{display:flex;justify-content:flex-end;align-items:flex-start;width:100%;height:100%;padding:0 4px;border:0;background:transparent;color:#63798a;pointer-events:none}
.draft-choice button span{display:grid;place-items:center;width:26px;height:24px;pointer-events:auto;cursor:pointer}
.draft-choice:has(.payment-editor:focus-within) .payment-preview{display:none}
.draft-choice .payment-editor:focus-within{position:relative}
.payment-preview{pointer-events:none}
.payment-preview :deep(input){text-overflow:ellipsis}
.payment-editor{position:absolute;inset:0 0 auto;opacity:0}
.payment-editor:not(:focus-within){height:100%;overflow:hidden}
.payment-editor:focus-within{opacity:1;z-index:1}
.payment-editor :deep(textarea){resize:none;line-height:20px;padding-block:3px;background:var(--el-fill-color-blank)}
.draft-payment :deep(.el-dropdown){z-index:2}
.draft-lines-title{display:flex;align-items:center;justify-content:space-between;padding:10px 0 6px;border-top:1px solid #dce5ea;color:#173f52}
.draft-quantity{display:grid;grid-template-columns:3fr 2fr;gap:3px}
.draft-product-line{display:flex;align-items:baseline;flex-wrap:wrap;text-align:left;font-size:13px;color:#314f60}
.draft-inline-field{position:relative;display:inline-block;max-width:100%;min-width:1.5em;vertical-align:baseline}
.draft-inline-field > span{white-space:pre-wrap;overflow-wrap:anywhere;line-height:22px}
.draft-inline-field :deep(.el-autocomplete),.draft-inline-field :deep(.el-textarea){position:absolute;inset:0;width:100%;opacity:0}
.draft-inline-field:focus-within > span{visibility:hidden}
.draft-inline-field:focus-within :deep(.el-autocomplete),.draft-inline-field:focus-within :deep(.el-textarea){opacity:1}
.draft-inline-field :deep(.el-input__wrapper),.draft-inline-field :deep(textarea){padding:0;line-height:22px;font:inherit}
.draft-name{font-weight:600}
.draft-spec-label{white-space:pre;color:#637888}
.draft-inline-field:hover,.draft-inline-field:has(.column-fill-selected){background:#eaf5fb}
.draft-items :deep(input[data-column-fill-field="unitPrice"]){text-align:right}
.draft-items :deep(input.column-fill-selected),.draft-items :deep(textarea.column-fill-selected){background:#dff1fc;outline:1px solid #43a9df}
.contract-draft-editor .items-foot{justify-content:flex-end}
@media(max-width:600px){.draft-grid{grid-template-columns:1fr}.draft-heading{flex-wrap:wrap}}
</style>

<style scoped>
:global(.contract-workspace .el-drawer__header){margin-bottom:0;padding:10px 20px}
:global(.contract-workspace .el-drawer__body){padding:0 20px 20px}
.contract-drawer-heading{display:flex;align-items:center;flex-wrap:wrap;gap:6px 14px}
.contract-drawer-heading .detail-statuses{gap:6px}
.contract-drawer-heading .version-chip,.contract-drawer-heading .in-force{font-size:12px}
.contract-detail .detail-head{gap:8px 16px;padding:0 0 8px;margin-bottom:0;border:0;border-bottom:1px solid var(--detail-border);border-radius:0;background:none}
.contract-detail .detail-head .detail-actions{margin-left:auto}
.contract-detail .detail-head :deep(.el-button){min-height:30px;padding:5px 10px;font-size:13px}
.contract-overview{display:grid;flex:1 1 440px;grid-template-columns:minmax(0,1.7fr) minmax(105px,1fr) minmax(92px,1fr);gap:12px;min-width:0}
.contract-overview span{display:block;font-size:11px;color:#64748b;margin-bottom:2px}
.contract-overview strong{display:block;font-size:15px;color:#173e54;font-weight:600}
.overview-customer{min-width:0}
.overview-customer strong{overflow-wrap:anywhere}
.contract-tabs{margin-top:4px}
.contract-tabs :deep(.el-tabs__header){margin-bottom:0}
.contract-tabs :deep(.el-tabs__item){height:34px;padding-inline:14px;font-size:13px}
.contract-detail .detail-section{margin:0;border:0;border-radius:0}
.contract-detail .detail-section-summary{min-height:30px;padding:0;border-bottom:1px solid #eef2f5;background:white;cursor:default}
.contract-detail .detail-section-summary::before{display:none}
.contract-detail .section-summary-title{font-size:13px}
.contract-detail .section-summary-meta{font-size:11px}
.contract-detail .detail-section-body{padding:6px 0;border:0}
.contract-detail [data-contract-items]>.detail-section-summary{display:none}
.items-toolbar{display:flex;align-items:center;justify-content:space-between;gap:12px;margin-bottom:6px}
.items-toolbar .el-input{max-width:330px}
.items-toolbar>span{font-size:12px;color:#64748b;white-space:nowrap}
.contract-detail :deep(.el-table th.el-table__cell){height:30px;font-weight:600}
.contract-items-footer{display:flex;align-items:center;justify-content:space-between;flex-wrap:wrap;gap:8px 14px;margin-top:8px}
.items-pagination{max-width:100%;overflow-x:auto}
.contract-items-footer .totals{margin:0 0 0 auto;padding:0;flex-wrap:wrap}
.contract-items-footer .total-value{font-size:16px}
.contract-detail .snapshot{margin-top:6px;padding:4px 0;background:transparent}
.snapshot summary{width:fit-content;cursor:pointer;color:#3d6074}
.snapshot summary .hint,.snapshot-exact .hint{margin-left:8px}
.snapshot-exact{margin-top:4px;padding:6px 10px;border-radius:6px;background:var(--el-fill-color-light);overflow-wrap:anywhere}
.contract-detail .basic-info-panel{margin-bottom:6px;padding:6px 0;border:0}
.contract-detail :deep(.el-descriptions__cell){padding:5px 8px!important;font-size:12px!important}
.contract-detail .upload-bar{display:flex;align-items:center;gap:6px;flex-wrap:wrap;margin-bottom:6px}
.contract-files-section{scroll-margin-top:8px}
.contract-detail :deep(.el-alert){padding:5px 8px}
.contract-detail :deep(.el-alert__title){font-size:12px;line-height:1.45}
.contract-detail :deep(.el-alert + .el-alert){margin-top:4px}
.contract-detail :deep(.handoff-plan){margin:6px 0 10px}
.contract-detail :deep(.handoff-plan .plan-heading){gap:6px 10px;flex-wrap:wrap}
.contract-detail :deep(.handoff-plan .plan-heading p){margin:2px 0 6px}
.contract-detail :deep(.handoff-plan .batch-names){gap:6px 8px;margin:6px 0}
.contract-detail :deep(.handoff-plan .el-input__wrapper){min-height:26px}
@media(max-width:720px){
  .contract-overview{grid-template-columns:repeat(2,minmax(0,1fr));gap:6px 12px}
  .overview-customer{grid-column:1/-1}
  .items-toolbar{flex-wrap:wrap}
  .contract-detail .section-summary-meta{margin-left:0;text-align:left}
}
</style>
