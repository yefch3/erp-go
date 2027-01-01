<template>
  <div class="business-workspace business-list requirements-page">
    <WorkflowPageHeader v-if="!detailBatchKey" :title="$t('procurementNav.requirements')" :description="$t('workflowText.obtainFreshFactoryQuotesAndSelectA')" />

    <template v-if="!detailBatchKey">
    <el-card class="business-list-panel" shadow="never">
      <div class="business-list-toolbar filters">
        <el-input
          v-model="keyword"
          :placeholder="t('requirements.searchPlaceholder')"
          clearable
          style="width: 260px"
          @keyup.enter="reload"
          @clear="reload"
        />
        <el-select v-model="quoteStatusFilter" :aria-label="t('requirements.quoteStatus.label')" style="width: 150px" @change="reload">
          <el-option :label="t('requirements.quoteStatus.all')" value="ALL"/>
          <el-option v-for="status in quoteStatuses" :key="status" :label="t(`requirements.quoteStatus.${status}`)" :value="status"/>
        </el-select>
        <el-button @click="reload">{{ t('common.query') }}</el-button>
        <el-button v-if="requirementColumns.customized.value" link @click="requirementColumns.reset">{{ t('common.restoreColumnOrder') }}</el-button>
      </div>

      <el-table class="business-list-table batch-hierarchy-table" :data="purchaseBatches" @sort-change="listSort.change" row-key="key" :expand-row-keys="expandedBatchKeys" v-loading="loading" @row-dblclick="openBatchReview">
        <el-table-column type="expand" width="1" class-name="hidden-native-expander">
          <template #default="{ row }">
            <div class="batch-product-hierarchy" @dblclick.stop>
              <details v-for="group in row.productGroups" :key="group.key" class="batch-product-group" open>
                <summary class="batch-product-heading">
                  <el-icon class="batch-product-chevron" aria-hidden="true"><ArrowDown /></el-icon>
                  <strong>{{ group.name }}</strong>
                  <span>{{ t('inquiryWorkspace.list.specificationCount', { count: group.lines.length }) }}</span>
                  <span class="batch-product-total">{{ t('inquiryWorkspace.list.totalQuantity') }} {{ requirementQuantitySummary(group.lines) }}</span>
                </summary>
                <table class="batch-specifications">
                  <colgroup><col /><col class="batch-specification-quantity" /></colgroup>
                  <thead>
                    <tr class="batch-specification-header">
                      <th scope="col"><TableSortButton :sort="specificationSort" :field="'productName'">{{ t('inquiryWorkspace.list.productDetails') }}</TableSortButton></th>
                      <th scope="col"><TableSortButton :sort="specificationSort" :field="'requiredQty'">{{ t('inquiryWorkspace.list.quantityUnit') }}</TableSortButton></th>
                    </tr>
                  </thead>
                  <tbody>
                    <tr v-for="line in specificationSort.rows(group.lines, { productName: requirementProductDescription })" :key="line.id" class="batch-specification-row">
                      <td>{{ requirementProductDescription(line) }}</td>
                      <td>{{ formatQtyTwo(line.requiredQty) }} {{ line.uomCode }}</td>
                    </tr>
                  </tbody>
                </table>
              </details>
            </div>
          </template>
        </el-table-column>
        <el-table-column :prop="column.key" sortable="custom" v-for="column in requirementColumns.columns.value" :key="column.key" :min-width="column.minWidth" :width="column.width" :align="column.align" :class-name="column.className" :label-class-name="column.className" :show-overflow-tooltip="column.showOverflowTooltip">
          <template #header><ReorderableTableHeader :label="column.label" :hint="t('common.dragColumnHint')" :move-left-label="t('common.moveColumnLeft')" :move-right-label="t('common.moveColumnRight')" :can-move-left="requirementColumns.canMoveLeft(column.key)" :can-move-right="requirementColumns.canMoveRight(column.key)" @move-left="requirementColumns.moveBy(column.key,-1)" @move-right="requirementColumns.moveBy(column.key,1)" /></template>
          <template #default="{ row }">
            <template v-if="column.key==='batch'">
              <div class="batch-no">{{ row.label }}</div>
              <div v-if="row.additionalContractNos" class="sub">{{ t('requirements.fromContract') }} {{ row.additionalContractNos }}</div>
            </template>
            <span v-else-if="column.key==='customer'">{{ row.customerName || '—' }}</span>
            <button v-else-if="column.key==='products'" type="button" class="batch-product-summary batch-product-summary--stacked" :aria-expanded="expandedBatchKeys.includes(row.key)" @click.stop="toggleBatchSpecifications(row.key)" @dblclick.stop>
              <span class="batch-product-summary__main">
                <span class="batch-product-summary__text" :title="row.productGroups[0]?.name">{{ row.productGroups[0]?.name || '—' }}</span>
                <span v-if="row.productGroups.length > 1" class="batch-product-summary__count">+{{ row.productGroups.length - 1 }}</span>
                <el-icon class="batch-product-chevron" :class="{ 'is-expanded': expandedBatchKeys.includes(row.key) }" aria-hidden="true"><ArrowDown /></el-icon>
              </span>
              <small>{{ t('requirements.batchDemand', { products: row.productGroups.length, specs: row.lines.length, quantity: row.requiredQuantity }) }}</small>
            </button>
            <template v-else-if="column.key==='progress'">
              <div v-if="row.progress">{{ progressLabel(row.progress) }}<small>{{ $t('contracts.remaining') }} {{ row.lines.length }}/{{ row.progress.totalSpecs }} {{ $t('workflowText.specifications') }}</small></div>
              <span v-else>—</span>
            </template>
            <span v-else-if="column.key==='receivedDate'">{{ row.receivedDate || '—' }}</span>
            <span v-else-if="column.key==='requiredDate'">{{ row.requiredDate || '—' }}</span>
          </template>
        </el-table-column>
        <el-table-column :label="t('common.actions')" min-width="125" align="center" fixed="right">
          <template #default="{ row }">
            <el-dropdown trigger="click">
              <el-button type="primary" plain size="small" :loading="deletingBatchKey === row.key">
                {{ t('orders.moreActions') }} <span aria-hidden="true" class="execution-menu-arrow">▾</span>
              </el-button>
              <template #dropdown>
                <el-dropdown-menu>
                  <el-dropdown-item @click="openBatchReview(row)">{{ t('requirements.openInquiry') }}</el-dropdown-item>
                  <el-dropdown-item v-if="canDeleteInquiry" divided :disabled="!!deletingBatchKey" @click="deleteBatchInquiry(row)">
                    <span class="batch-delete-action">{{ t('requirements.deleteInquiry') }}</span>
                  </el-dropdown-item>
                </el-dropdown-menu>
              </template>
            </el-dropdown>
          </template>
        </el-table-column>
        <template #empty>{{ t('requirements.empty') }}</template>
      </el-table>

      <el-pagination
        class="pager"
        layout="total, prev, pager, next"
        :total="batchTotal"
        :page-size="pageSize"
        :current-page="page"
        @current-change="(p: number) => { page = p; load() }"
      />
    </el-card>
    </template>

    <template v-else-if="activeBatch">
      <section class="inquiry-detail-hero">
        <div class="inquiry-detail-title">
          <h2>{{ activeBatch.label }}</h2>
          <el-button size="small" @click="backToBatchList">{{ $t('workflowText.backToOrderInquiries') }}</el-button>
        </div>
        <p v-if="activeBatch.additionalContractNos" class="inquiry-detail-source">
          {{ t('requirements.fromContract') }} {{ activeBatch.additionalContractNos }}
        </p>
        <dl class="inquiry-detail-summary">
          <div><dt>{{ $t('inquiryWorkspace.customer') }}</dt><dd>{{ activeBatch.customerName || '—' }}</dd></div>
          <div><dt>{{ $t('requirements.batchProducts') }}</dt><dd>{{ activeBatch.productGroups.length }} {{ $t('workflowText.products') }} {{ activeBatch.lines.length }} {{ $t('workflowText.specificationsLabel') }}</dd></div>
          <div><dt>{{ $t('workflowText.requiredQuantity') }}</dt><dd>{{ activeBatch.requiredQuantity }}</dd></div>
          <div><dt>{{ $t('requirements.earliestArrival') }}</dt><dd>{{ activeBatch.requiredDate || '—' }}</dd></div>
          <div><dt>{{ $t('shipping.quoteProgress') }}</dt><dd :title="$t('workflowText.basedOnFactoryQuotesVisibleToYou')">{{ loading ? '—' : $t('workflowText.specificationsLabelLabel', { p0: quotedLineCount, p1: activeBatch.lines.length }) }}</dd></div>
          <div><dt>{{ $t('workflowText.pendingTasks') }}</dt><dd>{{ loading ? '—' : $t('workflowText.itemsLabelLabelLabel', { p0: pendingTaskCount }) }}</dd></div>
        </dl>
      </section>

      <el-card shadow="never" class="inquiry-detail-card" :body-style="{ overflow: 'visible' }">
        <template v-if="batchQuoteOpen">
          <section v-for="note in sourceSalesRemarks(activeBatch)" :key="note.contractNo" class="source-sales-remark">
            <strong>{{ t('inquiryWorkspace.detail.salesRemark') }}<span v-if="note.contractNo && note.contractNo !== activeBatch.label"> · {{ note.contractNo }}</span></strong>
            <p>{{ note.text }}</p>
          </section>
          <h3 class="batch-entry-heading">{{ $t('inquiryWorkspace.detail.addFactoryQuote') }}</h3>
          <el-form label-position="top" size="small" class="batch-quote-form" @submit.prevent>
            <div class="batch-common-grid">
              <el-form-item :label="$t('inquiryWorkspace.quotes.factory')" required>
                <el-select v-model="batchQuoteForm.supplierId" filterable allow-create default-first-option clearable :placeholder="$t('workflowText.selectOrEnterFactory')">
                  <el-option v-for="supplier in suppliers" :key="supplier.id" :value="Number(supplier.id)" :label="`${supplier.code} · ${supplier.name}`" />
                </el-select><SupplierNameCheck v-if="typeof batchQuoteForm.supplierId==='string' && auth.can('masterdata:supplier:read')" :name="batchQuoteForm.supplierId" selecting @choose="item => { batchQuoteForm.supplierId=Number(item.id); rememberSupplier(item) }"/>
              </el-form-item>
              <el-form-item :label="$t('workflowText.factoryContractNoOptional')"><el-input v-model="batchQuoteForm.factoryContractNo" clearable /></el-form-item>
              <el-form-item :label="$t('workflowText.quoteFormat')" required>
                <el-select v-model="batchQuoteForm.quoteCategory" :placeholder="$t('workflowText.selectQuoteFormat')">
                  <el-option v-for="format in procurementQuoteCategories" :key="format.value" :value="format.value" :label="t(format.labelKey)" />
                </el-select>
              </el-form-item>
              <el-form-item :label="$t('bankTransactions.currency')">
                <el-input :model-value="batchQuoteCurrency" readonly :placeholder="$t('workflowText.basedOnQuoteFormat')" />
              </el-form-item>
              <el-form-item :label="$t('workflowText.expectedDeliveryDate')">
                <el-date-picker v-model="batchQuoteForm.expectedDate" value-format="YYYY-MM-DD" clearable />
              </el-form-item>
              <el-form-item :label="$t('inquiryWorkspace.quotes.validUntil')">
                <el-date-picker v-model="batchQuoteForm.validUntil" value-format="YYYY-MM-DD" clearable />
              </el-form-item>
              <el-form-item :label="$t('inquiryWorkspace.offer.paymentTerms')" required class="batch-payment-field">
                <el-autocomplete v-model="batchQuoteForm.paymentTerms" :fetch-suggestions="suggestPaymentTerms" :debounce="0" clearable :placeholder="$t('workflowText.selectOrEnterTerms')" />
              </el-form-item>
              <el-form-item :label="$t('workflowText.quotationNotesLabel')" class="batch-remark-field">
                <el-input v-model="batchQuoteForm.remark" type="textarea" :autosize="{ minRows: 1 }" :placeholder="$t('workflowText.enterTermsForAllLinesOfThis')" />
              </el-form-item>
            </div>
            <div class="batch-entry-caption"><strong>{{ $t('workflowText.productQuotes') }}</strong><span>{{ $t('workflowText.leaveUnavailableSpecificationsBlank') }}</span></div>
            <el-table :data="quotableBatchLinesSort.rows(quotableBatchLines)" @sort-change="quotableBatchLinesSort.change" row-key="id" border stripe size="small" class="execution-quote-grid">
              <el-table-column sortable="custom" prop="productName" :label="t('inquiryWorkspace.list.productDetails')" min-width="270">
                <template #default="{row}">
                  <ComparisonSpecification :product-name="row.productName" :text="requirementProductDescription(row)" hide-name />
                </template>
              </el-table-column>
              <el-table-column sortable="custom" prop="requiredQty" :label="$t('workflowText.requiredQuantity')" width="125" align="right">
                <template #default="{row}">{{ formatQtyTwo(row.requiredQty) }} {{ row.uomCode }}</template>
              </el-table-column>
              <el-table-column :label="$t('inquiryWorkspace.quotes.quotedUnitPrice')" min-width="180">
                <template #default="{row}">
                  <el-input :id="`execution-price-${row.id}`" v-model="batchQuotePrices[row.id]"
                    @keydown.enter.exact="advanceQuotePrice($event, () => nextExecutionInput(row.id))"
                    size="small" inputmode="decimal" :aria-label="$t('workflowText.quotePrice', { p0: row.productName })" :placeholder="$t('workflowText.enterUnitPrice')">
                    <template #append>{{ batchQuoteCurrency }}<template v-if="row.uomCode"> / {{ row.uomCode }}</template></template>
                  </el-input>
                </template>
              </el-table-column>
              <el-table-column :label="$t('workflowText.factoryLineNotesOptional')" min-width="210">
                <template #default="{row}">
                  <el-input v-model="batchQuoteRemarks[row.id]" type="textarea" :autosize="{minRows:1}" :placeholder="$t('workflowText.enterFactoryTermsForThisSpecification')" :aria-label="$t('workflowText.factoryNotes', { p0: row.productName, p1: row.spec })" />
                </template>
              </el-table-column>
            </el-table>
            <footer class="batch-entry-actions">
              <el-button :disabled="savingBatchQuote" @click="batchQuoteOpen=false">{{ $t('workflowText.backToFactoryQuotes') }}</el-button>
              <el-button type="primary" :loading="savingBatchQuote" @click="saveBatchQuote">{{ $t('shipping.saveQuote') }}</el-button>
            </footer>
          </el-form>
        </template>

        <div v-else class="inquiry-detail-tabs">
          <div v-if="activeInquiryTab === 'quotes'" class="execution-quote-actions">
            <el-button :disabled="loading || !activeBatch.lines.some(line => Number(line.requiredQty) > 0)" @click="openExecutionRFQExport">{{ $t('inquiryProducts.exportExcel') }}</el-button>
            <el-button v-if="canOrder" :disabled="loading || !quotableBatchLines.length" type="primary" @click="openBatchQuoteEditor">{{ $t('inquiryWorkspace.detail.addFactoryQuote') }}</el-button>
          </div>
          <el-tabs v-model="activeInquiryTab" class="inquiry-tabs" :class="{ 'has-quote-action': activeInquiryTab === 'quotes' }" @tab-change="onInquiryTabChange">
            <el-tab-pane v-for="tab in inquirySteps" :key="tab" :name="tab" :label="inquiryTabLabels[tab]">
              <template v-if="activeInquiryTab === tab">
                <section v-for="note in sourceSalesRemarks(activeBatch)" :key="note.contractNo" class="source-sales-remark">
                  <strong>{{ t('inquiryWorkspace.detail.salesRemark') }}<span v-if="note.contractNo && note.contractNo !== activeBatch.label"> · {{ note.contractNo }}</span></strong>
                  <p>{{ note.text }}</p>
                </section>
                <div v-if="tab === 'quotes' && canAssign" class="quote-selection-toolbar">
                  <span aria-live="polite">{{ $t('workflowText.selectedLabel') }} <strong>{{ pendingSelections.length }}</strong> {{ $t('todos.items') }}</span>
                  <el-button
                    size="small" type="primary"
                    :disabled="!pendingSelections.length || dispatchingSelections"
                    @click="selectionReviewOpen = true"
                  >{{ $t('shipping.confirmAssign') }}</el-button>
                  <small v-if="factoryQuoteRows.some(row => row.selectableCount > 1 && !row.selectable)">
                    {{ $t('workflowText.selectAFactoryForLinesWithMultiple') }}
                  </small>
                </div>
                <el-table
                  v-if="tab === 'quotes'"
                  class="execution-quote-grid"
                  v-loading="loading"
                  :data="factoryQuoteRowsSort.rows(factoryQuoteRows)" @sort-change="factoryQuoteRowsSort.change"
                  row-key="line.id"
                  size="small"
                  border
                >
                  <el-table-column v-if="canAssign" :label="$t('workflowText.selectFactory')" width="80" fixed align="center">
                    <template #header>
                      <span class="execution-select-all">
                        <el-checkbox
                          :model-value="bulkQuoteRows.length > 0 && selectedBulkQuoteCount === bulkQuoteRows.length"
                          :indeterminate="selectedBulkQuoteCount > 0 && selectedBulkQuoteCount < bulkQuoteRows.length"
                          :disabled="loading || !bulkQuoteRows.length"
                          :aria-label="$t('workflowText.selectAllAvailableQuotes')"
                          @change="toggleAllFactoryQuotes($event === true)"
                        />
                        <span>{{ $t('workflowText.selectFactory') }}</span>
                      </span>
                    </template>
                    <template #default="{row}">
                      <span v-if="row.quotes.length" :title="!row.quote ? $t('workflowText.selectAFactoryQuoteFirst') : !hasSelectableQuantity(row.line) ? $t('workflowText.noRemainingQuantityToAssign') : undefined">
                        <el-checkbox
                          :model-value="row.quote ? (!row.selectable && isDispatched(row.quote.id)) || quoteSelections[row.line.id]?.quote.id === row.quote.id : false"
                          :disabled="loading || !row.selectable"
                          :aria-label="$t('workflowText.chooseFactory', { p0: row.line.productName, p1: row.line.spec })"
                          @change="row.quote && toggleQuoteSelection(row.line, row.quote, $event === true)"
                        />
                      </span>
                    </template>
                  </el-table-column>
                  <el-table-column sortable="custom" prop="line.productName" :label="t('inquiryWorkspace.list.productDetails')" min-width="250">
                    <template #default="{row}">
                      <ComparisonSpecification :product-name="row.line.productName" :text="requirementProductDescription(row.line)" hide-name />
                      <el-button v-if="row.line.presaleReferenceJson || row.line.supplierName || Number(row.line.sourceUnitPrice) > 0" link size="small" class="presale-reference-link" @click="presalePreview=row.line">{{ $t('workflowText.viewPresalesReference') }}</el-button>
                    </template>
                  </el-table-column>
                  <el-table-column sortable="custom" prop="line.requiredQty" :label="$t('workflowText.requiredQuantity')" width="142" align="right">
                    <template #default="{row}">
                      {{ formatQtyTwo(row.line.requiredQty) }} {{ row.line.uomCode }}
                      <div v-if="Number(row.line.blockingDraftQty) > 0" class="execution-order-note">
                        <small>{{ $t('workflowText.draftCreatedFactorySelectionLocked') }}</small>
                        <router-link v-for="draft in blockingDraftOrders[row.line.id]" :key="draft.poId"
                          :to="{path:'/purchase-orders', query:{order:draft.poId, status:'DRAFT'}}">
                          {{ $t('workflowText.viewOriginalDraft') }}<span v-if="blockingDraftOrders[row.line.id]?.length > 1"> {{ draft.poNo }}</span>
                        </router-link>
                      </div>
                      <div v-else-if="!hasSelectableQuantity(row.line)" class="execution-order-note">
                        <small v-if="row.line.status === 'RECEIVED'">{{ $t('workflowText.receivedFactorySelectionLocked') }}</small>
                        <small v-else-if="Number(row.line.reservedQty) > 0">{{ $t('workflowText.quantityReservedByAnOrderPendingApproval') }}</small>
                        <small v-else>{{ $t('workflowText.orderedFactorySelectionLocked') }}</small>
                      </div>
                      <div v-else-if="hasOpenAssignment(row.line.id)" class="execution-order-note">
                        <small>{{ $t('workflowText.negotiationAlreadyAssigned') }}</small>
                      </div>
                      <div v-else-if="Number(row.line.availableQty) < Number(row.line.requiredQty)" class="execution-order-note">
                        <small>{{ $t('workflowText.availableToOrder') }} {{ formatQtyTwo(row.line.availableQty) }} {{ row.line.uomCode }}</small>
                      </div>
                    </template>
                  </el-table-column>
                  <el-table-column :label="$t('inquiryWorkspace.quotes.factoryQuote')" min-width="360">
                    <template #default="{row}">
                      <template v-if="row.quotes.length">
                        <el-select
                          class="execution-factory-select"
                          popper-class="execution-factory-popper"
                          fit-input-width
                          :model-value="row.quote?.id"
                          :placeholder="$t('workflowText.selectAFactoryQuote', { p0: row.quotes.length })"
                          :aria-label="$t('workflowText.factoryQuote', { p0: row.line.productName, p1: row.line.spec })"
                          :disabled="loading || dispatchingSelections"
                          @change="chooseFactoryQuote(row, $event)"
                        >
                          <template #label="{label}">
                            <span v-if="row.quote" :title="label" class="execution-factory-option">
                              <strong>{{ factoryQuotePrice(row.line, row.quote) }}</strong>
                              <span>{{ row.quote.supplierName }}</span>
                              <small v-if="row.quote.factoryContractNo">{{ $t('workflowText.factoryContractNo') }}{{ row.quote.factoryContractNo }}</small>
                              <small>{{ $t('workflowText.quoteFormatLabel') }}{{ quoteFormatLabel(row.quote) }}</small>
                              <time>{{ row.quote.expectedDate || $t('workflowText.deliveryDateMissing') }}</time>
                              <small v-if="row.quote.createdByName" class="execution-factory-author">{{ $t('workflowText.enteredBy') }}{{ row.quote.createdByName }}</small>
                            </span>
                          </template>
                          <el-option
                            v-for="quote in row.quotes" :key="quote.id" :value="quote.id"
                            :label="`${factoryQuotePrice(row.line, quote)} · ${quote.supplierName} · ${quote.expectedDate || $t('workflowText.deliveryDateMissing')}${quote.createdByName ? $t('workflowText.enteredByLabel', { p0: quote.createdByName }) : ''}`"
                          >
                            <span class="execution-factory-option">
                              <strong>{{ factoryQuotePrice(row.line, quote) }}</strong>
                              <span :title="quote.supplierName">{{ quote.supplierName }}</span>
                              <el-button link type="primary" size="small" @mousedown.prevent @click.stop="quotePreview = { line: row.line, quote }">{{ $t('managerReport.view') }}</el-button>
                            </span>
                            <div class="factory-option-details">
                              <div v-if="quote.factoryContractNo">{{ $t('workflowText.factoryContractNo') }}{{ quote.factoryContractNo }}</div>
                              <div>{{ $t('workflowText.quoteFormatLabel') }}{{ quoteFormatLabel(quote) }}</div>
                              <div v-if="quote.specificationRemark">{{ $t('workflowText.factoryLineNotes') }}{{ quote.specificationRemark }}</div>
                              <div v-if="quote.remark">{{ $t('workflowText.quotationNotes') }}{{ quote.remark }}</div>
                              <div>{{ $t('workflowText.deliveryDate') }}{{ quote.expectedDate || $t('shipping.unfilledTerm') }}</div>
                              <div>{{ $t('workflowText.paymentTerms') }}{{ quote.paymentTerms || $t('shipping.unfilledTerm') }}</div>
                            </div>
                          </el-option>
                        </el-select>
                      </template>
                      <el-tag v-else-if="canQuoteRequirement(row.line)" size="small" type="info" effect="plain">{{ canAssign ? $t('inquiryWorkspace.statuses.waiting') : $t('workflowText.noQuoteFromMe') }}</el-tag>
                      <span v-else>—</span>
                    </template>
                  </el-table-column>
                  <el-table-column :label="$t('dailyPrice.actions')" width="104" align="center">
                    <template #default="{row}">
                      <el-dropdown v-if="row.quote" trigger="click" @command="handleFactoryQuoteAction($event,row)">
                        <el-button link type="primary" size="small">{{ $t('partyDocuments.more') }} <span aria-hidden="true" class="execution-menu-arrow">▾</span></el-button>
                        <template #dropdown>
                          <el-dropdown-menu>
                            <el-dropdown-item command="view">{{ $t('managerReport.view') }}</el-dropdown-item>
                            <el-dropdown-item v-if="canOrder && canQuoteRequirement(row.line) && (canManageQuotes || auth.owns(row.quote.createdById))" command="edit">{{ $t('common.edit') }}</el-dropdown-item>
                            <el-dropdown-item v-if="canOrder && (canManageQuotes || auth.owns(row.quote.createdById))" command="delete">{{ $t('dailyPrice.delete') }}</el-dropdown-item>
                          </el-dropdown-menu>
                        </template>
                      </el-dropdown>
                      <span v-else>—</span>
                    </template>
                  </el-table-column>
                  <template #empty>{{ $t('workflowText.noAvailableFactoryQuotes') }}</template>
                </el-table>
                <section v-else class="assignment-workspace" v-loading="loading">
                  <section v-if="detailRows.length" class="negotiation-terms">
                    <header>
                      <strong>{{ $t('shipping.negDetails') }}</strong>
                      <span v-if="activeNegotiationTask" class="negotiation-current-spec" aria-live="polite">
                        {{ activeNegotiationTask.productName }}<template v-if="activeNegotiationTask.specification"> · {{ activeNegotiationTask.specification }}</template>
                      </span>
                      <span v-else-if="!negotiationRows.length && draftOnlyRows.length" class="negotiation-current-spec">{{ draftOnlyRows[0].line.productName }} · {{ draftOnlyRows[0].line.spec }}</span>
                      <span v-else class="negotiation-start-hint">{{ $t('shipping.pickNegotiationSpec') }}</span>
                    </header>
                    <el-form v-if="negotiation && negotiationForm" class="assignment-fields" label-position="top" size="small" @submit.prevent>
                      <el-form-item :label="$t('inquiryWorkspace.quotes.deliveryDate')" required>
                        <el-date-picker v-model="negotiationForm.date" :disabled="assignmentBusy" value-format="YYYY-MM-DD" />
                      </el-form-item>
                      <el-form-item :label="$t('inquiryWorkspace.offer.paymentTerms')" required>
                        <el-autocomplete v-model="negotiationForm.terms" :disabled="assignmentBusy" :fetch-suggestions="suggestPaymentTerms" :debounce="0" />
                      </el-form-item>
                      <el-form-item :label="$t('shipping.negRemark')">
                        <el-input v-model="negotiationForm.remark" :placeholder="$t('workflowText.enterAgreedTermsForThisSpecification')" :disabled="assignmentBusy" type="textarea" :autosize="{minRows:1,maxRows:4}" />
                      </el-form-item>
                      <div class="negotiation-attachments">
                        <template v-if="negotiation.files?.length">
                          <span class="negotiation-files-label">{{ $t('workflowText.negotiationAttachments') }}</span>
                          <ul class="negotiation-file-list" :aria-label="$t('workflowText.attachmentsForThisSpecification')">
                            <li v-for="file in negotiation.files" :key="file.id">
                              <el-button link size="small" :aria-label="$t('workflowText.download', { p0: file.fileName })" @click="downloadNegotiationFile(file.id)">
                                {{ file.fileName }}
                              </el-button>
                            </li>
                          </ul>
                        </template>
                        <label class="negotiation-upload" :class="{ 'negotiation-upload-disabled': assignmentBusy }">
                          <Paperclip class="negotiation-upload-icon" aria-hidden="true" />
                          <span>{{ $t('workflowText.uploadNegotiationFiles') }}</span>
                          <input type="file" multiple :disabled="assignmentBusy" @change="uploadNegotiationFiles" />
                        </label>
                      </div>
                    </el-form>
                  </section>
                  <h3 v-if="negotiationRows.length || draftOnlyRows.length" class="negotiation-detail-heading">{{ $t('shipping.negotiationLines') }}</h3>
                  <div v-if="canAssign && cancellableNegotiationRows.length" class="quote-selection-toolbar">
                    <el-button size="small" type="danger" plain :disabled="loading || assignmentBusy || !selectedCancellations.length"
                      @click="cancelAssignments(selectedCancellations)">{{ $t('workflowText.cancelSelectedAssignments') }}{{ selectedCancellations.length }}）</el-button>
                  </div>
                  <el-table
                    v-if="detailRows.length" :data="detailRowsSort.rows(detailRows, { productName: row => 'draft' in row ? row.line.productName : row.task.productName, quantity: row => 'draft' in row ? row.draft.qty : row.task.quantity, supplierName: row => 'draft' in row ? row.draft.supplierName : row.task.supplierName })" @sort-change="detailRowsSort.change" row-key="key"
                    :row-class-name="negotiationRowClass"
                    @row-click="selectNegotiationRow"
                    size="small" class="execution-quote-grid negotiation-table"
                  >
                    <el-table-column v-if="canAssign && cancellableNegotiationRows.length" :label="$t('customerArchive.selectColumn')" width="58" align="center">
                      <template #header>
                        <el-checkbox
                          :model-value="cancellableNegotiationRows.length > 0 && selectedCancellations.length === cancellableNegotiationRows.length"
                          :indeterminate="selectedCancellations.length > 0 && selectedCancellations.length < cancellableNegotiationRows.length"
                          :disabled="loading || assignmentBusy || !cancellableNegotiationRows.length"
                          :aria-label="$t('workflowText.selectAllCancellableNegotiations')"
                          @change="checkedCancellationIds = $event === true ? cancellableNegotiationRows.map(task => task.id) : []"
                        />
                      </template>
                      <template #default="{row}">
                        <el-checkbox v-if="row.draft" disabled :aria-label="$t('workflowText.purchaseDraftExists')" />
                        <span v-else @click.stop :title="hasOrder(row.task) ? $t('workflowText.draftOrOrderAlreadyCreated') : undefined">
                          <el-checkbox
                            :model-value="!hasOrder(row.task) && checkedCancellationIds.includes(row.task.id)"
                            :disabled="loading || assignmentBusy || hasOrder(row.task)"
                            :aria-label="$t('workflowText.selectAssignmentToCancel', { p0: row.task.productName, p1: row.task.specification })"
                            @change="toggleCancellation(row.task.id, $event === true)"
                          />
                        </span>
                      </template>
                    </el-table-column>
                    <el-table-column sortable="custom" prop="productName" :label="$t('workflowText.productSpecifications')" min-width="185">
                      <template #default="{row}">
                        <button v-if="row.draft" type="button" class="negotiation-product" @click.stop="openBatchDraft(row.draft)">{{ row.line.productName }}</button>
                        <button v-else type="button" class="negotiation-product" :disabled="assignmentBusy" :aria-pressed="row.task.id === activeNegotiationId" @click.stop="openNegotiation(row.task)">
                          {{ row.task.productName }}
                        </button>
                        <div v-if="row.draft ? row.line.spec : row.task.specification" class="sub">{{ row.draft ? row.line.spec : row.task.specification }}</div>
                        <div v-if="row.task?.factoryContractNo" class="quote-spec-note">{{ $t('workflowText.factoryContractNo') }}{{ row.task.factoryContractNo }}</div>
                        <div v-if="row.draft?.specificationRemark || row.task?.specificationRemark" class="quote-spec-note">{{ $t('workflowText.factoryLineNotes') }}{{ row.draft?.specificationRemark || row.task?.specificationRemark }}</div>
                      </template>
                    </el-table-column>
                    <el-table-column sortable="custom" prop="quantity" :label="$t('inquiryWorkspace.list.quantityUnit')" width="98" align="right">
                      <template #default="{row}">{{ formatQtyTwo(row.draft ? row.draft.qty : row.task.quantity) }} {{ row.draft ? row.line.uomCode : row.task.uomCode }}</template>
                    </el-table-column>
                    <el-table-column sortable="custom" prop="supplierName" :label="$t('workflowText.factoryOwner')" min-width="116">
                      <template #default="{row}">
                        {{ row.draft ? row.draft.supplierName : row.task.supplierName }}<small class="assignment-author">{{ row.draft ? row.draft.buyerName : row.task.buyerName }}</small>
                        <div v-if="!row.draft && row.tasks.length > 1" @click.stop>
                          <el-dropdown trigger="click" @command="(id: string) => selectNegotiationTask(row.requirementId, id)">
                            <el-button link type="info" size="small" :disabled="assignmentBusy">{{ $t('workflowText.switchTask') }}{{ row.tasks.length }}） <span aria-hidden="true">▾</span></el-button>
                            <template #dropdown>
                              <el-dropdown-menu>
                                <el-dropdown-item v-for="task in row.tasks" :key="task.id" :command="task.id">
                                  {{ task.supplierName }} · {{ task.buyerName }} · #{{ task.id }}
                                </el-dropdown-item>
                              </el-dropdown-menu>
                            </template>
                          </el-dropdown>
                        </div>
                      </template>
                    </el-table-column>
                    <el-table-column :label="$t('shipping.negInstruction')" min-width="136">
                      <template #default="{row}"><div class="negotiation-instructions">{{ row.task?.instructions || '—' }}</div></template>
                    </el-table-column>
                    <el-table-column :label="$t('workflowText.originalFactoryQuote')" width="108" align="right">
                      <template #default="{row}">
                        <template v-if="row.referenceQuote">{{ row.referenceQuote.currency }} {{ formatMoney(row.referenceQuote.unitPrice) }}<small class="assignment-author">{{ $t('workflowText.factorySelectionQuote') }}</small></template>
                        <template v-else>{{ row.task?.initialPrice ? `${row.task.currency} ${formatMoney(row.task.initialPrice)}` : '—' }}</template>
                      </template>
                    </el-table-column>
                    <el-table-column :label="$t('workflowText.negotiatedPrice')" width="140">
                      <template #default="{row}">
                        <span v-if="row.draft">{{ row.draft.unitPrice ? row.draft.currency + ' ' + formatMoney(row.draft.unitPrice) : '—' }}<small v-if="row.draft.unitPrice" class="assignment-author">{{ $t('workflowText.draftUnitPrice') }}</small></span>
                        <el-input
                          v-else-if="negotiationEdits[row.task.id]" v-model="negotiationEdits[row.task.id].price"
                          :disabled="assignmentBusy" size="small" inputmode="decimal"
                          :aria-label="$t('workflowText.negotiatedPriceLabel', { p0: row.task.productName, p1: row.task.specification })"
                          @focus="openNegotiation(row.task)"
                          @blur="normalizeNegotiationPrice(row.task.id)"
                        ><template #prepend>{{ row.task.currency }}</template></el-input>
                        <span v-else>{{ row.task.negotiatedPrice ? `${row.task.currency} ${formatMoney(row.task.negotiatedPrice)}` : '—' }}</span>
                      </template>
                    </el-table-column>
                  </el-table>
                  <div v-if="batchDrafts.length > 1" class="assignment-empty">
                    <strong>{{ $t('workflowText.purchaseDraftExists') }}</strong>
                    <router-link v-for="draft in batchDrafts" :key="draft.poId"
                      :to="{path:'/purchase-orders', query:{order:draft.poId, status:draft.status}}">
                      {{ draft.poNo || $t('workflowText.viewOriginalDraft') }} →
                    </router-link>
                  </div>
                  <div v-if="!negotiationRows.length && !loading && (batchCanSelect || !batchDrafts.length)" class="assignment-empty">
                    <span>{{ batchCanSelect ? $t('workflowText.tasksAppearAfterManagementSelectsFactoriesAnd') : $t('workflowText.noNegotiationsOrUnallocatedQuantity') }}</span>
                    <el-button v-if="canAssign && batchCanSelect" link type="primary" @click="replaceInquiryStep('quotes')">{{ $t('workflowText.goToFactorySelection') }}</el-button>
                  </div>
                  <footer v-if="draftBatchRows.length || negotiation || activeOrderAction || batchDrafts.length" class="negotiation-editor-actions">
                    <div class="negotiation-footer-buttons">
                      <el-button v-if="activeNegotiationTask && activeOrderAction" size="small" type="primary" @click="openAssignmentOrder(activeNegotiationTask)">{{ activeOrderAction }}</el-button>
                      <el-button v-if="batchDrafts.length === 1 && (!activeOrderAction || activeNegotiationTask?.poId !== batchDrafts[0].poId)" size="small" type="primary" @click="openBatchDraft(batchDrafts[0])">{{ $t('workflowText.openDraft') }}</el-button>
                      <el-dropdown v-if="batchDrafts.length > 1 && !activeOrderAction" trigger="click" @command="openBatchDraft">
                        <el-button size="small" type="primary">{{ $t('workflowText.openDraftLabel') }}</el-button>
                        <template #dropdown><el-dropdown-menu>
                          <el-dropdown-item v-for="draft in batchDrafts" :key="draft.poId" :command="draft">{{ draft.poNo }}</el-dropdown-item>
                        </el-dropdown-menu></template>
                      </el-dropdown>
                      <el-button v-if="negotiation" size="small" :disabled="assignmentBusy" @click="saveNegotiation">{{ $t('workflowText.saveNegotiation') }}</el-button>
                      <el-button v-if="draftBatchRows.length" size="small" type="primary" :disabled="loading || assignmentBusy" @click="openExecutionDraftBatch">{{ $t('workflowText.generatePurchaseDrafts') }}{{ draftBatchRows.length }} {{ $t('workflowText.itemsLabel') }}</el-button>
                    </div>
                  </footer>
                </section>
              </template>
            </el-tab-pane>
          </el-tabs>
        </div>
      </el-card>
    </template>
    <el-card v-else shadow="never" v-loading="loading"><el-empty :description="$t('workflowText.orderInquiryNotFound')"><el-button @click="backToBatchList">{{ $t('inquiryWorkspace.detail.back') }}</el-button></el-empty></el-card>

    <el-dialog
      v-model="selectionReviewOpen" :title="$t('workflowText.confirmFactorySelectionAndAssignNegotiations')" width="min(980px, 94vw)"
      @open="checkAssignmentRecipients"
      :close-on-click-modal="false" :close-on-press-escape="!dispatchingSelections" :show-close="!dispatchingSelections"
    >
      <p class="selection-review-hint">{{ $t('workflowText.eachOriginalQuoteAuthorWillNegotiateAnd') }}</p>
      <el-alert v-if="recipientCheckFailed" :title="t('todoReception.recipientCheckFailed')" type="warning" :closable="false" />
      <el-table :data="pendingSelectionsSort.rows(pendingSelections)" @sort-change="pendingSelectionsSort.change" row-key="line.id" size="small" border max-height="440" class="execution-quote-grid">
        <el-table-column sortable="custom" prop="line.productName" :label="$t('workflowText.productSpecifications')" min-width="190">
          <template #default="{row}">
            <ComparisonSpecification :product-name="row.line.productName" :text="requirementProductDescription(row.line)" hide-name />
            <small v-if="row.error" class="selection-error" role="alert">{{ row.error }}</small>
          </template>
        </el-table-column>
        <el-table-column sortable="custom" prop="quote.supplierName" :label="$t('inquiryWorkspace.quotes.factory')" min-width="105" />
        <el-table-column sortable="custom" prop="quote.createdByName" :label="$t('workflowText.assignedBuyer')" min-width="135">
          <template #default="{ row }">
            {{ row.quote.createdByName }}
            <small v-if="approvalOnlyRecipients[row.quote.createdById]" class="selection-error">{{ t('todoReception.recipientApprovalsOnly') }}</small>
          </template>
        </el-table-column>
        <el-table-column :label="$t('shipping.dispatchRequirement')" min-width="220">
          <template #default="{row}">
            <el-input
              v-model="row.instructions" size="small"
              :disabled="dispatchingSelections" :aria-label="$t('workflowText.specialRequirement', { p0: row.line.productName, p1: row.line.spec })"
              :placeholder="$t('workflowText.eGTargetPriceOrLeadTime')"
            />
          </template>
        </el-table-column>
      </el-table>
      <template #footer>
        <el-button :disabled="dispatchingSelections" @click="selectionReviewOpen = false">{{ $t('shipping.backToChecks') }}</el-button>
        <el-button type="primary" :loading="dispatchingSelections" :disabled="!pendingSelections.length || checkingRecipients" @click="dispatchSelections">
          {{ $t('workflowText.confirmAssignment') }} {{ pendingSelections.length }} {{ $t('todos.items') }}
        </el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="draftBatchOpen" :title="$t('workflowText.generatePurchaseDraftsInBulk')" width="min(1360px, 96vw)" top="5vh" destroy-on-close
      :close-on-click-modal="!assignmentBusy" :close-on-press-escape="!assignmentBusy" :show-close="!assignmentBusy">
      <template v-if="!draftBatchPreview">
        <el-form class="draft-batch-common" label-position="top" size="small">
          <el-form-item :label="$t('workflowText.deliveryDateForBlankFields')">
            <el-date-picker v-model="draftBatchDate" value-format="YYYY-MM-DD" :aria-label="$t('workflowText.commonDeliveryDate')" :disabled="assignmentBusy"/>
          </el-form-item>
          <el-form-item :label="$t('workflowText.paymentTermsForBlankFields')">
            <el-autocomplete v-model="draftBatchTerms" :fetch-suggestions="suggestPaymentTerms" :debounce="0" :disabled="assignmentBusy" :aria-label="$t('workflowText.commonPaymentTerms')"/>
          </el-form-item>
        </el-form>
        <p class="draft-batch-summary">{{ $t('workflowText.processing') }} {{ draftBatchRows.length }} {{ $t('workflowText.eligibleSpecifications') }}</p>
        <el-table :data="draftBatchRowsSort.rows(draftBatchRows)" @sort-change="draftBatchRowsSort.change" max-height="55vh" row-key="task.id" size="small" class="draft-batch-table">
          <el-table-column sortable="custom" prop="task.productName" :label="$t('workflowText.productSpecifications')" min-width="230">
            <template #default="{row}">
              <ComparisonSpecification :product-name="row.task.productName" :text="row.task.specification || row.task.productName"/>
              <div v-if="row.task.specificationRemark" class="quote-spec-note">{{ $t('workflowText.factoryLineNotes') }}{{ row.task.specificationRemark }}</div>
            </template>
          </el-table-column>
          <el-table-column sortable="custom" prop="task.buyerName" :label="$t('workflowText.assignedBuyer')" width="108"/>
          <el-table-column sortable="custom" prop="task.supplierName" :label="$t('inquiryWorkspace.quotes.factory')" min-width="105"/>
          <el-table-column :label="$t('workflowText.negotiatedPrice')" width="135">
            <template #default="{row}"><el-input v-model="row.form.price" size="small" inputmode="decimal" :aria-label="$t('workflowText.negotiatedPrice')" :disabled="assignmentBusy"><template #prepend>{{row.task.currency}}</template></el-input></template>
          </el-table-column>
          <el-table-column :label="$t('inquiryWorkspace.quotes.deliveryDate')" width="148">
            <template #default="{row}"><el-date-picker v-model="row.form.date" size="small" value-format="YYYY-MM-DD" :placeholder="draftBatchDate || $t('workflowText.selectDate')" :disabled="assignmentBusy" :aria-label="$t('workflowText.lineDeliveryDate')"/></template>
          </el-table-column>
          <el-table-column :label="$t('inquiryWorkspace.offer.paymentTerms')" min-width="135">
            <template #default="{row}"><el-input v-model="row.form.terms" size="small" :placeholder="draftBatchTerms || $t('workflowText.enterPaymentTerms')" :disabled="assignmentBusy" :aria-label="$t('workflowText.linePaymentTerms')"/></template>
          </el-table-column>
          <el-table-column :label="$t('workflowText.negotiationNotesOptional')" min-width="200">
            <template #default="{row}">
              <el-input v-model="row.form.remark" type="textarea" :autosize="{minRows:1,maxRows:3}"
                resize="none" :placeholder="$t('workflowText.enterAgreedTermsForThisSpecification')" :disabled="assignmentBusy"
                :aria-label="$t('workflowText.negotiationNotesLabel', { p0: row.task.productName, p1: row.task.specification })" />
            </template>
          </el-table-column>
        </el-table>
      </template>
      <template v-else>
        <p class="draft-batch-summary">{{draftBatchCreated ? $t('workflowText.created') : $t('workflowText.toCreate')}} {{draftBatchPreview.draftGroups.length}} {{ $t('workflowText.purchaseDrafts') }}</p>
        <div class="draft-batch-groups">
          <section v-for="(group,index) in draftBatchPreview.draftGroups" :key="index" class="draft-batch-group">
            <header>
              <strong>{{group.buyerName}} · {{group.supplierName}}</strong>
              <span>{{group.currency}} · {{group.expectedDate}} · {{group.paymentTerms}}</span>
              <el-button v-if="canReadOrder && auth.owns(group.buyerId) && Number(group.orderId)>0" link type="primary" @click="router.push({path:'/purchase-orders',query:{status:'DRAFT',order:group.orderId}})">{{ $t('workflowText.openDraft') }}</el-button>
            </header>
            <el-table :data="lineSort.rows(group.lines)" @sort-change="lineSort.change" row-key="assignmentId" size="small">
              <el-table-column sortable="custom" prop="productName" :label="$t('workflowText.productSpecifications')" min-width="280">
                <template #default="{row}"><ComparisonSpecification :product-name="row.productName" :text="row.specification || row.productName"/></template>
              </el-table-column>
              <el-table-column sortable="custom" prop="quantity" :label="$t('inquiryWorkspace.list.quantityUnit')" width="140" align="right">
                <template #default="{row}">{{formatCompactDecimal(row.quantity)}} {{row.uomCode}}</template>
              </el-table-column>
              <el-table-column sortable="custom" prop="negotiatedPrice" :label="$t('workflowText.negotiatedPrice')" width="140" align="right">
                <template #default="{row}">{{group.currency}} {{formatCompactDecimal(row.negotiatedPrice)}}</template>
              </el-table-column>
            </el-table>
          </section>
        </div>
      </template>
      <template #footer>
        <el-button :disabled="assignmentBusy" @click="draftBatchOpen=false">{{draftBatchCreated ? $t('inquiryWorkspace.offer.closeSpecification') : $t('masterDelete.close')}}</el-button>
        <el-button v-if="draftBatchPreview && !draftBatchCreated" :disabled="assignmentBusy" @click="draftBatchPreview=null">{{ $t('common.backToEdit') }}</el-button>
        <span v-if="!draftBatchPreview" class="draft-batch-preview-action"
          :title="draftBatchIncomplete ? $t('workflowText.enterAValidNegotiatedPriceDeliveryDate') : undefined">
          <el-button type="primary" :loading="assignmentBusy" :disabled="!draftBatchRows.length || draftBatchIncomplete" @click="previewExecutionDraftBatch">{{ $t('workflowText.previewDrafts') }}</el-button>
        </span>
        <el-button v-else-if="!draftBatchCreated" type="primary" :loading="assignmentBusy" @click="confirmExecutionDraftBatch">{{ $t('shipping.confirmNegotiatedDrafts') }}</el-button>
      </template>
    </el-dialog>

    <el-dialog :model-value="!!executionRFQExport" :title="$t('workflowText.exportFactoryInquiryToExcel')" width="min(1120px,94vw)" destroy-on-close @close="executionRFQExport=null">
      <template v-if="executionRFQExport">
        <div class="rfq-export-toolbar">
          <p class="rfq-export-hint">
            <strong>{{ $t('workflowText.exporting') }} {{ executionRFQExport.rows.length }} {{ $t('workflowText.purchaseSpecifications') }}</strong>
            <span v-if="executionRFQExport.omittedCount"> {{ $t('workflowText.plusLabel') }} {{ executionRFQExport.omittedCount }} {{ $t('workflowText.linesWithZeroDemand') }}</span>
          </p>
          <div v-if="executionRFQOptionalColumns.some(column => !executionRFQExport?.columns[column.key])" class="rfq-export-add-fields">
            <template v-for="column in executionRFQOptionalColumns" :key="column.key">
              <el-button v-if="!executionRFQExport.columns[column.key]" size="small" plain @click="addExecutionRFQColumn(column.key)">{{column.addLabel}}</el-button>
            </template>
          </div>
        </div>
        <el-table :data="exportPreviewSort.rows(executionRFQExport.rows)" @sort-change="exportPreviewSort.change" row-key="line.requirement_id" max-height="55vh" size="small" class="rfq-export-table">
          <el-table-column sortable="custom" prop="line.product" :label="$t('workflowText.productName')" width="180">
            <template #default="{row}"><el-input v-model="row.line.product_name" :aria-label="$t('workflowText.productName')" :placeholder="$t('workflowText.enterProductNameLabel')" type="textarea" resize="none" :autosize="{minRows:1,maxRows:4}"/></template>
          </el-table-column>
          <el-table-column sortable="custom" prop="line.material" v-if="executionRFQExport.columns.material_standard" :label="$t('procurementIntakes.material')" width="150">
            <template #default="{row}"><el-input v-model="row.line.material_standard" :aria-label="$t('procurementIntakes.material')" placeholder="—" type="textarea" resize="none" :autosize="{minRows:1,maxRows:4}"/></template>
          </el-table-column>
          <el-table-column sortable="custom" prop="line.specification" v-if="executionRFQExport.columns.specification" :label="$t('quality.sourceSpec')" min-width="235">
            <template #default="{row}"><el-input v-model="row.line.specification" :aria-label="$t('quality.sourceSpec')" placeholder="—" type="textarea" resize="none" :autosize="{minRows:1,maxRows:6}"/></template>
          </el-table-column>
          <el-table-column sortable="custom" prop="line.required" :label="$t('workflowText.requiredQuantity')" width="108" align="right">
            <template #default="{row}"><span class="rfq-export-qty">{{formatCompactDecimal(row.line.required_qty)}}</span></template>
          </el-table-column>
          <el-table-column sortable="custom" prop="unit" v-if="executionRFQExport.hasUnit" :label="$t('contractRepair.unit')" width="84">
            <template #default="{row}"><span class="rfq-export-unit">{{row.unit}}</span></template>
          </el-table-column>
          <el-table-column sortable="custom" prop="line.technical" v-if="executionRFQExport.columns.technical_requirements" :label="$t('customerArchive.remark')" min-width="235">
            <template #default="{row}">
              <el-input v-model="row.line.technical_requirements" :aria-label="$t('customerArchive.remark')" placeholder="—" type="textarea" resize="none" :autosize="{minRows:1,maxRows:6}"/>
              <details v-if="row.sourceRemark" class="rfq-export-source-note">
                <summary>{{ $t('workflowText.viewContractLineNotes') }}</summary>
                <p>{{row.sourceRemark}}</p>
              </details>
            </template>
          </el-table-column>
        </el-table>
      </template>
      <template #footer>
        <el-button @click="executionRFQExport=null">{{ $t('masterDelete.close') }}</el-button>
        <el-button type="primary" :loading="exportingExecutionRFQ" @click="downloadExecutionRFQ">{{ $t('orders.downloadExcel') }}</el-button>
      </template>
    </el-dialog>

    <el-dialog :model-value="!!presalePreview" :title="$t('shipping.inquiryReference')" width="min(850px,94vw)" destroy-on-close @close="presalePreview=null">
      <template v-if="presalePreview">
        <ComparisonSpecification :product-name="presalePreview.productName" :text="requirementProductDescription(presalePreview)" hide-name />
        <PresaleReference v-if="presalePreview.presaleReferenceJson" :json="presalePreview.presaleReferenceJson" show-specification-remarks />
        <div v-else class="presale-reference">
          <span>{{ $t('workflowText.presalesSupplier') }}</span><strong>{{ presalePreview.supplierName || $t('workflowText.noPresalesSupplier') }}</strong>
          <span>{{ displaySourcePrice(presalePreview) }}</span><span>{{ presalePreview.sourcePaymentTerms || $t('workflowText.paymentTermsMissing') }}</span>
        </div>
      </template>
      <template #footer><el-button @click="presalePreview=null">{{ $t('inquiryWorkspace.offer.closeSpecification') }}</el-button></template>
    </el-dialog>

    <el-dialog :model-value="!!quotePreview" :title="$t('workflowText.factoryQuoteDetails')" width="min(760px,94vw)" @close="quotePreview=null">
      <template v-if="quotePreview">
        <el-descriptions :column="2" border class="quote-preview-details">
          <el-descriptions-item :label="t('inquiryWorkspace.list.productDetails')" :span="2"><ComparisonSpecification :product-name="quotePreview.line.productName" :text="requirementProductDescription(quotePreview.line)" hide-name/></el-descriptions-item>
          <el-descriptions-item :label="$t('workflowText.requiredQuantity')">{{ formatQtyTwo(quotePreview.line.requiredQty) }} {{ quotePreview.line.uomCode }}</el-descriptions-item>
          <el-descriptions-item :label="$t('workflowText.quotingFactory')">{{ quotePreview.quote?.supplierName || $t('workflowText.awaitingQuote') }}</el-descriptions-item>
          <el-descriptions-item :label="$t('inquiryWorkspace.quotes.quotedUnitPrice')" :span="2">{{ quotePreview.quote ? `${quotePreview.quote.currency} ${formatMoney(quotePreview.quote.unitPrice)} / ${quotePreview.line.uomCode}` : '—' }}</el-descriptions-item>
          <el-descriptions-item :label="$t('inquiryWorkspace.offer.delivery')">{{ quotePreview.quote?.expectedDate || '—' }}</el-descriptions-item>
          <el-descriptions-item :label="$t('inquiryWorkspace.offer.validUntil')">{{ quotePreview.quote?.validUntil || '—' }}</el-descriptions-item>
          <el-descriptions-item :label="$t('inquiryWorkspace.offer.paymentTerms')" :span="2">{{ quotePreview.quote?.paymentTerms || '—' }}</el-descriptions-item>
          <el-descriptions-item v-if="quotePreview.quote?.factoryContractNo" :label="$t('workflowText.factoryContractNoLabel')">{{ quotePreview.quote.factoryContractNo }}</el-descriptions-item>
          <el-descriptions-item :label="$t('workflowText.factoryLineNotesLabel')" :span="2"><span class="quote-spec-note">{{ quotePreview.quote?.specificationRemark || '—' }}</span></el-descriptions-item>
          <el-descriptions-item :label="$t('workflowText.quotationNotesLabel')" :span="2">{{ quotePreview.quote?.remark || '—' }}</el-descriptions-item>
          <el-descriptions-item :label="$t('workflowText.selectedBy')">{{ quotePreview.quote?.selectedByName || '—' }}</el-descriptions-item>
          <el-descriptions-item :label="$t('workflowText.presalesSupplier')">{{ quotePreview.line.supplierName || '—' }}</el-descriptions-item>
          <el-descriptions-item :label="$t('workflowText.presalesPrice')">{{ displaySourcePrice(quotePreview.line) }}</el-descriptions-item>
          <el-descriptions-item :label="$t('workflowText.presalesPaymentTerms')" :span="2">{{ quotePreview.line.sourcePaymentTerms || '—' }}</el-descriptions-item>
        </el-descriptions>
      </template>
      <template #footer><el-button v-if="canOrder && quotePreview?.quote" type="danger" plain @click="deletePreviewQuote">{{ $t('workflowText.deleteQuote') }}</el-button><el-button @click="quotePreview=null">{{ $t('inquiryWorkspace.offer.closeSpecification') }}</el-button></template>
    </el-dialog>

    <el-dialog v-model="quoteOpen" :title="$t('workflowText.editFactoryQuote', { p0: quoteLine?.productName || '' })" width="620px" destroy-on-close>
      <el-form label-width="110px">
        <el-form-item :label="$t('inquiryWorkspace.quotes.factory')" required><el-select v-model="quoteForm.supplierId" filterable allow-create default-first-option clearable :placeholder="$t('workflowText.enterANewFactoryOrSelectAn')" style="width:100%"><el-option v-for="supplier in suppliers" :key="supplier.id" :value="Number(supplier.id)" :label="`${supplier.code} · ${supplier.name}`" /></el-select><SupplierNameCheck v-if="typeof quoteForm.supplierId==='string' && auth.can('masterdata:supplier:read')" :name="quoteForm.supplierId" selecting @choose="item => { quoteForm.supplierId=Number(item.id); rememberSupplier(item) }"/></el-form-item>
        <el-form-item :label="$t('workflowText.factoryContractNoOptional')"><el-input v-model="quoteForm.factoryContractNo" clearable /></el-form-item>
        <el-form-item v-if="quoteEditing" :label="$t('workflowText.quoteFormat')">{{ quoteFormatLabel(quoteEditing) }}</el-form-item>
        <el-form-item :label="$t('sourcingDetail.quotation')" required><div class="price-row"><el-select :disabled="!!quoteEditing?.quoteCategory" v-model="quoteForm.currency" filterable allow-create default-first-option @change="quoteForm.currency=String(quoteForm.currency).trim().toUpperCase()"><el-option v-for="currency in currencyOptions" :key="currency" :value="currency" /></el-select><el-input v-model="quoteForm.unitPrice" :placeholder="$t('inquiryWorkspace.quotes.bulkFillRate')" /></div></el-form-item>
        <el-form-item :label="$t('workflowText.expectedDeliveryDate')"><el-date-picker v-model="quoteForm.expectedDate" value-format="YYYY-MM-DD" clearable /></el-form-item>
        <el-form-item :label="$t('inquiryWorkspace.offer.paymentTerms')" required><el-autocomplete v-model="quoteForm.paymentTerms" :fetch-suggestions="suggestPaymentTerms" :debounce="0" clearable :placeholder="$t('workflowText.enterCustomTermsOrSelectStandardPayment')" style="width:100%"/></el-form-item>
        <el-form-item :label="$t('inquiryWorkspace.quotes.validUntil')"><el-date-picker v-model="quoteForm.validUntil" value-format="YYYY-MM-DD" clearable /></el-form-item>
        <el-form-item :label="$t('workflowText.factoryLineNotesOptional')"><el-input v-model="quoteForm.specificationRemark" type="textarea" :autosize="{minRows:1}" /></el-form-item>
        <el-form-item :label="$t('workflowText.quotationNotesLabel')">
          <div class="quote-supplement">
            <el-button link type="primary" :aria-expanded="quoteSupplementOpen" @click="quoteSupplementOpen = !quoteSupplementOpen">
              {{ quoteSupplementOpen ? $t('workflowText.hideNotes') : quoteForm.remark.trim() ? $t('workflowText.viewOrEditNotes') : $t('workflowText.addNotesOptional') }}
            </el-button>
            <el-input
              v-if="quoteSupplementOpen" v-model="quoteForm.remark" type="textarea" :rows="2"
              :aria-label="$t('workflowText.quotationNotesLabel')" :placeholder="$t('workflowText.enterTermsForAllLinesOfThis')"
            />
          </div>
        </el-form-item>
      </el-form>
      <template #footer><el-button @click="quoteOpen=false">{{ $t('masterDelete.close') }}</el-button><el-button type="primary" :loading="savingQuote" @click="saveQuote">{{ $t('shipping.saveQuote') }}</el-button></template>
    </el-dialog>

    <el-drawer v-model="detailOpen" :title="detail?.productName" size="620px">
      <el-descriptions :column="2" border size="small" class="desc">
        <el-descriptions-item v-if="detail" :label="t('inquiryWorkspace.list.productDetails')" :span="2"><ComparisonSpecification :product-name="detail.productName" :text="requirementProductDescription(detail)" hide-name/></el-descriptions-item>
        <el-descriptions-item :label="t('requirements.source')">
          <el-tag size="small" :type="detail?.source === 'MANUAL' ? 'info' : 'primary'" effect="plain">
            {{ detail?.source === 'MANUAL' ? t('requirements.manual') : t('requirements.fromContract') }}
          </el-tag>
        </el-descriptions-item>
        <el-descriptions-item :label="t('common.status')">
          {{ detail ? t(`requirements.statuses.${detail.status}`) : '' }}
        </el-descriptions-item>
        <el-descriptions-item v-if="detail?.source !== 'MANUAL'" :label="t('requirements.fromContract')">
          {{ detail?.contractNo }} · {{ detail?.customerName }}
          <template v-if="detail?.ownerName"> · {{ detail.ownerName }}</template>
        </el-descriptions-item>
        <el-descriptions-item :label="t('requirements.requiredDate')">
          {{ detail?.requiredDate || '—' }}
        </el-descriptions-item>
        <el-descriptions-item :label="t('requirements.qty')">
          {{ trimQty(detail?.requiredQty ?? '') }} {{ detail?.uomCode }}
        </el-descriptions-item>
        <el-descriptions-item :label="t('requirements.progress')">
          {{ t('requirements.ordered', { n: trimQty(detail?.orderedQty ?? '0') }) }} ·
          {{ t('requirements.arrived', { n: trimQty(detail?.receivedQty ?? '0') }) }}
        </el-descriptions-item>
        <el-descriptions-item v-if="detail?.closedReason" :label="t('requirements.reason')" :span="2">
          {{ detail?.closedReason }}
        </el-descriptions-item>
      </el-descriptions>

      <!-- The question a buyer actually has in front of an outstanding line:
           is nobody buying this, or is it already on order and merely late? -->
      <div class="side-title">{{ t('requirements.coveringOrders') }}</div>
      <el-table :data="coveringSort.rows(covering)" @sort-change="coveringSort.change" size="small">
        <el-table-column sortable="custom" prop="poNo" :label="t('requirements.poNo')" min-width="150">
          <template #default="{ row }">
            <router-link :to="`/purchase-orders?keyword=${row.poNo}`" class="doc-link">
              {{ row.poNo }}
            </router-link>
            <div class="sub">{{ row.supplierName }}</div>
          </template>
        </el-table-column>
        <el-table-column sortable="custom" prop="qty" :label="t('requirements.qty')" width="150" align="right">
          <template #default="{ row }">
            <span class="qty">{{ trimQty(row.qty) }}</span>
            <div v-if="Number(row.receivedQty) > 0" class="sub">
              {{ t('requirements.arrived', { n: trimQty(row.receivedQty) }) }}
            </div>
          </template>
        </el-table-column>
        <el-table-column sortable="custom" prop="expectedDate" :label="t('requirements.expected')" width="110">
          <template #default="{ row }">{{ row.expectedDate || '—' }}</template>
        </el-table-column>
        <el-table-column sortable="custom" prop="status" :label="t('common.status')" width="110">
          <template #default="{ row }">
            <el-tag size="small" effect="plain">{{ t(`orders.statuses.${row.status}`) }}</el-tag>
          </template>
        </el-table-column>
        <template #empty>{{ t('requirements.noOrders') }}</template>
      </el-table>
    </el-drawer>

    <el-dialog v-model="createOpen" :title="t('requirements.create')" width="520px">
      <el-alert type="info" :closable="false" show-icon class="alert">
        {{ t('requirements.createHint') }}
      </el-alert>
      <el-form label-width="90px">
        <el-form-item :label="t('requirements.product')" required>
          <el-select v-model="createForm.productId" filterable style="width: 100%">
            <el-option
              v-for="p in products"
              :key="p.id"
              :value="Number(p.id)"
              :label="`${p.code} · ${p.name}`"
            />
          </el-select>
        </el-form-item>
        <el-form-item :label="t('requirements.qty')" required>
          <el-input v-model="createForm.qty" style="width: 200px" />
        </el-form-item>
        <el-form-item :label="t('requirements.requiredDate')">
          <el-date-picker v-model="createForm.requiredDate" type="date" value-format="YYYY-MM-DD" style="width: 200px" />
        </el-form-item>
        <el-form-item :label="t('requirements.reason')">
          <el-input v-model="createForm.remark" type="textarea" :rows="2" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="createOpen = false">{{ common('cancel') }}</el-button>
        <el-button type="primary" :loading="saving" @click="submitCreate">{{ common('save') }}</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="closeOpen" :title="t('requirements.close')" width="480px">
      <el-alert type="warning" :closable="false" show-icon class="alert">
        {{ t('requirements.closeWarning') }}
      </el-alert>
      <el-form label-width="90px" class="close-form">
        <el-form-item :label="t('requirements.product')">
          <div>
            <div>{{ closing?.productName }}</div>
            <div class="sub">
              {{ closing?.contractNo }} · {{ trimQty(closing?.requiredQty ?? '') }} {{ closing?.uomCode }}
            </div>
          </div>
        </el-form-item>
        <el-form-item :label="t('requirements.reason')" required>
          <el-input v-model="closeReason" type="textarea" :rows="3" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="closeOpen = false">{{ common('cancel') }}</el-button>
        <el-button type="danger" :loading="saving" @click="confirmClose">
          {{ t('requirements.close') }}
        </el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="templateImportOpen" :title="t('requirements.importTemplate')" width="760px">
      <el-alert :title="t('requirements.templateHint')" type="info" :closable="false" show-icon class="alert" />
      <input type="file" accept=".xlsx,application/vnd.openxmlformats-officedocument.spreadsheetml.sheet" @change="selectTemplateFile" />
      <template v-if="templateGroups.length">
        <div class="side-title">{{ t('requirements.templateGroups', { n: templateGroups.length }) }}</div>
        <el-table :data="templateGroupsSort.rows(templateGroups)" @sort-change="templateGroupsSort.change" size="small" border>
          <el-table-column sortable="custom" prop="supplierName" :label="t('orders.supplier')" min-width="180" />
          <el-table-column sortable="custom" prop="currency" :label="t('requirements.currency')" width="90" />
          <el-table-column sortable="custom" prop="expectedDate" :label="t('orders.expected')" width="120" />
          <el-table-column :label="t('requirements.templateLines')" width="100"><template #default="{ row }">{{ row.lines.length }}</template></el-table-column>
          <el-table-column sortable="custom" prop="paymentTerms" :label="t('requirements.paymentTerms')" min-width="150" />
        </el-table>
      </template>
      <template #footer>
        <el-button @click="templateImportOpen = false">{{ common('cancel') }}</el-button>
        <el-button v-if="!templateGroups.length" type="primary" :disabled="!templateFile" :loading="saving" @click="previewTemplateImport">{{ t('requirements.previewTemplate') }}</el-button>
        <el-button v-else type="primary" :loading="saving" @click="confirmTemplateImport">{{ t('requirements.createTemplateOrders', { n: templateGroups.length }) }}</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import TableSortButton from '../components/TableSortButton.vue'
