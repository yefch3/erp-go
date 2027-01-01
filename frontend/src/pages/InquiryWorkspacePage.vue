<template>
 <main class="business-workspace business-list inquiry-workspace inquiry-workspace--operations" :class="{'sales-detail-layout':!!item&&(view==='SALES'||view==='QUOTATIONS'),'logistics-detail':!!item&&view==='LOGISTICS','list-compact':!item,'logistics-compact':view==='LOGISTICS'&&!item}" v-loading="busy">
  <WorkflowPageHeader v-if="!item" :title="title" :description="subtitle">
   <template v-if="view==='SALES'" #actions><div class="heading-actions"><el-button @click="router.push('/sales/settings/inquiry-templates')">{{t('inquiryWorkspace.templates')}}</el-button><el-button class="mail-import-action" @click="router.push('/emails')">{{t('inquiryWorkspace.fromMailbox')}}</el-button></div></template>
  </WorkflowPageHeader>
  <el-card v-if="!item" class="business-list-panel inquiry-list-panel" shadow="never">
   <div class="business-list-toolbar toolbar list-toolbar"><el-input v-model="keyword" :placeholder="t(department?'inquiryWorkspace.departmentSearch':'inquiryWorkspace.search')" clearable @change="loadList"/><el-select v-model="state" clearable :placeholder="t('inquiryWorkspace.allStatuses')" @change="loadList"><el-option v-for="o in states" :key="o.value" :value="o.value" :label="o.label"/></el-select><el-button @click="loadList">{{t('common.refresh')}}</el-button><el-button v-if="listColumnOrder.customized.value" link class="column-reset" @click="listColumnOrder.reset">{{t('common.restoreColumnOrder')}}</el-button><el-button v-if="view==='SALES'&&canWrite" class="create-inquiry-action" type="primary" @click="openCreateDialog">{{t('inquiryWorkspace.uploadOrCreate')}}</el-button></div>
   <div class="inquiry-table-scroll"><el-table class="business-list-table inquiry-list-table" :class="{'inquiry-list-table--sales':view==='SALES','inquiry-list-table--hierarchy':view!=='LOGISTICS'}" :data="items" @sort-change="listSort.change" row-key="id" stripe :expand-row-keys="expandedInquiryIds" @row-dblclick="openFromRow">
    <el-table-column v-if="view!=='LOGISTICS'" type="expand" width="1" class-name="hidden-native-expander">
     <template #default="{row}">
      <div v-if="view==='PROCUREMENT'" class="hierarchy-context"><span><b>{{t('inquiryWorkspace.customer')}}</b>{{row.body.customer||'—'}}</span><span><b>{{t('inquiryWorkspace.owner')}}</b>{{row.owner||'—'}}</span></div>
      <div class="product-hierarchy"><section v-for="group in inquiryProductGroups(row)" :key="group.key" class="product-group"><button type="button" class="product-group__heading" :aria-expanded="isProductGroupExpanded(row.id,group.key)" @click="toggleProductGroup(row.id,group.key)"><el-icon class="product-group__chevron" :class="{'is-expanded':isProductGroupExpanded(row.id,group.key)}"><ArrowDown/></el-icon><strong>{{group.name}}</strong><span>{{t('inquiryWorkspace.list.specificationCount',{count:group.specifications.length})}}</span><span class="product-group__quantity">{{t('inquiryWorkspace.list.totalQuantity')}} {{groupedQuantity(group.products)}}</span></button><div v-show="isProductGroupExpanded(row.id,group.key)" class="specification-list"><div class="specification-list__header"><span>{{t('inquiryWorkspace.list.productDetails')}}</span><span>{{t('inquiryWorkspace.list.quantityUnit')}}</span></div><article v-for="specification in group.specifications" :key="specification.key" class="specification-row"><ComparisonSpecification :product-name="group.name" :text="inquiryProductDescription(specification.representative,row.body.template?.fields)" hide-name/><strong class="specification-row__quantity">{{groupedQuantity(specification.products)}}</strong></article></div></section><div v-if="!row.body.products?.length" class="empty-products">{{t('inquiryWorkspace.list.noProducts')}}</div></div>
     </template>
    </el-table-column>
    <el-table-column :prop="column.key" :sortable="!['productDetails', 'totalQuantity', 'productCount', 'weightVolume'].includes(column.key) ? 'custom' : false" v-for="column in listColumnOrder.columns.value" :key="column.key" :min-width="column.minWidth" :width="column.width" :align="view==='LOGISTICS'?'center':column.align" :class-name="column.className" :label-class-name="column.className" :show-overflow-tooltip="column.showOverflowTooltip">
     <template #header><ReorderableTableHeader :label="column.label" :hint="t('common.dragColumnHint')" :move-left-label="t('common.moveColumnLeft')" :move-right-label="t('common.moveColumnRight')" :can-move-left="listColumnOrder.canMoveLeft(column.key)" :can-move-right="listColumnOrder.canMoveRight(column.key)" @move-left="listColumnOrder.moveBy(column.key,-1)" @move-right="listColumnOrder.moveBy(column.key,1)"/></template>
     <template #default="{row}">
      <span v-if="column.key==='number'" class="inquiry-number">{{displayInquiryNumber(row)}}</span>
      <span v-else-if="column.key==='customerShort'">{{customerShortName(row)}}</span>
      <span v-else-if="column.key==='procurementCustomer'">{{row.customerDisplayName||row.body.customer?.trim()||'—'}}</span>
      <span v-else-if="column.key==='customer'" class="logistics-customer" :title="row.body.customer">{{row.body.customer||'—'}}</span>
      <span v-else-if="column.key==='owner'">{{row.owner||'—'}}</span>
      <button v-else-if="column.key==='productDetails'&&view==='PROCUREMENT'" type="button" class="product-summary" :aria-expanded="isInquiryExpanded(row.id)" @click.stop="toggleInquiryProducts(row)">
       <span class="product-summary__text">{{inquiryProductCounts(row)}}</span>
       <el-icon class="product-summary__chevron" :class="{'is-expanded':isInquiryExpanded(row.id)}"><ArrowDown/></el-icon>
      </button>
      <button v-else-if="column.key==='productDetails'" type="button" class="product-summary" :aria-expanded="isInquiryExpanded(row.id)" @click.stop="toggleInquiryProducts(row)"><span class="product-summary__main"><span class="product-summary__text" :title="inquiryProductSummary(row)">{{inquiryProductSummary(row)}}</span><span v-if="inquiryProductGroups(row).length>1" class="product-summary__count">+{{inquiryProductGroups(row).length-1}}</span><el-icon class="product-summary__chevron" :class="{'is-expanded':isInquiryExpanded(row.id)}"><ArrowDown/></el-icon></span></button>
      <span v-else-if="column.key==='productCount'">{{row.body.products?.length||0}}</span>
      <span v-else-if="column.key==='totalQuantity'" class="logistics-quantities"><span v-for="(quantity,index) in compactQuantityLines(row.body.products)" :key="index">{{quantity}}</span></span>
      <span v-else-if="column.key==='weightVolume'">{{productTotal(row.body.products,'weight')}} / {{productTotal(row.body.products,'volume')}}</span>
      <span v-else-if="column.key==='delivery'">{{row.body.delivery||'—'}}</span>
      <span v-else-if="column.key==='loadingPort'">{{row.body.loadingPort||'—'}}</span>
      <span v-else-if="column.key==='destinationPort'">{{row.body.destinationPort||'—'}}</span>
      <span v-else-if="column.key==='incoterm'">{{row.body.incoterm||'—'}}</span>
      <span v-else-if="column.key==='quoteCount'" class="quote-progress">{{view==='PROCUREMENT'?$t('workflowText.submittedLabel', { p0: row.procurementCount }):row.logisticsCount}}</span>
      <span v-else-if="column.key==='submittedAt'">{{displayTime(row.submittedAt)}}</span>
      <el-tag v-else-if="column.key==='status'" effect="light" :type="department?personalQuotePresentation(row).type:inquiryListStatus(row).type">{{department?stateLabel(row):inquiryListStatus(row).label}}</el-tag>
     </template>
    </el-table-column>
    <el-table-column :label="t('common.actions')" :min-width="view==='PROCUREMENT'?155:view==='LOGISTICS'?86:120" align="center" :fixed="view==='LOGISTICS'||view==='QUOTATIONS'?false:'right'"><template #default="{row}"><el-dropdown v-if="view==='SALES'" trigger="click" placement="bottom-end" @command="handleListAction($event,row)"><el-button class="list-more-actions">{{t('inquiryWorkspace.list.moreActions')}}<span class="more-arrow">▼</span></el-button><template #dropdown><el-dropdown-menu><el-dropdown-item command="view">{{t('inquiryWorkspace.list.view')}}</el-dropdown-item><el-dropdown-item v-if="auth.can('sales:inquiry:delete')&&row.canDelete" command="delete" divided class="danger-menu-item">{{t('inquiryWorkspace.list.delete')}}</el-dropdown-item></el-dropdown-menu></template></el-dropdown><el-button v-else :link="view==='QUOTATIONS'||view==='LOGISTICS'" :plain="view!=='QUOTATIONS'&&view!=='LOGISTICS'" type="primary" @click.stop="open(row)">{{listActionLabel(row)}}</el-button></template></el-table-column>
   </el-table></div>
   <el-pagination class="list-pagination" v-model:current-page="page" v-model:page-size="size" :page-sizes="[20,50,100]" :total="total" layout="total, sizes, prev, pager, next" @change="loadList"/>
  </el-card>
  <template v-else>
   <section class="detail-hero" :class="{'procurement-detail-hero':department}">
     <div v-if="department" class="procurement-detail-heading">
      <div class="procurement-detail-heading__identity">
       <h3>{{displayInquiryNumber(item)}}</h3>
       <el-tag :type="personalQuotePresentation(item).type" effect="light" size="small">{{stateLabel(item)}}</el-tag>
       <span v-if="item.body.title" class="procurement-detail-heading__title" :title="item.body.title">{{item.body.title}}</span>
      </div>
      <div class="procurement-detail-heading__meta">
       <span><b>{{t('inquiryWorkspace.customer')}}</b> {{item.body.customer||'—'}}</span>
       <span><b>{{t('inquiryWorkspace.owner')}}</b> {{item.owner||'—'}}</span>
       <span><b>{{t('inquiryWorkspace.delivery')}}</b> {{item.body.delivery||'—'}}</span>
      </div>
     </div>
     <div v-else><span class="detail-kicker">{{t(item.number?'inquiryWorkspace.detail.inquiryNo':'inquiryWorkspace.detail.creating')}}</span><h3>{{item.number?displayInquiryNumber(item):t('inquiryWorkspace.detail.newInquiry')}}</h3><div v-if="item.body.title" class="detail-title">{{item.body.title}}</div><div class="detail-meta"><el-tag :type="item.state==='INQUIRING'?'success':item.state==='WITHDRAWN'?'info':'warning'">{{stateLabel(item)}}</el-tag><span>{{t('inquiryWorkspace.detail.owner',{name:item.owner})}}</span><span>{{t('inquiryWorkspace.detail.products',{count:item.body.products.length})}}</span><span v-if="view!=='SALES'">{{t('inquiryWorkspace.detail.quotes',{count:item.quotes?.length||0})}}</span></div></div>
     <div class="detail-actions"><el-button v-if="view==='SALES'&&item.canEdit&&item.state!=='INQUIRING'&&auth.can('sales:inquiry:submit')" type="primary" @click="submit">{{item.state==='WITHDRAWN'?t('inquiryWorkspace.detail.resubmit'):t('inquiryWorkspace.detail.submit')}}</el-button><el-button v-if="department&&canWrite&&!editor" type="primary" @click="editQuote()">{{t(view==='PROCUREMENT'?'inquiryWorkspace.detail.addFactoryQuote':'inquiryWorkspace.detail.addLogisticsQuote')}}</el-button><el-dropdown trigger="click" placement="bottom-end" popper-class="inquiry-action-menu" @visible-change="moreOpen=$event" @command="handleMore"><el-button class="more-actions" :class="{'is-open':moreOpen}">{{t('inquiryWorkspace.detail.more')}}<span class="more-arrow" aria-hidden="true">▼</span></el-button><template #dropdown><el-dropdown-menu><el-dropdown-item command="back"><el-icon><Back/></el-icon><span>{{t('inquiryWorkspace.detail.back')}}</span></el-dropdown-item><el-dropdown-item command="reload"><el-icon><Refresh/></el-icon><span>{{t('inquiryWorkspace.detail.reload')}}</span></el-dropdown-item><el-dropdown-item v-if="view==='SALES'&&item.canEdit&&item.state!=='INQUIRING'" class="menu-action-save" command="save"><el-icon><DocumentChecked/></el-icon><span>{{t('inquiryWorkspace.detail.saveDraft')}}</span></el-dropdown-item><el-dropdown-item v-if="view==='SALES'&&item.canEdit&&item.state==='INQUIRING'" class="menu-action-withdraw" divided :disabled="!item.canWithdraw" command="withdraw"><el-icon><RefreshLeft/></el-icon><span>{{t('inquiryWorkspace.detail.withdraw')}}</span></el-dropdown-item></el-dropdown-menu></template></el-dropdown></div>
    </section>
    <el-alert v-if="(view==='SALES'||view==='QUOTATIONS')&&(item.readOnlyReason||item.withdrawReason)" :title="item.readOnlyReason||item.withdrawReason" type="info" :closable="false" show-icon/>
    <el-tabs v-model="detailTab" class="detail-tabs" :class="{'procurement-detail-tabs':department,'procurement-quote-editing':procurementQuoteEditing}">
     <el-tab-pane v-if="view!=='PROCUREMENT'" :label="t('inquiryWorkspace.detail.overview')" name="overview">
     <div class="overview-grid">
     <section class="business-card customer-card"><div class="section-title"><div><h3>{{t('inquiryWorkspace.detail.customerDelivery')}}</h3><p>{{t('inquiryWorkspace.detail.customerDeliveryHint')}}</p></div><el-button v-if="basicInfoEditable" type="primary" plain :loading="busy" @click="saveBasicInfo">{{t('inquiryWorkspace.detail.saveBasicInfo')}}</el-button></div><el-form label-position="top" :disabled="!basicInfoEditable" class="inquiry-fields"><el-form-item :label="t('inquiryWorkspace.customer')"><el-autocomplete v-if="basicInfoEditable" v-model="item.body.customer" :fetch-suggestions="customerSuggestions" :placeholder="t('inquiryWorkspace.detail.customerSearch')" clearable @select="selectCustomer" @input="customerTyped"><template #default="{item:option}"><div class="option-title">{{customerDisplayName(option)}}</div><span class="option-meta">{{customerOptionLabel(option)}}</span></template></el-autocomplete><el-input v-else v-model="item.body.customer" placeholder="—"/><SupplierNameCheck v-if="basicInfoEditable && !item.body.customerId && auth.can('masterdata:customer:read')" kind="customer" :name="item.body.customer || ''" selecting @choose="chooseMatchedCustomer"/></el-form-item><el-form-item :label="t('inquiryWorkspace.detail.contact')"><el-autocomplete v-if="basicInfoEditable" v-model="item.body.contact" :fetch-suggestions="contactSuggestions" :placeholder="t('inquiryWorkspace.detail.contactSearch')" clearable @select="selectContact" @input="contactTyped"><template #default="{item:option}"><div class="option-title">{{option.name}}</div><span class="option-meta">{{contactOptionLabel(option)}}</span></template></el-autocomplete><el-input v-else v-model="item.body.contact" placeholder="—"/></el-form-item><el-form-item :label="t('inquiryWorkspace.delivery')"><el-date-picker v-model="item.body.delivery" type="date" format="YYYY-MM-DD" value-format="YYYY-MM-DD" :placeholder="t('inquiryWorkspace.delivery')" style="width:100%"/></el-form-item><el-form-item :label="t('inquiryWorkspace.loadingPort')"><el-input v-model="item.body.loadingPort" placeholder="—"/></el-form-item><el-form-item :label="t('inquiryWorkspace.destinationPort')"><el-input v-model="item.body.destinationPort" placeholder="—"/></el-form-item><el-form-item :label="t('inquiryWorkspace.detail.remark')" class="wide"><el-input v-model="item.body.remark" type="textarea" :rows="2" placeholder="—"/></el-form-item></el-form></section>
     </div></el-tab-pane>
     <el-tab-pane :label="t('inquiryWorkspace.detail.productRequirements',{count:item.body.products.length})" name="products">
      <section v-if="department" class="business-card procurement-requirements">
       <div v-if="item.body.remark?.trim()" class="sales-remark">
        <strong>{{t('inquiryWorkspace.detail.salesRemark')}}</strong>
        <ClampedText :text="item.body.remark.trim()" :lines="2"/>
       </div>
       <InquiryProducts :products="item.body.products" :fields="templateFields" compact :combine-quantity="view==='LOGISTICS'">
        <template #actions>
         <el-tag v-if="item.body.template" :title="t('inquiryWorkspace.detail.requirementsHint')" effect="plain" size="small">{{templateName(item.body.template)}} · v{{item.body.template.version}}</el-tag>
         <el-button :icon="Download" :disabled="!item.body.products.length" size="small" @click="exportProducts">{{t('inquiryProducts.exportExcel')}}</el-button>
        </template>
       </InquiryProducts>
      </section>
      <section v-else class="business-card product-card"><div class="section-title"><div><h3>{{t('inquiryWorkspace.detail.requirementsTitle')}}</h3><p>{{t('inquiryWorkspace.detail.requirementsHint')}}</p></div><div class="template-actions"><template v-if="view==='SALES'&&editable"><span class="template-label">{{t('inquiryWorkspace.templates')}}</span><el-select :model-value="item.body.template?.id" :placeholder="t('inquiryWorkspace.detail.selectTemplate')" @change="changeTemplate"><el-option v-for="template in selectableTemplates" :key="template.id" :label="`${templateName(template)} · v${template.version}${template.status==='ACTIVE'?'':t('inquiryWorkspace.detail.historical')}`" :value="template.id"/></el-select><el-button type="primary" plain @click="addProduct">{{t('inquiryWorkspace.detail.addProduct')}}</el-button></template><el-tag v-else-if="item.body.template" effect="plain">{{templateName(item.body.template)}} · v{{item.body.template.version}}</el-tag><el-button :icon="Download" :disabled="!item.body.products.length" @click="exportProducts">{{t('inquiryProducts.exportExcel')}}</el-button></div></div><div v-if="view==='PROCUREMENT'&&item.body.remark?.trim()" class="sales-remark"><strong>{{t('inquiryWorkspace.detail.salesRemark')}}</strong><p>{{item.body.remark}}</p></div><el-collapse v-if="editor" v-model="requirementsOpen"><el-collapse-item :title="t('inquiryWorkspace.detail.viewRequirements')" name="products"><InquiryProducts :products="item.body.products" :fields="templateFields"/></el-collapse-item></el-collapse><InquiryProducts v-else :products="item.body.products" :fields="templateFields" :editable="!!editable" :inline-description="view!=='LOGISTICS'" @remove="item.body.products.splice($event,1)"/></section></el-tab-pane>
     <el-tab-pane v-if="view!=='SALES'" :label="view==='QUOTATIONS'?t('inquiryWorkspace.quoteComparisonCalculation'):t(view==='LOGISTICS'?'inquiryWorkspace.quotes.forwarderQuotes':'inquiryWorkspace.detail.submittedQuotes',{count:item.quotes?.length||0})" name="quotes">
     <div v-if="department&&item.body.remark?.trim()" class="sales-remark sales-remark--quotes"><strong>{{t('inquiryWorkspace.detail.salesRemark')}}</strong><ClampedText class="sales-remark__text" :text="item.body.remark.trim()" :lines="procurementQuoteEditing?2:3"/></div>
     <section v-if="!editor&&view!=='QUOTATIONS'" class="business-card quotes-section" :class="{'procurement-quotes':department}">
      <div v-if="!department" class="section-title">
       <div><h3>{{ quoteSectionTitle }}</h3><p>{{t('inquiryWorkspace.quotes.listHint')}}</p></div>
       <el-tag effect="plain">{{t('inquiryWorkspace.quotes.count',{count:item.quotes?.length||0})}}</el-tag>
      </div>
      <el-table :data="quotesSort.rows(item.quotes||[])" @sort-change="quotesSort.change" :max-height="500" stripe :empty-text="t('inquiryWorkspace.quotes.empty')">
       <el-table-column v-if="view==='LOGISTICS'" :label="t('inquiryWorkspace.quotes.oceanUnitPrice')" min-width="162">
        <template #default="{row:q}"><strong v-for="range in freightPriceRanges(q,item.body.products)" :key="range" class="rate-range">{{range}}</strong></template>
       </el-table-column>
       <el-table-column sortable="custom" prop="body.company" :label="t('inquiryWorkspace.quotes.quotingParty')" :min-width="department?142:180" show-overflow-tooltip/>
       <el-table-column sortable="custom" prop="kind" v-if="view!=='LOGISTICS'" :label="t('inquiryWorkspace.quotes.type')" :min-width="department?130:145"><template #default="{row:q}"><el-tag size="small" :type="q.kind==='PROCUREMENT'?'warning':'success'">{{q.kind==='PROCUREMENT'?quoteCategoryLabel(q.body.quoteCategory):t('inquiryWorkspace.quotes.forwarder')}}</el-tag></template></el-table-column>
       <el-table-column v-if="view==='LOGISTICS'" :label="t('inquiryWorkspace.quotes.routeCoverage')" min-width="180">
        <template #default="{row:q}"><span>{{freightRoute(q)}}</span><small>{{t('inquiryWorkspace.quotes.quotedProgress',{quoted:quotedCargoCount(q),total:item.body.products.length})}}</small></template>
       </el-table-column>
       <el-table-column v-else :label="t('inquiryWorkspace.quotes.content')" :min-width="department?145:250"><template #default="{row:q}"><strong class="compact-quote">{{quoteSummary(q)}}</strong><small>{{quoteSubline(q)}}</small></template></el-table-column>
       <el-table-column sortable="custom" prop="author" :label="t('inquiryWorkspace.quotes.author')" :min-width="department?118:180"><template #default="{row:q}">{{q.author||'—'}}<small>{{q.updatedBy&&q.updatedBy!==q.author?t('inquiryWorkspace.quotes.updatedBy',{name:q.updatedBy}):''}}</small></template></el-table-column>
       <el-table-column sortable="custom" prop="submittedAt" :label="t('inquiryWorkspace.submittedAt')" :min-width="department?132:155"><template #default="{row:q}">{{displayTime(q.submittedAt)}}</template></el-table-column>
       <el-table-column sortable="custom" prop="historical" :label="t('common.status')" :width="department?82:100"><template #default="{row:q}"><el-tag size="small" effect="plain" :type="q.historical?'info':q.submittedAt?'success':'warning'">{{quoteStatus(q)}}</el-tag></template></el-table-column>
       <el-table-column :label="t('common.actions')" :width="department?124:280" fixed="right">
        <template #default="{row:q}">
         <div v-if="department" class="procurement-quote-actions">
          <el-dropdown trigger="click" placement="bottom-end">
           <el-button link type="primary">{{t('inquiryWorkspace.list.moreActions')}}<span class="procurement-quote-actions__arrow" aria-hidden="true">▼</span></el-button>
           <template #dropdown>
            <el-dropdown-menu>
             <el-dropdown-item @click="preview=q">{{t('inquiryWorkspace.list.view')}}</el-dropdown-item>
             <el-dropdown-item v-if="q.canEdit" @click="editQuote(q)">{{t('inquiryWorkspace.quotes.edit')}}</el-dropdown-item>
             <el-dropdown-item v-else-if="canCopyQuote(q)" @click="editQuote(copyInquiryQuote(q))">{{t('inquiryWorkspace.personalQuotes.copy')}}</el-dropdown-item>
             <el-dropdown-item v-if="q.canDelete" :disabled="busy" class="danger-menu-item" @click="deleteQuote(q)">{{t('common.delete')}}</el-dropdown-item>
            </el-dropdown-menu>
           </template>
          </el-dropdown>
         </div>
         <template v-else><el-button v-if="q.canEdit" link type="primary" @click="editQuote(q)">{{t('inquiryWorkspace.quotes.edit')}}</el-button><el-button v-else-if="canCopyQuote(q)" link type="primary" @click="editQuote(copyInquiryQuote(q))">{{t('inquiryWorkspace.personalQuotes.copy')}}</el-button><el-button link type="primary" @click="preview=q">{{t('inquiryWorkspace.quotes.viewFull')}}</el-button><el-button v-if="q.canDelete" link type="danger" :disabled="busy" @click="deleteQuote(q)">{{t('common.delete')}}</el-button></template>
        </template>
       </el-table-column>
      </el-table>
     </section>
   <section v-if="editor" class="quote-editor" :class="{'factory-quote-editor':department}"><div class="quote-editor-heading"><div><h3>{{ quoteEditorTitle }}</h3><p v-if="!procurementQuoteEditing && view!=='LOGISTICS'">{{t('inquiryWorkspace.quotes.editorHint')}}</p></div><el-tag v-if="!procurementQuoteEditing && view!=='LOGISTICS'" effect="plain">{{t('inquiryWorkspace.quotes.originalQuote')}}</el-tag></div>
    <el-form :label-position="view==='LOGISTICS'?'left':'top'" :label-width="view==='LOGISTICS'?'102px':undefined" class="inquiry-fields" :class="{'freight-header-fields':view==='LOGISTICS'}"><template v-if="view==='PROCUREMENT'"><el-form-item :label="t('inquiryWorkspace.quotes.factorySupplier')"><el-select v-model="editor.body.company" filterable allow-create default-first-option clearable remote :remote-method="procurementCompanySearch" :loading="procurementCompanyLoading" :placeholder="t('inquiryWorkspace.quotes.selectOrType')" @visible-change="showProcurementCompanyOptions"><el-option v-for="option in procurementCompanyOptions" :key="option.value" :label="option.label" :value="option.value"/></el-select></el-form-item><el-form-item :label="t('inquiryWorkspace.quotes.quoteCategory')" required><el-select v-model="editor.body.quoteCategory" :placeholder="t('inquiryWorkspace.quotes.selectQuoteCategory')" @change="quoteCategoryChanged"><el-option v-for="category in quoteCategoryOptions" :key="category.value" :value="category.value" :label="category.label"/></el-select><small class="factory-quote-category-hint">{{t('inquiryWorkspace.quotes.editorHint')}}</small></el-form-item><el-form-item :label="t('inquiryWorkspace.quotes.currency')"><el-input v-model="editor.body.currency" maxlength="3" :disabled="!!procurementQuoteCurrency(editor.body.quoteCategory)"/></el-form-item><el-form-item :label="t('inquiryWorkspace.loadingPort')"><el-select v-model="editor.body.loadingPort" filterable allow-create default-first-option clearable remote :remote-method="portSearch" :loading="portLoading" :placeholder="t('inquiryWorkspace.quotes.portSelectOrType')" @visible-change="showPortOptions"><el-option v-for="option in portOptions" :key="option.value" :label="option.label" :value="option.value"/></el-select></el-form-item><el-form-item :label="t('inquiryWorkspace.quotes.unifiedDelivery')"><el-date-picker v-model="editor.body.delivery" type="date" value-format="YYYY-MM-DD"/></el-form-item>
     <el-form-item :label="t('inquiryWorkspace.quotes.validUntil')"><el-date-picker v-model="editor.body.validUntil" value-format="YYYY-MM-DD"/></el-form-item>
     <el-form-item :label="t('inquiryWorkspace.quotes.paymentTerms')">
      <el-autocomplete v-model="editor.body.paymentTerms" :fetch-suggestions="factoryPaymentSuggestions" :placeholder="t('inquiryWorkspace.quotes.selectOrType')" clearable/>
     </el-form-item>
     <el-form-item :label="t('inquiryWorkspace.quotes.attachments')" class="factory-quote-attachments"><input type="file" @change="upload($event,true)"/><el-tag v-for="a in editor.body.attachments" :key="a.key" closable @close="editor!.body.attachments=editor!.body.attachments.filter(x=>x.key!==a.key)">{{a.name}}</el-tag></el-form-item>
     <el-form-item :label="t('inquiryWorkspace.quotes.overallRemark')" class="wide"><el-input v-model="editor.body.remark" type="textarea" :autosize="{minRows:1,maxRows:4}"/></el-form-item>
    </template><template v-else>
      <el-form-item :label="t('inquiryWorkspace.quotes.forwarder')"><el-autocomplete v-model="editor.body.company" :fetch-suggestions="companySuggestions" :placeholder="t('inquiryWorkspace.quotes.shippingCompanyPlaceholder')" :trigger-on-focus="true" clearable/></el-form-item>
      <el-form-item class="freight-currency-field" :label="t('inquiryWorkspace.quotes.currency')"><el-select :model-value="freightCurrency" filterable allow-create default-first-option @change="changeFreightCurrency"><el-option v-for="ccy in freightCurrencyOptions" :key="ccy" :label="ccy" :value="ccy"/></el-select><small class="sales-currency">{{t('inquiryWorkspace.quotes.salesCurrency')}}</small><div v-if="nonUsdCurrencies.length" class="freight-inline-rates" :aria-label="t('inquiryWorkspace.quotes.exchangeRates')"><label v-for="currency in nonUsdCurrencies" :key="currency" class="exchange-rate-field"><span>1 USD =</span><el-input v-model="editor.body.exchangeRates[currency]" inputmode="decimal" :placeholder="t('inquiryWorkspace.quotes.exchangeRatePlaceholder')"><template #append>{{currency}}</template></el-input></label></div></el-form-item>
      <el-form-item :label="t('inquiryWorkspace.quotes.validUntil')"><el-date-picker v-model="editor.body.validUntil" value-format="YYYY-MM-DD"/></el-form-item>
      <el-form-item v-for="f in logisticsPorts" :key="f.key" :label="f.label"><el-input v-model="editor.body[f.key]"/></el-form-item>
      <el-form-item :label="t('inquiryWorkspace.quotes.transitDays')"><el-input v-model="editor.body.transitDays" :placeholder="t('inquiryWorkspace.quotes.durationExample')"/></el-form-item>
      <el-form-item :label="t('inquiryWorkspace.quotes.departure')"><el-date-picker v-model="editor.body.departure" value-format="YYYY-MM-DD"/></el-form-item>
      <el-form-item :label="t('inquiryWorkspace.quotes.arrival')"><el-date-picker v-model="editor.body.arrival" value-format="YYYY-MM-DD"/></el-form-item>
      <el-form-item :label="t('inquiryWorkspace.quotes.paymentTerms')"><el-input v-model="editor.body.paymentTerms"/></el-form-item>
      <el-form-item :label="t('inquiryWorkspace.quotes.vessel')"><el-input v-model="editor.body.vessel"/></el-form-item>
      <el-form-item :label="t('inquiryWorkspace.quotes.voyage')"><el-input v-model="editor.body.voyage"/></el-form-item>
      <el-form-item :label="t('inquiryWorkspace.quotes.attachments')" class="freight-attachment"><el-button size="small" @click="freightAttachmentInput?.click()">{{t('inquiryWorkspace.quotes.addAttachment')}}</el-button><input hidden ref="freightAttachmentInput" type="file" @change="upload($event,true)"/><el-tag v-for="a in editor.body.attachments" :key="a.key" closable @close="editor!.body.attachments=editor!.body.attachments.filter(x=>x.key!==a.key)">{{a.name}}</el-tag></el-form-item>
      <el-form-item :label="t('inquiryProducts.fields.remark')" class="freight-remark"><el-input v-model="editor.body.remark" type="textarea" :autosize="{minRows:1,maxRows:4}"/></el-form-item>
    </template></el-form>
     <template v-if="view==='PROCUREMENT'">
      <div class="factory-quote-products">
       <el-input v-model="productSearch" size="small" :placeholder="t('inquiryWorkspace.quotes.searchProducts')" @input="productPage=1"/>
       <div class="factory-quote-totals">
        <span>{{t('inquiryProducts.totalDemand')}} <strong>{{procurementTotals.quantity}}</strong></span>
        <span v-if="procurementTotals.weight!=='—'">{{t('inquiryProducts.totalWeight')}} <strong>{{procurementTotals.weight}}</strong></span>
        <span v-if="procurementTotals.volume!=='—'">{{t('inquiryProducts.totalVolume')}} <strong>{{procurementTotals.volume}}</strong></span>
        <span v-if="procurementSelectionState.count">{{t('inquiryProducts.selectedDemand')}} <strong>{{procurementTotals.selected}}</strong></span>
       </div>
       <el-select v-model="productFilter" size="small" @change="productPage=1">
        <el-option :label="t('inquiryWorkspace.quotes.allProducts')" value="all"/>
        <el-option :label="t('inquiryWorkspace.quotes.unquotedProducts')" value="unquoted"/>
        <el-option :label="t('inquiryWorkspace.quotes.quotedProducts')" value="quoted"/>
       </el-select>
       <el-dropdown trigger="click" :disabled="!procurementSelectionState.total||busy">
        <el-button size="small" :disabled="!procurementSelectionState.total||busy">{{t('inquiryWorkspace.bulkSelection.actions')}}<span class="procurement-quote-actions__arrow" aria-hidden="true">▼</span></el-button>
        <template #dropdown>
         <el-dropdown-menu>
          <el-dropdown-item :disabled="procurementSelectionState.checked||busy" @click="selectAllProcurementProducts">{{t('inquiryWorkspace.bulkSelection.selectAll')}}</el-dropdown-item>
          <el-dropdown-item :disabled="!procurementSelectionState.count||busy" @click="clearProcurementProducts">{{t('inquiryWorkspace.bulkSelection.clearAll')}}</el-dropdown-item>
         </el-dropdown-menu>
        </template>
       </el-dropdown>
       <strong class="factory-quote-selection-count" role="status">{{t('inquiryWorkspace.bulkSelection.progress',procurementSelectionState)}}</strong>
      </div>
      <div class="factory-quote-table-scroll">
       <table class="factory-quote-table" :class="{'has-factory-price':editor.body.quoteCategory==='REPROCESSING_CNY'}">
        <colgroup>
         <col class="factory-quote-table__check"/><col/><col class="factory-quote-table__quantity"/>
         <col v-if="editor.body.quoteCategory==='REPROCESSING_CNY'" class="factory-quote-table__price"/>
         <col class="factory-quote-table__price"/><col class="factory-quote-table__date"/>
         <col class="factory-quote-table__remark"/>
        </colgroup>
        <thead>
         <tr>
          <th scope="col" :title="t('inquiryWorkspace.bulkSelection.include')">{{t('inquiryWorkspace.bulkSelection.includeShort')}}</th>
          <th scope="col"><TableSortButton :sort="quoteEditorSort" :field="'product'">{{t('inquiryWorkspace.list.productDetails')}}</TableSortButton></th>
          <th scope="col"><TableSortButton :sort="quoteEditorSort" :field="'quantity'">{{t('inquiryWorkspace.list.quantityUnit')}}</TableSortButton></th>
          <th v-if="editor.body.quoteCategory==='REPROCESSING_CNY'" scope="col"><TableSortButton :sort="quoteEditorSort" :field="'factoryPrice'">{{t('inquiryWorkspace.quotes.exFactoryUnitPrice')}}</TableSortButton></th>
          <th scope="col"><TableSortButton :sort="quoteEditorSort" :field="'price'">{{quotePriceLabel(editor.body.quoteCategory)}}</TableSortButton></th>
          <th scope="col"><TableSortButton :sort="quoteEditorSort" :field="'delivery'">{{t('inquiryWorkspace.quotes.deliveryDate')}}</TableSortButton></th>
          <th scope="col"><TableSortButton :sort="quoteEditorSort" :field="'remark'">{{t('inquiryProducts.fields.remark')}}</TableSortButton></th>
         </tr>
        </thead>
        <tbody>
         <tr v-for="product in pagedQuoteProducts" :key="product.id" class="quote-specification-row">
          <td><el-checkbox :model-value="selectedProcurementIds.has(product.id)" :aria-label="`${t('inquiryWorkspace.bulkSelection.include')}: ${product.product}`" @change="toggleProduct(product.id,!!$event)"/></td>
          <td>
           <ComparisonSpecification :product-name="product.product" :text="inquiryProductDescription(product,templateFields)" hide-name/>
          </td>
          <td class="factory-quote-table__amount"><strong>{{groupedQuantity([product])}}</strong></td>
          <td v-if="editor.body.quoteCategory==='REPROCESSING_CNY'">
           <el-input :id="`quote-factoryPrice-${product.id}`"
            @focus="editingPriceId=product.id" @blur="editingPriceId=''"
            @keydown.enter.exact="advanceQuotePrice($event, () => nextProductInput(product.id, 'factoryPrice'))"
            :model-value="priceFor(product.id)?.factoryPrice??''" size="small" inputmode="decimal" :placeholder="t('inquiryWorkspace.quotes.exFactoryUnitPrice')" :aria-label="t('inquiryWorkspace.quotes.exFactoryUnitPrice')" @update:model-value="updateProcurementPrice(product.id,'factoryPrice',$event)" @paste="paste($event,product.id)"/>
          </td>
          <td>
           <el-input :id="`quote-price-${product.id}`"
            @focus="editingPriceId=product.id" @blur="editingPriceId=''"
            @keydown.enter.exact="advanceQuotePrice($event, () => nextProductInput(product.id, 'price'))"
            :model-value="priceFor(product.id)?.price??''" size="small" inputmode="decimal" :placeholder="quotePriceLabel(editor.body.quoteCategory)" :aria-label="quotePriceLabel(editor.body.quoteCategory)" @update:model-value="updateProcurementPrice(product.id,'price',$event)" @paste="paste($event,product.id)"/>
          </td>
          <td>
           <el-date-picker :model-value="priceFor(product.id)?.delivery??''" size="small" value-format="YYYY-MM-DD" :placeholder="editor.body.delivery||t('inquiryWorkspace.quotes.deliveryDate')" @update:model-value="updateProcurementPrice(product.id,'delivery',String($event??''))"/>
          </td>
          <td>
           <el-input :model-value="priceFor(product.id)?.remark??''" type="textarea" :autosize="{minRows:1,maxRows:5}" resize="none" size="small" :placeholder="t('inquiryWorkspace.quotes.specificationRemark')" :aria-label="t('inquiryWorkspace.quotes.specificationRemark')" @update:model-value="updateProcurementPrice(product.id,'remark',$event)"/>
          </td>
         </tr>
         <tr v-if="!pagedQuoteProducts.length"><td :colspan="editor.body.quoteCategory==='REPROCESSING_CNY'?7:6" class="empty-products">{{t('inquiryWorkspace.list.noProducts')}}</td></tr>
        </tbody>
       </table>
      </div>
      <p>{{quotePriceHint(editor.body.quoteCategory)}}</p>
      <el-pagination v-model:current-page="productPage" v-model:page-size="productSize" :page-sizes="[10,20,50,100]" :total="filteredProducts.length" layout="total, sizes, prev, pager, next"/>
     </template>
     <template v-else>


      <div class="logistics-section-title logistics-section-title--cargo"><div><h4>{{t('inquiryWorkspace.quotes.applicableCargo')}} <small>· {{t('inquiryWorkspace.quotes.cargoCount',{count:item.body.products.length})}}</small></h4></div><div class="freight-bulk-fill" role="group" :aria-label="t('inquiryWorkspace.quotes.bulkFill')"><span class="freight-bulk-fill__label"><b>{{t('inquiryWorkspace.quotes.batchPrice')}}</b></span><el-input v-model="freightFill.price" class="freight-bulk-fill__price" inputmode="decimal" clearable :placeholder="t('inquiryWorkspace.quotes.bulkFillRate')" :aria-label="t('inquiryWorkspace.quotes.oceanUnitPrice')"><template #suffix>{{freightFill.currency || freightCurrency}}</template></el-input><el-input v-if="freightOverrides" v-model="freightFill.currency" class="freight-bulk-fill__currency" maxlength="3" :placeholder="t('inquiryWorkspace.quotes.bulkFillCurrency')" :aria-label="t('inquiryWorkspace.quotes.currency')"/><el-input v-if="freightOverrides" v-model="freightFill.unit" class="freight-bulk-fill__unit" :placeholder="t('inquiryWorkspace.quotes.bulkFillUnit')" :aria-label="t('inquiryWorkspace.quotes.pricingUnit')"/><el-button :disabled="!freightSelectionState.count" @click="fillFreightColumns(false)">{{t('inquiryWorkspace.quotes.applySelected',{count:freightSelectionState.count})}}</el-button><el-button type="primary" plain :disabled="!item.body.products.length" @click="fillFreightColumns(true)">{{t('inquiryWorkspace.quotes.applyAll')}}</el-button><el-button link type="primary" :aria-expanded="freightOverrides" @click="freightOverrides=!freightOverrides">{{t('inquiryWorkspace.quotes.rowPricing')}}</el-button><el-button v-if="freightFillUndo" link type="primary" @click="undoFreightColumns">{{t('inquiryWorkspace.quotes.undoFill')}}</el-button></div></div>
      <ColumnFillRegion compact-hint :rows="item.body.products" :fields="freightOverrides?[{key:'price',column:3},{key:'currency',column:4},{key:'unit',column:5}]:[{key:'price',column:3}]" :can-fill-row="canFillFreightRow" :get-cell="getFreightCell" :set-cell="setFreightCell">
      <el-table :data="item.body.products" class="freight-rate-table" table-layout="fixed">
       <el-table-column :label="t('inquiryProducts.select')" width="62" align="center"><template #header><el-checkbox :model-value="freightSelectionState.checked" :indeterminate="freightSelectionState.indeterminate" :disabled="!item.body.products.length" :aria-label="t('inquiryWorkspace.quotes.selectAllCargo')" @change="toggleAllFreightProducts(!freightSelectionState.checked)"/></template><template #default="{row}"><el-checkbox :model-value="!!freightRateFor(row.id)" @change="toggleFreightProduct(row,!!$event)"/></template></el-table-column>
       <el-table-column :label="t('inquiryWorkspace.list.productDetails')" min-width="220"><template #default="{row}"><ComparisonSpecification :product-name="freightSpecification(row)" :hide-name="!freightSpecification(row)" :text="inquiryProductDescription(row,templateFields)"/></template></el-table-column>
       <el-table-column :label="t('inquiryWorkspace.quotes.requiredQuantity')" width="105" align="right"><template #default="{row}">{{row.quantity}} {{row.unit}}</template></el-table-column>
       <el-table-column :label="t('inquiryWorkspace.quotes.oceanUnitPrice')" width="195"><template #default="{row}"><el-input :model-value="freightRateFor(row.id)?.price ?? ''" inputmode="decimal" :placeholder="t('inquiryWorkspace.quotes.bulkFillRate')" :aria-label="t('inquiryWorkspace.quotes.oceanUnitPrice')" @update:model-value="setFreightPrice(row,$event)"><template v-if="!freightOverrides" #suffix>{{freightRateFor(row.id)?.currency || freightCurrency}} / {{freightRateFor(row.id)?.unit || row.unit || 'MT'}}</template></el-input><small v-if="freightRateFor(row.id)?.price && freightRateFor(row.id)!.currency.toUpperCase()!=='USD' && usdAmount(freightRateFor(row.id)!.price,freightRateFor(row.id)!.currency)!==null" class="usd-preview">{{usdPreview(freightRateFor(row.id)!.price,freightRateFor(row.id)!.currency)}}</small></template></el-table-column>
       <el-table-column :label="t('inquiryWorkspace.quotes.currency')" v-if="freightOverrides" width="100"><template #default="{row}"><el-input v-if="freightRateFor(row.id)" v-model="freightRateFor(row.id)!.currency" maxlength="3"/></template></el-table-column>
       <el-table-column :label="t('inquiryWorkspace.quotes.pricingUnit')" v-if="freightOverrides" width="105"><template #default="{row}"><el-input v-if="freightRateFor(row.id)" v-model="freightRateFor(row.id)!.unit" :placeholder="row.unit||'MT'"/></template></el-table-column>
      </el-table>
      </ColumnFillRegion>


      <div class="logistics-section-title"><div><h4>{{t('inquiryWorkspace.quotes.charges')}}</h4><p>{{t('inquiryWorkspace.quotes.chargesHint')}}</p></div><el-button @click="addCharge">{{t('inquiryWorkspace.quotes.addCharge')}}</el-button></div>
      <ColumnFillRegion :rows="editor.body.charges" :fields="[{key:'name',column:0},{key:'amount',column:2},{key:'currency',column:3},{key:'unit',column:4},{key:'quantity',column:5},{key:'remark',column:6}]">
      <el-table :data="editor.body.charges" :max-height="420" table-layout="fixed">
       <el-table-column :label="t('inquiryWorkspace.quotes.chargeName')" min-width="130"><template #default="{row}"><el-input v-model="row.name"/></template></el-table-column>
       <el-table-column :label="t('inquiryWorkspace.quotes.applicableCargo')" min-width="150"><template #default="{row}"><el-select v-model="row.allocationType" @change="chargeAllocationChanged(row)"><el-option value="DIRECT" :label="t('inquiryWorkspace.quotes.directProduct')"/><el-option value="PER_TON" :label="t('inquiryWorkspace.quotes.perTon')"/><el-option value="FIXED" :label="t('inquiryWorkspace.quotes.fixedShipment')"/></el-select><el-select v-if="row.allocationType==='DIRECT'" v-model="row.productId" :placeholder="t('inquiryWorkspace.quotes.selectProduct')"><el-option v-for="p in item.body.products" :key="p.id" :value="p.id" :label="p.product"/></el-select></template></el-table-column>
       <el-table-column :label="t('inquiryWorkspace.quotes.amount')" min-width="125"><template #default="{row}"><el-input v-model="row.amount" inputmode="decimal"/><small class="usd-preview">{{chargeUsdPreview(row)}}</small></template></el-table-column>
       <el-table-column :label="t('inquiryWorkspace.quotes.currency')" min-width="86"><template #default="{row}"><el-input v-model="row.currency" maxlength="3"/></template></el-table-column>
       <el-table-column :label="t('inquiryWorkspace.quotes.pricingUnit')" min-width="92"><template #default="{row}"><el-input v-model="row.unit"/></template></el-table-column>
       <el-table-column :label="t('inquiryWorkspace.quotes.billingQuantity')" min-width="90"><template #default="{row}"><el-input v-model="row.quantity" inputmode="decimal"/></template></el-table-column>
       <el-table-column :label="t('inquiryProducts.fields.remark')" min-width="130"><template #default="{row}"><el-input v-model="row.remark"/></template></el-table-column>
       <el-table-column width="64"><template #default="{$index}"><el-button link type="danger" @click="editor!.body.charges.splice($index,1)">{{t('common.remove')}}</el-button></template></el-table-column>
      </el-table>
      </ColumnFillRegion>
      <div v-if="Object.keys(chargeTotals(editor.body.charges)).length" class="charge-summary"><span v-for="(v,k) in chargeTotals(editor.body.charges)" :key="k">{{t('inquiryWorkspace.quotes.totalCharges',{currency:k,total:v})}}</span><strong>{{t('inquiryWorkspace.quotes.usdChargesTotal',{total:currentUsdChargeTotal})}}</strong></div>
     </template>
     <div class="toolbar" :class="{'factory-quote-footer':department}">
      <el-button v-if="department" class="factory-quote-footer__back" @click="editor=null">{{t('inquiryWorkspace.quotes.backToInquiry')}}</el-button>
      <el-button type="primary" @click="saveQuote(false)">{{t(procurementQuoteEditing&&!editor.submittedAt?'inquiryWorkspace.detail.saveDraft':'common.save')}}</el-button>
      <el-button v-if="!editor.submittedAt" type="success" @click="saveQuote(true)">{{t('inquiryWorkspace.quotes.submitQuote')}}</el-button>
      <el-button v-if="!department" @click="editor=null">{{t('inquiryWorkspace.quotes.backToInquiry')}}</el-button>
     </div>
     </section>
     </el-tab-pane>
     <el-tab-pane v-if="view==='QUOTATIONS'" :label="t('inquiryWorkspace.detail.customerOffer')" name="offer"></el-tab-pane>
    </el-tabs>
    <CustomerOfferEditor v-if="view==='QUOTATIONS'" v-show="detailTab==='quotes'||detailTab==='offer'" :case-id="item.id" :mode="detailTab==='offer'?'offer':'compare'" :source-version="item.quotes.map(q=>`${q.id}:${q.version}`).join(',')" @navigate="detailTab=$event"/>
   </template>
   <el-dialog v-model="uploadOpen" :title="t('procurementIntakes.uploadTitle')" width="min(720px,94vw)" destroy-on-close>
    <el-alert :title="t('procurementIntakes.uploadHint')" type="info" :closable="false" show-icon/>
    <el-form label-position="top" class="upload-form">
     <el-form-item :label="t('procurementIntakes.format')"><div class="upload-template"><el-select v-model="uploadForm.templateId" filterable :placeholder="t('procurementIntakes.templatePlaceholder')"><el-option value="" :label="t('procurementIntakes.autoRecognize')"/><el-option v-for="template in activeTemplates" :key="template.id" :value="String(template.id)" :label="`${templateName(template)} · v${template.version}`"/></el-select><el-button :disabled="!uploadForm.templateId" @click="downloadSelectedTemplate">{{t('procurementIntakes.downloadSelectedTemplate')}}</el-button></div><small>{{t('procurementIntakes.autoFormatHint')}}</small></el-form-item>
     <el-form-item :label="t('procurementIntakes.inquiryTitle')"><el-input v-model="uploadForm.title" :placeholder="t('procurementIntakes.titleAuto')"/></el-form-item>
     <el-form-item :label="t('inquiryWorkspace.customer')" required><el-select v-model="uploadForm.customerId" filterable remote :remote-method="searchUploadCustomers" :placeholder="t('procurementIntakes.customerPlaceholder')" style="width:100%" @change="uploadCustomerChanged"><el-option v-for="option in customerOptions" :key="option.id" :value="option.id" :label="customerOptionLabel(option)"/><template #footer v-if="uploadSearch && auth.can('masterdata:customer:read')"><SupplierNameCheck kind="customer" :name="uploadSearch" selecting @choose="chooseUploadCustomer"/></template></el-select></el-form-item>
     <el-form-item :label="t('procurementIntakes.contactOptional')"><el-select v-model="uploadForm.contactId" filterable clearable :disabled="!uploadForm.customerId" :placeholder="uploadForm.customerId?t('procurementIntakes.contactPlaceholder'):t('procurementIntakes.selectCustomerFirst')" style="width:100%"><el-option v-for="option in contactOptions" :key="option.id" :value="option.id" :label="`${option.name}${contactOptionLabel(option)?` · ${contactOptionLabel(option)}`:''}`"/></el-select></el-form-item>
     <el-form-item :label="t('procurementIntakes.contactEmail')"><el-input :model-value="selectedUploadContact?.email||''" readonly :placeholder="t('procurementIntakes.contactEmailAuto')"/></el-form-item>
     <el-form-item :label="t('procurementIntakes.standardFile')" required><input type="file" accept=".xlsx,.csv" @change="pickImportFile"/></el-form-item>
    </el-form>
    <template #footer><el-button @click="uploadOpen=false">{{t('common.cancel')}}</el-button><el-button @click="startManualInquiry">{{t('inquiryWorkspace.manualEntry')}}</el-button><el-button type="primary" :loading="busy" @click="importInquiry">{{t('procurementIntakes.uploadAndReview')}}</el-button></template>
   </el-dialog>
   <el-dialog :model-value="!!preview" :title="t('inquiryWorkspace.quotes.fullQuote')" width="92%" @close="preview=null"><template v-if="preview&&item"><div class="toolbar"><el-button v-for="a in preview.body.attachments" :key="a.key" link @click="download(a.key)">{{a.name}}</el-button></div><el-descriptions :column="3" border><el-descriptions-item v-if="preview.kind==='PROCUREMENT'" :label="t('inquiryWorkspace.quotes.quoteCategory')">{{quoteCategoryLabel(preview.body.quoteCategory)}}</el-descriptions-item><el-descriptions-item v-for="f in quoteDisplayFields" :key="f.key" :label="preview.kind==='PROCUREMENT'&&f.key==='remark'?t('inquiryWorkspace.quotes.overallRemark'):f.label">{{preview.body[f.key]||'—'}}</el-descriptions-item></el-descriptions><el-table v-if="preview.kind==='PROCUREMENT'" :data="pricePreviewSort.rows([...preview.body.prices,...(preview.body.draftPrices??[])])" @sort-change="pricePreviewSort.change" :max-height="480"><el-table-column :label="t('inquiryWorkspace.list.productDetails')" min-width="310"><template #default="{row}"><ComparisonSpecification :product-name="productFor(row.productId)?.product||''" :text="inquiryProductDescription(productFor(row.productId),templateFields)" hide-name/></template></el-table-column><el-table-column v-if="preview.body.quoteCategory==='REPROCESSING_CNY'" sortable="custom" prop="factoryPrice" :label="t('inquiryWorkspace.quotes.exFactoryUnitPrice')"/><el-table-column sortable="custom" prop="price" :label="quotePriceLabel(preview.body.quoteCategory)"/><el-table-column sortable="custom" prop="delivery" :label="t('inquiryWorkspace.quotes.deliveryDate')"><template #default="{row}">{{row.delivery||preview.body.delivery||'—'}}</template></el-table-column><el-table-column sortable="custom" prop="remark" :label="t('inquiryWorkspace.quotes.specificationRemark')" min-width="190"><template #default="{row}"><span class="factory-quote-preview-remark">{{row.remark}}</span></template></el-table-column></el-table><template v-else><p>{{t('inquiryWorkspace.quotes.applicableCargo')}}：{{preview.body.cargoIds?.length?preview.body.cargoIds.map(id=>productFor(id)?.product).join('、'):t('inquiryWorkspace.quotes.wholeShipment')}}</p><h4>{{t('inquiryWorkspace.quotes.productOceanFreight')}}</h4>
<el-table :data="freightPreviewSort.rows(preview.body.freightRates)" @sort-change="freightPreviewSort.change" :max-height="360">
 <el-table-column :label="t('inquiryProducts.fields.product')" min-width="170"><template #default="{row}">{{productFor(row.productId)?.product||'—'}}</template></el-table-column>
 <el-table-column :label="t('inquiryProducts.fields.specification')" min-width="180"><template #default="{row}">{{productFor(row.productId)?.specification||'—'}}</template></el-table-column>
 <el-table-column sortable="custom" prop="price" :label="t('inquiryWorkspace.quotes.oceanUnitPrice')" min-width="150"><template #default="{row}">{{row.currency}} {{row.price||'—'}} / {{row.unit}}</template></el-table-column>
 <el-table-column sortable="custom" prop="usdPrice" :label="t('inquiryWorkspace.offer.usdUnitPrice')" min-width="150"><template #default="{row}">USD {{row.usdPrice||(row.currency==='USD'?row.price:'—')}} / {{row.unit}}</template></el-table-column>
 <el-table-column sortable="custom" prop="remark" :label="t('inquiryProducts.fields.remark')" min-width="180"/>
</el-table>
<template v-if="preview.body.charges?.length"><h4>{{t('inquiryWorkspace.quotes.charges')}}</h4>
<el-table :data="preview.body.charges" :max-height="360"><el-table-column v-for="f in chargeFields" :key="f.key" :prop="f.key" :label="f.label"/></el-table>
</template><p v-for="(v,k) in preview.body.totals" :key="k">{{t('inquiryWorkspace.quotes.totalCharges',{currency:k,total:v})}}</p></template></template></el-dialog>
 </main>