import { useTableSort } from '../lib/tableSort'
import { uiText } from '../i18n'
import SupplierNameCheck from '../components/masterdata/SupplierNameCheck.vue'
import ComparisonSpecification from '../components/ComparisonSpecification.vue'
import {formatProductDescription} from '../lib/productDescription'

import {suggestPaymentTerms} from "../lib/paymentTermOptions"
import PresaleReference from '../components/PresaleReference.vue'
import { computed, onMounted, onUnmounted, reactive, ref, watch } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { ArrowDown, Paperclip } from '@element-plus/icons-vue'
import { procurementQuoteCategories, procurementQuoteCategory, procurementQuoteCurrency } from '../lib/quoteClassification'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import { del, download, get, post, postDownload, quietErrors, saveBlob } from '../api'
import { onLive } from '../live'
import { useAuthStore } from '../stores/auth'
import { advanceQuotePrice, nextPriceRow } from '../lib/quotePriceNavigation'
import { purchaseBatchKey } from '../lib/requirements'
import { executionRFQExportRows } from '../lib/executionRFQExport'
import WorkflowPageHeader from '../components/WorkflowPageHeader.vue'
import ReorderableTableHeader from '../components/ReorderableTableHeader.vue'
import { useTableColumnOrder, type TableColumnDefinition } from '../composables/useTableColumnOrder'