</template>
<script setup lang="ts">
import TableSortButton from '../components/TableSortButton.vue'
import { useEditableSort, useTableSort } from '../lib/tableSort'
import { templateName } from '../lib/presetLabels'
import ColumnFillRegion from '../components/ColumnFillRegion.vue'
import {freightPriceRanges} from '../lib/productFreight'
import ClampedText from '../components/ClampedText.vue'
import {computed,h,onMounted,onUnmounted,reactive,ref,watch} from 'vue'
import {useRoute,useRouter} from 'vue-router'
import {useI18n} from 'vue-i18n'
import {ElMessage,ElMessageBox} from 'element-plus'
import {ArrowDown,Back,DocumentChecked,Download,Refresh,RefreshLeft} from '@element-plus/icons-vue'
import {get,post,quietErrors,saveBlob} from '../api'
import {isAxiosError} from 'axios'
import InquiryProducts from '../components/InquiryProducts.vue'
import ComparisonSpecification from '../components/ComparisonSpecification.vue'
import {comparisonProductDescription,comparisonProductFields} from '../lib/comparisonSpecifications'
import CustomerOfferEditor from '../components/CustomerOfferEditor.vue'
import ReorderableTableHeader from '../components/ReorderableTableHeader.vue'
import WorkflowPageHeader from '../components/WorkflowPageHeader.vue'
import {useLiveRefresh,type LiveRefresh} from '../lib/liveRefresh'
import SupplierNameCheck from '../components/masterdata/SupplierNameCheck.vue'
import {useAuthStore} from '../stores/auth'
import {copyInquiryQuote,personalQuotePresentation} from '../lib/personalQuoteStatus'
import { advanceQuotePrice, nextPriceRow } from '../lib/quotePriceNavigation'
import {emptyProcurementPrice,procurementPricesForSave,quoteSelectionState} from '../lib/procurementQuoteSelection'
import type {InquiryTemplate,TemplateField as ProductTemplateField} from '../lib/inquiryTemplates'
import {parseTableFile} from '../lib/attachmentExcel'
import {productsFromImportedSheet,selectImportTemplate} from '../lib/inquiryImport'
import {buildInquiryProductsXlsx,exportableInquiryFields,safeInquiryExportName} from '../lib/inquiryProductExport'
import {applyTemplateDefaults,blankBody,blankProduct,blankQuote,canonicalInquiryRouteID,pastePrices,chargeSubtotal,chargeTotals,productTotal,type FreightRate,type Inquiry,type InquiryTemplateSnapshot,type Result,type Quote,type QuoteBody,type Product} from '../lib/inquiryWorkspace'
import {freightSpecification,groupedQuantity,groupInquiryProducts,productSummary} from '../lib/inquiryList'
import {procurementQuoteCategories,procurementQuoteCategory,procurementQuoteCurrency} from '../lib/quoteClassification'
import {fillFreightTable,freightFillPatch,freightSelection,missingFreightPrices,pricedFreightRates,selectAllFreightRates,undoFreightFill,unselectAllFreightRates,type FreightFillInput,type FreightFillUndo} from '../lib/freightRateFill'
import {afterFailure,afterSuccess,idleGate,mayAttempt,shouldWarn,type RefreshGate} from '../lib/refreshBackoff'
import {useTableColumnOrder,type TableColumnDefinition} from '../composables/useTableColumnOrder'
import {customerDisplayName,customerOptionLabel} from '../lib/customerDisplay'
const listSort = useTableSort(() => { page.value = 1; void loadList() })
const quotesSort = useTableSort()
const pricePreviewSort = useTableSort()
const freightPreviewSort = useTableSort()

const props=defineProps<{view:'SALES'|'QUOTATIONS'|'PROCUREMENT'|'LOGISTICS'}>()
const {t,te,locale}=useI18n()
const view=computed(()=>props.view),route=useRoute(),router=useRouter(),auth=useAuthStore()
const title=computed(()=>view.value==='PROCUREMENT'?t('sourcing.title'):view.value==='LOGISTICS'?t('presalesShipping.workspaceTitle'):t(view.value==='SALES'?'inquiryWorkspace.inquiryTitle':'inquiryWorkspace.quotationTitle'))
const subtitle=computed(()=>view.value==='PROCUREMENT'?t('sourcing.subtitle'):view.value==='LOGISTICS'?t('presalesShipping.workspaceHint'):t(view.value==='SALES'?'inquiryWorkspace.inquirySubtitle':'inquiryWorkspace.quotationSubtitle'))
const department=computed(()=>view.value==='PROCUREMENT'||view.value==='LOGISTICS')
const canWrite=computed(()=>auth.can(view.value==='SALES'?'sales:inquiry:write':view.value==='PROCUREMENT'?'procurement:sourcing:write':'shipping:sourcing:write'))
const listColumnDefaults=computed<TableColumnDefinition[]>(()=>{
 const common={number:{key:'number',label:t('inquiryWorkspace.number'),minWidth:145},submittedAt:{key:'submittedAt',label:t('inquiryWorkspace.submittedAt'),minWidth:145,className:'hierarchy-time-column'},status:{key:'status',label:t('common.status'),minWidth:locale.value==='zh'?125:180}}
 if(view.value==='SALES')return[common.number,{key:'customerShort',label:t('inquiryWorkspace.list.customerShortName'),minWidth:155,showOverflowTooltip:true},{key:'productDetails',label:t('inquiryWorkspace.list.productDetails'),minWidth:300},common.submittedAt,common.status]
 if(view.value==='QUOTATIONS')return[
  {...common.number,minWidth:132,align:'center'},
  {key:'customerShort',label:t('inquiryWorkspace.list.customerShortName'),minWidth:144,align:'center',showOverflowTooltip:true},
  {key:'productDetails',label:t('inquiryWorkspace.list.productDetails'),minWidth:300},
  {...common.submittedAt,minWidth:140,align:'center'},
  {...common.status,align:'center'},
 ]
 if(view.value==='PROCUREMENT')return[
  {...common.number,minWidth:132},
  {key:'procurementCustomer',label:t('inquiryWorkspace.customer'),minWidth:150,showOverflowTooltip:true},
  {key:'productDetails',label:t('inquiryWorkspace.list.productDetails'),minWidth:190},
  {key:'delivery',label:t('inquiryWorkspace.delivery'),minWidth:105},
  {...common.submittedAt,minWidth:137,className:undefined},
  {...common.status,minWidth:locale.value==='zh'?100:180},
 ]
 return[{...common.number,minWidth:125},{key:'customer',label:t('inquiryWorkspace.customer'),minWidth:145},{key:'owner',label:t('inquiryWorkspace.owner'),minWidth:84},{key:'totalQuantity',label:t('inquiryWorkspace.totalQuantity'),minWidth:105},{key:'delivery',label:t('inquiryWorkspace.delivery'),minWidth:94},{key:'loadingPort',label:t('inquiryWorkspace.loadingPort'),minWidth:85},{key:'destinationPort',label:t('inquiryWorkspace.destinationPort'),minWidth:100},{...common.submittedAt,minWidth:122},common.status]
})
const listColumnOrder=useTableColumnOrder(computed(()=>({SALES:'inquiry-list',QUOTATIONS:'customer-quotation-list',PROCUREMENT:'procurement-sourcing-list',LOGISTICS:'logistics-sourcing-list'} as const)[view.value]),listColumnDefaults)
const item=ref<Inquiry|null>(null),items=ref<Inquiry[]>([]),total=ref(0),keyword=ref(''),state=ref(''),page=ref(1),size=ref(100),busy=ref(false),editor=ref<Quote|null>(null),preview=ref<Quote|null>(null),detailTab=ref('overview')
const compactProcurementDetail=computed(()=>view.value==='PROCUREMENT')
const procurementQuoteEditing=computed(()=>compactProcurementDetail.value&&!!editor.value)
// 自动刷新的重试状态，见 lib/refreshBackoff。
//
// 从前这里是一个 refreshSuspended 布尔：失败一次就永久置真，再没有任何东西
// 会把它翻回来，人只能手动刷。在中国大陆掉线率大约 0.2%，可每掉一次就废掉
// 那个会话的自动刷新——0.2% 的抖动被放大成「一整天看不到新数据」。
// 现在改成退避重试：失败了等一会儿再试，等待一次比一次长，成功一次就归零。
const refreshGate=ref<RefreshGate>(idleGate())
const moreOpen=ref(false)
interface CustomerOption {value:string;id:string;code:string;name:string;shortName:string}
interface ContactOption {value:string;id:string;name:string;department:string;title:string;email:string;isPrimary:boolean}
const customerOptions=ref<CustomerOption[]>([]),contactOptions=ref<ContactOption[]>([])
const uploadOpen=ref(false)
const uploadForm=reactive<{templateId:string;title:string;customerId:string;contactId:string;file:File|null}>({templateId:'',title:'',customerId:'',contactId:'',file:null})
const selectedUploadContact=computed(()=>contactOptions.value.find(option=>option.id===uploadForm.contactId))
const templates=ref<InquiryTemplate[]>([])
const activeTemplates=computed(()=>templates.value.filter(template=>template.status==='ACTIVE'))
const templateFields=computed(()=>item.value?.body.template?.fields)
const selectableTemplates=computed(()=>{const rows=[...activeTemplates.value];const current=item.value?.body.template;if(current&&!rows.some(row=>row.id===current.id))rows.push({...current,description:'',status:'SUPERSEDED',isDefault:false,isSystem:false,fieldCount:current.fields.length,createdByName:'',updatedAt:''});return rows})
const editable=computed(()=>view.value==='SALES'&&item.value?.canEdit&&item.value.state!=='INQUIRING')
const basicInfoEditable=computed(()=>view.value==='SALES'&&!!item.value?.canEdit)
const states=computed(()=>department.value?[{value:'WAITING',label:t('inquiryWorkspace.personalQuotes.waitingForMe')},{value:'MY_QUOTED',label:t('inquiryWorkspace.personalQuotes.myQuoted')},{value:'UPDATED',label:t('inquiryWorkspace.personalQuotes.quoteUpdated')}]:view.value==='SALES'?[{value:'UNSUBMITTED',label:t('inquiryWorkspace.statuses.unsubmitted')},{value:'INQUIRING',label:t('inquiryWorkspace.statuses.inquiring')},{value:'WITHDRAWN',label:t('inquiryWorkspace.statuses.withdrawn')}]:[{value:'INQUIRING',label:t('inquiryWorkspace.statuses.inquiring')},{value:'HAS_QUOTES',label:t('inquiryWorkspace.statuses.hasQuote')}])
const quoteSectionTitle=computed(()=>t(view.value==='QUOTATIONS'?'inquiryWorkspace.quotes.originalSupplierQuotes':view.value==='PROCUREMENT'?'inquiryWorkspace.quotes.factoryQuote':'inquiryWorkspace.quotes.shippingQuote'))
const freightEditorMode=ref<'newFreight'|'copyFreight'|'editFreight'>('newFreight')
const quoteEditorTitle=computed(()=>t(view.value==='LOGISTICS'?'inquiryWorkspace.quotes.'+freightEditorMode.value:'inquiryWorkspace.quotes.factoryQuote'))
const quoteCategoryOptions=computed(()=>procurementQuoteCategories.map(category=>({...category,label:t(category.labelKey)})))
const submittedProcurementQuotes=computed(()=>(item.value?.quotes||[]).filter(q=>q.kind==='PROCUREMENT'&&!!q.submittedAt))
const submittedLogisticsQuotes=computed(()=>(item.value?.quotes||[]).filter(q=>q.kind==='LOGISTICS'&&!!q.submittedAt))
const submittedProcurementQuoteGroups=computed(()=>[
 ...quoteCategoryOptions.value.map(category=>({...category,quotes:submittedProcurementQuotes.value.filter(q=>q.body.quoteCategory===category.value)})),
 {value:'UNCLASSIFIED',label:t('inquiryWorkspace.quotes.categories.unclassified'),quotes:submittedProcurementQuotes.value.filter(q=>!procurementQuoteCategory(q.body.quoteCategory))},
])
const submittedQuotesCount=computed(()=>submittedProcurementQuotes.value.length+submittedLogisticsQuotes.value.length)
function submittedCategoryProductRows(category:string){return submittedProcurementQuotes.value.flatMap(quote=>{if(category==='UNCLASSIFIED'?(!!procurementQuoteCategory(quote.body.quoteCategory)):quote.body.quoteCategory!==category)return[];return (quote.body.prices||[]).map(price=>({quote,price,product:productFor(price.productId)}))})}
const productFields=computed(()=>[{key:'product',label:t('inquiryProducts.fields.product'),width:180},{key:'specification',label:t('inquiryProducts.fields.specification'),width:190},{key:'delivery',label:t('inquiryProducts.fields.delivery'),width:150},{key:'weight',label:t('inquiryProducts.fields.weight'),width:100},{key:'volume',label:t('inquiryProducts.fields.volume'),width:100},{key:'packaging',label:t('inquiryProducts.fields.packaging'),width:130},{key:'remark',label:t('inquiryProducts.fields.remark'),width:190}])
type QuoteTextKey={ [K in keyof QuoteBody]-?: QuoteBody[K] extends string ? K : never }[keyof QuoteBody]
interface QuoteField {key:QuoteTextKey;label:string}
const logisticsPrimaryFields=computed<QuoteField[]>(()=>[{key:'vessel',label:t('inquiryWorkspace.quotes.vessel')},{key:'voyage',label:t('inquiryWorkspace.quotes.voyage')},{key:'loadingPort',label:t('inquiryWorkspace.loadingPort')},{key:'destinationPort',label:t('inquiryWorkspace.destinationPort')},{key:'transitDays',label:t('inquiryWorkspace.quotes.transitDays')}])
const logisticsPorts=computed(()=>logisticsPrimaryFields.value.filter(f=>['loadingPort','destinationPort'].includes(f.key)))
const logisticsFields=computed<QuoteField[]>(()=>[...logisticsPrimaryFields.value,{key:'route',label:t('inquiryWorkspace.quotes.route')}])
const quoteDisplayFields=computed<QuoteField[]>(()=>[{key:'company',label:t('inquiryWorkspace.quotes.factoryOrForwarder')},{key:'currency',label:t('inquiryWorkspace.quotes.currency')},{key:'delivery',label:t('inquiryWorkspace.quotes.unifiedDelivery')},{key:'validUntil',label:t('inquiryWorkspace.quotes.validUntil')},{key:'paymentTerms',label:t('inquiryWorkspace.quotes.paymentTerms')},...logisticsFields.value,{key:'departure',label:t('inquiryWorkspace.quotes.departure')},{key:'arrival',label:t('inquiryWorkspace.quotes.arrival')},{key:'remark',label:t('inquiryProducts.fields.remark')}])
const chargeFields=computed(()=>[{key:'name',label:t('inquiryWorkspace.quotes.chargeName'),width:140},{key:'amount',label:t('inquiryWorkspace.quotes.amount'),width:110},{key:'remark',label:t('inquiryProducts.fields.remark'),width:170}])
const productSearch=ref(''),productFilter=ref('all'),productPage=ref(1),productSize=ref(100),requirementsOpen=ref<string[]>([])
const procurementCompanyOptions=ref<{label:string;value:string}[]>([]),procurementCompanyLoading=ref(false)
let factoryPaymentOptions:Promise<{code:string;label:string}[]>|undefined
async function factoryPaymentSuggestions(query:string,done:(items:{value:string}[])=>void){
 factoryPaymentOptions??=get<{options:{code:string;label:string}[]}>('/options',{category:'PAYMENT_METHOD'},quietErrors)
  .then(data=>data.options??[])
  .catch(()=>{factoryPaymentOptions=undefined;return []})
 const keyword=query.trim().toLowerCase()
 const options=await factoryPaymentOptions
 done(options.filter(option=>[option.code,option.label].some(value=>value.toLowerCase().includes(keyword)))
  .map(option=>({value:option.label})))
}
const portOptions=ref<{label:string;value:string}[]>([]),portLoading=ref(false)
const nonUsdCurrencies=computed(()=>{
 const body=editor.value?.body;if(!body||view.value!=='LOGISTICS')return[]
 return [...new Set([...body.freightRates.map(row=>row.currency),...body.charges.map(row=>row.currency)].map(value=>value.trim().toUpperCase()).filter(value=>/^[A-Z]{3}$/.test(value)&&value!=='USD'))].sort()
})
function usdAmount(amount:string,currency:string):number|null{if(!amount.trim())return null;const value=Number(amount),code=currency.trim().toUpperCase();if(!Number.isFinite(value)||value<0)return null;if(code==='USD')return value;const rate=Number(editor.value?.body.exchangeRates?.[code]);return Number.isFinite(rate)&&rate>0?value/rate:null}
function usdPreview(amount:string,currency:string){if(!amount.trim())return t('inquiryWorkspace.quotes.usdEquivalentEmpty');const converted=usdAmount(amount,currency);return converted===null?t('inquiryWorkspace.quotes.exchangeRatePending'):t('inquiryWorkspace.quotes.usdEquivalent',{amount:converted.toFixed(4)})}
function chargeUsdPreview(row:{amount:string;quantity:string;currency:string}){const subtotal=chargeSubtotal(row.amount,row.quantity);return subtotal?usdPreview(subtotal,row.currency):t('inquiryWorkspace.quotes.usdEquivalentEmpty')}
const currentUsdChargeTotal=computed(()=>{if(!editor.value)return'—';let total=0;for(const row of editor.value.body.charges){const subtotal=chargeSubtotal(row.amount,row.quantity),converted=usdAmount(subtotal,row.currency);if(converted===null)return t('inquiryWorkspace.quotes.exchangeRatePending');total+=converted}return total.toFixed(2)})
// Keep a row visible while its price changes under the quoted/unquoted filter.
const editingPriceId = ref('')
function nextProductInput(id: string, field: 'price' | 'factoryPrice') {
 const next = nextPriceRow(filteredProducts.value, id)
 if (!next) return
 editingPriceId.value = ''
 const index = filteredProducts.value.findIndex(row => row.id === next)
 if (index < 0) return
 productPage.value = Math.floor(index / productSize.value) + 1
 return `quote-${field}-${next}`
}
const quoteEditorSort = useEditableSort(() => item.value?.body.products ?? [], (product, key) => {
  if (key === 'product') return [product.product, product.specification].join(' ')
  if (key === 'quantity') return product.quantity
  const price = priceFor(product.id)
  if (key === 'delivery') return price?.delivery
  if (key === 'remark') return price?.remark
  return key === 'factoryPrice' ? price?.factoryPrice : price?.price
}, () => { productPage.value = 1 })
watch(() => editor.value, quoteEditorSort.reset)
const filteredProducts=computed(()=>quoteEditorSort.rows(item.value?.body.products || []).filter(p=>(`${p.product} ${p.specification}`.toLowerCase().includes(productSearch.value.toLowerCase()))&&(productFilter.value==='all'||p.id===editingPriceId.value||(productFilter.value==='quoted')===hasProcurementPrice(p.id))))
const pagedQuoteProducts=computed(()=>filteredProducts.value.slice((productPage.value-1)*productSize.value,productPage.value*productSize.value))
const selectedProcurementIds=ref(new Set<string>())
const procurementTotals=computed(()=>{
 const products=item.value?.body.products||[]
 const selected=products.filter(product=>selectedProcurementIds.value.has(product.id))
 const format={locale:locale.value,separator:' + '}
 return {
  quantity:productTotal(products,'quantity','unit',format),
  weight:productTotal(products,'weight',undefined,format),
  volume:productTotal(products,'volume',undefined,format),
  selected:productTotal(selected,'quantity','unit',format),
 }
})
const procurementSelectionState=computed(()=>quoteSelectionState((item.value?.body.products||[]).map(p=>p.id),selectedProcurementIds.value))
watch(editor,quote=>{
 editingPriceId.value = ''
 selectedProcurementIds.value=new Set(quote?.kind==='PROCUREMENT'?quote.body.prices.map(row=>row.productId):[])
 if(quote?.kind==='PROCUREMENT'&&quote.body.draftPrices?.length){
  quote.body.prices.push(...quote.body.draftPrices)
  delete quote.body.draftPrices
 }
},{flush:'sync'})
watch(()=>filteredProducts.value.length,()=>{productPage.value=Math.min(productPage.value,Math.max(1,Math.ceil(filteredProducts.value.length/productSize.value)))})
function selectProcurementProducts(ids:string[],selected:boolean){
 const next=new Set(selectedProcurementIds.value)
 for(const id of ids){
  if(selected)next.add(id)
  else next.delete(id)
 }
 selectedProcurementIds.value=next
}
async function clearProcurementProducts(){
 if(!editor.value||!procurementSelectionState.value.count)return
 const currentEditor=editor.value
 try{await ElMessageBox.confirm(t('inquiryWorkspace.bulkSelection.clearConfirm'),t('inquiryWorkspace.bulkSelection.clearAll'),{type:'warning',confirmButtonText:t('inquiryWorkspace.bulkSelection.clearAll'),cancelButtonText:t('common.cancel')})}catch{return}
 if(editor.value!==currentEditor)return
 selectProcurementProducts((item.value?.body.products||[]).map(p=>p.id),false)
}
function selectAllProcurementProducts(){selectProcurementProducts((item.value?.body.products||[]).map(p=>p.id),true)}
function priceFor(id:string){return editor.value?.body.prices.find(p=>p.productId===id)}
function updateProcurementPrice(id:string,field:'factoryPrice'|'price'|'delivery'|'remark',value:string){
 if(!editor.value)return
 const row=priceFor(id)
 if(row)row[field]=value
 else if(value)editor.value.body.prices.push({...emptyProcurementPrice(id),[field]:value})
}
function hasProcurementPrice(id:string){
 const row=priceFor(id)
 return !!(row?.price?.trim()||row?.factoryPrice?.trim()||row?.fobPrice?.trim())
}
function productFor(id:string){return item.value?.body.products.find(p=>p.id===id)}
function quotedCargoCount(q:Quote){
 const priced=new Set((q.body.freightRates||[]).filter(r=>String(r.price??'').trim()!=='').map(r=>r.productId))
 return item.value?.body.products.filter(p=>priced.has(p.id)).length || 0
}
function freightRoute(q:Quote){
 const {loadingPort,destinationPort,route}=q.body
 if(!loadingPort&&!destinationPort)return route||'—'
 const ports=[loadingPort||'—',destinationPort||'—'].join(' → ')
 return route && loadingPort && destinationPort && route.includes(loadingPort) && route.includes(destinationPort)?route:ports
}
function quoteTotals(q:Quote){return(q.body.otherChargesTotalUsd||q.body.totalUsd)?t('inquiryWorkspace.quotes.usdChargesTotal',{total:q.body.otherChargesTotalUsd||q.body.totalUsd}):''}
function canCopyQuote(q:Quote){return canWrite.value&&department.value&&!q.historical&&q.submittedAt&&q.authorId!==String(auth.employeeId)}
function quoteSummary(q:Quote){const quoted=q.kind==='PROCUREMENT'?q.body.prices?.length||0:q.body.freightRates?.filter(rate=>String(rate.price??'').trim()!=='').length||0;return q.kind==='PROCUREMENT'||quoted>0?t('inquiryWorkspace.quotes.productCoverage',{quoted,total:item.value?.body.products.length||0,currency:q.body.currency||'—'}):quoteTotals(q)||t('inquiryWorkspace.quotes.waiting')}
function quoteSubline(q:Quote){return q.kind==='PROCUREMENT'?t('inquiryWorkspace.quotes.deliverySummary',{delivery:q.body.delivery||t('inquiryWorkspace.quotes.byProduct')}):t('inquiryWorkspace.quotes.shippingSummary',{carrier:q.body.company||q.body.carrier||t('inquiryWorkspace.quotes.carrierMissing'),route:q.body.route||t('inquiryWorkspace.quotes.routeMissing')})}
function quoteStatus(q:Quote){return t(q.historical?'inquiryWorkspace.quotes.historical':q.submittedAt?'inquiryWorkspace.quotes.submitted':'inquiryWorkspace.quotes.saved')}
function quoteCategoryLabel(value:string){const category=procurementQuoteCategory(value);return category?t(category.labelKey):t('inquiryWorkspace.quotes.categories.unclassified')}
function quoteCategoryChanged(value:string){if(!editor.value)return;const currency=procurementQuoteCurrency(value);if(currency)editor.value.body.currency=currency}
function quotePriceLabel(value:string){return t(value==='REPROCESSING_CNY'?'inquiryWorkspace.quotes.processingFee':value==='DIRECT_CFR_USD'?'inquiryWorkspace.offer.factoryCfrUnitPrice':'inquiryWorkspace.quotes.quotedUnitPrice')}
function quotePriceHint(value:string){return t(value==='REPROCESSING_CNY'?'inquiryWorkspace.quotes.processingFeeHint':'inquiryWorkspace.quotes.factoryPriceHint')}
function toggleProduct(id:string,yes:boolean){selectProcurementProducts([id],yes)}
function paste(e:ClipboardEvent,id:string){const text=e.clipboardData?.getData('text')||'';if(editor.value&&/[\t\n]/.test(text)){e.preventDefault();editor.value.body.prices=pastePrices(text,filteredProducts.value,editor.value.body.prices,id)}}
function displayTime(value:string){if(!value)return '—';const date=new Date(value);return Number.isNaN(date.getTime())?value:date.toLocaleString(locale.value,{year:'numeric',month:'2-digit',day:'2-digit',hour:'2-digit',minute:'2-digit',hour12:false})}
function stateLabel(r:Inquiry){return department.value?t(`inquiryWorkspace.personalQuotes.${personalQuotePresentation(r).key}`):({UNSUBMITTED:t('inquiryWorkspace.statuses.unsubmitted'),INQUIRING:t('inquiryWorkspace.statuses.inquiring'),WITHDRAWN:t('inquiryWorkspace.statuses.withdrawn')}[r.state]||r.state)}
function inquiryHasQuote(r:Inquiry){return Number(r.procurementCount||0)+Number(r.logisticsCount||0)>0}
function inquiryListStatus(r:Inquiry):{label:string;type:'success'|'primary'|'warning'|'info'}{if(r.state==='WITHDRAWN')return{label:t('inquiryWorkspace.statuses.withdrawn'),type:'info'};if(r.state==='UNSUBMITTED')return{label:t('inquiryWorkspace.statuses.unsubmitted'),type:'warning'};return inquiryHasQuote(r)?{label:t('inquiryWorkspace.statuses.hasQuote'),type:'success'}:{label:t('inquiryWorkspace.statuses.inquiring'),type:'primary'}}
const retryKeys=new Map<string,string>()
async function command(action:string,extra:object={}){const body={action,view:view.value,...extra};if(['list','get'].includes(action))return post<Result>('/inquiry-workspace',body, action === 'list' && !(view.value === 'QUOTATIONS' && state.value) ? { params: listSort.params() } : undefined);const fingerprint=JSON.stringify(body);let key=retryKeys.get(fingerprint);if(!key){key=crypto.randomUUID();retryKeys.set(fingerprint,key)}const r=await post<Result>('/inquiry-workspace',body,{headers:{'Idempotency-Key':key}});retryKeys.delete(fingerprint);return r}
function compactQuantityLines(products:Product[]){
 return productTotal(products||[],'quantity','unit').split('；').map(line=>line.replace(/^(\d+)\.(\d+)/,(_,whole,fraction)=>{const trimmed=fraction.replace(/0+$/,'');return trimmed?`${whole}.${trimmed}`:whole}))
}
function listActionLabel(row:Inquiry){const mine=row.personalQuoteStatus==='MY_QUOTED'||row.personalQuoteStatus==='UPDATED';if(view.value==='PROCUREMENT')return t(mine?'inquiryWorkspace.actions.factoryContinue':'inquiryWorkspace.actions.factoryNew');if(view.value==='LOGISTICS')return t(mine?'inquiryWorkspace.actions.logisticsContinueCompact':'inquiryWorkspace.actions.logisticsNewCompact');return t('inquiryWorkspace.actions.open')}
const expandedInquiryIds=ref<string[]>([])
const expandedProductKeys=ref<string[]>([])
function isInquiryExpanded(id:string){return expandedInquiryIds.value.includes(id)}
function toggleInquiryProducts(row:Inquiry){expandedInquiryIds.value=isInquiryExpanded(row.id)?expandedInquiryIds.value.filter(id=>id!==row.id):[...expandedInquiryIds.value,row.id]}
function inquiryProductGroups(row:Inquiry){return groupInquiryProducts(row.body.products||[])}
function inquiryProductCounts(row:Inquiry){
 const groups=inquiryProductGroups(row)
 const specs=groups.reduce((total,group)=>total+group.specifications.length,0)
 return t('inquiryWorkspace.list.productCounts',{specs,products:groups.length})
}
function inquiryProductSummary(row:Inquiry){const first=inquiryProductGroups(row)[0];return first?`${first.name} · ${t('inquiryWorkspace.list.specificationCount',{count:first.specifications.length})}`:'—'}
function inquiryCustomerOption(row:Inquiry){const customerId=String(row.body.customerId||'');const snapshot=row.body.customer?.trim().toLocaleLowerCase()||'';return customerOptions.value.find(option=>option.id===customerId)||customerOptions.value.find(option=>snapshot&&[option.name,option.shortName].some(name=>name?.trim().toLocaleLowerCase()===snapshot))}
function customerShortName(row:Inquiry){return customerDisplayName(inquiryCustomerOption(row))||row.body.customer?.trim()||'—'}
function productGroupStateKey(inquiryId:string,groupKey:string){return `${inquiryId}:${groupKey}`}
function isProductGroupExpanded(inquiryId:string,groupKey:string){return expandedProductKeys.value.includes(productGroupStateKey(inquiryId,groupKey))}
function toggleProductGroup(inquiryId:string,groupKey:string){const key=productGroupStateKey(inquiryId,groupKey);expandedProductKeys.value=isProductGroupExpanded(inquiryId,groupKey)?expandedProductKeys.value.filter(value=>value!==key):[...expandedProductKeys.value,key]}
function displayInquiryNumber(row:Inquiry){
 if(row.displayInquiryNo)return row.displayInquiryNo
 const match=/^SC-(\d{2})(\d{2})(\d{2})-(\d+)$/.exec(row.number||'')
 return match?`INQ-${match[1]}${match[2]}${match[3]}-${match[4].slice(-3).padStart(3,'0')}`:row.number
}
function inquiryProductDescription(product:Product|undefined,fields:ProductTemplateField[]=[]){
 if(!product)return '—'
 const values=comparisonProductFields(product,fields,key=>{
  const localeKey=`inquiryProducts.fields.${key}`
  return te(localeKey)?t(localeKey):key
 })
 return comparisonProductDescription(product,values)
}
async function handleListAction(action:string,row:Inquiry){
 if(action==='view'){await open(row);return}
 if(action!=='delete'||!auth.can('sales:inquiry:delete')||!row.canDelete)return
 const number=displayInquiryNumber(row)
 try{await ElMessageBox.confirm(t('inquiryWorkspace.list.deleteConfirm',{number}),t('inquiryWorkspace.list.deleteTitle'),{type:'warning',confirmButtonText:t('inquiryWorkspace.list.confirmDelete'),cancelButtonText:t('common.cancel')})}catch{return}
 busy.value=true
 try{await command('delete',{id:row.id});expandedInquiryIds.value=expandedInquiryIds.value.filter(id=>id!==row.id);await loadList();ElMessage.success(t('inquiryWorkspace.list.deleted'))}finally{busy.value=false}
}
let listRequest=0
async function loadList(){
 const request=++listRequest
 if((view.value==='SALES'||view.value==='QUOTATIONS')&&!customerOptions.value.length){try{await loadCustomerOptions()}catch{/* 客户简称查询失败时使用询盘内的客户名称。 */}}
 if(view.value==='QUOTATIONS'&&state.value){
  const matches:Inquiry[]=[];let sourcePage=1,sourceTotal=0
  do{const r=await command('list',{page:sourcePage,size:100,keyword:keyword.value,state:''});if(request!==listRequest)return;sourceTotal=r.total;matches.push(...r.items.map(i=>normalizeInquiry(i)!).filter(i=>state.value==='HAS_QUOTES'?inquiryHasQuote(i):!inquiryHasQuote(i)));if(!r.items.length)break;sourcePage++}while((sourcePage-1)*100<sourceTotal)
  total.value=matches.length;page.value=Math.min(page.value,Math.max(1,Math.ceil(matches.length/size.value)));items.value=listSort.rows(matches, { customerShort: customerShortName, number: displayInquiryNumber, status: row => inquiryHasQuote(row) ? 'HAS_QUOTES' : row.state }).slice((page.value-1)*size.value,page.value*size.value);return
 }
 const r=await command('list',{page:page.value,size:size.value,keyword:keyword.value,state:state.value});if(request!==listRequest)return;items.value=r.items.map(i=>normalizeInquiry(i)!);total.value=r.total
}