const specificationSort = useTableSort()
const listSort = useTableSort(() => { page.value = 1; void load() })
const quotableBatchLinesSort = useTableSort()
const factoryQuoteRowsSort = useTableSort()
const detailRowsSort = useTableSort()
const pendingSelectionsSort = useTableSort()
const draftBatchRowsSort = useTableSort()
const lineSort = useTableSort()
const exportPreviewSort = useTableSort()
const coveringSort = useTableSort()
const templateGroupsSort = useTableSort()

function requirementProductDescription(line:Requirement){
 return formatProductDescription(line.productName,[
  {key:'productCode',label:uiText('workflowText.productCode'),value:line.productCode},
  {key:'specification',label:t('inquiryProducts.fields.specification'),value:line.spec},
  {key:'contractItemRemark',label:uiText('shipping.draftContractRemark'),value:line.contractItemRemark},
 ])
}
interface Requirement {
  id: string
  contractId: string
  contractVersionId?: string
  contractNo: string
  versionNo: number
  customerName: string
  productCode: string
  productName: string
  spec: string
  uomCode: string
  requiredQty: string
  orderedQty: string
  reservedQty: string
  availableQty: string
  blockingDraftQty?: string
  requiredDate: string
  createdAt?: string
  source: string
  status: string
  ownerName: string
  closedReason: string
  receivedQty: string
  quotationId: string
  quotationNo: string
  supplierId: string
  supplierCode: string
  supplierName: string
  factoryId: string
  factoryName: string
  sourceCurrency: string
  sourceUnitPrice: string
  moq: string
  leadTime: string
  sourcePaymentTerms: string
  contractItemRemark?:string
  presaleReferenceJson?:string
  sourceSalesRemark: string
  sourceIncoterm: string
  sourceValidUntil: string
}

interface CoveringOrder {
  specificationRemark?: string
  supplierId?: string
  buyerName?: string
  currency?: string
  unitPrice?: string
  poId: string
  poNo: string
  supplierName: string
  status: string
  expectedDate: string
  qty: string
  receivedQty: string
}

interface PurchaseBatch {
  key: string
  label: string
  customerName: string
  supplierNames: string
  supplierCount: number
  receivedDate: string
  requiredDate: string
  progress?: ExecutionBatchProgress
  additionalContractNos: string
  requiredQuantity: string
  statusLabels: string
  waitingRequote: boolean
  productGroups: PurchaseProductGroup[]
  lines: Requirement[]
}

const quoteStatuses = ['MY_QUOTED', 'COLLEAGUE_QUOTED', 'WAITING'] as const
type ExecutionQuoteStatus = typeof quoteStatuses[number]


interface PurchaseProductGroup {
  key: string
  name: string
  lines: Requirement[]
}

interface Supplier { id: string; code: string; name: string }
interface ExecutionQuote {
  factoryContractNo?: string
  specificationRemark?: string
  createdById: string
  id: string; requirementId: string; supplierId: string; supplierCode: string; supplierName: string
  currency: string; unitPrice: string; expectedDate: string; paymentTerms: string; validUntil: string
  remark: string; createdByName: string; createdAt: string; updatedAt: string
  selected: boolean; selectedById: string; selectedByName: string; selectedAt: string
  quoteCategory: string; incoterm: string; calculatedUnitPrice: string; calculationInput: string
  calculatedAt: string; calculatedById: string; calculatedByName: string
}

const { t } = useI18n()
const auth = useAuthStore()
const requirementColumnDefaults=computed<TableColumnDefinition[]>(()=>[
 {key:'batch',label:t('requirements.purchaseBatch'),minWidth:170},
 {key:'customer',label:t('requirements.customer'),minWidth:145,showOverflowTooltip:true},
 {key:'products',label:t('requirements.batchProducts'),minWidth:240},
 {key:'progress',label:uiText('workflowText.inquiryProgress'),minWidth:156},
 {key:'receivedDate',label:t('requirements.executionReceivedDate'),width:116,align:'center'},
 {key:'requiredDate',label:t('requirements.earliestArrival'),width:138},
])
const requirementColumns=useTableColumnOrder('purchase-requirement-list',requirementColumnDefaults)
const router = useRouter()
const route = useRoute()
const canWrite = auth.can('procurement:requirement:write')
// Raising a requirement and committing money to a supplier are separate
// permissions, so the ordering actions are gated separately too.
const canOrder = auth.can('procurement:order:write')
const canReadOrder = auth.can('procurement:order:read')
const canAssign = auth.can('procurement:execution-quote:select')
const canDeleteInquiry = auth.can('procurement:execution-rfq:delete')
const deletingBatchKey = ref('')
const canManageQuotes = auth.can('procurement:sourcing:approve')
const detailBatchKey = computed(() => String(route.params.batchKey ?? ''))
const inquirySteps = ['quotes', 'negotiation'] as const
const activeInquiryTab = ref<typeof inquirySteps[number]>('quotes')