// 失败之后记一次，并决定要不要弹提示。只在**第一次**失败时弹：之后一直在
// 后台退避重试，每次都弹的话，网络不好的那半小时里人会收到一串一模一样的
// 红条，反而盖住真正要看的东西。恢复之后再坏会重新提醒——那是新的一轮。
function noteRefreshFailure(){
 refreshGate.value=afterFailure(refreshGate.value,Date.now())
 if(shouldWarn(refreshGate.value))ElMessage.error(t('inquiryWorkspace.messages.refreshFailed'))
}
// 返回是否拉成功：失败的那次由 liveRefresh 记着，退避窗口过了再补。
async function reload():Promise<boolean>{
 try{
  if(item.value?.id){const r=await command('get',{id:item.value.id});item.value=normalizeInquiry(r.item)}else await loadList()
  refreshGate.value=afterSuccess()
  return true
 }catch(e){
  if(isAxiosError(e)&&[403,404].includes(e.response?.status||0)){item.value=null;preview.value=null;await router.replace({query:{}});await loadList();return true}
  noteRefreshFailure()
  return false
 }
}
 function initialDetailTab(){return view.value==='SALES'||view.value==='QUOTATIONS'?'overview':'products'}
function normalizeQuote(q:Quote){q.body.prices??=[];q.body.freightRates??=[];q.body.charges??=[];q.body.exchangeRates??={};q.body.totals??={};q.body.totalUsd??='';q.body.otherChargesTotalUsd??=q.body.totalUsd||'';q.body.quoteCategory??='';q.body.incoterm??='';q.body.cargoIds??=[];q.body.attachments??=[];return q}
function normalizeInquiry(inquiry:Inquiry|undefined):Inquiry|null{if(!inquiry)return null;inquiry.body.title??='';inquiry.body.customerId??='';const customer=inquiryCustomerOption(inquiry);if(customer)inquiry.body.customer=customerDisplayName(customer);inquiry.body.contactId??='';inquiry.body.products??=[];inquiry.body.attachments??=[];inquiry.quotes??=[];inquiry.quotes.forEach(normalizeQuote);inquiry.body.products.forEach(product=>{product.customFields??={}});return inquiry}
async function open(r:Inquiry){editor.value=null;detailTab.value=initialDetailTab();const out=await command('get',{id:r.id});item.value=normalizeInquiry(out.item);refreshGate.value=afterSuccess();await router.replace({query:{...route.query,id:r.id}})}
async function openFromRow(row:Inquiry,_column:unknown,event:MouseEvent){const target=event.target instanceof Element?event.target:null;if(target?.closest('button,a,input,textarea,select,.el-checkbox,.el-select,.el-date-editor,.el-dropdown,.el-table__expanded-cell'))return;await open(row)}
async function back(){if(editor.value||basicInfoEditable.value){await ElMessageBox.confirm(t('inquiryWorkspace.messages.backConfirm'),t('inquiryWorkspace.messages.notice'))}item.value=null;editor.value=null;await router.replace({query:{}});await loadList()}
function templateSnapshot(template:InquiryTemplate):InquiryTemplateSnapshot{return{id:template.id,templateCode:template.templateCode,version:template.version,name:template.name,fields:(template.fields||[]).map(field=>({...field})).sort((a,b)=>a.sortOrder-b.sortOrder)}}

function exportFieldName(field:{fieldKey:string;displayName:string}){const key=`inquiryProducts.fields.${field.fieldKey}`;return te(key)?t(key):field.displayName}
function exportProducts(){
 if(!item.value?.body.products.length)return
 const fields=exportableInquiryFields(templateFields.value).map(field=>({...field,displayName:exportFieldName(field)}))
 const data=buildInquiryProductsXlsx(item.value.body.products,fields,t('inquiryProducts.sheetName'))
 saveBlob(new Blob([data],{type:'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet'}),safeInquiryExportName(displayInquiryNumber(item.value)))
 ElMessage.success(t('inquiryProducts.exported'))
}
async function loadTemplates(){if(view.value!=='SALES')return;const data=await get<{templates:InquiryTemplate[]}>('/inquiry-templates');templates.value=data.templates||[]}
function create(){const body=blankBody(),template=activeTemplates.value.find(row=>row.isDefault)||activeTemplates.value[0];if(template){body.template=templateSnapshot(template);body.products.forEach(product=>applyTemplateDefaults(product,body.template!.fields))}detailTab.value='overview';item.value={id:'',number:'',displayInquiryNo:'',ownerId:'',owner:t('inquiryWorkspace.messages.currentSales'),state:'UNSUBMITTED',revision:0,submittedAt:'',body,quotes:[],procurementCount:0,logisticsCount:0,canEdit:true,canDelete:false,sourceMailId:'',legacy:false}}
function changeTemplate(id:string){if(!item.value)return;const template=activeTemplates.value.find(row=>row.id===id);if(!template)return;item.value.body.template=templateSnapshot(template);item.value.body.products.forEach(product=>applyTemplateDefaults(product,item.value!.body.template!.fields))}
function addProduct(){if(!item.value)return;const product=blankProduct();applyTemplateDefaults(product,item.value.body.template?.fields||[]);item.value.body.products.push(product)}
async function save(notify=true){if(!item.value)return;busy.value=true;try{const r=await command('save',{id:item.value.id,revision:item.value.revision,body:item.value.body});item.value=normalizeInquiry(r.item);if(notify)ElMessage.success(t('inquiryWorkspace.messages.saved'))}finally{busy.value=false}}
async function saveBasicInfo(){
 if(!item.value||busy.value)return
 if(item.value.state!=='INQUIRING'){await save();return}
 busy.value=true
 try{const r=await command('updateBasic',{id:item.value.id,revision:item.value.revision,body:item.value.body});item.value=normalizeInquiry(r.item);ElMessage.success(t('inquiryWorkspace.messages.basicInfoSaved'))}finally{busy.value=false}
}
async function submit(){
 if(busy.value)return
 try{
  await save(false)
  if(!item.value)return
  busy.value=true
  const r=await command('submit',{id:item.value.id,revision:item.value.revision})
  item.value=normalizeInquiry(r.item)
  ElMessage.success(t('inquiryWorkspace.messages.submitted'))
 }catch{
  // The API interceptor displays the server error. Saving alone is not submission.
 }finally{busy.value=false}
}
async function withdraw(){
 if(!item.value||busy.value)return
 try{
  await ElMessageBox.confirm(t('inquiryWorkspace.messages.withdrawConfirm'),t('inquiryWorkspace.detail.withdraw'),{type:'warning'})
  busy.value=true
  const r=await command('withdraw',{id:item.value.id,revision:item.value.revision})
  item.value=normalizeInquiry(r.item)
  ElMessage.success(t('inquiryWorkspace.messages.withdrawn'))
 }catch{
  // Cancellation needs no toast; request failures are shown by the API interceptor.
 }finally{busy.value=false}
}
async function handleMore(commandName:string){
 try{if(commandName==='back')await back();else if(commandName==='reload')await reload();else if(commandName==='save')await save();else if(commandName==='withdraw')await withdraw()}
 catch{ /* Dialog cancellation or an error already displayed by the API interceptor. */ }
}
async function loadCustomerOptions(keyword=''){const data=await get<{customers:{id:string;code:string;name:string;shortName:string}[]}>('/sourcing-customer-options',{page_size:200,keyword});customerOptions.value=(data.customers||[]).map(option=>({...option,shortName:option.shortName||'',value:customerDisplayName(option)}))}
async function customerSuggestions(query:string,done:(items:CustomerOption[])=>void){try{await loadCustomerOptions(query);const needle=query.trim().toLowerCase();done(customerOptions.value.filter(option=>!needle||`${option.code} ${option.shortName} ${option.name}`.toLowerCase().includes(needle)).slice(0,50))}catch{done([])}}
async function loadContactOptions(customerId:string){if(!customerId){contactOptions.value=[];return}const data=await get<{contacts:Omit<ContactOption,'value'>[]}>(`/sourcing-customer-options/${customerId}/contacts`);contactOptions.value=(data.contacts||[]).map(option=>({...option,value:option.name}))}
async function contactSuggestions(query:string,done:(items:ContactOption[])=>void){try{if(item.value?.body.customerId&&!contactOptions.value.length)await loadContactOptions(item.value.body.customerId);const needle=query.trim().toLowerCase();done(contactOptions.value.filter(option=>!needle||`${option.name} ${option.department} ${option.title} ${option.email}`.toLowerCase().includes(needle)).slice(0,50))}catch{done([])}}
const uploadSearch=ref('')
async function searchUploadCustomers(name:string){uploadSearch.value=name;await loadCustomerOptions(name)}
async function matchingCustomer(id:string){
  const {customer}=await get<{customer:CustomerOption}>('/customers/'+id)
  const option={...customer,value:customerDisplayName(customer)}
  if (!customerOptions.value.some(row=>row.id===id)) customerOptions.value.push(option)
  return option
}
async function chooseMatchedCustomer(row:{id:string}){await selectCustomer(await matchingCustomer(row.id))}
async function chooseUploadCustomer(row:{id:string}){await matchingCustomer(row.id);uploadForm.customerId=row.id;await uploadCustomerChanged(row.id)}
async function selectCustomer(option:CustomerOption){if(!item.value)return;item.value.body.customerId=option.id;item.value.body.customer=customerDisplayName(option);item.value.body.contactId='';contactOptions.value=[];await loadContactOptions(option.id);if(!item.value.body.contact){const primary=contactOptions.value.find(contact=>contact.isPrimary)||contactOptions.value[0];if(primary)selectContact(primary)}}
function customerTyped(){if(item.value)item.value.body.customerId='';contactOptions.value=[];if(item.value)item.value.body.contactId=''}
function selectContact(option:ContactOption){if(!item.value)return;item.value.body.contactId=option.id;item.value.body.contact=option.name}
function contactTyped(){if(item.value)item.value.body.contactId=''}
function contactOptionLabel(option:ContactOption){return [[option.department,option.title].filter(Boolean).join(' / '),option.email,option.isPrimary?t('inquiryWorkspace.messages.primaryContact'):''].filter(Boolean).join(' · ')}
async function openCreateDialog(){uploadForm.templateId='';uploadForm.title='';uploadForm.customerId='';uploadForm.contactId='';uploadForm.file=null;contactOptions.value=[];if(!templates.value.length)await loadTemplates();await loadCustomerOptions();uploadOpen.value=true}
async function uploadCustomerChanged(customerId:string){uploadForm.contactId='';await loadContactOptions(customerId)}
function pickImportFile(event:Event){const input=event.target as HTMLInputElement,file=input.files?.[0]||null;if(file&&!/\.(xlsx|csv)$/i.test(file.name)){ElMessage.error(t('inquiryWorkspace.messages.invalidImportFile'));input.value='';uploadForm.file=null;return}if(file&&file.size>8*1024*1024){ElMessage.error(t('inquiryWorkspace.messages.fileTooLarge'));input.value='';uploadForm.file=null;return}uploadForm.file=file}
function downloadSelectedTemplate(){if(uploadForm.templateId)window.open(`/api/inquiry-templates/${uploadForm.templateId}/download`,'_blank','noopener')}
function startManualInquiry(){uploadOpen.value=false;create()}
function fileTitle(name:string){return name.replace(/\.(xlsx|csv)$/i,'').trim()||t('inquiryWorkspace.messages.defaultImportTitle')}
async function importInquiry(){if(!uploadForm.customerId){ElMessage.error(t('inquiryWorkspace.messages.customerRequired'));return}if(!uploadForm.file){ElMessage.error(t('inquiryWorkspace.messages.importFileRequired'));return}busy.value=true;try{const workbook=await parseTableFile(uploadForm.file.name,await uploadForm.file.arrayBuffer(),{maxRows:10001});const sheet=workbook.sheets[0];if(!sheet)throw new Error(t('inquiryWorkspace.messages.noReadableSheet'));const selected=selectImportTemplate(sheet.columns,activeTemplates.value,uploadForm.templateId);const customer=customerOptions.value.find(option=>option.id===uploadForm.customerId);const contact=uploadForm.contactId?contactOptions.value.find(option=>option.id===uploadForm.contactId):undefined;if(!customer||(uploadForm.contactId&&!contact))throw new Error(t('inquiryWorkspace.messages.customerChanged'));const body=blankBody();body.title=uploadForm.title.trim()||fileTitle(uploadForm.file.name);body.customerId=customer.id;body.customer=customerDisplayName(customer);body.contactId=contact?.id||'';body.contact=contact?.name||'';body.template=templateSnapshot(selected);body.products=productsFromImportedSheet(sheet,selected);body.attachments=[];item.value={id:'',number:'',displayInquiryNo:'',ownerId:'',owner:t('inquiryWorkspace.messages.currentSales'),state:'UNSUBMITTED',revision:0,submittedAt:'',body,quotes:[],procurementCount:0,logisticsCount:0,canEdit:true,canDelete:false,sourceMailId:'',legacy:false};await save(false);await storeAttachment(uploadForm.file,false);await save(false);uploadOpen.value=false;detailTab.value='products';ElMessage.success(t('inquiryWorkspace.messages.imported',{count:body.products.length}))}catch(error){ElMessage.error(error instanceof Error?error.message:t('inquiryWorkspace.messages.importFailed'))}finally{busy.value=false}}
async function deleteQuote(q:Quote){
 if(!item.value||!q.canDelete||busy.value)return
 try{await ElMessageBox.confirm(t('inquiryWorkspace.quoteDeletion.confirm',{company:q.body.company||t('inquiryWorkspace.quotes.factoryQuote')}),t('inquiryWorkspace.quoteDeletion.title'),{type:'warning',confirmButtonText:t('common.delete'),cancelButtonText:t('common.cancel')})}catch{return}
 if(!item.value||busy.value)return
 busy.value=true
 try{
  const r=await command('deleteQuote',{id:item.value.id,revision:item.value.revision,quoteId:q.id,quoteVersion:q.version})
  item.value=normalizeInquiry(r.item)
  if(preview.value?.id===q.id)preview.value=null
  if(editor.value?.id===q.id)editor.value=null
  ElMessage.success(t('inquiryWorkspace.quoteDeletion.deleted'))
 }finally{busy.value=false}
}
const freightAttachmentInput=ref<HTMLInputElement|null>(null)
const freightCurrency=ref('USD')
const freightOverrides=ref(false)
const freightCurrencyOptions=computed(()=>[...new Set(['USD','CNY','EUR',freightCurrency.value,...(editor.value?.body.freightRates||[]).map(r=>r.currency).filter(Boolean)])])
function changeFreightCurrency(value:string){
 const next=value.trim().toUpperCase()
 if(!/^[A-Z]{3}$/.test(next)){ElMessage.warning(t('inquiryWorkspace.quotes.fillInvalidCurrency'));return}
 for(const rate of editor.value?.body.freightRates || []){
  if(!rate.currency || rate.currency.toUpperCase()===freightCurrency.value)rate.currency=next
 }
 freightCurrency.value=next
 freightFillUndo.value=null
}
function editQuote(q?:Quote){
 const currencies=new Set((q?.body.freightRates||[]).map(r=>r.currency?.toUpperCase()).filter(Boolean))
 freightCurrency.value=currencies.size===1?[...currencies][0]:q?.body.currency||'USD'
 freightOverrides.value=currencies.size>1
 freightEditorMode.value=q?(q.id?'editFreight':'copyFreight'):'newFreight';detailTab.value='quotes';editor.value=q?normalizeQuote(structuredClone(JSON.parse(JSON.stringify(q)))):{id:'',kind:view.value,version:0,body:blankQuote(),authorId:'',author:'',submittedAt:'',updatedBy:'',updatedAt:'',canEdit:true};productPage.value=1;productSearch.value='';productFilter.value='all';requirementsOpen.value=[];if(!q&&item.value&&editor.value){editor.value.body.loadingPort=item.value.body.loadingPort;editor.value.body.destinationPort=item.value.body.destinationPort;if(view.value==='LOGISTICS')editor.value.body.incoterm=item.value.body.incoterm||''}}