const rows = ref<Requirement[]>([])
const batchTotal = ref(0)
interface ExecutionBatchProgress {
  totalSpecs: number
  waitingQuote?: number
  waitingSelection?: number
  negotiating?: number
  waitingDraft?: number
}
function progressLabel(p: ExecutionBatchProgress) {
  return [[uiText('inquiryWorkspace.statuses.waiting'), p.waitingQuote], [uiText('workflowText.awaitingFactorySelection'), p.waitingSelection], [uiText('workflowText.negotiating'), p.negotiating], [uiText('workflowText.awaitingDraft'), p.waitingDraft]]
    .filter(([, count]) => Number(count) > 0).map(([label, count]) => `${label} ${count}`).join(' · ')
}
const executionProgress = ref<Record<string, ExecutionBatchProgress>>({})
const quoteStatusFilter = ref<ExecutionQuoteStatus | 'ALL'>('ALL')
const receivedDateFormat = new Intl.DateTimeFormat('en-CA', { year: 'numeric', month: '2-digit', day: '2-digit' })
// 同一客户报价是一批采购业务；批次内仍保留产品行，便于按供应商拆分审批。
const displayRows = computed(() => [...rows.value].sort((a, b) => {
  const batch = purchaseBatchKey(a, true).localeCompare(purchaseBatchKey(b, true))
  if (batch !== 0) return batch
  return `${a.supplierName}\u0000${a.productName}`.localeCompare(`${b.supplierName}\u0000${b.productName}`)
}))
// 主页面按客户报价/采购批次汇总，避免同一单据的每个产品重复占一行。
const purchaseBatches = computed<PurchaseBatch[]>(() => {
  const grouped = new Map<string, Requirement[]>()
  for (const row of displayRows.value) {
    const key = detailBatchKey.value || purchaseBatchKey(row, true)
    grouped.set(key, [...(grouped.get(key) ?? []), row])
  }
  const batches = [...grouped.entries()].map(([key, lines]) => {
    const supplierNames = [...new Set(lines.map((line) => line.supplierName).filter(Boolean))]
    const productGroups = groupBatchProducts(lines)
    const label = lines[0]?.contractNo || lines[0]?.quotationNo || t('requirements.manualBatch')
    const receivedAt = lines.reduce((first, line) => {
      const createdAt = Date.parse(line.createdAt ?? '')
      return Number.isFinite(createdAt) ? Math.min(first, createdAt) : first
    }, Infinity)
    return {
      key,
      label,
      customerName: lines[0]?.customerName?.trim() ?? '',
      supplierNames: supplierNames.join('、'),
      supplierCount: supplierNames.length,
      receivedDate: Number.isFinite(receivedAt) ? receivedDateFormat.format(receivedAt) : '',
      requiredDate: [...lines.map((line) => line.requiredDate).filter(Boolean)].sort()[0] ?? '',
      progress: executionProgress.value[key],
      additionalContractNos: [...new Set(lines.map(line => line.contractNo).filter(no => no && no !== label))].join('、'),
      requiredQuantity: requirementQuantitySummary(lines, ' + '),
      statusLabels: [...new Set(lines.map((line) => t(`requirements.statuses.${line.status}`)))].join('、'),
      waitingRequote: lines.some((line) => line.status === 'WAITING_REQUOTE'),
      productGroups,
      lines,
    }
  })
  if (listSort.current.value.order && !detailBatchKey.value) {
    // Preserve server batch order while keeping the usual order within a batch.
    const byKey = new Map(batches.map(batch => [batch.key, batch]))
    const keys = new Set(rows.value.map(line => purchaseBatchKey(line, true)))
    return [...keys].map(key => byKey.get(key)!)
  }
  return batches.sort((a,b) => (a.requiredDate || '9999-12-31').localeCompare(b.requiredDate || '9999-12-31') || a.key.localeCompare(b.key))
})
function groupBatchProducts(lines: Requirement[]): PurchaseProductGroup[] {
  const groups = new Map<string, PurchaseProductGroup>()
  for (const line of lines) {
    const name = line.productName.trim() || '—'
    const key = name.toLocaleLowerCase()
    const group = groups.get(key)
    if (group) group.lines.push(line)
    else groups.set(key, { key, name, lines: [line] })
  }
  return [...groups.values()]
}
function sourceSalesRemarks(batch: PurchaseBatch): {contractNo:string;text:string}[] {
  const notes = new Map<string,string>()
  for (const line of batch.lines) {
    const text = line.sourceSalesRemark?.trim()
    if (text) notes.set(line.contractNo || line.quotationNo || line.id, text)
  }
  return [...notes].map(([contractNo,text]) => ({contractNo,text}))
}
function formatQtyTwo(value: string): string {
  const quantity = Number(value)
  return Number.isFinite(quantity) ? quantity.toFixed(2) : value || '—'
}
function requirementQuantitySummary(lines: Requirement[], separator?: string): string {
  const totals = new Map<string, number>()
  const unstructured: string[] = []
  for (const line of lines) {
    const quantity = Number(line.requiredQty)
    const unit = line.uomCode.trim()
    if (Number.isFinite(quantity)) totals.set(unit, (totals.get(unit) || 0) + quantity)
    else if (line.requiredQty) unstructured.push(`${line.requiredQty}${unit ? ` ${unit}` : ''}`)
  }
  return [...totals].map(([unit, total]) => `${separator ? trimQty(total.toFixed(2)) : total.toFixed(2)}${unit ? ` ${unit}` : ''}`).concat(unstructured).join(separator ?? '；') || '—'
}
const page = ref(1)
const pageSize = 100
const expandedBatchKeys = ref<string[]>([])
function toggleBatchSpecifications(key: string) {
  expandedBatchKeys.value = expandedBatchKeys.value.includes(key)
    ? expandedBatchKeys.value.filter(expanded => expanded !== key)
    : [...expandedBatchKeys.value, key]
}
// Outstanding work is what a buyer opens this page for; everything else is
// history they go looking for deliberately.
const keyword = ref('')
const loading = ref(false)
const saving = ref(false)
const closeOpen = ref(false)
const createOpen = ref(false)
const products = ref<{ id: string; code: string; name: string; uomId: string; uomCode: string }[]>([])
const createForm = reactive({ productId: 0, qty: '', requiredDate: '', remark: '' })
const closing = ref<Requirement | null>(null)
const closeReason = ref('')
const selected = ref<Requirement[]>([])
const activeBatch = ref<PurchaseBatch | null>(null)
const executionRFQOptionalColumns = [
  { key: 'material_standard', get addLabel() { return uiText('workflowText.addMaterialStandard') } },
  { key: 'specification', get addLabel() { return uiText('workflowText.addSpecification') } },
  { key: 'technical_requirements', get addLabel() { return uiText('workflowText.addNotes') } },
] as const
type ExecutionRFQOptionalColumn = typeof executionRFQOptionalColumns[number]['key']
const executionRFQExport = ref<{
  batchKey: string
  rows: ReturnType<typeof executionRFQExportRows>
  omittedCount: number
  columns: Record<ExecutionRFQOptionalColumn, boolean>
  hasUnit: boolean
} | null>(null)
const exportingExecutionRFQ = ref(false)

function formatCompactDecimal(value: string) {
  return value.includes('.') ? value.replace(/0+$/, '').replace(/\.$/, '') : value
}

function addExecutionRFQColumn(key: ExecutionRFQOptionalColumn) {
  if (executionRFQExport.value) executionRFQExport.value.columns[key] = true
}

function openExecutionRFQExport() {
  const batch = activeBatch.value
  if (!batch) return
  const rows = executionRFQExportRows(batch.lines)
  if (!rows.length) return
  executionRFQExport.value = {
    batchKey: batch.key,
    rows,
    omittedCount: batch.lines.length - rows.length,
    columns: {
      material_standard: rows.some(row => row.line.material_standard.trim()),
      specification: rows.some(row => row.line.specification.trim()),
      technical_requirements: rows.some(row => row.line.technical_requirements.trim()),
    },
    hasUnit: rows.some(row => row.unit?.trim()),
  }
}

async function downloadExecutionRFQ() {
  const draft = executionRFQExport.value
  if (!draft || exportingExecutionRFQ.value) return
  if (draft.rows.some(row => !row.line.product_name.trim())) {
    ElMessage.warning(uiText('workflowText.enterAProductNameForEachSpecification'))
    return
  }
  exportingExecutionRFQ.value = true
  try {
    const file = await postDownload('/requirements/execution-rfq/export', {
      batch_key: draft.batchKey,
      lines: draft.rows.map(row => row.line),
    })
    if (executionRFQExport.value !== draft) return
    saveBlob(file.blob, file.fileName || uiText('workflowText.factoryInquiryXlsx'))
    executionRFQExport.value = null
  } catch {
    // The API displays the error. Keep the reviewed content available for retry.
  } finally {
    exportingExecutionRFQ.value = false
  }
}
const suppliers = ref<Supplier[]>([])
const currencyOptions = ['CNY','USD','EUR','GBP','HKD','JPY','AUD','CAD','AED','SAR']

const executionQuotes = reactive<Record<string, ExecutionQuote[]>>({})
const blockingDraftOrders = ref<Record<string, CoveringOrder[]>>({})
const batchDrafts = computed(() => {
  const byOrder = new Map<string, CoveringOrder>()
  for (const drafts of Object.values(blockingDraftOrders.value)) {
    for (const draft of drafts) byOrder.set(draft.poId, draft)
  }
  return [...byOrder.values()]
})
const batchCanSelect = computed(() => activeBatch.value?.lines.some(hasSelectableQuantity) ?? false)
const draftOnlyRows = computed(() => (activeBatch.value?.lines ?? []).flatMap(line =>
  (blockingDraftOrders.value[line.id] ?? [])
    .filter(draft => !assignments.value.some(task => task.requirementId === line.id && task.poId === draft.poId))
    .map(draft => {
      const quotes = quotesFor(line.id).filter(quote => quote.supplierId === draft.supplierId && quote.currency === draft.currency)
      return { line, draft, referenceQuote: quotes.length === 1 ? quotes[0] : undefined }
    })
))
function openBatchDraft(draft: CoveringOrder) {
  return router.push({ path: '/purchase-orders', query: { order: draft.poId, status: draft.status } })
}
const batchQuoteOpen = ref(false)
const savingBatchQuote = ref(false)
const batchQuoteForm = reactive({ factoryContractNo:'', supplierId:null as number|string|null, quoteCategory:'', expectedDate:'', paymentTerms:'', validUntil:'', remark:'' })
const batchQuoteCurrency = computed(() => procurementQuoteCurrency(batchQuoteForm.quoteCategory) || '')
const batchQuoteRemarks = ref<Record<string, string>>({})
const batchQuotePrices = reactive<Record<string, string>>({})
const quoteOpen = ref(false)
const quoteSupplementOpen = ref(false)
const presalePreview = ref<Requirement | null>(null)
const quotePreview = ref<{line:Requirement;quote:ExecutionQuote|null}|null>(null)
const quoteLine = ref<Requirement | null>(null)
const quoteEditing = ref<ExecutionQuote | null>(null)
const savingQuote = ref(false)
const quoteForm = reactive({ factoryContractNo:'', specificationRemark:'', supplierId:null as number|string|null, currency:'CNY', unitPrice:'', expectedDate:'', paymentTerms:'', validUntil:'', remark:'' })

interface FactoryQuoteRow {
  line: Requirement
  quotes: ExecutionQuote[]
  quote: ExecutionQuote | null
  selectable: boolean
  selectableCount: number
}
const chosenFactoryQuotes = ref<Record<string, string>>({})
function nextExecutionInput(id: string) {
  const next = nextPriceRow(quotableBatchLines.value, id)
  return next && `execution-price-${next}`
}
const quotableBatchLines = computed(() => (activeBatch.value?.lines ?? []).filter(canQuoteRequirement))
const factoryQuoteRows = computed(() => (activeBatch.value?.lines ?? []).map<FactoryQuoteRow>(line => {
  const quotes = quotesFor(line.id)
  const selectableQuotes = quotes.filter(quote => canSelectQuote(line, quote))
  const quote = quotes.find(item => item.id === chosenFactoryQuotes.value[line.id])
    ?? (selectableQuotes.length === 1 ? selectableQuotes[0] : undefined)
    ?? quotes.find(item => isDispatched(item.id))
    ?? (selectableQuotes.length ? null : quotes[0] ?? null)
  return {line, quotes, quote, selectable: quote !== null && selectableQuotes.includes(quote), selectableCount: selectableQuotes.length}
}))
const bulkQuoteRows = computed(() => factoryQuoteRows.value.filter(row => row.selectable))
const selectedBulkQuoteCount = computed(() => bulkQuoteRows.value.filter(row =>
  quoteSelections.value[row.line.id]?.quote.id === row.quote?.id,
).length)

function quoteFormatLabel(quote: ExecutionQuote) {
  const format = procurementQuoteCategory(quote.quoteCategory)
  return format ? t(format.labelKey) : uiText('shipping.unfilledTerm')
}
function factoryQuotePrice(line: Requirement, quote: ExecutionQuote) {
  return `${quote.currency} ${formatMoney(quote.unitPrice)}${line.uomCode ? ` / ${line.uomCode}` : ''}`
}

function chooseFactoryQuote(row: FactoryQuoteRow, quoteId: string) {
  const quote = row.quotes.find(item => item.id === quoteId)
  if (!quote) return
  chosenFactoryQuotes.value[row.line.id] = quote.id
  const selection = quoteSelections.value[row.line.id]
  if (!selection || selection.quote.id === quote.id) return
  delete quoteSelections.value[row.line.id]
  toggleQuoteSelection(row.line, quote, true)
}

function toggleAllFactoryQuotes(checked: boolean) {
  for (const row of bulkQuoteRows.value) {
    if (row.quote) toggleQuoteSelection(row.line, row.quote, checked)
  }
}

const quotedLineCount = computed(() => (activeBatch.value?.lines ?? []).filter((line) => quotesFor(line.id).length > 0).length)
interface ExecutionAssignment {
  factoryContractNo?: string
  specificationRemark?: string
  id: string; requirementId: string; quoteId: string; buyerId: string; buyerName: string; supplierName: string
  productName: string; specification: string; currency: string; initialPrice: string; negotiatedPrice: string
  quantity: string; uomCode: string; instructions: string; expectedDate: string; paymentTerms: string
  remark: string; poId: string; orderStatus: string; files?: { id: string; fileName: string }[]
}
const assignments = ref<ExecutionAssignment[]>([])
const selectedNegotiationTasks = ref<Record<string, string>>({})
const pendingTaskCount = computed(() => assignments.value.filter(needsNegotiationAction).length)
const negotiationRows = computed(() => {
  const byRequirement = new Map<string, ExecutionAssignment[]>()
  for (const task of assignments.value) {
    const group = byRequirement.get(task.requirementId) ?? []
    group.push(task)
    byRequirement.set(task.requirementId, group)
  }
  return Array.from(byRequirement, ([requirementId, group]) => {
    const tasks = [...group].reverse()
    const task = tasks.find(item => item.id === selectedNegotiationTasks.value[requirementId])
      ?? tasks.find(needsNegotiationAction)
      ?? tasks[0]!
    return {requirementId, task, tasks}
  })
})
const detailRows = computed(() => [
  ...negotiationRows.value.map(row => ({ ...row, key: row.requirementId })),
  ...draftOnlyRows.value.map(row => ({ ...row, key: `draft-${row.line.id}-${row.draft.poId}` })),
])
interface QuoteSelection {
  line: Requirement
  quote: ExecutionQuote
  instructions: string
  error: string
}
const quoteSelections = ref<Record<string, QuoteSelection>>({})
const pendingSelections = computed(() => Object.values(quoteSelections.value))
const selectionReviewOpen = ref(false)
const approvalOnlyRecipients = ref<Record<string, boolean>>({})
const recipientCheckFailed = ref(false)
const checkingRecipients = ref(false)
let recipientCheckRequest = 0

async function checkAssignmentRecipients() {
  const request = ++recipientCheckRequest
  const ids = [...new Set(pendingSelections.value.map(row => row.quote.createdById).filter(id => /^[1-9]\d*$/.test(id)))]
  approvalOnlyRecipients.value = {}
  recipientCheckFailed.value = false
  checkingRecipients.value = true
  try {
    const results: Record<string, boolean> = {}
    for (let index = 0; index < ids.length; index += 100) {
      const response = await post<{ approvalsOnly: Record<string, boolean> }>(
        '/execution-assignments/todo-reception', { employeeIds: ids.slice(index, index + 100) }, quietErrors,
      )
      Object.assign(results, response.approvalsOnly)
    }
    if (request === recipientCheckRequest) approvalOnlyRecipients.value = results
  } catch {
    if (request === recipientCheckRequest) recipientCheckFailed.value = true
  } finally {
    if (request === recipientCheckRequest) checkingRecipients.value = false
  }
}
const dispatchingSelections = ref(false)
const assignmentBusy = ref(false)
interface NegotiationEdit {
  price: string
  storedPrice: string
  date: string
  terms: string
  remark: string
}
const negotiationEdits = ref<Record<string, NegotiationEdit>>({})
const activeNegotiationId = ref('')
const activeNegotiationTask = computed(() => assignments.value.find(task => task.id === activeNegotiationId.value))
const negotiation = computed(() => {
  const task = activeNegotiationTask.value
  return task && canHandleNegotiation(task) ? task : undefined
})
const activeOrderAction = computed(() => {
  const task = activeNegotiationTask.value
  return task && hasOrder(task) && canReadOrder ? assignmentOrderAction(task) : ''
})
const checkedCancellationIds = ref<string[]>([])
const cancellableNegotiationRows = computed(() => negotiationRows.value.map(row => row.task).filter(task => !hasOrder(task)))
const selectedCancellations = computed(() => cancellableNegotiationRows.value.filter(task => checkedCancellationIds.value.includes(task.id)))
const negotiationForm = computed(() => negotiationEdits.value[activeNegotiationId.value])
interface DraftBatchLine {
  assignment_id: string
  negotiated_price: string
  expected_date: string
  payment_terms: string
  remark: string
  file_ids: string[]
}
interface DraftBatchResponse {
  draftPreviewToken: string
  draftGroups: {
    buyerId: string; buyerName: string; supplierName: string; currency: string; expectedDate: string; paymentTerms: string; orderId?: string
    lines: {assignmentId: string; productName: string; specification: string; quantity: string; uomCode: string; negotiatedPrice: string}[]
  }[]
}
const draftBatchOpen = ref(false)
const draftBatchDate = ref('')
const draftBatchTerms = ref('')
const draftBatchPreview = ref<DraftBatchResponse | null>(null)
const draftBatchCreated = ref(false)
const draftBatchRows = computed(() => {
  const pending = new Set(quotableBatchLines.value.map(line => line.id))
  return assignments.value.flatMap(task => {
    const form = negotiationEdits.value[task.id]
    return form && pending.has(task.requirementId) && canHandleNegotiation(task) ? [{task, form}] : []
  })
})
const draftBatchIncomplete = computed(() => draftBatchRows.value.some(({form}) => {
  const price = Number(negotiationUnitPrice(form))
  return !Number.isFinite(price) || price <= 0
    || !(form.date || draftBatchDate.value)
    || !(form.terms.trim() || draftBatchTerms.value.trim())
}))
let previewDraftLines: DraftBatchLine[] = []

function openExecutionDraftBatch() {
  draftBatchDate.value = ''
  draftBatchTerms.value = ''
  draftBatchPreview.value = null
  draftBatchCreated.value = false
  draftBatchOpen.value = true
}

async function previewExecutionDraftBatch() {
  const batch = activeBatch.value
  if (!batch || !draftBatchRows.value.length || draftBatchIncomplete.value || assignmentBusy.value) return
  const lines = draftBatchRows.value.map(({task, form}) => ({
    assignment_id: task.id,
    negotiated_price: negotiationUnitPrice(form),
    expected_date: form.date || draftBatchDate.value,
    payment_terms: form.terms.trim() || draftBatchTerms.value.trim(),
    remark: form.remark,
    file_ids: (task.files ?? []).map(file => file.id),
  }))
  assignmentBusy.value = true
  try {
    const preview = await post<DraftBatchResponse>('/execution-assignments', {action:'preview_drafts', batch_key:batch.key, draft_lines:lines})
    if (activeBatch.value?.key !== batch.key || !draftBatchOpen.value) return
    previewDraftLines = lines
    draftBatchPreview.value = preview
  } catch {
    // The request error is shown by the API client.
  } finally { assignmentBusy.value = false }
}

async function confirmExecutionDraftBatch() {
  const batch = activeBatch.value
  const draft = draftBatchPreview.value
  if (!batch || !draft || assignmentBusy.value || draftBatchCreated.value) return
  assignmentBusy.value = true
  try {
    const result = await post<DraftBatchResponse>('/execution-assignments', {
      action:'draft_batch', batch_key:batch.key, draft_preview_token:draft.draftPreviewToken, draft_lines:previewDraftLines,
    })
    if (activeBatch.value?.key !== batch.key || !draftBatchOpen.value) return
    draftBatchPreview.value = result
    draftBatchCreated.value = true
    ElMessage.success(uiText('workflowText.createdPurchaseDrafts', { p0: result.draftGroups.length }))
    await load()
    if (!activeBatch.value) { draftBatchOpen.value = false; backToBatchList() }
  } catch {
    // The request error is shown by the API client.
  } finally { assignmentBusy.value = false }
}

function negotiationRowClass({row}: {row: {task: ExecutionAssignment}}) {
  return row.task && row.task.id === activeNegotiationId.value ? 'negotiation-current-row' : ''
}
const inquiryTabLabels = computed(() => ({
  quotes: uiText('workflowText.factoryQuotesAndSelection', { p0: quotedLineCount.value, p1: activeBatch.value?.lines.length ?? 0 }),
  negotiation: uiText('workflowText.negotiations', { p0: assignments.value.length, p1: draftOnlyRows.value.length ? uiText('workflowText.drafts', { p0: batchDrafts.value.length }) : '' }),
}))
const detailOpen = ref(false)
const detail = ref<Requirement | null>(null)
const covering = ref<CoveringOrder[]>([])
interface TemplateLine { rowNo: number; requirementId: string; productName: string; qty: string; uomCode: string; unitPrice: string; moq: string }
interface TemplateGroup { importToken: string; supplierId: string; supplierCode: string; supplierName: string; currency: string; expectedDate: string; paymentTerms: string; lines: TemplateLine[] }
const templateImportOpen = ref(false)
const templateFile = ref<File | null>(null)
const templateGroups = ref<TemplateGroup[]>([])

const common = (k: string) => t(`common.${k}`)

let requirementsRequest = 0
async function load() {
  const request = ++requirementsRequest
  const batchKey = detailBatchKey.value
  loading.value = true
  try {
    const data = await get<{
      requirements: Requirement[]
      executionProgress?: Record<string, ExecutionBatchProgress>
      meta?: { total: string | number }
    }>('/requirements', batchKey
      ? {view:'execution_batches', batch_key:batchKey}
      : {view:'execution_batches', ...listSort.params(), page: page.value, page_size:pageSize, keyword:keyword.value,
          quote_status:quoteStatusFilter.value === 'ALL' ? undefined : quoteStatusFilter.value})
    if (request !== requirementsRequest) return
    if (!batchKey) {
      batchTotal.value = Number(data.meta?.total ?? 0)
      const lastPage = Math.max(1, Math.ceil(batchTotal.value / pageSize))
      if (page.value > lastPage) {
        page.value = lastPage
        await load()
        return
      }
    }
    rows.value = data.requirements ?? []
    executionProgress.value = data.executionProgress ?? {}
    await hydrateActiveBatchFromRoute()
  } catch {
    // The API shows the request error. Preserve the last successfully loaded view.
  } finally {
    if (request === requirementsRequest) loading.value = false
  }
}

function reload() {
  page.value = 1
  load()
}

async function openBatchReview(batch: PurchaseBatch) {
  activeBatch.value = batch
  activeInquiryTab.value = 'quotes'
  await router.push({ path: `/requirements/${encodeURIComponent(batch.key)}` })
}

async function deleteBatchInquiry(batch: PurchaseBatch) {
  if (!canDeleteInquiry || deletingBatchKey.value) return
  deletingBatchKey.value = batch.key
  try {
    await ElMessageBox.confirm(t('requirements.deleteInquiryConfirm', { no: batch.label }), t('requirements.deleteInquiry'), {
      type: 'warning',
      confirmButtonText: t('requirements.confirmDeleteInquiry'),
      cancelButtonText: t('common.back'),
      confirmButtonClass: 'el-button--danger',
    })
    await post('/execution-assignments', { action: 'delete_batch', batch_key: batch.key })
    ElMessage.success(t('requirements.inquiryDeleted'))
    await load()
  } catch {
    // Dismissing the confirmation needs no message. The API client shows failures.
  } finally {
    deletingBatchKey.value = ''
  }
}

function routeInquiryStep(): 'quotes'|'negotiation' {
  return route.query.step === 'negotiation' || route.query.step === 'selection' ? 'negotiation' : 'quotes'
}

function replaceInquiryStep(step: 'quotes'|'negotiation') {
  activeInquiryTab.value = step
  const query = { ...route.query }
  if (step === 'negotiation') query.step = 'negotiation'
  else { delete query.step; delete query.assignment }
  return router.replace({ path: route.path, query })
}

function onInquiryTabChange(value: string | number) {
  const step = value === 'negotiation' ? 'negotiation' : 'quotes'
  if (routeInquiryStep() !== step) void replaceInquiryStep(step)
}

async function hydrateActiveBatchFromRoute() {
  if (!detailBatchKey.value) {
    activeBatch.value = null
    return
  }
  const batch = purchaseBatches.value.find((item) => item.key === detailBatchKey.value) ?? null
  activeBatch.value = batch
  if (!batch) return
  activeInquiryTab.value = routeInquiryStep()
  void loadBlockingDraftOrders(batch)
  await Promise.all([loadBatchQuotes(batch), loadAssignments(batch)])
  focusLinkedNegotiation()
}

async function loadBlockingDraftOrders(batch: PurchaseBatch) {
  const request = requirementsRequest
  blockingDraftOrders.value = {}
  if (!canReadOrder) return
  const entries = await Promise.all(batch.lines.filter(line => Number(line.blockingDraftQty) > 0).map(async line => {
    const result = await get<{orders: CoveringOrder[]}>(`/requirements/${line.id}/orders`, undefined, quietErrors).catch(() => null)
    const orders = result?.orders ?? []
    const drafts = await Promise.all(orders.filter(order => ['DRAFT', 'REJECTED'].includes(order.status)).map(async order => {
      const details = await get<{order?: {status: string; buyerName: string; supplierId: string; currency: string}; items?: {requirementId: string; unitPrice: string; specificationRemark?: string}[]}>(`/purchase-orders/${order.poId}`, undefined, quietErrors).catch(() => null)
      if (!details?.order || !['DRAFT', 'REJECTED'].includes(details.order.status)) return null
      const items = details.items?.filter(item => String(item.requirementId) === String(line.id)) ?? []
      const prices = new Set(items.map(item => item.unitPrice))
      const remarks = new Set(items.map(item => item.specificationRemark))
      return { ...order, specificationRemark: remarks.size === 1 ? [...remarks][0] : undefined, status: details.order.status, buyerName: details.order.buyerName, supplierId: details.order.supplierId, currency: details.order.currency, unitPrice: prices.size === 1 ? [...prices][0] : undefined }
    }))
    return [line.id, drafts.filter(draft => draft !== null)] as const
  }))
  if (request === requirementsRequest && detailBatchKey.value === batch.key) blockingDraftOrders.value = Object.fromEntries(entries)
}

async function loadBatchQuotes(batch: PurchaseBatch) {
  if (canOrder && !suppliers.value.length) suppliers.value = (await get<{suppliers:Supplier[]}>('/suppliers', { page_size: 200, status: 'ACTIVE' })).suppliers ?? []
  await Promise.all(batch.lines.map(async (line) => {
    const result = await get<{quotes:ExecutionQuote[]}>(`/requirements/${line.id}/execution-quotes`)
    executionQuotes[line.id] = result.quotes ?? []
  }))
}

function backToBatchList() { router.push('/requirements') }

function quotesFor(requirementId: string) { return executionQuotes[requirementId] ?? [] }
function formatMoney(value: string) { const amount = Number(value); return Number.isFinite(amount) ? amount.toFixed(2) : value || '—' }
function displaySourcePrice(line: Requirement) {
  return Number(line.sourceUnitPrice) > 0 ? `${line.sourceCurrency || ''} ${trimQty(line.sourceUnitPrice)}/${line.uomCode}` : uiText('workflowText.presalesPriceNotCopied')
}
function openBatchQuoteEditor() {
  if (!canOrder || savingBatchQuote.value || !quotableBatchLines.value.length) return
  Object.assign(batchQuoteForm, { factoryContractNo:'',supplierId:null,quoteCategory:'',expectedDate:'',paymentTerms:'',validUntil:'',remark:'' })
  batchQuoteRemarks.value = {}
  for (const key of Object.keys(batchQuotePrices)) delete batchQuotePrices[key]
  for (const line of quotableBatchLines.value) batchQuotePrices[line.id] = ''
  batchQuoteOpen.value = true
}
function rememberSupplier(item:Supplier){suppliers.value=[item,...suppliers.value.filter(s=>s.id!==item.id)]}
async function resolveSupplier(value: number|string|null, currency: string, paymentTerms: string): Promise<number> {
  if (typeof value === 'number' && value > 0) return value
  const name = String(value ?? '').trim()
  if (!name) throw new Error(uiText('workflowText.enterFactoryName'))
  const matched = suppliers.value.find((supplier) => [supplier.code, supplier.name].some((candidate) => candidate.trim().toLocaleLowerCase() === name.toLocaleLowerCase()))
  if (matched) return Number(matched.id)
  const result = await post<{supplier:Supplier}>('/requirements/execution-suppliers/resolve', { name, currency, payment_terms:paymentTerms })
  suppliers.value = [result.supplier, ...suppliers.value.filter((supplier) => supplier.id !== result.supplier.id)]
  return Number(result.supplier.id)
}
async function saveBatchQuote() {
  if (!canOrder || savingBatchQuote.value) return
  const missingPrice = quotableBatchLines.value.find(line => batchQuoteRemarks.value[line.id]?.trim() && !batchQuotePrices[line.id]?.trim())
  if (missingPrice) {
    ElMessage.warning(uiText('workflowText.hasFactoryNotesEnterAUnitPrice', { p0: missingPrice.productName, p1: missingPrice.spec }))
    document.getElementById(`execution-price-${missingPrice.id}`)?.focus()
    return
  }
  const pricedLines = quotableBatchLines.value.filter((line) => String(batchQuotePrices[line.id] ?? '').trim() !== '')
  if (!batchQuoteForm.supplierId || !batchQuoteForm.paymentTerms.trim() || !pricedLines.length) {
    ElMessage.warning(uiText('workflowText.selectAFactoryEnterPaymentTermsAnd'))
    return
  }
  const currency = batchQuoteCurrency.value
  const quoteCategory = batchQuoteForm.quoteCategory
  if (!currency) {
    ElMessage.warning(uiText('workflowText.selectQuoteFormat'))
    return
  }
  if (pricedLines.some((line) => !(Number(batchQuotePrices[line.id]) > 0))) {
    ElMessage.warning(uiText('workflowText.unitPricesMustBePositive'))
    return
  }
  savingBatchQuote.value = true
  try {
    const supplierId = await resolveSupplier(batchQuoteForm.supplierId, currency, batchQuoteForm.paymentTerms)
    batchQuoteForm.supplierId = supplierId
    const results = await Promise.all(pricedLines.map((line) => post<{quote:ExecutionQuote}>(`/requirements/${line.id}/execution-quotes`, {
      id:0,supplier_id:supplierId,currency,quote_category:quoteCategory,unit_price:batchQuotePrices[line.id],
      factory_contract_no:batchQuoteForm.factoryContractNo.trim(),expected_date:batchQuoteForm.expectedDate,payment_terms:batchQuoteForm.paymentTerms,valid_until:batchQuoteForm.validUntil,remark:batchQuoteForm.remark,specification_remark:batchQuoteRemarks.value[line.id]?.trim() || '',
    })))
    results.forEach((result, index) => {
      const line = pricedLines[index]!
      executionQuotes[line.id] = [result.quote, ...quotesFor(line.id).filter((item) => item.id !== result.quote.id)]
    })
    batchQuoteOpen.value = false
    ElMessage.success(uiText('workflowText.savedProductQuotesForThisFactory', { p0: results.length }))
  } finally { savingBatchQuote.value = false }
}
async function handleFactoryQuoteAction(command: string, { line, quote }: FactoryQuoteRow) {
  if (!quote) return
  if (command === 'view') {
    quotePreview.value = { line, quote }
  } else if (canOrder && command === 'edit') {
    openQuoteEditor(line, quote)
  } else if (canOrder && command === 'delete') {
    await removeQuote(line, quote)
  }
}
function openQuoteEditor(line: Requirement, quote: ExecutionQuote) {
  quoteSupplementOpen.value = false
  quoteLine.value = line
  quoteEditing.value = quote
  Object.assign(quoteForm, {
    supplierId:Number(quote.supplierId),currency:quote.currency,unitPrice:quote.unitPrice,expectedDate:quote.expectedDate,
    factoryContractNo:quote.factoryContractNo ?? '',paymentTerms:quote.paymentTerms,validUntil:quote.validUntil,remark:quote.remark ?? '',specificationRemark:quote.specificationRemark ?? '',
  })
  quoteOpen.value = true
}
async function saveQuote() {
  if (!quoteLine.value || !quoteForm.supplierId || !(Number(quoteForm.unitPrice)>0) || !quoteForm.paymentTerms.trim()) {
    ElMessage.warning(uiText('workflowText.enterFactoryValidPriceAndPaymentTerms'))
    return
  }
  quoteForm.currency = quoteForm.currency.trim().toUpperCase()
  if (!/^[A-Z]{3}$/.test(quoteForm.currency)) {
    ElMessage.warning(uiText('workflowText.useAThreeLetterCurrencyCodeSuch'))
    return
  }
  savingQuote.value = true
  try {
    const supplierId = await resolveSupplier(quoteForm.supplierId, quoteForm.currency, quoteForm.paymentTerms)
    quoteForm.supplierId = supplierId
    const result = await post<{quote:ExecutionQuote}>(`/requirements/${quoteLine.value.id}/execution-quotes`, {
      id:Number(quoteEditing.value?.id ?? 0),quote_category:quoteEditing.value?.quoteCategory || '',supplier_id:supplierId,currency:quoteForm.currency,unit_price:quoteForm.unitPrice,
      factory_contract_no:quoteForm.factoryContractNo.trim(),expected_date:quoteForm.expectedDate,payment_terms:quoteForm.paymentTerms,valid_until:quoteForm.validUntil,remark:quoteForm.remark,specification_remark:quoteForm.specificationRemark.trim(),
    })
    const list = quotesFor(quoteLine.value.id).filter((item) => item.id !== result.quote.id)
    executionQuotes[quoteLine.value.id] = [result.quote, ...list]
    const selection = quoteSelections.value[quoteLine.value.id]
    if (selection?.quote.id === result.quote.id) selection.quote = result.quote
    quoteOpen.value = false
    ElMessage.success(uiText('workflowText.factoryQuoteSaved'))
  } finally { savingQuote.value = false }
}

function hasOrder(task: ExecutionAssignment) {
  return Number(task.poId) > 0
}
function needsNegotiationAction(task: ExecutionAssignment) {
  return !hasOrder(task) || task.orderStatus === 'DRAFT' || task.orderStatus === 'REJECTED'
}
function canHandleNegotiation(task: ExecutionAssignment) {
  return !hasOrder(task) && (canManageQuotes || (canOrder && auth.owns(task.buyerId)))
}
function formatNegotiationPrice(value: string) {
  const price = value.trim()
  return /^[+-]?(?:\d+(?:\.\d*)?|\.\d+)$/.test(price) ? formatMoney(price) : price
}
function normalizeNegotiationPrice(taskId: string) {
  const form = negotiationEdits.value[taskId]
  if (form) form.price = formatNegotiationPrice(form.price)
}
function assignmentOrderAction(task: ExecutionAssignment) {
  if (task.orderStatus === 'REJECTED') return uiText('workflowText.openOriginalDraft')
  return task.orderStatus === 'DRAFT' ? uiText('workflowText.openDraft') : uiText('workflowText.viewPurchaseOrder')
}
function isDispatched(quoteId: string) {
  return assignments.value.some(task => task.quoteId === quoteId && task.orderStatus !== 'CANCELLED')
}
function hasOpenAssignment(requirementId: string) {
  return assignments.value.some(task => task.requirementId === requirementId && !hasOrder(task))
}
function hasSelectableQuantity(line: Requirement) {
  return canQuoteRequirement(line) && Number(line.availableQty) > 0
}
function canQuoteRequirement(line: Requirement) {
  const releasedContract = Number(line.contractId) > 0 && Number(line.contractVersionId) > 0
  const eligible = line.status === 'WAITING_REQUOTE'
    || (releasedContract && ['PENDING', 'PARTIALLY_ORDERED'].includes(line.status))
  return eligible && Number(line.availableQty || 0) + Number(line.reservedQty || 0) > 0
}
function canSelectQuote(line: Requirement, quote: ExecutionQuote) {
  return canAssign && !dispatchingSelections.value && hasSelectableQuantity(line)
    && quote.requirementId === line.id && !hasOpenAssignment(line.id)
}
async function loadAssignments(batch: PurchaseBatch) {
  const pages = await Promise.all(batch.lines.map(line => post<{assignments?: ExecutionAssignment[]}>('/execution-assignments', {action:'list', requirement_id:line.id})))
  if (detailBatchKey.value !== batch.key) return
  assignments.value = pages.flatMap(page => page.assignments ?? [])
  const editable = assignments.value.filter(canHandleNegotiation)
  for (const task of editable) {
    const storedPrice = task.negotiatedPrice || task.initialPrice || ''
    negotiationEdits.value[task.id] ??= {
      price: formatNegotiationPrice(storedPrice),
      storedPrice,
      date: task.expectedDate || '',
      terms: task.paymentTerms || '',
      remark: task.remark || '',
    }
  }
  const editableIds = new Set(editable.map(task => task.id))
  for (const id of Object.keys(negotiationEdits.value)) {
    if (!editableIds.has(id)) delete negotiationEdits.value[id]
  }
  if (!activeNegotiationTask.value) activeNegotiationId.value = ''
}
function toggleQuoteSelection(line: Requirement, quote: ExecutionQuote, checked: boolean) {
  if (!canSelectQuote(line, quote)) return
  if (checked) {
    if (quoteSelections.value[line.id]?.quote.id !== quote.id) {
      quoteSelections.value[line.id] = {line, quote, instructions: '', error: ''}
    }
  } else if (quoteSelections.value[line.id]?.quote.id === quote.id) {
    delete quoteSelections.value[line.id]
  }
}
async function dispatchSelections() {
  const batch = activeBatch.value
  const selections = pendingSelections.value
  if (!canAssign || !batch || !selections.length || dispatchingSelections.value) return
  dispatchingSelections.value = true
  const sent = new Set<string>()
  try {
    for (const selection of selections) {
      selection.error = ''
      try {
        await post('/execution-assignments', {
          action: 'assign',
          requirement_id: selection.line.id,
          quote_id: selection.quote.id,
          instructions: selection.instructions.trim(),
        }, quietErrors)
        sent.add(selection.line.id)
      } catch (error) {
        selection.error = typeof error === 'object' && error && 'message' in error && typeof error.message === 'string'
          ? error.message
          : uiText('workflowText.assignmentUnconfirmedRetry')
      }
    }
    if (activeBatch.value !== batch) return
    try {
      await loadAssignments(batch)
      // A response can be lost after the task was created. Confirm against the refreshed list.
      for (const selection of selections) {
        if (assignments.value.some(task => task.quoteId === selection.quote.id && !hasOrder(task))) sent.add(selection.line.id)
      }
    } catch {
      ElMessage.warning(uiText('workflowText.couldNotRefreshNegotiationsReopenDetailsTo'))
    }
    if (activeBatch.value !== batch) return
    for (const lineId of sent) delete quoteSelections.value[lineId]
    if (sent.size === selections.length) {
      selectionReviewOpen.value = false
      ElMessage.success(uiText('workflowText.assignedNegotiations', { p0: sent.size }))
      await replaceInquiryStep('negotiation')
    } else {
      ElMessage.warning(uiText('workflowText.assignedUnconfirmedCheckLineMessages', { p0: sent.size, p1: selections.length - sent.size }))
    }
  } finally {
    dispatchingSelections.value = false
  }
}
function toggleCancellation(id: string, checked: boolean) {
  checkedCancellationIds.value = checked
    ? [...checkedCancellationIds.value, id]
    : checkedCancellationIds.value.filter(item => item !== id)
}