function showProcurementCompanyOptions(visible:boolean){if(visible)void procurementCompanySearch('')}
function showPortOptions(visible:boolean){if(visible)void portSearch('')}
async function procurementCompanySearch(query=''){
 procurementCompanyLoading.value=true
 try{
  const [factories,suppliers]=await Promise.allSettled([
   get<{suppliers:{nameZh?:string;nameEn?:string;name?:string}[]}>('/suppliers',{keyword:query,page:1,page_size:50,status:'ACTIVE'}),
   get<{suppliers:{name:string}[]}>('/suppliers',{keyword:query,page:1,page_size:50,status:'ACTIVE'}),
  ])
  const names=[
   ...(factories.status==='fulfilled'?(factories.value.suppliers||[]).flatMap(row=>[row.nameZh,row.nameEn,row.name]):[]),
   ...(suppliers.status==='fulfilled'?(suppliers.value.suppliers||[]).map(row=>row.name):[]),
  ].map(value=>(value||'').trim()).filter(Boolean)
  procurementCompanyOptions.value=[...new Set(names)].map(value=>({label:value,value}))
 }finally{procurementCompanyLoading.value=false}
}
async function portSearch(query=''){
 portLoading.value=true
 try{
  const data=await get<{ports:{unlocode?:string;nameZh?:string;nameEn?:string;countryCode?:string}[]}>('/ports',{keyword:query,page:1,page_size:100,status:'ACTIVE'})
  portOptions.value=(data.ports||[]).map(port=>{const value=(port.nameZh||port.nameEn||port.unlocode||'').trim();return{value,label:[port.unlocode,port.nameZh||port.nameEn,port.countryCode].filter(Boolean).join(' · ')||value}}).filter(option=>option.value)
 }catch{portOptions.value=[]}finally{portLoading.value=false}
}
async function companySuggestions(query:string,done:(items:{value:string}[])=>void){try{const r=await get<{suppliers?:{nameZh?:string;nameEn?:string;name?:string}[]}>('/suppliers',{keyword:query,page:1,page_size:50,status:'ACTIVE'});done((r.suppliers||[]).map(x=>({value:x.nameZh||x.nameEn||x.name||''})).filter(x=>x.value!==''))}catch{done([])}}
function freightRateFor(productId:string){return editor.value?.body.freightRates.find(rate=>rate.productId===productId)}
function canFillFreightRow(row:object){return !!freightRateFor((row as Product).id)}
function getFreightCell(row:object,key:string){return (freightRateFor((row as Product).id) as unknown as Record<string,unknown>|undefined)?.[key]}
function setFreightCell(row:object,key:string,value:unknown){const rate=freightRateFor((row as Product).id) as unknown as Record<string,unknown>|undefined;if(rate)rate[key]=value}
function setFreightPrice(product:Product,price:string){
 if(!freightRateFor(product.id) && price.trim())toggleFreightProduct(product,true)
 const rate=freightRateFor(product.id)
 if(rate)rate.price=price
}
function toggleFreightProduct(product:Product,selected:boolean){if(!editor.value)return;if(selected){if(!freightRateFor(product.id))editor.value.body.freightRates.push({productId:product.id,price:'',currency:freightCurrency.value,unit:product.unit||'MT',remark:''})}else editor.value.body.freightRates=editor.value.body.freightRates.filter(rate=>rate.productId!==product.id);editor.value.body.cargoIds=editor.value.body.freightRates.map(rate=>rate.productId)}
// 运费表一键填写（逻辑在 lib/freightRateFill）。逐行勾选和拖动填充原样保留，这里只多给
// 表头全选和「统一填写」条；勾选集合变了就照 toggleFreightProduct 的口径重算 cargoIds。
const freightFill=reactive<FreightFillInput>({price:'',currency:'',unit:''}),freightFillUndo=ref<FreightFillUndo|null>(null)
const freightSelectionState=computed(()=>freightSelection(item.value?.body.products||[],editor.value?.body.freightRates||[]))
watch(editor,()=>{freightFill.price='';freightFill.currency='';freightFill.unit='';freightFillUndo.value=null})
function setFreightRates(rates:FreightRate[]){if(!editor.value)return;editor.value.body.freightRates=rates;editor.value.body.cargoIds=rates.map(rate=>rate.productId)}
// 表头框调用时传的是「按当前状态该做什么」，不是 $event：取消确认后状态没变、框不重绘，
// el-checkbox 里那个原生勾却已经翻过去了，再点一次 $event 就反了，会变成「全选」。
async function toggleAllFreightProducts(selected:boolean){
 if(!editor.value||!item.value)return
 const products=item.value.body.products
 if(selected){setFreightRates(selectAllFreightRates(products,editor.value.body.freightRates,freightCurrency.value).rates);return}
 const priced=pricedFreightRates(products,editor.value.body.freightRates)
 if(priced.length){try{await ElMessageBox.confirm(t('inquiryWorkspace.quotes.unselectAllConfirm',{count:priced.length}),t('inquiryWorkspace.messages.notice'),{type:'warning'})}catch{return}}
 if(editor.value)setFreightRates(unselectAllFreightRates(products,editor.value.body.freightRates))
}
function fillFreightColumns(selectAll:boolean){
 if(!editor.value||!item.value)return
 const parsed=freightFillPatch(freightOverrides.value?freightFill:{price:freightFill.price,currency:'',unit:''})
 if('error' in parsed){ElMessage.warning({empty:t('inquiryWorkspace.quotes.fillEmpty'),price:t('inquiryWorkspace.quotes.fillInvalidPrice'),currency:t('inquiryWorkspace.quotes.fillInvalidCurrency')}[parsed.error]);return}
 const result=fillFreightTable(item.value.body.products,editor.value.body.freightRates,parsed.patch,{selectAll,currency:freightCurrency.value})
 setFreightRates(result.rates);freightFillUndo.value=result.undo
 ElMessage.success(t('inquiryWorkspace.quotes.fillApplied',{count:result.count}))
}
function undoFreightColumns(){if(!editor.value||!freightFillUndo.value)return;setFreightRates(undoFreightFill(editor.value.body.freightRates,freightFillUndo.value));freightFillUndo.value=null;ElMessage.success(t('inquiryWorkspace.quotes.fillUndone'))}
// 后端遇到空单价只回一句「请填写有效的产品海运单价……」，几十行里不知道是哪行；保存前先按产品列出来。
function warnMissingFreightPrices(){
 if(!item.value||!editor.value)return false
 const missing=missingFreightPrices(item.value.body.products,editor.value.body.freightRates)
 if(!missing.length)return false
 void ElMessageBox.alert(h('div',[h('p',{style:{margin:'0 0 8px'}},t('inquiryWorkspace.quotes.missingFreightPricesHint',{count:missing.length})),h('ol',{style:{maxHeight:'240px',margin:0,paddingLeft:'20px',overflowY:'auto',overflowWrap:'anywhere'}},missing.map(product=>h('li',{key:product.id},productSummary(product))))]),t('inquiryWorkspace.quotes.missingFreightPricesTitle'),{type:'warning'}).catch(()=>{/* 关掉提示框不用处理。 */})
 return true
}
function chargeAllocationChanged(row:{allocationType?:string;productId?:string}){if(row.allocationType!=='DIRECT')row.productId=''}
function addCharge(){if(!editor.value)return;editor.value.body.charges.push({name:'',amount:'',currency:editor.value.body.currency||'USD',unit:'SHIPMENT',quantity:'1',subtotal:'',remark:'',allocationType:'FIXED',productId:''})}
async function saveQuote(submit:boolean){if(!item.value||!editor.value)return;if(view.value==='LOGISTICS'&&warnMissingFreightPrices())return;if(view.value==='PROCUREMENT'){if(submit&&!procurementQuoteCategory(editor.value.body.quoteCategory)){ElMessage.warning(t('inquiryWorkspace.quotes.selectQuoteCategory'));return}quoteCategoryChanged(editor.value.body.quoteCategory)}if(view.value==='LOGISTICS'){editor.value.body.currency='USD';editor.value.body.freightRates.forEach(rate=>{rate.currency=rate.currency.trim().toUpperCase()});editor.value.body.cargoIds=editor.value.body.freightRates.map(rate=>rate.productId);editor.value.body.charges.forEach(charge=>{charge.currency=charge.currency.trim().toUpperCase();charge.quantity=charge.quantity||'1';charge.unit=charge.unit||'SHIPMENT';if(charge.allocationType!=='DIRECT')charge.productId=''});editor.value.body.exchangeRates=Object.fromEntries(Object.entries(editor.value.body.exchangeRates).map(([currency,rate])=>[currency.trim().toUpperCase(),rate.trim()]))}const quote=view.value==='PROCUREMENT'
 ? {...editor.value.body,...procurementPricesForSave(editor.value.body.prices,selectedProcurementIds.value,!submit&&!editor.value.submittedAt)}
 : editor.value.body
 busy.value=true;try{const r=await command('quote',{id:item.value.id,revision:item.value.revision,quoteId:editor.value.id,quoteVersion:editor.value.version,submit,quote});item.value=normalizeInquiry(r.item);editor.value=null;ElMessage.success(t(submit?'inquiryWorkspace.messages.quoteSubmitted':'inquiryWorkspace.messages.quoteSaved'))}finally{busy.value=false}}