async function cancelAssignments(tasks: ExecutionAssignment[]) {
  const batch = activeBatch.value
  if (!batch || !canAssign || assignmentBusy.value || !tasks.length) return
  assignmentBusy.value = true
  try {
    try {
      await ElMessageBox.confirm(
        uiText('workflowText.cancelAssignmentsAndAllowFactoryReselection', { p0: tasks.length }),
        uiText('workflowText.cancelNegotiation'),
        {type:'warning', confirmButtonText:uiText('workflowText.confirmCancellation'), cancelButtonText:uiText('common.back')},
      )
    } catch { return }
    if (batch.key !== detailBatchKey.value) return
    const cancelled = new Set<string>()
    for (const task of tasks) {
      try {
        await post('/execution-assignments', {action:'cancel', requirement_id:task.requirementId, id:task.id}, quietErrors)
        cancelled.add(task.id)
      } catch {
        // A failed cancellation must not prevent the other tasks from being processed.
      }
    }
    if (batch.key === detailBatchKey.value) {
      assignments.value = assignments.value.filter(task => !cancelled.has(task.id))
      checkedCancellationIds.value = checkedCancellationIds.value.filter(id => !cancelled.has(id))
      if (cancelled.has(activeNegotiationId.value)) activeNegotiationId.value = ''
    }
    const failed = tasks.length - cancelled.size
    if (failed) ElMessage.warning(uiText('workflowText.canceledRemainingRefreshAndRetry', { p0: cancelled.size, p1: failed }))
    else ElMessage.success(uiText('workflowText.canceledAssignments', { p0: cancelled.size }))
    if (batch.key === detailBatchKey.value) await loadAssignments(batch)
  } finally {
    assignmentBusy.value = false
  }
}
function openNegotiation(task: ExecutionAssignment) {
  if (assignmentBusy.value) return
  activeNegotiationId.value = task.id
  selectedNegotiationTasks.value[task.requirementId] = task.id
}
function selectNegotiationRow(row: {task: ExecutionAssignment}) {
  if (row.task) openNegotiation(row.task)
}
function selectNegotiationTask(requirementId: string, id: string) {
  if (assignmentBusy.value) return
  const task = assignments.value.find(item => item.id === id && item.requirementId === requirementId)
  if (task) openNegotiation(task)
}
function focusLinkedNegotiation() {
  if (routeInquiryStep() !== 'negotiation') return
  const target = assignments.value.find(task => task.id === String(route.query.assignment ?? ''))
  if (target) openNegotiation(target)
}
function openAssignmentOrder(task: ExecutionAssignment) {
  return router.push({path:'/purchase-orders', query:{order:task.poId, status:task.orderStatus || 'DRAFT'}})
}
function negotiationUnitPrice(form: NegotiationEdit) {
  const displayedPrice = formatNegotiationPrice(form.price)
  return displayedPrice === formatNegotiationPrice(form.storedPrice) ? form.storedPrice : displayedPrice
}

async function saveNegotiation() {
  const task = negotiation.value
  const form = negotiationForm.value
  if (!task || !form || assignmentBusy.value) return
  const unitPrice = negotiationUnitPrice(form)
  assignmentBusy.value = true
  try {
    const target = {id:task.id, requirement_id:task.requirementId}
    await post('/execution-assignments', {...target, action:'negotiate', negotiated_price:unitPrice,
      expected_date:form.date, payment_terms:form.terms, remark:form.remark})
    form.storedPrice = unitPrice
    form.price = formatNegotiationPrice(unitPrice)
    if (activeBatch.value) await loadAssignments(activeBatch.value)
    ElMessage.success(uiText('workflowText.negotiationSaved'))
  } finally { assignmentBusy.value = false }
}

async function uploadNegotiationFiles(event: Event) {
  const input = event.target as HTMLInputElement
  const files = [...(input.files ?? [])]
  input.value = ''
  const task = negotiation.value
  const batch = activeBatch.value
  if (!task || !batch || !files.length || assignmentBusy.value) return
  assignmentBusy.value = true
  let uploaded = 0
  try {
    for (const file of files) {
      if (!file.size || file.size > 10 * 1024 * 1024) {
        ElMessage.warning(uiText('workflowText.chooseANonemptyFileUpTo10', { p0: file.name }))
        continue
      }
      try {
        await post('/execution-assignments', {
          action:'upload', requirement_id:task.requirementId, id:task.id,
          file_name:file.name, content_type:file.type, file_data:await fileBase64(file),
        }, quietErrors)
        uploaded++
      } catch {
        ElMessage.error(uiText('workflowText.uploadFailedLabel', { p0: file.name }))
      }
    }
    if (uploaded && detailBatchKey.value === batch.key) {
      await loadAssignments(batch)
      ElMessage.success(uiText('workflowText.uploadedNegotiationFiles', { p0: uploaded }))
    }
  } finally { assignmentBusy.value = false }
}

async function downloadNegotiationFile(fileId: string) {
  const task = negotiation.value
  if (!task) return
  const data = await post<{fileData: string; fileName: string; contentType: string}>('/execution-assignments', {
    action:'download', requirement_id:task.requirementId, id:task.id, file_id:fileId,
  })
  const bytes = Uint8Array.from(atob(data.fileData), character => character.charCodeAt(0))
  saveBlob(new Blob([bytes], {type:data.contentType}), data.fileName)
}

async function deletePreviewQuote() {
  const preview = quotePreview.value
  if (!preview?.quote) return
  await removeQuote(preview.line, preview.quote)
  if (!quotesFor(preview.line.id).some(quote => quote.id === preview.quote?.id)) quotePreview.value = null
}
async function removeQuote(line: Requirement, quote: ExecutionQuote) {
  await ElMessageBox.confirm(uiText('workflowText.deleteThisQuoteFrom', { p0: quote.supplierName }), uiText('workflowText.deleteQuote'), { type:'warning' })
  await del(`/requirements/${line.id}/execution-quotes/${quote.id}`)
  executionQuotes[line.id] = quotesFor(line.id).filter((item) => item.id !== quote.id)
  if (quoteSelections.value[line.id]?.quote.id === quote.id) delete quoteSelections.value[line.id]
  if (chosenFactoryQuotes.value[line.id] === quote.id) delete chosenFactoryQuotes.value[line.id]
  ElMessage.success(uiText('workflowText.quoteDeleted'))
}

// This is an exceptional requirement raised independently of a contract.
async function openCreate() {
  createForm.productId = 0
  createForm.qty = ''
  createForm.requiredDate = ''
  createForm.remark = ''
  if (!products.value.length) {
    products.value = (await get<{ products: typeof products.value }>('/products', { page_size: 200 })).products ?? []
  }
  createOpen.value = true
}

async function submitCreate() {
  const product = products.value.find((p) => Number(p.id) === createForm.productId)
  if (!product || !createForm.qty) {
    ElMessage.warning(t('requirements.createRequired'))
    return
  }
  saving.value = true
  try {
    await post('/requirements', {
      product_id: Number(product.id),
      sku_id: 0,
      product_code: product.code,
      product_name: product.name,
      uom_id: Number(product.uomId ?? 0),
      uom_code: product.uomCode ?? '',
      required_qty: createForm.qty,
      required_date: createForm.requiredDate,
      remark: createForm.remark,
    })
    ElMessage.success(t('requirements.created'))
    createOpen.value = false
    reload()
  } finally {
    saving.value = false
  }
}

function openClose(row: Requirement) {
  closing.value = row
  closeReason.value = ''
  closeOpen.value = true
}

async function confirmClose() {
  if (!closing.value) return
  if (!closeReason.value.trim()) {
    ElMessage.warning(t('requirements.reasonRequired'))
    return
  }
  saving.value = true
  try {
    await post(`/requirements/${closing.value.id}/cancel`, { reason: closeReason.value })
    ElMessage.success(t('requirements.closed'))
    closeOpen.value = false
    load()
  } finally {
    saving.value = false
  }
}

// Only lines with something still unbought can go onto an order.
function isOrderable(row: Requirement): boolean {
  if (row.status !== 'PENDING' && row.status !== 'PARTIALLY_ORDERED') return false
  return Number(row.availableQty ?? 0) > 0
}

function canReopen(row: Requirement): boolean {
  return (row.status === 'CANCELLED' || row.status === 'SUPERSEDED')
    && Number(row.orderedQty ?? 0) === 0
}

function onSelect(rows: Requirement[]) {
  selected.value = rows
}

async function exportTemplate() {
  saving.value = true
  try {
    const file = await postDownload('/requirements/purchase-template/export', { requirement_ids: selected.value.map((row) => Number(row.id)) })
    saveBlob(file.blob, file.fileName || 'purchase-import.xlsx')
  } finally { saving.value = false }
}

function openTemplateImport() {
  templateFile.value = null
  templateGroups.value = []
  templateImportOpen.value = true
}

function selectTemplateFile(event: Event) {
  templateFile.value = (event.target as HTMLInputElement).files?.[0] ?? null
  templateGroups.value = []
}

async function fileBase64(file: File) {
  const bytes = new Uint8Array(await file.arrayBuffer())
  let binary = ''
  for (let i = 0; i < bytes.length; i += 0x8000) binary += String.fromCharCode(...bytes.subarray(i, i + 0x8000))
  return btoa(binary)
}