async function download(key:string){if(!item.value)return;const r=await post<{url:string}>('/inquiry-workspace',{action:'download',view:view.value,id:item.value.id,fileKey:key});window.open(r.url,'_blank','noopener')}
async function storeAttachment(file:File,quote:boolean){if(!item.value)return;if(file.size>8*1024*1024)throw new Error(t('inquiryWorkspace.messages.fileTooLarge'));if(!item.value.id)await save(false);if(!item.value)return;const data=await new Promise<string>((resolve,reject)=>{const reader=new FileReader();reader.onload=()=>resolve(String(reader.result).split(',')[1]);reader.onerror=reject;reader.readAsDataURL(file)});const r=await command('upload',{id:item.value.id,revision:item.value.revision,fileName:file.name,fileData:data});if(!r.attachment)throw new Error(t('inquiryWorkspace.messages.attachmentMissing'));if(quote&&editor.value){editor.value.body.attachments??=[];editor.value.body.attachments.push(r.attachment)}else{item.value.body.attachments??=[];item.value.body.attachments.push(r.attachment)}}
async function upload(e:Event,quote:boolean){const input=e.target as HTMLInputElement,file=input.files?.[0];if(!file||!item.value)return;try{await storeAttachment(file,quote);ElMessage.success(t('inquiryWorkspace.messages.attachmentUploaded'))}catch(error){ElMessage.error(error instanceof Error?error.message:t('inquiryWorkspace.messages.attachmentFailed'))}finally{input.value=''}}
async function initial(){item.value=null;editor.value=null;detailTab.value=initialDetailTab();state.value='';page.value=1;refreshGate.value=afterSuccess();const routeID=String(route.params.id||route.query.id||''),id=canonicalInquiryRouteID(routeID);if(id){if((view.value==='SALES'||view.value==='QUOTATIONS')&&!customerOptions.value.length){try{await loadCustomerOptions()}catch{/* 客户选项不可用时保留询盘快照。 */}}if(id!==routeID&&route.query.id!==undefined)await router.replace({query:{...route.query,id}});const r=await command('get',{id});item.value=normalizeInquiry(r.item)}else await loadList()}
// 手上正在改东西的时候不要重拉，会把人填了一半的内容冲掉。退避窗口没过也
// 不拉。推送来了但现在拉不了，liveRefresh 会记着，能拉的时候补上。
function canAutoRefresh(){return mayAttempt(refreshGate.value,Date.now())&&!editor.value&&!basicInfoEditable.value&&!busy.value}
// 不再每 5 秒重拉整张列表：询盘有变化时服务端会推 inquiry.changed，听到才拉
// （见 lib/liveRefresh，断线、后台标签页和两分钟兜底都在那里）。
let liveRefresh:LiveRefresh|undefined
// 进页面的第一次拉失败了也交给它：退避窗口过了自己补，不用等两分钟。
onMounted(()=>{liveRefresh=useLiveRefresh(['inquiry.changed','requirement.changed'],{refresh:reload,canRefresh:canAutoRefresh});void (async()=>{try{await loadTemplates();await initial()}catch{noteRefreshFailure();liveRefresh?.owe()}})()})
onUnmounted(()=>liveRefresh?.stop())
watch(view,()=>void initial())
</script>
<style scoped>
.inquiry-workspace{padding:20px;min-width:0}.toolbar{display:flex;align-items:center;gap:12px;flex-wrap:wrap;margin-bottom:18px}.toolbar h2,.toolbar h3{margin:0 auto 0 0}.toolbar .el-input{width:280px}.toolbar .el-select{width:150px}.inquiry-fields{display:grid;grid-template-columns:repeat(3,minmax(180px,1fr));gap:0 20px}.wide{grid-column:1/-1}.quote-card{margin:12px 0}.quote-editor{margin-top:20px}.quote-editor-heading{display:flex;align-items:flex-start;justify-content:space-between;gap:20px;margin-bottom:18px;padding:18px 20px;border:1px solid #d9e8e5;border-radius:12px;background:#f4faf8}.quote-editor-heading h3{margin:0;color:#173e53}.quote-editor-heading p{margin:6px 0 0;color:#637889}.field-help{display:inline-grid;place-items:center;width:17px;height:17px;margin-left:3px;border-radius:50%;background:#e5f2f5;color:#176b87;font-size:11px}.el-pagination{margin:20px 0}.el-table{margin-bottom:14px}.el-date-editor.el-input{max-width:100%}.el-checkbox-group{display:flex;flex-wrap:wrap;gap:8px}.quote-card p{color:var(--el-text-color-secondary)}@media(max-width:900px){.inquiry-fields{grid-template-columns:repeat(2,minmax(150px,1fr))}}

.inquiry-workspace { --ink:#17324d; --muted:#6b7c8f; --line:#dce6ef; --brand:#176b87; --surface:#fff; padding: 12px; color: var(--ink); }
.workspace-heading { display: flex; align-items: center; justify-content: space-between; gap: 24px; margin: 2px 0 24px; padding: 24px 26px; background: linear-gradient(120deg,#f3f9fb 0%,#eef6fb 52%,#f7fafc 100%); border: 1px solid #d8e8ef; border-radius: 14px; }
.workspace-heading h2 { margin: 0; font-size: 28px; letter-spacing: -.5px; color: #12334d; }
.workspace-heading p { margin: 9px 0 0; color: var(--muted); font-size: 14px; line-height: 1.6; }
.module-chip { margin-bottom: 10px; color: var(--brand); border-color: #9fc9d6; background: #f6fcfd; }
.heading-actions { display: flex; gap: 10px; flex-wrap: wrap; justify-content: flex-end; }
.list-toolbar { padding: 16px 18px; background: var(--surface); border: 1px solid var(--line); border-radius: 12px; box-shadow: 0 5px 18px rgba(31,65,91,.04); }
.list-toolbar > .el-input { width: min(390px, 100%); margin-right: auto; }
.inquiry-workspace--operations { --ink:#141817; --muted:#66727d; --line:#dfeaf0; --brand:#159fdc; }
.inquiry-workspace--operations .inquiry-list-panel { overflow:hidden; border-color:#dfeaf0; border-radius:14px; background:#fff; box-shadow:0 10px 28px rgb(20 24 23 / 5%); }
.inquiry-workspace--operations .list-toolbar { margin-bottom:14px; padding:0; border:0; border-radius:0; background:transparent; box-shadow:none; }
.inquiry-workspace--operations :deep(.inquiry-list-table) { margin-bottom:14px; border:0; border-radius:0; --el-table-header-bg-color:#eef9fe; --el-table-header-text-color:#24323a; --el-table-row-hover-bg-color:#f0fbf6; }
.inquiry-workspace--operations :deep(.inquiry-list-table th.el-table__cell) { height:48px; border-bottom-color:#d9edf5; font-weight:650; }
.inquiry-workspace--operations :deep(.inquiry-list-table td.el-table__cell) { padding:13px 0; border-bottom-color:#e7eff3; color:#141817; }
.inquiry-workspace--operations :deep(.inquiry-list-table .el-table__row--striped td.el-table__cell) { background:#fbfdfe; }
.inquiry-number { color:#159fdc; font-weight:600; }
.inquiry-workspace--operations :deep(.inquiry-list-table--sales .hidden-native-expander .cell),
.inquiry-workspace--operations :deep(.inquiry-list-table--sales th:first-child .cell),
.inquiry-workspace--operations :deep(.inquiry-list-table--hierarchy .hidden-native-expander .cell),
.inquiry-workspace--operations :deep(.inquiry-list-table--hierarchy th:first-child .cell) { display:none; padding:0; }
.product-summary { display:flex; align-items:center; width:100%; min-width:0; padding:7px 8px; color:#203747; background:transparent; border:0; border-radius:8px; font:inherit; text-align:left; cursor:pointer; transition:background-color .18s ease,color .18s ease; }
.product-summary:hover,.product-summary:focus-visible { color:#0f719b; background:#edf8fd; outline:none; }
.product-summary__text { min-width:0; overflow:hidden; text-overflow:ellipsis; white-space:nowrap; }
.product-summary__count { flex:0 0 auto; margin-left:9px; padding:2px 7px; color:#1479a6; background:#e7f6fc; border-radius:999px; font-size:12px; font-weight:650; }
.product-summary__chevron { flex:0 0 auto; margin-left:9px; color:#618294; transition:transform .2s ease; }
.product-summary__chevron.is-expanded { transform:rotate(180deg); }
.product-summary__main { display:flex; align-items:center; min-width:0; }
.inquiry-workspace--operations :deep(.inquiry-list-table--sales .el-table__expanded-cell),
.inquiry-workspace--operations :deep(.inquiry-list-table--hierarchy .el-table__expanded-cell) { padding:0!important; }
.hierarchy-context { display:flex; gap:24px; flex-wrap:wrap; padding:10px 22px 0; color:#6b7f8d; background:#f7fbfd; font-size:12px; }
.hierarchy-context b { margin-right:6px; color:#415f70; font-weight:650; }
.quote-progress { color:#426273; font-size:13px; white-space:nowrap; }
.product-hierarchy { width:100%; padding:10px 14px 12px; background:#f7fbfd; }
.product-group { overflow:hidden; margin-bottom:8px; background:#fff; border:1px solid #dbe8ef; border-radius:9px; }
.product-group:last-child { margin-bottom:0; }
.product-group__heading { display:grid; grid-template-columns:20px minmax(220px,2fr) minmax(100px,.65fr) minmax(160px,1fr); align-items:center; width:100%; min-height:46px; padding:8px 14px; color:#243f52; background:#fff; border:0; font:inherit; text-align:left; cursor:pointer; transition:background-color .18s ease; }
.product-group__heading:hover,.product-group__heading:focus-visible { background:#f1f8fb; outline:none; }
.product-group__heading strong { overflow:hidden; color:#143d56; text-overflow:ellipsis; white-space:nowrap; }
.product-group__heading>span { color:#6b7f8d; font-size:13px; }
.product-group__quantity { text-align:right; }
.product-group__chevron { color:#648395; transition:transform .2s ease; }
.product-group__chevron.is-expanded { transform:rotate(180deg); }
.specification-list { border-top:1px solid #e2edf2; }
.specification-list__header,.specification-row { display:grid; grid-template-columns:minmax(0,1fr) minmax(135px,auto); column-gap:22px; align-items:center; padding:0 38px; }
.specification-list__header { min-height:34px; color:#7a8b98; background:#f8fbfc; font-size:12px; font-weight:650; }
.specification-row { min-height:58px; padding-top:9px; padding-bottom:9px; border-top:1px solid #edf2f5; }
.specification-list__header+.specification-row { border-top:0; }
.specification-row__quantity { color:#173f56; text-align:right; white-space:nowrap; }
.empty-products { grid-column:1/-1; padding:18px; color:#8797a3; text-align:center; }
.list-more-actions { min-width:108px; color:#176b87; border-color:#b7d8e5; background:#fff; }
:global(.danger-menu-item) { color:#d34e4e!important; }
:global(.danger-menu-item:hover),:global(.danger-menu-item:focus) { color:#bd3434!important; background:#fff1f1!important; }
.inquiry-workspace--operations :deep(.inquiry-list-table .el-button--primary.is-plain) { color:#159fdc; border-color:#9bdcff; background:#f4fbff; }
.inquiry-workspace--operations :deep(.inquiry-list-table .el-button--primary.is-plain:hover) { color:#141817; border-color:#4ac1ff; background:#4ac1ff; }
.inquiry-workspace--operations .list-pagination { justify-content:flex-end; margin:0; }
@media(max-width:1100px){.product-hierarchy{padding:8px}.product-group__heading{grid-template-columns:20px minmax(150px,1.4fr) 90px minmax(130px,1fr)}.specification-list__header,.specification-row{grid-template-columns:minmax(0,1fr) minmax(120px,auto);padding-left:28px;padding-right:28px}}
@media(max-width:900px){.inquiry-workspace--operations :deep(.inquiry-list-table--hierarchy .hierarchy-secondary-column),.inquiry-workspace--operations :deep(.inquiry-list-table--hierarchy .hierarchy-time-column){display:none}.inquiry-workspace--operations :deep(.inquiry-list-table--hierarchy th.el-table__cell),.inquiry-workspace--operations :deep(.inquiry-list-table--hierarchy td.el-table__cell){padding-top:9px;padding-bottom:9px}.inquiry-workspace--operations :deep(.inquiry-list-table--hierarchy .el-table__body),.inquiry-workspace--operations :deep(.inquiry-list-table--hierarchy .el-table__header){width:100%!important}.hierarchy-context{gap:8px 18px;padding-left:16px;padding-right:16px}.product-hierarchy{padding:8px}.product-group__heading{grid-template-columns:20px minmax(120px,1fr) auto;gap:8px;padding-left:10px;padding-right:10px}.product-group__quantity{grid-column:2/-1;margin-top:-4px;text-align:left}.specification-list__header,.specification-row{grid-template-columns:minmax(0,1fr) auto;column-gap:10px;padding-left:16px;padding-right:16px}}
.inquiry-workspace :deep(.el-table) { border: 1px solid var(--line); border-radius: 12px; --el-table-header-bg-color: #f4f8fa; --el-table-header-text-color: #486174; --el-table-row-hover-bg-color: #f0f8fa; }
.inquiry-workspace :deep(.el-table th.el-table__cell) { height: 48px; font-weight: 600; }
.inquiry-workspace :deep(.el-table td.el-table__cell) { padding: 13px 0; color: #334155; }
.inquiry-workspace :deep(.el-button) { border-radius: 8px; }
.inquiry-workspace :deep(.el-button--primary:not(.is-plain):not(.is-link)) { --el-button-bg-color:#4ac1ff; --el-button-border-color:#4ac1ff; --el-button-text-color:#103a4e; --el-button-hover-bg-color:#34b5f6; --el-button-hover-border-color:#34b5f6; --el-button-hover-text-color:#102f3d; font-weight:600; }
.heading-actions :deep(.mail-import-action) { border-color:#9bdcff; background:#eefaff; color:#1479a6; font-weight:600; }
.heading-actions :deep(.mail-import-action:hover) { border-color:#4ac1ff; background:#ddf4ff; color:#0f6f9b; }
.inquiry-workspace :deep(.el-tag) { border-radius: 6px; }
.detail-hero { display:flex; align-items:center; justify-content:space-between; gap:24px; margin-bottom:16px; padding:20px 22px; color:#fff; background:linear-gradient(120deg,#143f5a,#176b87); border-radius:14px; box-shadow:0 10px 24px rgba(16,77,103,.14); }
.detail-kicker { display:block; margin-bottom:5px; color:#c8e7ef; font-size:12px; }
.detail-hero h3 { margin:0; font-size:21px; }
.detail-title { margin-top:5px; color:#eefbff; font-size:14px; }
.detail-meta { display:flex; align-items:center; gap:12px; margin-top:10px; color:#dceef3; font-size:13px; }
.detail-actions { display:flex; gap:10px; flex-wrap:wrap; justify-content:flex-end; }
.detail-actions :deep(.el-button:not(.el-button--primary)) { color:#17455f; border-color:#fff; background:#fff; }
.more-actions { min-width:126px; font-weight:700; box-shadow:0 4px 14px rgba(4,36,54,.18); }
.more-actions.is-open { color:#116f98; border-color:#a8ddf4; background:#f1faff; }
.more-arrow { margin-left:10px; color:#176b87; font-size:10px; line-height:1; transition:transform .18s ease; }
.more-actions.is-open .more-arrow { transform:rotate(180deg); }
:global(.inquiry-action-menu.el-popper) { box-sizing:border-box; overflow:hidden; width:160px; min-width:160px; padding:6px; border:1px solid #d9e8ef; border-radius:10px; box-shadow:0 12px 30px rgba(20,63,90,.16); }
:global(.inquiry-action-menu .el-dropdown-menu) { padding:0; }
:global(.inquiry-action-menu .el-dropdown-menu__item) { height:40px; gap:10px; margin:2px 0; padding:0 12px; color:#334b5c; border-radius:7px; font-size:14px; }
:global(.inquiry-action-menu .el-dropdown-menu__item .el-icon) { width:18px; margin:0; color:#718696; font-size:16px; }
:global(.inquiry-action-menu .el-dropdown-menu__item:not(.is-disabled):focus),
:global(.inquiry-action-menu .el-dropdown-menu__item:not(.is-disabled):hover) { color:#0e79a8; background:#edf8fd; }
:global(.inquiry-action-menu .el-dropdown-menu__item:not(.is-disabled):hover .el-icon) { color:#159fdc; }
:global(.inquiry-action-menu .el-dropdown-menu__item.el-dropdown-menu__item--divided) { margin-top:7px; }
:global(.inquiry-action-menu .el-dropdown-menu__item.el-dropdown-menu__item--divided::before) { left:-6px; right:-6px; height:1px; background:#e7eef2; }
:global(.inquiry-action-menu .menu-action-save) { color:#217652; }
:global(.inquiry-action-menu .menu-action-save .el-icon) { color:#2d966c; }
:global(.inquiry-action-menu .menu-action-save:not(.is-disabled):hover) { color:#176344; background:#edf8f2; }
:global(.inquiry-action-menu .menu-action-withdraw) { color:#bd542f; }
:global(.inquiry-action-menu .menu-action-withdraw .el-icon) { color:#d66a42; }
:global(.inquiry-action-menu .menu-action-withdraw:not(.is-disabled):hover) { color:#a84225; background:#fff2ed; }
.business-card { margin-bottom:16px; padding:20px 22px; background:var(--surface); border:1px solid var(--line); border-radius:14px; box-shadow:0 5px 18px rgba(31,65,91,.04); }
.section-title { display:flex; align-items:center; justify-content:space-between; gap:16px; margin-bottom:17px; }
.section-title h3 { margin:0; font-size:16px; color:var(--ink); }
.section-title p { margin:5px 0 0; color:var(--muted); font-size:13px; }
.template-actions { display:flex; align-items:center; gap:10px; flex-wrap:wrap; }
.template-actions .el-select { width:250px; }
.template-label { color:#4b6073; font-size:13px; font-weight:600; }
.inquiry-fields { padding: 0; border: 0; border-radius: 0; background: transparent; margin-bottom: 0; }
.inquiry-fields :deep(.el-form-item) { margin-bottom:17px; }
.inquiry-fields :deep(.el-form-item__label) { padding-bottom:7px; color:#4b6073; font-weight:600; }
.inquiry-fields :deep(.el-input__wrapper),.inquiry-fields :deep(.el-textarea__inner) { box-shadow:0 0 0 1px #cedbe5 inset; }
.inquiry-fields :deep(.el-autocomplete) { width:100%; }
.overview-grid { display:grid; grid-template-columns:minmax(0,1fr); gap:16px; align-items:start; }
.customer-card { min-width:0; }
.attachment-card { min-width:0; padding:18px; }
.attachment-heading { display:flex; align-items:flex-start; justify-content:space-between; gap:12px; margin-bottom:12px; }
.attachment-heading h3 { margin:0; font-size:16px; }
.attachment-heading p { margin:5px 0 0; color:var(--muted); font-size:12px; }
.attachment-empty { padding:13px 14px; color:#91a0ad; background:#f7fafb; border:1px dashed #d3e0e7; border-radius:8px; font-size:12px; text-align:center; }
.attachment-list { display:flex; gap:8px; flex-wrap:wrap; }
.attachment-list :deep(.el-button) { max-width:100%; overflow:hidden; text-overflow:ellipsis; }
.file-input { max-width:270px; color:var(--muted); font-size:13px; }
.file-input::file-selector-button { margin-right:10px; padding:8px 12px; color:var(--brand); background:#f1f9fb; border:1px solid #b8d7df; border-radius:7px; cursor:pointer; }
.product-card { overflow:hidden; }
.quotes-section { padding:22px; }
.original-category-panel { margin:0 0 22px; overflow:hidden; border:1px solid #d8e5eb; border-radius:12px; background:#fff; }
.original-category-panel--unclassified { border-color:#d8dee2; }
.original-category-heading { display:flex; align-items:center; justify-content:space-between; gap:20px; padding:16px 20px; border-bottom:1px solid #dce8ed; background:linear-gradient(135deg,#f8fbfc,#f1f8fa); }
.original-category-heading span { font-size:11px; font-weight:700; letter-spacing:.08em; color:#18809a; }
.original-category-heading h3 { margin:3px 0 4px; font-size:19px; color:#173f53; }
.original-category-heading p { margin:0; color:#637889; }
.original-category-heading>div:last-child { min-width:100px; text-align:right; }
.original-category-heading>div:last-child strong { display:block; font-size:24px; color:#126f87; }
.original-category-heading>div:last-child small { margin-top:2px; color:#718691; }
.original-category-panel :deep(th.el-table__cell) { background:#f7fafb; color:#365a6c; }
.original-category-panel :deep(td.el-table__cell) { padding:12px 0; }
.original-category-panel td small { display:block; margin-top:4px; color:#718691; }
.submitted-quote-name,.submitted-logistics-title { display:flex; align-items:center; justify-content:space-between; gap:10px; }
.submitted-logistics-title { margin:5px 0 12px; padding-top:14px; border-top:1px solid #e1eaee; color:#214a5e; }
.detail-tabs { min-width:0; }
.detail-tabs :deep(.el-tabs__header) { margin:0 0 16px; padding:0 18px; background:#fff; border:1px solid var(--line); border-radius:12px; box-shadow:0 5px 18px rgba(31,65,91,.04); }
.detail-tabs :deep(.el-tabs__nav-wrap::after) { display:none; }
.detail-tabs :deep(.el-tabs__item) { height:50px; color:#5a6e7f; font-weight:600; }
.detail-tabs :deep(.el-tabs__item.is-active) { color:var(--brand); }
.compact-quote { display:block; overflow:hidden; color:#173f59; text-overflow:ellipsis; white-space:nowrap; }
.compact-quote+small,.quotes-section td small { display:block; margin-top:3px; overflow:hidden; color:#81909c; font-size:12px; text-overflow:ellipsis; white-space:nowrap; }
.upload-form { margin-top:20px; }
.upload-form :deep(.el-form-item__content) { min-width:0; }
.upload-form small { display:block; width:100%; margin-top:6px; color:#7a8995; line-height:1.5; }
.upload-template { display:grid; grid-template-columns:minmax(0,1fr) auto; width:100%; gap:10px; }
.upload-template .el-select { flex:1; min-width:0; }
.upload-form input[type=file] { width:100%; padding:8px; color:#657786; background:#f7fafb; border:1px solid #d7e2e9; border-radius:8px; }
.upload-form input[type=file]::file-selector-button { margin-right:12px; padding:8px 13px; color:var(--brand); background:#fff; border:1px solid #b9d3dd; border-radius:7px; cursor:pointer; }
.option-title { color:#23455c; font-weight:600; }.option-meta { color:#8493a0; font-size:12px; }
.quote-editor { padding:22px; background:#fff; border:1px solid var(--line); border-radius:14px; }
@media (max-width:1100px) { .overview-grid { grid-template-columns:1fr; } }
@media (max-width: 760px) {
  .inquiry-workspace { padding: 0; }
  .workspace-heading { align-items: flex-start; flex-direction: column; gap: 16px; padding:20px; }
  .workspace-heading h2 { font-size: 23px; }
  .heading-actions { width:100%; justify-content:flex-start; }
  .list-toolbar { padding: 12px; gap: 10px; }
  .list-toolbar > .el-input { width: 100%; }
  .detail-hero { align-items:flex-start; flex-direction:column; }
  .detail-actions { justify-content:flex-start; }
  .business-card { padding:16px; }
  .attachment-heading { align-items:flex-start; flex-direction:column; }
  .section-title { align-items:flex-start; flex-direction:column; }
  .inquiry-fields { grid-template-columns: 1fr; }
  .detail-tabs :deep(.el-tabs__header) { padding:0 8px; overflow-x:auto; }
  .upload-template { align-items:stretch; flex-direction:column; }
  .el-pagination { overflow-x: auto; padding-bottom: 8px; }
}

.logistics-section-title{display:flex;align-items:flex-start;justify-content:space-between;gap:16px;margin:22px 0 10px}.logistics-section-title--cargo{flex-wrap:wrap}.freight-bulk-fill{display:flex;flex:1 1 560px;align-items:center;justify-content:flex-end;gap:6px;flex-wrap:wrap;padding:8px 10px;border:1px solid #d9e8e5;border-radius:10px;background:#f4faf8}.freight-bulk-fill__label{display:grid;gap:1px;margin-right:auto;color:#173e53;font-size:13px;line-height:1.3}.freight-bulk-fill__label small{color:#7a8b98;font-size:11px}.freight-bulk-fill .el-input{width:96px}.freight-bulk-fill .freight-bulk-fill__currency{width:80px}.freight-bulk-fill__currency :deep(input){text-transform:uppercase}.freight-bulk-fill .el-button+.el-button{margin-left:0}.logistics-section-title h4{margin:0;color:#173e53}.logistics-section-title p{margin:5px 0 0;color:#637889;font-size:13px}.freight-rate-table{border:1px solid #dfe9ed;border-radius:10px;overflow:hidden}.freight-rate-table :deep(th.el-table__cell){background:#f5f9fa}.freight-rate-table :deep(.el-input__wrapper){padding:1px 8px}@media(max-width:900px){.logistics-section-title{align-items:stretch}.freight-rate-table :deep(.cell){padding:0 6px}.freight-rate-table :deep(th.el-table__cell){font-size:12px}}
.exchange-rate-panel{display:flex;align-items:center;gap:14px;flex-wrap:wrap;margin:18px 0 6px;padding:13px 15px;border:1px solid #cfe3ea;border-radius:10px;background:#f4fafc}.exchange-rate-copy{display:grid;gap:3px;margin-right:auto}.exchange-rate-copy span{font-weight:650;color:#17485d}.exchange-rate-copy strong{font-size:12px;font-weight:400;color:#637889}.exchange-rate-field{display:flex;align-items:center;gap:8px;color:#4c6875;font-size:13px;white-space:nowrap}.exchange-rate-field .el-input{width:170px}.usd-preview{display:block;margin-top:5px;color:#19718b;font-size:11px;line-height:1.2}.charge-summary{display:flex;align-items:center;justify-content:flex-end;gap:16px;flex-wrap:wrap;margin:8px 0 20px;padding:10px 14px;border-radius:8px;background:#f7fafb;color:#607987;font-size:12px}.charge-summary strong{color:#17485d;font-size:13px}@media(max-width:700px){.exchange-rate-panel{align-items:stretch}.exchange-rate-copy{width:100%}.exchange-rate-field{justify-content:space-between}.exchange-rate-field .el-input{width:min(210px,65vw)}}
.inquiry-table-scroll{min-width:0;overflow-x:auto}.inquiry-table-scroll :deep(.el-table){min-width:920px}.column-reset{margin-left:0!important;font-size:12px}.inquiry-workspace--operations :deep(.inquiry-list-table th.el-table__cell){height:42px;font-size:13px}.inquiry-workspace--operations :deep(.inquiry-list-table td.el-table__cell){padding:10px 0;font-size:14px}.inquiry-workspace--operations :deep(.inquiry-list-table .cell){padding-left:10px;padding-right:10px}.inquiry-workspace--operations .list-toolbar{gap:8px}.inquiry-workspace--operations .list-toolbar :deep(.el-input__wrapper),.inquiry-workspace--operations .list-toolbar :deep(.el-select__wrapper){min-height:34px}@media(max-width:1400px){.inquiry-workspace--operations :deep(.el-card__body){padding:16px}.inquiry-workspace--operations :deep(.inquiry-list-table th.el-table__cell){height:38px}.inquiry-workspace--operations :deep(.inquiry-list-table td.el-table__cell){padding:8px 0}.inquiry-workspace--operations :deep(.inquiry-list-table .cell){padding-left:8px;padding-right:8px}.inquiry-number{font-size:13px}.product-summary{font-size:13px}.list-pagination{margin-top:8px}}

 /* Match the shared compact list density in every inquiry view. */
 .list-compact :deep(.procurement-page-header){min-height:32px;padding:10px 14px;margin-bottom:12px;gap:12px}
 .list-compact :deep(.procurement-page-header h1){font-size:20px}
 .list-compact :deep(.procurement-page-header p){background:transparent;padding:0;font-size:12px}
 .inquiry-workspace.list-compact .inquiry-list-panel{border:0;border-radius:0;box-shadow:none}
 .list-compact :deep(.el-card__body){padding:12px 8px}
 .list-compact .list-toolbar{margin-bottom:10px}
 .list-compact .list-toolbar>.el-input{width:min(320px,100%)}
 .list-compact .list-toolbar>.el-select{width:140px}
 .list-compact .list-toolbar :deep(.el-input__inner),.list-compact .list-toolbar :deep(.el-select__wrapper),.list-compact .list-toolbar :deep(.el-button){font-size:12px}
 .list-compact .inquiry-table-scroll :deep(.el-table){border:0!important;border-radius:0!important}
 /* Logistics has more columns and keeps its wider scrollable table. */
 .logistics-compact .inquiry-table-scroll :deep(.el-table){min-width:1080px}
 .inquiry-workspace.list-compact :deep(.inquiry-list-table th.el-table__cell){height:34px;padding:3px 0;font-size:12px}
 .inquiry-workspace.list-compact :deep(.inquiry-list-table td.el-table__cell){padding:7px 0;font-size:12px}
 .inquiry-workspace.list-compact :deep(.inquiry-list-table .cell){padding:0 6px;line-height:19px;word-break:normal;overflow-wrap:anywhere}
 .list-compact :deep(.reorderable-table-header){padding:0;min-height:26px}
 .list-compact :deep(.reorderable-table-header:hover .column-label),.list-compact :deep(.reorderable-table-header:focus-within .column-label){opacity:.15}
 .list-compact .inquiry-number{font-size:12px;font-weight:600;white-space:nowrap}
 .list-compact .product-summary{padding:2px 0;font-size:12px}
 .logistics-compact .logistics-customer{display:-webkit-box;-webkit-line-clamp:2;-webkit-box-orient:vertical;overflow:hidden;overflow-wrap:anywhere}
.logistics-quantities{display:flex;flex-direction:column;gap:0}
.logistics-quantities>span{white-space:nowrap}
 .list-compact :deep(.inquiry-list-table .el-button){font-size:12px;padding:4px 0;white-space:nowrap;min-height:26px}
 .list-compact :deep(.inquiry-list-table .el-tag){font-size:12px;padding:0;border:0;background:transparent;white-space:normal;line-height:18px;height:auto}
 .list-compact .list-pagination{margin-top:10px}
 @media(max-width:600px){.list-compact .list-toolbar>.el-input{width:100%}}
.sales-remark{margin:14px 0;padding:12px 16px;border:1px solid #cfe3ea;border-radius:10px;background:#f4fafc;color:#17485d}.sales-remark p{margin:6px 0 0;white-space:pre-wrap;overflow-wrap:anywhere;color:#334e5c}
/* 报价页签顶上那块：点「添加报价」「编辑」都会切到这里，备注得跟着在眼前。 */
.sales-remark--quotes{margin:0 0 16px}.sales-remark__text{margin-top:6px;color:#334e5c}
/* Customer inquiry and quotation details share the same compact layout. */
.sales-detail-layout .detail-hero{margin-bottom:8px;padding:12px 16px;border-radius:8px;box-shadow:none;gap:12px}
.sales-detail-layout .detail-hero>div:first-child{display:grid;grid-template-columns:auto minmax(0,1fr);gap:4px 10px;min-width:0}
.sales-detail-layout .detail-kicker{align-self:center;margin:0;font-size:11px}
.sales-detail-layout .detail-hero h3{font-size:18px;line-height:24px}
.sales-detail-layout .detail-title{grid-column:1/-1;margin:0;font-size:12px;line-height:1.4;overflow-wrap:anywhere}
.sales-detail-layout .detail-meta{grid-column:1/-1;flex-wrap:wrap;margin:0;gap:5px 10px;font-size:11px}
.sales-detail-layout .detail-meta :deep(.el-tag){height:20px;padding:0 6px;font-size:11px;line-height:18px}
.sales-detail-layout .detail-actions :deep(.el-button){min-height:30px;height:30px;font-size:12px}
.sales-detail-layout .detail-tabs{margin:0}
.sales-detail-layout .detail-tabs :deep(.el-tabs__header){margin:0;padding:0 12px;border-radius:0;box-shadow:none}
.sales-detail-layout .detail-tabs :deep(.el-tabs__item){height:40px;font-size:13px}
.sales-detail-layout .detail-tabs :deep(.el-tabs__content){padding:0;margin:0;overflow:visible}
@media(max-width:700px){.sales-detail-layout .detail-hero{align-items:flex-start;padding:10px;gap:8px}.sales-detail-layout .detail-actions{margin-left:auto}}
.sales-detail-layout .business-card{margin:0;padding:0;border:1px solid var(--line);border-top:0;border-radius:0;box-shadow:none}
.sales-detail-layout .section-title{margin:0;padding:8px 12px;gap:8px;border-bottom:1px solid var(--line);flex-wrap:wrap}
.sales-detail-layout .section-title h3{font-size:14px}
.sales-detail-layout .section-title p{margin-top:2px;font-size:12px}
.sales-detail-layout .inquiry-fields{padding:10px 12px}
.sales-detail-layout .inquiry-fields :deep(.el-form-item){margin-bottom:8px}
.sales-detail-layout .overview-grid{gap:0}

.detail-hero.procurement-detail-hero {
 gap:12px;
 margin-bottom:8px;
 padding:10px 14px;
 border-radius:8px;
 box-shadow:none;
}
.procurement-detail-heading { flex:1; min-width:0; }
.procurement-detail-heading__identity,.procurement-detail-heading__meta { display:flex; align-items:center; gap:6px 10px; }
.procurement-detail-heading__identity h3 { flex:none; font-size:18px; line-height:24px; }
.procurement-detail-heading__title { overflow:hidden; color:#eefbff; font-size:12px; text-overflow:ellipsis; white-space:nowrap; }
.procurement-detail-heading__meta { flex-wrap:wrap; margin-top:4px; color:#eefbff; font-size:12px; }
.procurement-detail-heading__meta b { font-weight:500; color:#c8e7ef; }
.procurement-detail-hero .detail-actions { flex:none; gap:8px; }
.procurement-detail-hero .detail-actions :deep(.el-button) { height:30px; padding:0 9px; font-size:12px; }
.procurement-detail-hero .detail-actions :deep(.more-actions) { min-width:auto; border-color:#cbdce4; box-shadow:none; }
.procurement-detail-tabs :deep(.el-tabs__header) { margin:0; padding:0 10px; border-radius:8px 8px 0 0; box-shadow:none; }
.procurement-detail-tabs :deep(.el-tabs__item) { height:38px; font-size:13px; }
.procurement-detail-tabs :deep(.el-tabs__content) {
 background:#fff;
 border:1px solid var(--line);
 border-top:0;
 border-radius:0 0 8px 8px;
}
.procurement-detail-tabs .procurement-requirements,.procurement-detail-tabs .procurement-quotes {
 margin:0;
 padding:0;
 border:0;
 border-radius:0;
 box-shadow:none;
}
.procurement-detail-tabs .sales-remark { margin:0; padding:7px 10px; border:0; border-bottom:1px solid var(--line); border-radius:0; font-size:12px; }
.procurement-detail-tabs .sales-remark :deep(.clamped-text__body) { margin-top:3px; line-height:18px; }
.procurement-quotes :deep(.el-table) { margin-bottom:0; border:0; border-radius:0; }
.procurement-quotes :deep(.el-table th.el-table__cell) { height:34px; }
.procurement-quotes :deep(.el-table th.el-table__cell),.procurement-quotes :deep(.el-table td.el-table__cell) { padding:5px 0; font-size:12px; }
.procurement-quotes :deep(.el-table .cell) { padding:0 8px; line-height:18px; }
.procurement-quotes :deep(.el-table td:first-child .cell) { font-weight:600; }
.procurement-quote-actions { display:flex; align-items:center; justify-content:center; }
.procurement-quote-actions :deep(.el-button) { margin:0; padding:4px 0; font-size:12px; }
.procurement-quote-actions__arrow { margin-left:4px; font-size:9px; line-height:1; }
.procurement-quote-editing :deep(.el-tabs__content) { overflow:visible; }
.factory-quote-editor.quote-editor { margin-top:0; padding:0; border:0; border-radius:0 0 8px 8px; }
.factory-quote-editor .quote-editor-heading {
 margin:0;
 padding:8px 12px 2px;
 border:0;
 border-radius:0;
 background:transparent;
}
.factory-quote-editor .quote-editor-heading h3 { margin:0; font-size:14px; }
.factory-quote-editor .inquiry-fields {
 grid-template-columns:repeat(3,minmax(0,1fr));
 gap:6px 12px;
 padding:6px 12px 8px;
}
.factory-quote-editor .inquiry-fields :deep(.el-form-item) { margin:0; }
.factory-quote-editor .inquiry-fields :deep(.el-form-item__label) { margin:0 0 3px; font-size:12px; line-height:16px; }
.factory-quote-editor .inquiry-fields :deep(.el-select__wrapper),
.factory-quote-editor .inquiry-fields :deep(.el-input__wrapper) { min-height:30px; }
.factory-quote-editor .factory-quote-attachments { grid-column:span 2; }
.factory-quote-editor .factory-quote-attachments :deep(.el-form-item__content) { gap:4px 8px; }
.factory-quote-editor .inquiry-fields :deep(.el-date-editor) { width:100%; }
.factory-quote-editor .inquiry-fields :deep(.el-textarea__inner) { min-height:30px!important; }
.factory-quote-category-hint { margin-top:3px; color:#597280; font-size:11px; line-height:15px; }
.factory-quote-products,.factory-quote-totals { display:flex; align-items:center; flex-wrap:wrap; gap:6px 10px; }
.factory-quote-products { padding:8px 12px; background:#f6fafc; }
.factory-quote-totals { color:#405b6c; font-size:12px; }
.factory-quote-totals strong { color:#173f56; }
.factory-quote-products>.el-input { width:min(205px,100%); }
.factory-quote-products>.el-select { width:115px; }
.factory-quote-selection-count { color:#17475e; font-size:12px; white-space:nowrap; }
.factory-quote-table-scroll { overflow-x:auto; border-block:1px solid var(--line); }
.factory-quote-table { width:100%; min-width:810px; border-collapse:collapse; table-layout:fixed; font-size:12px; }
.factory-quote-table.has-factory-price { min-width:918px; }
.factory-quote-table__check { width:48px; }
.factory-quote-table__quantity { width:98px; }
.factory-quote-table__price { width:108px; }
.factory-quote-table__date { width:140px; }
.factory-quote-table__remark { width:190px; }
.factory-quote-preview-remark { white-space:pre-wrap; overflow-wrap:anywhere; }
.factory-quote-table th,.factory-quote-table td {
 height:37px;
 padding:4px 7px;
 border-bottom:1px solid #edf2f5;
 text-align:left;
 vertical-align:middle;
}
.factory-quote-table th { height:32px; color:#496171; background:#f4f8fa; }
.factory-quote-table :is(td,th):first-child { padding-inline:3px; text-align:center; }
.factory-quote-table td:first-child :deep(.el-checkbox) { margin:0; }
.factory-quote-table tbody tr:last-child td { border-bottom:0; }
.factory-quote-table tbody tr:nth-child(even) { background:#fbfdfe; }
.factory-quote-table tbody tr:hover { background:#f2f9fc; }
.factory-quote-table :deep(input[inputmode="decimal"]) { scroll-margin-block: 12px 76px; }
.factory-quote-table :deep(.el-input),.factory-quote-table :deep(.el-date-editor) { width:100%; }
.factory-quote-table :deep(.el-date-editor.el-input) { height:auto; }
.factory-quote-table :deep(.el-input__wrapper) { min-height:28px; }
.factory-quote-table .factory-quote-table__amount { white-space:nowrap; }
.factory-quote-table .empty-products { text-align:center; }
.factory-quote-editor>p,.factory-quote-editor>.el-pagination { margin:6px 12px; font-size:12px; }
.factory-quote-editor .factory-quote-footer {
 position:sticky;
 z-index:4;
 bottom:0;
 gap:8px;
 margin:0;
 padding:7px 12px;
 background:#fff;
 border-top:1px solid var(--line);
 border-radius:0 0 8px 8px;
}
.factory-quote-footer :deep(.el-button+.el-button) { margin-left:0; }
.factory-quote-footer .factory-quote-footer__back { margin-right:auto; }
@media(max-width:760px){
 .detail-hero.procurement-detail-hero { align-items:stretch; gap:7px; }
 .procurement-detail-hero .detail-actions { justify-content:flex-start; }
 .factory-quote-editor .inquiry-fields { grid-template-columns:repeat(2,minmax(0,1fr)); }
}
.logistics-detail .factory-quote-editor .inquiry-fields {grid-template-columns:repeat(2,minmax(0,1fr));gap:7px 16px}
.logistics-detail .inquiry-fields :deep(.el-autocomplete) {width:100%}
.logistics-detail .quote-editor-heading p {font-size:12px;margin:3px 0 0}
.logistics-detail .overview-grid .business-card {box-shadow:none;border:0;border-radius:0}
.logistics-detail .procurement-detail-tabs :deep(.el-tabs__content) {overflow:visible}
@media(max-width:640px){.logistics-detail .factory-quote-editor .inquiry-fields {grid-template-columns:minmax(0,1fr)}}
.rate-range{display:block}
.logistics-detail .logistics-section-title--cargo{margin:8px 12px;gap:6px}
.logistics-detail .logistics-section-title--cargo{align-items:center}
.logistics-detail .freight-bulk-fill{flex:0 1 auto;margin-left:auto;padding:0;border:0;background:transparent;justify-content:flex-start}
.logistics-detail .freight-bulk-fill__label{margin:0}
.logistics-detail .freight-bulk-fill__price{width:90px}
.logistics-detail .factory-quote-editor .el-form--label-left :deep(.el-form-item__label){align-items:center;line-height:1.25}
.logistics-detail .sales-remark--quotes{display:flex;align-items:baseline;gap:8px}
.logistics-detail .sales-remark--quotes>strong{flex-shrink:0}
.freight-currency-field :deep(.el-select){flex:1 1 95px}
.freight-inline-rates{display:flex;flex-wrap:wrap;gap:4px 8px;margin-left:8px}
.freight-inline-rates .el-input{width:110px}
.logistics-detail .freight-rate-table :deep(tbody .el-table__cell){vertical-align:top}
.freight-attachment :deep(.el-form-item__content){gap:4px 8px}
.freight-attachment :deep(.el-tag){max-width:100%}
.freight-attachment :deep(.el-tag__content){white-space:normal;overflow-wrap:anywhere}
.sales-currency,.logistics-section-title--cargo h4 small{font-size:12px;font-weight:400;color:#536d7d}
.sales-currency{margin-left:8px;white-space:nowrap}
.logistics-detail .freight-bulk-fill__price{width:110px}
.logistics-detail .freight-rate-table :deep(.el-table__cell){padding:5px 0}
.logistics-detail .factory-quote-editor .freight-header-fields {
  grid-template-columns: minmax(0, 1.25fr) repeat(2, minmax(0, 1fr));
  align-items: start;
  padding-bottom: 10px;
  border-bottom: 1px solid var(--line);
}
.freight-header-fields .freight-remark { grid-column: 1 / -1; }
@media (max-width: 960px) {
  .logistics-detail .factory-quote-editor .freight-header-fields { grid-template-columns: repeat(2, minmax(0, 1fr)); }
}
@media (max-width: 640px) {
  .logistics-detail .factory-quote-editor .freight-header-fields { grid-template-columns: minmax(0, 1fr); }
}
</style>