function base64Blob(value: string): Blob {
  const binary = atob(value)
  const bytes = new Uint8Array(binary.length)
  for (let i = 0; i < binary.length; i++) bytes[i] = binary.charCodeAt(i)
  return new Blob([bytes], { type: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet' })
}

async function previewTemplateImport() {
  if (!templateFile.value) return
  if (templateFile.value.size > 2 * 1024 * 1024) { ElMessage.warning(t('requirements.templateTooLarge')); return }
  saving.value = true
  try {
    const result = await post<{ groups: TemplateGroup[]; errorFileName?: string; errorFileData?: string }>('/purchase-orders/template-imports/preview', { file_data: await fileBase64(templateFile.value), source_file_name: templateFile.value.name })
    if (result.errorFileData) {
      saveBlob(base64Blob(result.errorFileData), result.errorFileName || 'purchase-import-errors.xlsx')
      ElMessage.warning(t('requirements.templateHasErrors'))
      return
    }
    templateGroups.value = result.groups ?? []
    if (!templateGroups.value.length) ElMessage.warning(t('requirements.templateNoGroups'))
  } finally { saving.value = false }
}

async function confirmTemplateImport() {
  saving.value = true
  try {
    const created: { id: string; poNo: string }[] = []
    for (const group of templateGroups.value) {
      const moq = group.lines.filter((line) => line.moq).map((line) => `${line.productName}: MOQ ${line.moq}`).join('; ')
      const remark = [t('requirements.templateImportRemark'), group.paymentTerms ? `${t('requirements.paymentTerms')}: ${group.paymentTerms}` : '', moq].filter(Boolean).join('; ')
      created.push(await post<{ id: string; poNo: string }>(`/purchase-orders/imports/${group.importToken}/confirm`, {
        supplier_id: Number(group.supplierId), currency: group.currency, expected_date: group.expectedDate, remark,
        lines: group.lines.map((line) => ({ row_no: line.rowNo, requirement_id: Number(line.requirementId), qty: line.qty, unit_price: line.unitPrice || '0' })),
      }))
    }
    ElMessage.success(t('requirements.templateOrdersCreated', { n: created.length }))
    templateImportOpen.value = false
    if (created.length === 1) router.push({ path: '/purchase-orders', query: { order: created[0].id } })
    else router.push('/purchase-orders')
  } finally { saving.value = false }
}

async function openDetail(row: Requirement) {
  detail.value = row
  covering.value = []
  detailOpen.value = true
  if (canOrder || auth.can('procurement:order:read')) {
    covering.value = (await get<{ orders: CoveringOrder[] }>(`/requirements/${row.id}/orders`)).orders ?? []
  }
}

async function reopen(row: Requirement) {
  await ElMessageBox.confirm(t('requirements.reopenWarning'), t('requirements.reopen'), {
    type: 'warning',
    confirmButtonText: t('requirements.reopen'),
    cancelButtonText: t('common.cancel'),
  })
  await post(`/requirements/${row.id}/reopen`, {})
  ElMessage.success(t('requirements.reopened'))
  load()
}

// Quantities arrive as exact decimals; "1500.0000 PCS" reads worse than
// "1500 PCS" and means the same thing.
function trimQty(v: string): string {
  if (!v.includes('.')) return v
  return v.replace(/0+$/, '').replace(/\.$/, '')
}

function isOverdue(row: Requirement): boolean {
  if (!row.requiredDate || row.status !== 'PENDING') return false
  return row.requiredDate < new Date().toISOString().slice(0, 10)
}

// Requirements move for reasons nobody on this page did: a contract change
// retires a line or an order is raised.
// A buyer working from a list that went stale minutes ago orders the wrong
// things, so the page re-reads rather than waiting for a manual refresh.
//
// The re-read goes through the normal API instead of trusting the event, so
// permissions are checked exactly as they are on first load.
const stopListening = onLive((event) => {
  if (event.type !== 'requirement.changed') return
  // Not while a dialog is open: swapping the numbers under somebody who is
  // halfway through filling in a form is worse than showing them stale ones.
  if (createOpen.value || closeOpen.value || detailOpen.value || detailBatchKey.value || templateImportOpen.value) return
  load()
})
onUnmounted(stopListening)

watch(detailBatchKey, () => {
  batchQuoteOpen.value = false
  draftBatchOpen.value = false
  executionRFQExport.value = null
  presalePreview.value = null
  assignments.value = []
  blockingDraftOrders.value = {}
  checkedCancellationIds.value = []
  selectedNegotiationTasks.value = {}
  negotiationEdits.value = {}
  activeNegotiationId.value = ''
  quoteSelections.value = {}
  chosenFactoryQuotes.value = {}
  selectionReviewOpen.value = false
  void load()
})
watch(() => route.query.step, () => {
  activeInquiryTab.value = routeInquiryStep()
  if (activeInquiryTab.value === 'negotiation') batchQuoteOpen.value = false
})
watch(() => route.query.assignment, focusLinkedNegotiation)
onMounted(load)
</script>

<style scoped>
.quote-spec-note { white-space: pre-wrap; overflow-wrap: anywhere; color: #526a7b; }
.batch-delete-action { color: var(--el-color-danger); }
.requirements-page {
  --proc-blue: #4ac1ff;
  --proc-green: #1fbf6c;
  --proc-ink: #141817;
  --proc-canvas: #f5f7fb;
  --proc-surface: #fff;
  --el-color-primary: var(--proc-blue);
  --el-color-success: var(--proc-green);
  color: var(--proc-ink);
}
.head-note,
.sub {
  font-size: 12px;
  color: #66727d;
}
.requirements-page :deep(.el-card) {
  border-color: #dfeaf0;
  border-radius: 12px;
  background: var(--proc-surface);
  box-shadow: 0 10px 28px rgb(20 24 23 / 5%);
}
.requirements-page :deep(.el-table) {
  --el-table-header-bg-color: #eef9fe;
  --el-table-header-text-color: #24323a;
  --el-table-row-hover-bg-color: #f0fbf6;
}
.requirements-page :deep(.el-table th.el-table__cell) {
  border-bottom-color: #d9edf5;
  font-weight: 650;
}
.filters {
  display: flex;
  gap: 10px;
  margin-bottom: 14px;
}
.row-actions {
  display: flex;
  align-items: center;
  gap: 10px;
  white-space: nowrap;
}
.row-actions :deep(.el-button) {
  margin-left: 0;
}
.prod {
  font-weight: 500;
}
.batch-no {
  color: #159fdc;
  font-weight: 600;
}
.batch-products {
  line-height: 1.5;
}
.requirements-page :deep(.batch-hierarchy-table .hidden-native-expander .cell) {
  display: none;
  padding: 0;
}
.requirements-page :deep(.batch-hierarchy-table .el-table__expanded-cell) {
  padding: 0 !important;
}
.batch-product-summary {
  display: flex;
  align-items: center;
  width: 100%;
  min-width: 0;
  padding: 7px 8px;
  color: #203747;
  background: transparent;
  border: 0;
  border-radius: 8px;
  font: inherit;
  text-align: left;
  cursor: pointer;
}
.batch-product-summary:hover,
.batch-product-summary:focus-visible {
  color: #0f719b;
  background: #edf8fd;
}
.batch-product-summary:focus-visible,
.batch-product-heading:focus-visible { outline: 2px solid #0f719b; outline-offset: -2px; }
.batch-product-summary--stacked { align-items: stretch; flex-direction: column; }
.batch-product-summary__main { display: flex; align-items: center; min-width: 0; }
.batch-product-summary__mobile-meta { display: none; margin-top: 3px; color: #718390; font-size: 11px; line-height: 1.35; }
.batch-mobile-source { display: none; }
.batch-product-summary__text,
.supplier-summary {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.batch-product-summary__count {
  flex: 0 0 auto;
  padding: 2px 7px;
  margin-left: 9px;
  color: #1479a6;
  background: #e7f6fc;
  border-radius: 999px;
  font-size: 12px;
  font-weight: 650;
}
.batch-product-chevron {
  flex: 0 0 auto;
  margin-left: 9px;
  color: #648395;
  transition: transform .2s ease;
}
.batch-product-chevron.is-expanded,
.batch-product-group[open] > summary .batch-product-chevron { transform: rotate(180deg); }
.batch-product-hierarchy { padding: 10px 14px 12px; background: #f7fbfd; }
.batch-product-group { overflow: hidden; margin-bottom: 8px; background: #fff; border: 1px solid #dbe8ef; border-radius: 9px; }
.batch-product-group:last-child { margin-bottom: 0; }
.batch-product-heading {
  box-sizing: border-box;
  display: grid;
  grid-template-columns: 20px minmax(0, 1fr) auto minmax(0, 24%);
  gap: 12px;
  align-items: center;
  width: 100%;
  min-height: 46px;
  padding: 8px 14px;
  color: #243f52;
  background: #fff;
  border: 0;
  font: inherit;
  text-align: left;
  cursor: pointer;
}
.batch-product-heading::marker { content: ''; }
.batch-product-heading::-webkit-details-marker { display: none; }
.batch-product-heading:hover,
.batch-product-heading:focus-visible { background: #f1f8fb; }
.batch-product-heading .batch-product-chevron { margin-left: 0; }
.batch-product-heading strong { color: #143d56; overflow-wrap: anywhere; }
.batch-product-heading > span { color: #6b7f8d; font-size: 13px; }
.batch-product-total { text-align: right; }
.batch-specifications { width: 100%; table-layout: fixed; border-collapse: collapse; border-top: 1px solid #e2edf2; }
.batch-specification-quantity { width: 145px; }
.batch-specifications th,
.batch-specifications td { padding: 9px 14px; text-align: left; }
.batch-specification-header { color: #496575; background: #f1f8fb; font-size: 12px; }
.batch-specification-row + .batch-specification-row { border-top: 1px solid #edf2f5; }
.batch-specification-row td:first-child { color: #334f62; overflow-wrap: anywhere; }
.batch-specifications th:last-child,
.batch-specifications td:last-child { text-align: right; }
.batch-specifications td:last-child { color: #173f56; font-weight: 650; font-variant-numeric: tabular-nums; }
.supplier-group {
  padding: 14px;
  margin-top: 14px;
  border: 1px solid var(--el-border-color-light);
  border-radius: 8px;
  background: #f5fbf8;
}
.supplier-group-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  margin-bottom: 12px;
}
.requirements-page :deep(.batch-hierarchy-table .el-table__row) { cursor: pointer; }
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
.inquiry-detail-card { overflow: visible; }
.inquiry-detail-card :deep(.el-card__body) { padding: 0 12px 12px; }
.inquiry-detail-tabs { position: relative; }
.execution-quote-actions { position: absolute; top: 5px; right: 0; z-index: 1; display: flex; }
.inquiry-tabs.has-quote-action :deep(.el-tabs__header) { padding-right: 245px; }
.rfq-export-toolbar { display: flex; align-items: center; justify-content: space-between; flex-wrap: wrap; gap: 8px 16px; margin-bottom: 12px; }
.draft-batch-common { display: flex; flex-wrap: wrap; gap: 0 16px; }
.draft-batch-common :deep(.el-form-item) { min-width: 215px; margin-bottom: 12px; }
.draft-batch-table :deep(.el-date-editor.el-input) { width: 100%; }
.draft-batch-summary { margin: 0 0 10px; color: #315667; font-weight: 600; }
.draft-batch-preview-action { margin-inline-start: 12px; }
.draft-batch-groups { display: grid; gap: 10px; max-height: 60vh; overflow: auto; }
.draft-batch-group { overflow: hidden; border: 1px solid #dce7ed; border-radius: 8px; }
.draft-batch-group header { display: flex; flex-wrap: wrap; align-items: center; gap: 6px 15px; padding: 8px 12px; background: #edf6f8; color: #315667; }
.rfq-export-hint { margin: 0; color: #526c7a; font-size: 13px; }
.rfq-export-hint strong { color: #243f50; font-weight: 600; }
.rfq-export-add-fields { display: flex; flex-wrap: wrap; gap: 6px; }
.rfq-export-add-fields :deep(.el-button + .el-button) { margin-left: 0; }
.rfq-export-table {
  overflow: hidden;
  border: 1px solid #dce7ed;
  border-radius: 8px;
  --el-table-border-color: #e5edf1;
  --el-table-header-bg-color: #f0f6f8;
  --el-table-header-text-color: #354e5e;
  --el-table-tr-bg-color: #fff;
  --el-table-row-hover-bg-color: #f6fafc;
}
.rfq-export-table :deep(.el-table__cell) { padding-block: 5px; vertical-align: top; }
.rfq-export-table :deep(th.el-table__cell) { padding-block: 8px; }
.rfq-export-table :deep(.el-textarea__inner) {
  padding: 4px 7px;
  border-radius: 5px;
  background: #fff;
  box-shadow: inset 0 0 0 1px #cddbe3;
  color: #243f50;
  line-height: 20px;
}
.rfq-export-table :deep(.el-textarea__inner:hover) { box-shadow: inset 0 0 0 1px #9eb8c8; }
.rfq-export-table :deep(.el-textarea__inner:focus) { background: #fff; box-shadow: inset 0 0 0 1px #2396ca; }
.rfq-export-qty, .rfq-export-unit { display: block; padding-block: 4px; line-height: 20px; }
.rfq-export-qty { color: #243f50; font-variant-numeric: tabular-nums; font-weight: 600; }
.rfq-export-source-note { margin-top: 4px; color: #526c7a; }
.rfq-export-source-note summary { cursor: pointer; }
.rfq-export-source-note p { margin: 4px 0 0; white-space: pre-wrap; overflow-wrap: anywhere; }
.inquiry-tabs { min-width: 0; }
.inquiry-tabs :deep(.el-tabs__header) { margin: 0; border-bottom: 1px solid #e1e8ed; }
.inquiry-tabs :deep(.el-tabs__nav-wrap::after) { display: none; }
.inquiry-tabs :deep(.el-tabs__item) { height: 42px; padding: 0 15px; color: #527084; font-weight: 650; }
.inquiry-tabs :deep(.el-tabs__item.is-active) { color: #0d779d; }
@media (max-width: 660px) {
  .execution-quote-actions { position: static; justify-content: flex-end; padding-block: 6px; }
  .inquiry-tabs.has-quote-action :deep(.el-tabs__header) { padding-right: 0; }
}
.pricing-category { margin: 9px 0; overflow: hidden; border: 1px solid #c9dce8; border-radius: 10px; background: #fff; }
.pricing-category__head { display: flex; align-items: center; justify-content: space-between; min-height: 44px; padding: 7px 14px; background: #edf6fa; border-bottom: 1px solid #d7e6ee; cursor: pointer; }
.pricing-category__head:hover { background: #e7f3f8; }
.pricing-category__head.is-empty { min-height: 38px; border-bottom:0; background:#f7fafb; cursor:default; }
.pricing-category__head.is-empty:hover { background:#f7fafb; }
.pricing-category__head>div { display: flex; align-items: baseline; gap: 11px; }
.pricing-category__head strong { color: #23485d; font-size: 15px; font-weight:600; }
.pricing-category__head span { color: #6a8290; font-size: 13px; }
.pricing-category__head .pricing-category__eyebrow { color: #4b7b92; font-size: 11px; font-weight: 500; letter-spacing: .03em; }
.trade-term-chevron { flex:0 0 auto; color:#5f8193; transition:transform .18s ease; }
.trade-term-chevron.is-expanded { transform:rotate(180deg); }
.category-calculation { display: grid; grid-template-columns: minmax(340px,1.15fr) minmax(500px,2fr); gap: 14px; padding: 10px 14px; border-bottom: 1px solid #e0eaf0; background: #f9fcfd; }
.category-formula { display: flex; flex-direction: column; justify-content: center; gap: 5px; min-width: 0; }
.category-formula>span { color: #27789c; font-size: 12px; font-weight: 500; }
.category-formula>strong { color: #294b5e; font-size: 14px; font-weight:600; line-height: 1.45; }
.category-formula>small { color: #718591; line-height: 1.45; }
.category-inputs { display: grid; grid-template-columns: repeat(3,minmax(145px,1fr)); gap: 8px; align-items: end; }
.category-inputs label { display: flex; flex-direction: column; gap: 5px; color: #496879; font-size: 12px; font-weight: 600; }
.category-empty { padding: 16px 18px; color: #8a9aa4; text-align: center; background: #fff; }
.quote-calculation { margin: 0; padding: 0; border: 0; background: transparent; }
.calculation-result { display: flex; align-items: center; justify-content: flex-end; gap: 7px; margin: 0; color: #607b8a; font-size: 11px; white-space: nowrap; }
.calculation-result strong { color: #17617a; font-size: 13px; font-weight:600; }
.execution-files { margin: 7px 0; padding: 8px 10px; border: 1px solid #d7e5ed; border-radius: 7px; background: #fbfdfe; }
.execution-files>header { display:flex; align-items:center; justify-content:space-between; gap:16px; }
.execution-files>header>div:first-child { display:flex; flex-direction:column; gap:2px; min-width:0; }
.execution-files>header strong { color:#294a58; font-size:13px; font-weight:600; }
.execution-files>header span { color:#708591; font-size:11px; }
.execution-file-toolbar { display:flex; align-items:center; gap:9px; white-space:nowrap; }
.execution-file-toolbar small { color:#708591; font-size:11px; }
.supplier-factories {
  margin-left: 10px;
}
.presale-reference { display:flex;gap:12px;align-items:center;padding:9px 11px;margin-bottom:10px;border-radius:7px;background:#f5f7fa;color:#66727d;font-size:12px }
.presale-reference>span:first-child { color:#8793a1;font-weight:600 }
.presale-reference strong { color:#344563 }
.price-row { display:grid;grid-template-columns:110px 1fr;gap:8px;width:100% }
.batch-entry-heading { margin: 0; padding: 12px 0 8px; color: #173a4d; font-size: 15px; }
.batch-common-grid {
  display: grid;
  grid-template-columns: minmax(180px, 1.2fr) minmax(160px, 1fr) minmax(180px, 1fr) minmax(120px, .5fr);
  align-items: start;
  gap: 8px 12px;
  padding-bottom: 9px;
}
.batch-common-grid .batch-payment-field { grid-column: span 2; }
.batch-common-grid .batch-remark-field { grid-column: 1 / -1; }
.batch-quote-form :deep(.el-form-item) { min-width: 0; margin-bottom: 0; }
.batch-quote-form :deep(.el-form-item__label) { height: auto; margin-bottom: 4px; padding-bottom: 0; color: #536773; font-size: 13px; line-height: 1.4; }
.batch-quote-form :deep(.el-select),
.batch-quote-form :deep(.el-date-editor),
.batch-quote-form :deep(.el-autocomplete) { width: 100%; }
.batch-entry-caption { display: flex; align-items: baseline; flex-wrap: wrap; gap: 6px 10px; padding: 7px 0; color: #173a4d; font-size: 13px; }
.batch-entry-caption span { color: #607787; font-size: 12px; }
.batch-entry-actions { position: sticky; bottom: 0; z-index: 6; display: flex; justify-content: space-between; gap: 8px; padding: 8px 0; border-top: 1px solid #dce5ed; background: #fff; }
@media (max-width: 830px) {
  .batch-common-grid { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .batch-common-grid :is(.batch-payment-field, .batch-remark-field) { grid-column: 1 / -1; }
}
@media (max-width: 480px) {
  .batch-common-grid { grid-template-columns: 1fr; }
}
@media(max-width:1100px){.category-calculation{grid-template-columns:1fr}.category-inputs{grid-template-columns:repeat(2,minmax(150px,1fr))}}
@media(max-width:900px){.requirements-page :deep(.batch-hierarchy-table .batch-secondary-column){display:none}.batch-product-summary__mobile-meta,.batch-mobile-source{display:block}.requirements-page :deep(.batch-hierarchy-table .el-table__body),.requirements-page :deep(.batch-hierarchy-table .el-table__header){width:100%!important}}
@media(min-width:801px){.batch-mobile-stage{display:none}}
@media(max-width:800px){.requirements-page :deep(.batch-hierarchy-table .batch-status-column){display:none}.batch-mobile-stage{display:inline-flex;margin-top:5px}}
@media(max-width:800px){.pricing-category__head{align-items:flex-start;flex-direction:column;gap:8px}.pricing-category__head>div{align-items:flex-start;flex-direction:column;gap:4px}.category-calculation{grid-template-columns:1fr;padding:12px}.category-inputs{grid-template-columns:1fr}.execution-files>header{align-items:flex-start;flex-direction:column}.calculation-result{justify-content:flex-start}.batch-product-hierarchy{padding:8px}.batch-product-heading{grid-template-columns:16px minmax(0,1fr) auto;gap:8px;padding-left:10px;padding-right:10px}.batch-product-total{grid-column:2/-1;margin-top:-4px;text-align:left}.batch-specification-quantity{width:105px}.batch-specifications th,.batch-specifications td{padding:8px 10px}}
.qty {
  font-variant-numeric: tabular-nums;
  font-weight: 600;
}
.ver {
  margin-left: 6px;
  font-size: 12px;
  color: var(--el-text-color-secondary);
}
.reason {
  margin-top: 2px;
  line-height: 1.4;
}
.overdue {
  color: var(--el-color-danger);
  font-weight: 600;
}
.doc-link {
  color: var(--el-color-primary);
  text-decoration: none;
}
.doc-link:hover {
  text-decoration: underline;
}
.alert {
  margin-bottom: 16px;
}
.close-form {
  margin-top: 4px;
}
.desc {
  margin-bottom: 16px;
}
.side-title {
  margin: 4px 0 8px;
  font-size: 13px;
  font-weight: 600;
  color: var(--el-text-color-regular);
}
.pager {
  margin-top: 14px;
  justify-content: flex-end;
}
.source-sales-remark { padding: 7px 10px; border-bottom: 1px solid #dce5ed; background: #f2f8fb; color: #17485d; font-size: 12px; }
.source-sales-remark strong span { font-weight: 400; }
.source-sales-remark p { margin: 2px 0 0; white-space: pre-wrap; overflow-wrap: anywhere; color: #334e5c; }
.execution-quote-grid :deep(input[id^="execution-price-"]) { scroll-margin-block: 12px 76px; }
.execution-quote-grid { width: 100%; --el-table-border-color: #dce5ed; --el-table-header-bg-color: #f4f7fb; }
.execution-quote-grid :deep(th.el-table__cell) { padding: 7px 0; color: #294b60; font-size: 12px; }
.execution-quote-grid :deep(td.el-table__cell) { padding: 5px 0; font-size: 13px; vertical-align: middle; }
.execution-quote-grid :deep(.cell) { padding: 0 8px; line-height: 19px; word-break: normal; overflow-wrap: anywhere; }
.execution-select-all { display: inline-flex; align-items: center; gap: 5px; white-space: nowrap; }
.execution-order-note { margin-top: 3px; color: #84520e; font-size: 11px; line-height: 1.4; }
.execution-order-note small { font-size: inherit; }
.execution-order-note a { display: block; color: #176f85; text-decoration: underline; }
.execution-factory-select { width: 100%; }
.execution-factory-select :deep(.el-select__placeholder) { position: static; transform: none; }
.execution-factory-option { display: flex; flex-wrap: wrap; align-items: baseline; gap: 2px 10px; min-width: 0; white-space: normal; line-height: 19px; }
.execution-factory-option > * { max-width: 100%; overflow-wrap: anywhere; }
.execution-factory-option strong { color: #18516b; font-variant-numeric: tabular-nums; }
.execution-factory-option time { color: #607787; font-size: 12px; }
.execution-factory-author { color: #607787; font-size: 11px; }
.factory-option-details { margin-top: 2px; color: #526a7b; font-size: 12px; font-weight: 400; line-height: 18px; text-align: left; white-space: pre-wrap; overflow-wrap: anywhere; }
:global(.execution-factory-popper .el-select-dropdown__item) { height: auto; min-height: 34px; padding-block: 5px; white-space: normal; line-height: 19px; }
.assignment-author { display:block;color:#607787; }
.assignment-workspace { padding-top:4px; }
.negotiation-instructions { white-space: pre-wrap; overflow-wrap: anywhere; }
.negotiation-table :deep(.negotiation-current-row td) { background: #f0f8fc; }
.negotiation-table :deep(td.el-table__cell) { cursor: pointer; }
.negotiation-product { padding: 0; border: 0; background: none; color: #284e60; font: inherit; font-weight: 600; cursor: pointer; }
.negotiation-product:hover { text-decoration: underline; }
.negotiation-terms header { display: flex; flex-wrap: wrap; align-items: baseline; gap: 4px 12px; padding: 8px 10px; color: #284e60; font-size: 13px; }
.negotiation-current-spec { min-width: 0; overflow-wrap: anywhere; color: #345367; }
.negotiation-start-hint { color: #526a7b; font-size: 12px; }
.negotiation-attachments { grid-column: 1 / -1; display: flex; flex-wrap: wrap; align-items: center; gap: 6px 10px; padding-top: 7px; border-top: 1px solid #edf2f6; }
.negotiation-files-label { flex: none; color: #526a7b; font-size: 12px; }
.negotiation-upload { position: relative; display: inline-flex; flex: none; align-items: center; gap: 5px; min-height: 26px; margin-left: auto; padding: 1px 8px; border: 1px solid #bfd5e1; border-radius: 4px; background: #f7fbfd; color: #17647c; cursor: pointer; font-size: 12px; line-height: 18px; }
.negotiation-upload:not(.negotiation-upload-disabled):hover { border-color: #6495ae; background: #edf7fb; }
.negotiation-upload:focus-within { outline: 2px solid #187992; outline-offset: 2px; }
.negotiation-upload-icon { width: 14px; height: 14px; }
.negotiation-upload input { position: absolute; inset: 0; width: 100%; height: 100%; opacity: 0; cursor: inherit; }
.negotiation-upload-disabled { opacity: .55; cursor: not-allowed; }
.negotiation-file-list { display: flex; flex: 1 1 180px; flex-wrap: wrap; gap: 4px; min-width: 0; margin: 0; padding: 0; list-style: none; }
.negotiation-file-list li { max-width: 100%; }
.negotiation-file-list .el-button { max-width: 100%; height: auto; padding: 2px 6px; border-radius: 4px; background: #eff5f8; color: #345367; text-align: left; white-space: normal; overflow-wrap: anywhere; }
.negotiation-file-list .el-button :deep(span) { display: block; min-width: 0; }
.negotiation-detail-heading { margin: 8px 0 0; padding: 7px 10px; color: #284e60; border-top: 1px solid #e1e8ed; font-size: 14px; }
.negotiation-table :deep(.el-input-group__prepend) { padding: 0 6px; }
.negotiation-editor-actions { display: flex; justify-content: flex-end; padding: 10px; border-top: 1px solid #e1e8ed; }
.negotiation-footer-buttons { display: flex; align-items: center; flex-wrap: wrap; gap: 8px; }
.negotiation-footer-buttons .el-button { margin-left: 0; }
.negotiation-footer-buttons .el-button--primary { --el-button-bg-color: #176f85; --el-button-border-color: #176f85; --el-button-hover-bg-color: #218399; --el-button-hover-border-color: #218399; }
.assignment-empty { display: flex; align-items: center; flex-wrap: wrap; gap: 8px 14px; padding: 12px; color: #526a7b; font-size: 13px; }
.assignment-empty :deep(.el-button) { padding: 0; min-height: 0; }
.quote-selection-toolbar { display: flex; align-items: center; gap: 12px; padding: 7px 10px; background: #f4f8fb; color: #345367; font-size: 13px; }
.selection-review-hint { margin: 0 0 10px; color: #526a7b; }
.quote-supplement { display: grid; gap: 6px; width: 100%; }
.quote-supplement .el-button { justify-self: start; }
.selection-error { display: block; margin-top: 4px; color: var(--el-color-danger-dark-2); }
.assignment-fields { display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:10px;padding: 8px 12px; }
.assignment-fields :deep(.el-date-editor),.assignment-fields :deep(.el-autocomplete) { width:100%; }
.assignment-fields :deep(.el-form-item) { margin-bottom: 0; }
@media (max-width: 650px) { .assignment-fields { grid-template-columns: 1fr; } }
.execution-menu-arrow { margin-left: 3px; }
.presale-reference-link { display: flex; min-height: 0; width: max-content; padding: 0; color: #557b90; font-size: 11px; }
.execution-quote-grid :deep(.el-checkbox) { height:22px; }
.quote-preview-details :deep(.el-descriptions__content) { white-space:pre-wrap; overflow-wrap:anywhere; }
.factory-quote-cards .quote-option { padding-right:170px; }
@media(max-width:800px) { .factory-quote-cards .quote-option { padding-right:12px; } }
</style>
