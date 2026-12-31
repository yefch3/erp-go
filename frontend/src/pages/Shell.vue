<template>
  <el-container class="shell">
    <el-aside :width="sidebarCollapsed ? '72px' : '220px'" class="side" :class="{ 'side-open': navigationOpen, 'side-collapsed': sidebarCollapsed }">
      <div class="side-brand">
        <span class="mark">ERP</span>
        <span class="txt">{{ t('login.title') }}</span>
        <button
          type="button"
          class="side-collapse-toggle"
          :title="sidebarCollapsed ? t('menu.expandNav') : t('menu.collapseNav')"
          :aria-label="sidebarCollapsed ? t('menu.expandNav') : t('menu.collapseNav')"
          :aria-expanded="!sidebarCollapsed"
          @click="toggleSidebar"
        >
          {{ sidebarCollapsed ? '›' : '‹' }}
        </button>
      </div>
      <!-- 菜单按一笔生意的走向排，而不是按模块字母序：待办与邮箱是每天的入口，
           中间四组是一张单子的行程（签合同 → 采购 → 进出库 → 出运），财务收尾，
           基础数据与设置沉到底部——它们是偶尔配置一次的东西。 -->
      <el-menu :default-active="menuActive" class="side-menu" @select="navigateFromMenu">
        <!-- No permission gate: 我的待办 is the landing page and the one
             surface every employee owns. Somebody with no approval role sees
             an empty list (and, with no roles at all, a hint to ask the
             administrator) — hiding the page would leave them nowhere. -->
        <el-menu-item index="/todos" :style="moduleStyle('todos')" draggable="true" @dragstart="startModuleDrag('todos', $event)" @dragover.prevent @drop.prevent="dropModuleDirect('todos')" @dragend="finishNavigationDrag">
          <span class="module-short" aria-hidden="true"><el-icon><List /></el-icon></span><span class="module-label">{{ t('menu.todos') }}</span>
        </el-menu-item>
        <!-- 邮箱是每位在职 ERP 用户的个人工作入口，访问范围仍由服务端固定为本人。 -->
        <el-menu-item index="/emails" :style="moduleStyle('emails')" draggable="true" @dragstart="startModuleDrag('emails', $event)" @dragover.prevent @drop.prevent="dropModuleDirect('emails')" @dragend="finishNavigationDrag">
          <span class="module-short" aria-hidden="true"><el-icon><Message /></el-icon></span><span class="module-label">{{ t('menu.emails') }}</span>
        </el-menu-item>
        <el-menu-item v-if="auth.can('report:business:read')" index="/manager/daily-report" :style="moduleStyle('managerReport')" draggable="true" @dragstart="startModuleDrag('managerReport', $event)" @dragover.prevent @drop.prevent="dropModuleDirect('managerReport')" @dragend="finishNavigationDrag">
          <span class="module-short" aria-hidden="true"><el-icon><DataBoard /></el-icon></span><span class="module-label">{{ t('managerReport.title') }}</span>
        </el-menu-item>
        <!-- 一张订单的走向：签合同 → 采购 → 出货 → 收钱。四个分组按这个
             顺序排，相邻的就是流程上相邻的。 -->
        <el-popover
          v-if="hasSales"
          v-model:visible="salesOpen"
          placement="right-start"
          :width="200"
          :offset="6"
          :show-arrow="false"
          trigger="hover"
          popper-class="module-flyout-popper"
        >
          <template #reference>
            <button
              type="button"
              class="module-menu-trigger"
              :class="{ 'is-active': salesActive }"
              :style="moduleStyle('sales')"
              draggable="true"
              @dragstart="startModuleDrag('sales', $event)"
              @dragover.prevent
              @drop.prevent="dropModuleDirect('sales')"
              @dragend="finishNavigationDrag"
              @click="goModule(salesItems)"
            >
              <span class="module-short" aria-hidden="true"><el-icon><Sell /></el-icon></span><span class="module-label">{{ t('menu.sales') }}</span>
              <span class="module-menu-arrow" aria-hidden="true">›</span>
            </button>
          </template>
          <nav class="module-flyout" :aria-label="t('menu.sales')">
            <div class="module-flyout-title">{{ t('menu.sales') }}</div>
            <button
              v-for="item in salesItems"
              :key="item.path"
              type="button"
              class="module-flyout-item"
              :class="{ 'is-active': isSalesItemActive(item.path) }"
              draggable="true"
              @dragstart.stop="startChildDrag('sales', item.key, $event)"
              @dragover.prevent
              @drop.prevent.stop="dropChildDirect('sales', item.key)"
              @dragend="finishNavigationDrag"
              @click="goSales(item.path)"
            >
              {{ item.label }}
            </button>
          </nav>
        </el-popover>
        <el-popover
          v-if="hasProcurement"
          v-model:visible="procurementOpen"
          placement="right-start"
          :width="200"
          :offset="6"
          :show-arrow="false"
          trigger="hover"
          popper-class="module-flyout-popper"
        >
          <template #reference>
            <button
              type="button"
              class="module-menu-trigger"
              :class="{ 'is-active': procurementActive }"
              :style="moduleStyle('procurement')"
              draggable="true"
              @dragstart="startModuleDrag('procurement', $event)"
              @dragover.prevent
              @drop.prevent="dropModuleDirect('procurement')"
              @dragend="finishNavigationDrag"
              @click="goModule(procurementItems)"
            >
              <span class="module-short" aria-hidden="true"><el-icon><ShoppingCart /></el-icon></span><span class="module-label">{{ t('menu.procurement') }}</span>
              <span class="module-menu-arrow" aria-hidden="true">›</span>
            </button>
          </template>
          <nav class="module-flyout" :aria-label="t('menu.procurement')">
            <div class="module-flyout-title">{{ t('menu.procurement') }}</div>
            <button
              v-for="item in procurementItems"
              :key="item.path"
              type="button"
              class="module-flyout-item"
              :class="{ 'is-active': isProcurementItemActive(item.path) }"
              draggable="true"
              @dragstart.stop="startChildDrag('procurement', item.key, $event)"
              @dragover.prevent
              @drop.prevent.stop="dropChildDirect('procurement', item.key)"
              @dragend="finishNavigationDrag"
              @click="goProcurement(item.path)"
            >
              {{ item.label }}
            </button>
          </nav>
        </el-popover>
        <el-menu-item v-if="auth.can('quality:task:read')" index="/quality/tasks" :style="moduleStyle('quality')" draggable="true" @dragstart="startModuleDrag('quality', $event)" @dragover.prevent @drop.prevent="dropModuleDirect('quality')" @dragend="finishNavigationDrag">
          <span class="module-short" aria-hidden="true"><el-icon><CircleCheck /></el-icon></span><span class="module-label">{{ t('menu.quality') }}</span>
        </el-menu-item>
        <el-popover
          v-if="hasWarehouse"
          v-model:visible="warehouseOpen"
          placement="right-start"
          :width="200"
          :offset="6"
          :show-arrow="false"
          trigger="hover"
          popper-class="module-flyout-popper"
        >
          <template #reference>
            <button
              type="button"
              class="module-menu-trigger"
              :class="{ 'is-active': warehouseActive }"
              :style="moduleStyle('warehouse')"
              draggable="true"
              @dragstart="startModuleDrag('warehouse', $event)"
              @dragover.prevent
              @drop.prevent="dropModuleDirect('warehouse')"
              @dragend="finishNavigationDrag"
              @click="goModule(warehouseItems)"
            >
              <span class="module-short" aria-hidden="true"><el-icon><Box /></el-icon></span><span class="module-label">{{ warehouseLabel }}</span>
              <span class="module-menu-arrow" aria-hidden="true">›</span>
            </button>
          </template>
          <nav class="module-flyout" :aria-label="warehouseLabel">
            <div class="module-flyout-title">{{ warehouseLabel }}</div>
            <button
              v-for="item in warehouseItems"
              :key="item.path"
              type="button"
              class="module-flyout-item"
              :class="{ 'is-active': route.path === item.path }"
              draggable="true"
              @dragstart.stop="startChildDrag('warehouse', item.key, $event)"
              @dragover.prevent
              @drop.prevent.stop="dropChildDirect('warehouse', item.key)"
              @dragend="finishNavigationDrag"
              @click="goWarehouse(item.path)"
            >
              {{ item.label }}
            </button>
          </nav>
        </el-popover>
        <!-- 出运单与船期：货离开公司之后的事，和采购收货是两段。 -->
        <el-popover
          v-if="hasLogistics"
          v-model:visible="logisticsOpen"
          placement="right-start"
          :width="200"
          :offset="6"
          :show-arrow="false"
          trigger="hover"
          popper-class="module-flyout-popper"
        >
          <template #reference>
            <button
              type="button"
              class="module-menu-trigger"
              :class="{ 'is-active': logisticsActive }"
              :style="moduleStyle('logistics')"
              draggable="true"
              @dragstart="startModuleDrag('logistics', $event)"
              @dragover.prevent
              @drop.prevent="dropModuleDirect('logistics')"
              @dragend="finishNavigationDrag"
              @click="goModule(logisticsItems)"
            >
              <span class="module-short" aria-hidden="true"><el-icon><Van /></el-icon></span><span class="module-label">{{ t('menu.logistics') }}</span>
              <span class="module-menu-arrow" aria-hidden="true">›</span>
            </button>
          </template>
          <nav class="module-flyout" :aria-label="t('menu.logistics')">
            <div class="module-flyout-title">{{ t('menu.logistics') }}</div>
            <button
              v-for="item in logisticsItems"
              :key="item.path"
              type="button"
              class="module-flyout-item"
              :class="{ 'is-active': route.path === item.path }"
              draggable="true"
              @dragstart.stop="startChildDrag('logistics', item.key, $event)"
              @dragover.prevent
              @drop.prevent.stop="dropChildDirect('logistics', item.key)"
              @dragend="finishNavigationDrag"
              @click="goLogistics(item.path)"
            >
              {{ item.label }}
            </button>
          </nav>
        </el-popover>
        <el-popover
          v-if="hasFinance"
          v-model:visible="financeOpen"
          placement="right-start"
          :width="220"
          :offset="6"
          :show-arrow="false"
          trigger="hover"
          popper-class="module-flyout-popper"
        >
          <template #reference>
            <button
              type="button"
              class="module-menu-trigger"
              :class="{ 'is-active': financeActive }"
              :style="moduleStyle('finance')"
              draggable="true"
              @dragstart="startModuleDrag('finance', $event)"
              @dragover.prevent
              @drop.prevent="dropModuleDirect('finance')"
              @dragend="finishNavigationDrag"
              @click="goModule(financeItems)"
            >
              <span class="module-short" aria-hidden="true"><el-icon><Money /></el-icon></span><span class="module-label">{{ t('menu.finance') }}</span>
              <span class="module-menu-arrow" aria-hidden="true">›</span>
            </button>
          </template>
          <nav class="module-flyout" :aria-label="t('menu.finance')">
            <div class="module-flyout-title">{{ t('menu.finance') }}</div>
            <button
              v-for="item in financeItems"
              :key="item.path"
              type="button"
              class="module-flyout-item"
              :class="{ 'is-active': route.path === item.path }"
              draggable="true"
              @dragstart.stop="startChildDrag('finance', item.key, $event)"
              @dragover.prevent
              @drop.prevent.stop="dropChildDirect('finance', item.key)"
              @dragend="finishNavigationDrag"
              @click="goFinance(item.path)"
            >
              {{ item.label }}
            </button>
          </nav>
        </el-popover>
        <el-popover
          v-if="hasBasicData"
          v-model:visible="basicDataOpen"
          placement="right-start"
          :width="200"
          :offset="6"
          :show-arrow="false"
          trigger="hover"
          popper-class="module-flyout-popper"
        >
          <template #reference>
            <button
              type="button"
              class="module-menu-trigger"
              :class="{ 'is-active': route.path.startsWith('/basic/') }"
              :style="moduleStyle('basic')"
              draggable="true"
              @dragstart="startModuleDrag('basic', $event)"
              @dragover.prevent
              @drop.prevent="dropModuleDirect('basic')"
              @dragend="finishNavigationDrag"
              @click="goModule(basicDataItems)"
            >
              <span class="module-short" aria-hidden="true"><el-icon><DataBoard /></el-icon></span><span class="module-label">{{ t('menu.basicData') }}</span>
              <span class="module-menu-arrow" aria-hidden="true">›</span>
            </button>
          </template>
          <nav class="module-flyout" :aria-label="t('menu.basicData')">
            <div class="module-flyout-title">{{ t('menu.basicData') }}</div>
            <button
              v-for="item in basicDataItems"
              :key="item.path"
              type="button"
              class="module-flyout-item"
              :class="{ 'is-active': route.path.startsWith(item.activePrefix) }"
              draggable="true"
              @dragstart.stop="startChildDrag('basic', item.key, $event)"
              @dragover.prevent
              @drop.prevent.stop="dropChildDirect('basic', item.key)"
              @dragend="finishNavigationDrag"
              @click="goBasicData(item.path)"
            >
              <span>{{ item.label }}</span>
              <span v-if="item.todo" class="module-flyout-badge">{{ t('menu.todo') }}</span>
            </button>
          </nav>
        </el-popover>
        <!-- 设置与旁观类的页面收在一起：平时不进，进来是为了配置或核查。
             /team-mail（员工邮件）暂时不给入口——业务还用不到，路由留着，
             想放出来把它加回 systemItems 即可。 -->
        <el-popover
          v-if="hasSystem"
          v-model:visible="systemOpen"
          placement="right-start"
          :width="200"
          :offset="6"
          :show-arrow="false"
          trigger="hover"
          popper-class="module-flyout-popper"
        >
          <template #reference>
            <button
              type="button"
              class="module-menu-trigger"
              :class="{ 'is-active': systemActive }"
              :style="moduleStyle('system')"
              draggable="true"
              @dragstart="startModuleDrag('system', $event)"
              @dragover.prevent
              @drop.prevent="dropModuleDirect('system')"
              @dragend="finishNavigationDrag"
              @click="goModule(systemItems)"
            >
              <span class="module-short" aria-hidden="true"><el-icon><Setting /></el-icon></span><span class="module-label">{{ t('menu.system') }}</span>
              <span class="module-menu-arrow" aria-hidden="true">›</span>
            </button>
          </template>
          <nav class="module-flyout" :aria-label="t('menu.system')">
            <div class="module-flyout-title">{{ t('menu.system') }}</div>
            <button
              v-for="item in systemItems"
              :key="item.path"
              type="button"
              class="module-flyout-item"
              :class="{ 'is-active': route.path === item.path }"
              draggable="true"
              @dragstart.stop="startChildDrag('system', item.key, $event)"
              @dragover.prevent
              @drop.prevent.stop="dropChildDirect('system', item.key)"
              @dragend="finishNavigationDrag"
              @click="goSystem(item.path)"
            >
              {{ item.label }}
            </button>
          </nav>
        </el-popover>
      </el-menu>
      <div class="side-footer">
        <LangSwitcher light sidebar :collapsed="sidebarCollapsed" />
        <el-popover
          v-model:visible="accountOpen"
          placement="right-end"
          :width="200"
          :offset="6"
          :show-arrow="false"
          trigger="click"
          popper-class="module-flyout-popper"
        >
          <template #reference>
          <button type="button" class="account-card" :class="{ 'is-active': accountActive || accountOpen }">
            <el-avatar :size="44" :src="myAvatar" class="account-card-avatar">
              {{ (auth.employeeName || '—').slice(0, 1) }}
            </el-avatar>
            <span class="account-card-copy">
              <strong>{{ auth.employeeName || '—' }}</strong>
              <small>{{ auth.employeeEmail || '—' }}</small>
            </span>
          </button>
          </template>
          <nav class="module-flyout account-flyout" :aria-label="t('profile.accountTitle')">
            <div class="module-flyout-title">{{ t('profile.accountTitle') }}</div>
            <button type="button" class="module-flyout-item" :class="{ 'is-active': accountActive }" @click="onCommand('profile')">{{ t('profile.title') }}</button>
            <button type="button" class="module-flyout-item" @click="onCommand('password')">{{ t('password.title') }}</button>
            <button type="button" class="module-flyout-item" @click="onCommand('logout')">{{ t('common.logout') }}</button>
          </nav>
        </el-popover>
      </div>
    </el-aside>
    <el-container class="pane-col">
      <el-header class="topbar">
        <div class="topbar-left">
          <button class="navigation-toggle" type="button" :aria-expanded="navigationOpen" :aria-label="t('menu.toggleNav')" @click="navigationOpen = !navigationOpen">☰ {{ t('menu.navigation') }}</button>
          <button v-if="backTarget" class="page-back" type="button" @click="goBack">← {{ t('common.back') }}</button>
        </div>
        <div class="topbar-right">
          <ShippingArrivalNotifications
            v-if="auth.can('shipping:schedule:read')"
            ref="shippingNotifications"
          />
          <!-- 应收提醒常驻：逾期的钱不该只在打开某个页面时才看得见。 -->
          <ReceivableReminders v-if="auth.can('export:receipt:read')" />
          <!-- 提单签发提醒（E2）：船开了正本还没签，整个船务部门都收得到。 -->
          <BLReminders v-if="auth.can('shipping:schedule:read')" />
        </div>
      </el-header>
      <el-main class="content compact-module-lists" :class="{ 'content--procurement': procurementActive, 'content--logistics': logisticsActive }">
        <router-view :key="`${route.path}:${pageInstanceKey}:${auth.permissionRevision}`" />
      </el-main>
    </el-container>

    <!-- One dialog, two moods. Voluntary: opened from the user menu, closable.
         Obligatory: the password that logged this session in was typed by an
         administrator (must_change_password), so the dialog is already open,
         cannot be dismissed, and the rest of the app waits behind it. -->
    <el-dialog
      :model-value="passwordOpen || auth.mustChangePassword"
      :title="t('password.title')"
      width="420px"
      :close-on-click-modal="!auth.mustChangePassword"
      :close-on-press-escape="!auth.mustChangePassword"
      :show-close="!auth.mustChangePassword"
      @update:model-value="(v: boolean) => { if (!auth.mustChangePassword) passwordOpen = v }"
    >
      <el-alert
        v-if="auth.mustChangePassword"
        type="warning"
        :title="t('password.mustChange')"
        :closable="false"
        show-icon
        class="pw-must"
      />
      <el-form label-width="110px">
        <el-form-item :label="t('password.current')">
          <el-input v-model="pw.oldPassword" type="password" show-password autocomplete="current-password" />
        </el-form-item>
        <el-form-item :label="t('password.new')">
          <el-input v-model="pw.newPassword" type="password" show-password autocomplete="new-password" />
        </el-form-item>
        <el-form-item :label="t('password.confirm')">
          <el-input v-model="pw.confirm" type="password" show-password autocomplete="new-password" />
        </el-form-item>
      </el-form>
      <PasswordRules :password="pw.newPassword" :context="[auth.employeeName, auth.employeeEmail]" />
      <p class="pw-hint">{{ t('password.hint') }}</p>
      <template #footer>
        <el-button v-if="!auth.mustChangePassword" @click="passwordOpen = false">{{ t('common.cancel') }}</el-button>
        <el-button type="primary" :loading="saving" @click="changePassword">{{ t('common.save') }}</el-button>
      </template>
    </el-dialog>
  </el-container>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, reactive, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { Box, CircleCheck, DataBoard, List, Message, Money, Sell, Setting, ShoppingCart, Van } from '@element-plus/icons-vue'
import { useRoute, useRouter } from 'vue-router'
import { hasPreviousPage } from '../lib/pageBack'
import { useI18n } from 'vue-i18n'
import { get, post, quietErrors } from '../api'
import { useAuthStore } from '../stores/auth'
import PasswordRules from '../components/PasswordRules.vue'
import { checkPassword } from '../lib/passwordPolicy'
import LangSwitcher from '../components/LangSwitcher.vue'
import ShippingArrivalNotifications from '../components/ShippingArrivalNotifications.vue'
import ReceivableReminders from '../components/ReceivableReminders.vue'
import BLReminders from '../components/BLReminders.vue'
import { onLive, startLive, stopLive } from '../live'
import { mergeVisibleOrder, moveItem, readNavigationPreferences, sortByOrder, writeNavigationPreferences } from '../lib/navigationOrder'

const passwordOpen = ref(false)
const accountOpen = ref(false)
const saving = ref(false)
const pw = reactive({ oldPassword: '', newPassword: '', confirm: '' })

const { t } = useI18n()
const auth = useAuthStore()

const route = useRoute()
const moduleDefaults = ['todos','emails','managerReport','sales','procurement','quality','warehouse','logistics','finance','basic','system']
const childDefaults: Record<string,string[]> = {
  sales: ['/sales/inquiries','/sales/quotations','/sales/settings/inquiry-templates','/contracts'],
  procurement: ['/procurement/sourcing','/requirements','/purchase-orders'],
  warehouse: ['/products','/warehouses','/warehouses/profiles','/warehouses/arrivals','/warehouses/receipts','/stocks','/outbounds','/warehouses/imports'],
  logistics: ['/shipping/sourcing','/shipping/requirements','/shipping/orders','/shipping/schedules'],
  finance: ['/customer-recon','/supplier-recon','/fx'],
  basic: ['/basic/employees','/basic/customers','/basic/ports','/basic/suppliers','/basic/excel-usage','/platform/tenants'],
  system: ['/settings/approvals','/mail/export-log'],
}
const navigationStorageKey = `erp.navigation-order.${auth.employeeId || auth.employeeEmail || 'anonymous'}`
const navigationPreferences = ref(readNavigationPreferences(navigationStorageKey,moduleDefaults,childDefaults))
const sidebarStorageKey = `erp.sidebar-collapsed.${auth.employeeId || auth.employeeEmail || 'anonymous'}`
const sidebarCollapsed = ref(localStorage.getItem(sidebarStorageKey) === 'true')
const navigationOpen = ref(false)
const pageInstanceKey = ref(0)
watch(() => route.path, () => { navigationOpen.value = false })
const router = useRouter()
const shippingNotifications = ref<InstanceType<typeof ShippingArrivalNotifications> | null>(null)
const basicDataOpen = ref(false)
// 平台操作员探测。默认 false：探测挂了就当不是——菜单少亮一项，真操作员
// 刷新一下就回来；反过来（默认 true）会把平台入口闪给每一个普通用户。
const isPlatformOperator = ref(false)
get<{ operator: boolean }>('/platform/me')
  .then((d) => { isPlatformOperator.value = !!d.operator })
  .catch(() => { /* 不是操作员或网络抖动,保持 false */ })
const procurementOpen = ref(false)
const financeOpen = ref(false)
const warehouseOpen = ref(false)
const salesOpen = ref(false)
const logisticsOpen = ref(false)
const systemOpen = ref(false)

function toggleSidebar() {
  sidebarCollapsed.value = !sidebarCollapsed.value
  localStorage.setItem(sidebarStorageKey, String(sidebarCollapsed.value))
  salesOpen.value = false
  procurementOpen.value = false
  warehouseOpen.value = false
  logisticsOpen.value = false
  financeOpen.value = false
  basicDataOpen.value = false
  systemOpen.value = false
}
const hasProcurement = computed(() => [
  'procurement:sourcing:read',
  'procurement:requirement:read',
  'procurement:order:read',
  'procurement:daily-price:read',
].some(auth.can))
const procurementActive = computed(() => procurementItems.value.some((item) => isProcurementItemActive(item.path)))
const menuActive = computed(() => route.path)
const accountActive = computed(() => route.path === '/basic/employees/me' || route.path === '/me')
// 仓储：产品是「货是什么」，仓库/库存/出库是「货在哪、走了没」——同一件事的
// 两面，原来产品和出库各自散在顶层。
const warehouseItems = computed(() => sortByOrder([
  ...(auth.can('product:product:read')
    ? [{ key: '/products', path: '/products', label: t('products.title') }]
    : []),
  ...(auth.can('inventory:stock:read')
    ? [
        { key: '/warehouses', path: '/warehouses', label: t('warehouse.workbench.title') },
        { key: '/warehouses/profiles', path: '/warehouses/profiles', label: t('warehouseNav.profiles') },
      ]
    : []),
  ...(auth.can('inventory:stock:read') && auth.can('procurement:order:read')
    ? [
        { key: '/warehouses/arrivals', path: '/warehouses/arrivals', label: t('purchaseFulfillment.warehousePending') },
        { key: '/warehouses/receipts', path: '/warehouses/receipts', label: t('warehouse.receipts.title') },
      ]
    : []),
  ...(auth.can('inventory:stock:read')
    ? [
        { key: '/stocks', path: '/stocks', label: t('stocks.title') },
        { key: '/outbounds', path: '/outbounds', label: t('outbounds.title') },
      ]
    : []),
  ...(auth.can('inventory:stock:import')
    ? [{ key: '/warehouses/imports', path: '/warehouses/imports', label: t('warehouse.imports.title') }]
    : []),
], navigationPreferences.value.children.warehouse))
// A product-only user lands directly on Products. Keep the group name when stock pages are available.
const warehouseLabel = computed(() => warehouseItems.value.length === 1 && warehouseItems.value[0]?.path === '/products'
  ? t('products.title')
  : t('menu.stockAndGoods'))
const hasWarehouse = computed(() => warehouseItems.value.length > 0)
const warehouseActive = computed(() =>
  warehouseItems.value.some((item) => route.path === item.path) ||
  route.path.startsWith('/warehouses') ||
  route.path.startsWith('/products'),
)

// 销售询盘与采购寻源分别按自己的权限显示，避免销售为了看进度而获得采购底价权限。
const salesItems = computed(() => sortByOrder([
  ...(auth.can('sales:inquiry:read')
    ? [
         { key: '/sales/inquiries', path: '/sales/inquiries', label: t('inquiryWorkspace.inquiryTitle') },
         { key: '/sales/quotations', path: '/sales/quotations', label: t('inquiryWorkspace.quotationTitle') },
         { key: '/sales/settings/inquiry-templates', path: '/sales/settings/inquiry-templates', label: t('inquiryTemplates.title') },
       ]
    : []),
  ...(auth.can('export:contract:read')
    ? [
        { key: '/contracts', path: '/contracts', label: t('contracts.title') },
      ]
    : []),
], navigationPreferences.value.children.sales))
// 合同只读权限也会授予财务，供入账页下钻核对合同；它不代表财务需要整组
// 销售导航。只有真正参与客户询盘的岗位才显示“销售”入口。
const hasSales = computed(() => auth.can('sales:inquiry:read') && salesItems.value.length > 0)
const salesActive = computed(() =>
  salesItems.value.some((item) => isSalesItemActive(item.path)) ||
  route.path.startsWith('/sales/') ||
  route.path.startsWith('/contracts') ||
  route.path.startsWith('/contract-execution'),
)

// 物流分成售前询价、合同执行后的实单询价和正式船期管理。
const logisticsItems = computed(() => sortByOrder([
  ...(auth.can('shipping:sourcing:read')
    ? [{ key: '/shipping/sourcing', path: '/shipping/sourcing', label: t('presalesShipping.workspaceTitle') }]
    : []),
  ...(auth.can('shipping:schedule:read')
    ? [
        { key: '/shipping/requirements', path: '/shipping/requirements', label: t('shipping.executionInquiryTitle') },
        { key: '/shipping/orders', path: '/shipping/orders', label: t('shipping.ordersTitle') },
        { key: '/shipping/schedules', path: '/shipping/schedules', label: t('presalesShipping.scheduleTitle') },
      ]
    : []),
], navigationPreferences.value.children.logistics))
const hasLogistics = computed(() => logisticsItems.value.length > 0)
const logisticsActive = computed(() =>
  route.path.startsWith('/shipments') || route.path.startsWith('/shipping'),
)

// 系统：平时不进，进来是为了配置或核查。
//
// 员工邮件（/team-mail）暂时不在这里——业务还用不到。路由留着没删，想放出来
// 把它加回这个数组即可。
const systemItems = computed(() => sortByOrder([
  ...(auth.can('approval:flow:read')
    ? [{ key: '/settings/approvals', path: '/settings/approvals', label: t('menu.approvalFlows') }]
    : []),
  ...(auth.can('mail:export:audit')
    ? [{ key: '/mail/export-log', path: '/mail/export-log', label: t('menu.exportLog') }]
    : []),
], navigationPreferences.value.children.system))
const hasSystem = computed(() => systemItems.value.length > 0)
const systemActive = computed(() => systemItems.value.some((item) => route.path === item.path))

// 基础数据的子模块集中在右侧浮层中，避免展开后挤压左侧主导航。
const basicDataItems = computed(() => sortByOrder([
  ...(auth.can('iam:employee:read') || auth.can('iam:department:read')
    ? [{ key: '/basic/employees', path: '/basic/employees', activePrefix: '/basic/employees', label: t('menu.employees'), todo: false }]
    : []),
  ...(auth.can('masterdata:customer:read')
    ? [{ key: '/basic/customers', path: '/basic/customers', activePrefix: '/basic/customers', label: t('customers.listTitle'), todo: false }]
    : []),
  ...(auth.can('masterdata:port:read')
    ? [{ key: '/basic/ports', path: '/basic/ports', activePrefix: '/basic/ports', label: t('ports.portCategory'), todo: false }]
    : []),
  ...(auth.can('masterdata:supplier:read')
    ? [{ key: '/basic/suppliers', path: '/basic/suppliers', activePrefix: '/basic/suppliers', label: t('suppliers.suppliers'), todo: false }]
    : []),
  // 智能转换用量：这是账不是业务数据，跟员工管理同一道权限——它跨全公司
  // 的人，不该谁能用这个功能谁就能看全公司花了多少。
  ...(auth.can('iam:employee:read')
    ? [{ key: '/basic/excel-usage', path: '/basic/excel-usage', activePrefix: '/basic/excel-usage', label: t('menu.excelUsage'), todo: false }]
    : []),
  // 平台开户：不看权限看名单（platform_operators）。权限每家公司的超管都有，
  // 拿它当开关等于把这一项亮给所有客户管理员。名单在服务端，前端登录后探测
  // 一次 /api/platform/me——探测失败按「不是操作员」处理，页面本身还有服务端
  // 的 403 兜底，这里只决定菜单亮不亮。
  ...(isPlatformOperator.value
    ? [{ key: '/platform/tenants', path: '/platform/tenants', activePrefix: '/platform', label: t('menu.platformTenants'), todo: false }]
    : []),
], navigationPreferences.value.children.basic))

// 采购管理与基础数据使用同一种浮层导航，子页面不再各自重复一排按钮。
const procurementItems = computed(() => sortByOrder([
  { key: '/procurement/sourcing', path: '/procurement/sourcing', label: t('procurementNav.sourcing'), allowed: auth.can('procurement:sourcing:read') },
  { key: '/requirements', path: '/requirements', label: t('procurementNav.requirements'), allowed: auth.can('procurement:requirement:read') },
  { key: '/purchase-orders', path: '/purchase-orders', label: t('procurementNav.orders'), allowed: auth.can('procurement:order:read') },
  { key: '/procurement/daily-prices', path: '/procurement/daily-prices', label: t('procurementNav.dailyPrices'), allowed: auth.can('procurement:daily-price:read') },
].filter((item) => item.allowed), navigationPreferences.value.children.procurement))

// Element Plus teleports dialogs and drawers under <body>, outside .content.
// Core business workspaces share one palette, including those overlays.
const operationsThemeClass = 'operations-theme'
const operationsThemeActive = computed(() => salesActive.value || procurementActive.value || logisticsActive.value || route.path.startsWith('/quality/'))
watch(operationsThemeActive, (active) => {
  document.body.classList.toggle(operationsThemeClass, active)
}, { immediate: true })
onUnmounted(() => document.body.classList.remove(operationsThemeClass))

function isSalesItemActive(path: string) {
  if (path === '/sales/inquiries') return route.path === path || route.path.startsWith('/sales/inquiries/')
  return route.path === path
}

function isProcurementItemActive(path: string) {
  if (path === '/procurement/sourcing/pending') return route.path === path
  if (path === '/procurement/sourcing') return route.path === path || /^\/procurement\/sourcing\/[^/]+$/.test(route.path)
  return route.path === path
}

// 收付款记录分别归入入账和出账，不再显示独立银行流水入口。
const financeItems = computed(() => sortByOrder([
  { key: '/customer-recon', path: '/customer-recon', label: t('receivableDue.title'), allowed: auth.can('export:receipt:read') },
  { key: '/supplier-recon', path: '/supplier-recon', label: auth.can('procurement:recon:read') ? t('supplierRecon.title') : t('supplierRecon.travelTitle'), allowed: true },
  { key: '/fx', path: '/fx', label: t('fx.referenceTitle'), allowed: true },
].filter((item) => item.allowed), navigationPreferences.value.children.finance))
const hasFinance = computed(() => financeItems.value.length > 0)
const financeActive = computed(() => financeItems.value.some((item) => route.path === item.path))
const hasBasicData = computed(() => basicDataItems.value.length > 0)
const visibleModules = computed(() => sortByOrder([
  { key: 'todos', visible: true },
  { key: 'emails', visible: true },
  { key: 'managerReport', visible: auth.can('report:business:read') },
  { key: 'sales', visible: hasSales.value },
  { key: 'procurement', visible: hasProcurement.value },
  { key: 'quality', visible: auth.can('quality:task:read') },
  { key: 'warehouse', visible: hasWarehouse.value },
  { key: 'logistics', visible: hasLogistics.value },
  { key: 'finance', visible: hasFinance.value },
  { key: 'basic', visible: hasBasicData.value },
  { key: 'system', visible: hasSystem.value },
].filter((item) => item.visible), navigationPreferences.value.modules).map((item) => item.key))

const draggedModuleKey = ref('')
const draggedChildModule = ref('')
const draggedChildKey = ref('')

function moduleStyle(key: string) {
  return { order: navigationPreferences.value.modules.indexOf(key) }
}
function childItems(module: string): {key:string;label:string}[] {
  if(module==='sales')return salesItems.value
  if(module==='procurement')return procurementItems.value
  if(module==='warehouse')return warehouseItems.value
  if(module==='logistics')return logisticsItems.value
  if(module==='finance')return financeItems.value
  if(module==='basic')return basicDataItems.value
  if(module==='system')return systemItems.value
  return []
}
function persistNavigationOrder() {
  writeNavigationPreferences(navigationStorageKey,navigationPreferences.value)
}
function prepareDrag(event: DragEvent, value: string) {
  if (!event.dataTransfer) return
  event.dataTransfer.effectAllowed = 'move'
  event.dataTransfer.setData('text/plain', value)
}
function startModuleDrag(key: string, event: DragEvent) {
  draggedModuleKey.value = key
  prepareDrag(event, key)
}
function dropModuleDirect(targetKey: string) {
  const sourceKey = draggedModuleKey.value
  const visible = visibleModules.value
  const from = visible.indexOf(sourceKey)
  const to = visible.indexOf(targetKey)
  if (from < 0 || to < 0 || from === to) return finishNavigationDrag()
  const reordered = moveItem(visible, from, to)
  navigationPreferences.value = {
    ...navigationPreferences.value,
    modules: mergeVisibleOrder(navigationPreferences.value.modules, reordered),
  }
  persistNavigationOrder()
  finishNavigationDrag()
}
function startChildDrag(module: string, key: string, event: DragEvent) {
  draggedChildModule.value = module
  draggedChildKey.value = key
  prepareDrag(event, `${module}:${key}`)
}
function dropChildDirect(module: string, targetKey: string) {
  if (draggedChildModule.value !== module) return finishNavigationDrag()
  const visible = childItems(module).map((item) => item.key)
  const from = visible.indexOf(draggedChildKey.value)
  const to = visible.indexOf(targetKey)
  if (from < 0 || to < 0 || from === to) return finishNavigationDrag()
  const reordered = moveItem(visible, from, to)
  navigationPreferences.value = {
    ...navigationPreferences.value,
    children: {
      ...navigationPreferences.value.children,
      [module]: mergeVisibleOrder(navigationPreferences.value.children[module] ?? childDefaults[module] ?? [], reordered),
    },
  }
  persistNavigationOrder()
  finishNavigationDrag()
}
function finishNavigationDrag() {
  draggedModuleKey.value = ''
  draggedChildModule.value = ''
  draggedChildKey.value = ''
}

function closeNavigationMenus() {
  navigationOpen.value = false
  salesOpen.value = false
  procurementOpen.value = false
  warehouseOpen.value = false
  logisticsOpen.value = false
  financeOpen.value = false
  basicDataOpen.value = false
  systemOpen.value = false
}

async function navigateFromMenu(path: string) {
  closeNavigationMenus()
  const samePage = route.path === path
  await router.push({ path })
  // Detail state on several workspaces lives in ?id=. Vue keeps the same
  // component instance when only the query changes, so clicking the active
  // navigation item used to clear the address while leaving the old detail on
  // screen. An explicit menu click means "open this page from its entrance";
  // remount that page even when its path is already active.
  if (samePage) pageInstanceKey.value += 1
}

function goModule(items: Array<{ path: string }>) {
  const target = items[0]?.path
  if (target) void navigateFromMenu(target)
}

function goBasicData(path: string) {
  void navigateFromMenu(path)
}

function goProcurement(path: string) {
  void navigateFromMenu(path)
}

function goWarehouse(path: string) {
  void navigateFromMenu(path)
}

function goFinance(path: string) {
  void navigateFromMenu(path)
}

function goSales(path: string) {
  void navigateFromMenu(path)
}

// 船期页有个额外动作：进去时主动拉一次未读提醒，原来挂在顶层菜单项上。
// 等导航完成再拉——提醒组件是按路由 v-if 渲染的，跳转还没落地时它还不在。
async function goLogistics(path: string) {
  await navigateFromMenu(path)
  if (path === '/shipping') pullShippingReminders()
}

function goSystem(path: string) {
  void navigateFromMenu(path)
}

function moduleEntrance(path: string): string {
  if (path.startsWith('/sales/inquiries')) return '/sales/inquiries'
  if (path.startsWith('/sales/quotations')) return '/sales/quotations'
  if (path.startsWith('/procurement/sourcing')) return '/procurement/sourcing'
  if (path.startsWith('/shipping/sourcing')) return '/shipping/sourcing'
  if (/^\/shipping\/[^/]+$/.test(path)) return '/shipping/schedules'
  if (path.startsWith('/basic/customers/')) return '/basic/customers'
  if (path.startsWith('/basic/suppliers/')) return '/basic/suppliers'
  if (/^\/basic\/employees\/\d+$/.test(path)) return '/basic/employees'
  return '/todos'
}

const backTarget = computed(() => {
  // Query-based details need an explicit list remount via navigateFromMenu.
  if (route.query.id !== undefined && route.path !== '/todos') return route.path
  if (hasPreviousPage(route.fullPath, router.options.history.state)) return 'history'
  const entrance = moduleEntrance(route.path)
  return entrance === route.path ? null : entrance
})

function goBack() {
  const target = backTarget.value
  if (target === 'history') {
    closeNavigationMenus()
    router.back()
  } else if (target) {
    void navigateFromMenu(target)
  }
}

// 即使用户已经位于船期页面，再次点击菜单也会主动拉取并展示未读提醒。
function pullShippingReminders() {
  shippingNotifications.value?.refreshAndPopup()
}

// One stream for the whole session, opened once the user is inside the shell
// and closed when they leave it.
// A newly granted permission cannot trigger a 403 because its button is still
// hidden. Poll often enough that an administrator's change becomes visible
// while the employee keeps this tab open; focus/visibility still refresh it
// immediately when they return to the ERP.
const permissionRefreshIntervalMs = 15_000
let permissionRefreshTimer: number | undefined

function refreshPermissionCache() {
  if (document.visibilityState === 'hidden') return
  void auth.refreshPermissionCodes().catch(() => {})
}

function refreshPermissionCacheWhenVisible() {
  if (document.visibilityState === 'visible') refreshPermissionCache()
}

onMounted(() => {
  startLive()
  window.addEventListener('focus', refreshPermissionCache)
  window.addEventListener('permissions-stale', refreshPermissionCache)
  document.addEventListener('visibilitychange', refreshPermissionCacheWhenVisible)
  permissionRefreshTimer = window.setInterval(refreshPermissionCache, permissionRefreshIntervalMs)
})

// 顶栏的小头像。每次进壳子现取一次——地址带签名、十几分钟就过期，
// 所以它存不进 localStorage（见 stores/auth.ts）。
//
// 取不到就当没有头像：首字母的圆圈照样能用，不该为一张装饰性的图片
// 在控制台里刷一条红的，更不该挡住页面加载。
const myAvatar = computed(() => auth.avatarUrl)
onMounted(async () => {
  try {
    const d = await get<{ profile: { avatarUrl?: string } }>('/me/profile', undefined, quietErrors)
    auth.avatarUrl = d.profile?.avatarUrl ?? ''
  } catch {
    auth.avatarUrl = ''
  }
})
onUnmounted(() => {
  stopLive()
  window.removeEventListener('focus', refreshPermissionCache)
  window.removeEventListener('permissions-stale', refreshPermissionCache)
  document.removeEventListener('visibilitychange', refreshPermissionCacheWhenVisible)
  if (permissionRefreshTimer !== undefined) window.clearInterval(permissionRefreshTimer)
})

// Desktop notification for new mail — but only when the person is NOT
// looking at the mailbox: on another ERP page, another window, or another
// app. Somebody watching the inbox already sees the list refresh itself,
// and ringing a bell at them is noise. Permission is requested from the
// mailbox page, never demanded here.
onUnmounted(
  onLive((e) => {
    if (e.type !== 'mail.inbound') return
    if (!('Notification' in window) || Notification.permission !== 'granted') return
    if (!document.hidden && route.path === '/emails') return
    const n = new Notification(t('emails.notifTitle'), {
      body: t('emails.notifBody'),
      // One collapsed notification however many mails arrive in a burst.
      tag: 'erp-new-mail',
    })
    n.onclick = () => {
      window.focus()
      router.push('/emails')
      n.close()
    }
  }),
)

function onCommand(cmd: string) {
  accountOpen.value = false
  if (cmd === 'profile') {
    router.push('/basic/employees/me')
  }
  if (cmd === 'logout') {
    stopLive()
    auth.logout()
    router.push('/login')
  }
  if (cmd === 'password') {
    passwordOpen.value = true
  }
}

async function changePassword() {
  if (!pw.oldPassword || !pw.newPassword) {
    ElMessage.warning(t('password.required'))
    return
  }
  if (pw.newPassword !== pw.confirm) {
    ElMessage.warning(t('password.mismatch'))
    return
  }
  // 和服务端同一套规则，说清是哪一条没过——从前这里一条都不查，人要等
  // 服务端答复才知道。
  const problem = checkPassword(pw.newPassword, [auth.employeeName, auth.employeeEmail])
  if (problem) {
    ElMessage.warning(t(`passwordPolicy.password_${problem}`))
    return
  }
  saving.value = true
  try {
    await post('/me/password', { oldPassword: pw.oldPassword, newPassword: pw.newPassword })
    ElMessage.success(t('password.changed'))
    passwordOpen.value = false
    // Pays off the must-change debt too: the server cleared its flag the
    // moment an owner-chosen password landed, and the gate follows.
    auth.passwordChanged()
    Object.assign(pw, { oldPassword: '', newPassword: '', confirm: '' })
  } finally {
    saving.value = false
  }
}
</script>

<style scoped>
.pw-hint {
  margin: 0;
  font-size: 12px;
  color: var(--el-text-color-secondary);
}
.pw-must {
  margin-bottom: 14px;
}
/* The shell is exactly the viewport, and the content column is the only
   thing that scrolls. It used to be the document: el-main asked for
   overflow:auto but nothing capped its height, so it grew with its content
   and the page scrolled instead — taking the navigation and the mail folder
   rail off the top of the screen with it, and breaking every position:sticky
   inside, since sticky resolves against a scroller that never scrolled. */
.shell {
  height: 100vh;
  overflow: hidden;
}
.side {
  background: #0f172a;
  color: #cbd5e1;
  /* A long menu on a short screen scrolls here rather than pushing the
     window taller. overflow-y auto, not scroll: no phantom scrollbar. */
  height: 100%;
  overflow: hidden;
  display: flex;
  flex-direction: column;
  transition: width .22s ease;
}
.pane-col {
  /* min-height:0 is what lets a flex child shrink below its content and
     hand the overflow to el-main. Without it the column stays as tall as
     the page and the scrollbar reappears on the window. */
  min-width: 0;
  min-height: 0;
}
.content {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  /* 给滚动条**永久留出**那条槽，即使这一屏不需要滚。
     
     auto 的滚动条是「内容长了才出现」，而它一出现就把可用宽度削掉十几像素，
     右边整块跟着往左跳一下。在邮箱页上最容易撞见：一个箱有几十封信（有
     滚动条），切到另一个只有七封（没有），列表的宽度就变了。
     
     **只在滚动条真的占宽度时有区别。** macOS 默认是覆盖式滚动条，宽度为
     零，这条属性什么也不改；系统设置里选了「始终显示滚动条」的人（用鼠标
     的人常这么设）才会看到那一跳。所以它是消掉一类偏移，不是消掉所有偏移。
     
     stable 而不是 overflow-y: scroll：后者会画出一条永远在那儿的灰槽，
     .side 那边的注释专门为此选了 auto。stable 只占位，不画。 */
  scrollbar-gutter: stable;
}
.side-brand {
  position: relative;
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 18px 38px 18px 14px;
  min-height: 64px;
  box-sizing: border-box;
}
.side-brand .mark {
  border: 1.5px solid #38bdf8;
  color: #38bdf8;
  font-weight: 700;
  font-size: 13px;
  padding: 2px 7px;
  border-radius: 5px;
  letter-spacing: 1px;
}
.side-brand .txt {
  min-width: 0;
  overflow: hidden;
  color: #e2e8f0;
  font-size: 13px;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.side-collapse-toggle {
  position: absolute;
  top: 17px;
  right: 7px;
  width: 26px;
  height: 30px;
  border: 1px solid #334155;
  border-radius: 7px;
  color: #94a3b8;
  background: #172033;
  font-size: 22px;
  line-height: 1;
  cursor: pointer;
  flex: 0 0 auto;
}
.side-collapse-toggle:hover,
.side-collapse-toggle:focus-visible { outline: none; color: #e2e8f0; border-color: #4b607d; background: #24344d; }
.module-short {
  display: none;
  width: 34px;
  height: 34px;
  border-radius: 9px;
  align-items: center;
  justify-content: center;
  color: currentColor;
  background: #1b2940;
  font-size: 14px;
  font-weight: 650;
  flex: 0 0 auto;
}
.module-short :deep(.el-icon) { font-size: 19px; }
.side-menu {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  background: transparent;
  border-right: none;
  --el-menu-text-color: #94a3b8;
  --el-menu-hover-bg-color: #1e293b;
  --el-menu-active-color: #38bdf8;
}
.side-menu [draggable="true"] { cursor: grab; user-select: none; }
.side-menu [draggable="true"]:active { cursor: grabbing; }
.side-footer {
  flex: 0 0 auto;
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 12px;
  border-top: 1px solid #243147;
  background: #10192b;
}
.side-footer :deep(.el-popover__reference-wrapper) { width: 100%; }
.account-card {
  width: 100%;
  min-height: 64px;
  padding: 9px 10px;
  border: 0;
  border-radius: 7px;
  display: grid;
  grid-template-columns: 44px minmax(0, 1fr);
  align-items: center;
  gap: 10px;
  color: #e2e8f0;
  background: transparent;
  text-align: left;
  cursor: pointer;
  transition: color .18s, background .18s;
}
.account-card:hover,
.account-card:focus-visible {
  outline: none;
  background: #26334a;
}
.account-card.is-active { background: #24344d; }
.account-card-avatar { background: #34445c; color: #dff5ff; font-weight: 700; }
.account-card-copy { min-width: 0; display: flex; flex-direction: column; gap: 3px; }
.account-card-copy strong,
.account-card-copy small { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.account-card-copy strong { color: #f1f5f9; font-size: 13px; font-weight: 650; }
.account-card-copy small { color: #7f8da3; font-size: 10px; }
.account-flyout .module-flyout-item { cursor: pointer; }
.account-flyout .module-flyout-item:active { cursor: pointer; }
.module-menu-trigger {
  width: 100%;
  height: 56px;
  padding: 0 20px;
  border: 0;
  background: transparent;
  color: #94a3b8;
  /* `font: inherit` alone made 基础数据 and 采购管理 the two odd items in the
     sidebar: it inherits from el-menu (16px), while every el-menu-item sizes
     itself from --el-menu-item-font-size (14px) applied to the item, not the
     container. Reading Element's own variable keeps the two kinds of row in
     step through a theme change instead of pinning a number here. */
  font: inherit;
  font-size: var(--el-menu-item-font-size, var(--el-font-size-base, 14px));
  text-align: left;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: space-between;
  transition: color 0.2s, background-color 0.2s;
}
.module-menu-trigger:hover,
.module-menu-trigger:focus-visible {
  outline: none;
  color: #e2e8f0;
  background: #1e293b;
}
.module-menu-trigger.is-active {
  color: #38bdf8;
  background: #172033;
}
.module-menu-arrow {
  font-size: 22px;
  line-height: 1;
  transition: transform 0.2s;
}
.module-menu-trigger:hover .module-menu-arrow,
.module-menu-trigger:focus-visible .module-menu-arrow {
  transform: translateX(3px);
}
@media (min-width: 1001px) {
  .side.side-collapsed .side-brand { padding: 13px 8px; justify-content: center; flex-direction: column; gap: 5px; }
  .side.side-collapsed .side-brand .mark { padding: 2px 5px; font-size: 11px; }
  .side.side-collapsed .side-brand .txt { display: none; }
  .side.side-collapsed .side-collapse-toggle { position: static; width: 34px; height: 24px; margin-left: 0; font-size: 18px; }
  .side.side-collapsed :deep(.el-menu-item),
  .side.side-collapsed .module-menu-trigger { width: 56px; height: 52px; margin: 2px 8px; padding: 0; justify-content: center; border-radius: 9px; }
  .side.side-collapsed :deep(.el-menu-item) { min-width: 56px; }
  .side.side-collapsed .module-short { display: inline-flex; }
  .side.side-collapsed .module-label,
  .side.side-collapsed .module-menu-arrow { display: none; }
  .side.side-collapsed .side-footer { padding: 10px 8px; align-items: center; }
  .side.side-collapsed .account-card { width: 56px; min-height: 56px; padding: 6px; display: flex; justify-content: center; }
  .side.side-collapsed .account-card-copy { display: none; }
  .side.side-collapsed .account-card-avatar { width: 40px !important; height: 40px !important; }
}
:global(.module-flyout-popper.el-popper) {
  padding: 8px;
  border: 1px solid #334155;
  border-radius: 10px;
  background: #172033;
  box-shadow: 0 14px 34px rgb(15 23 42 / 32%);
}
.module-flyout {
  display: flex;
  flex-direction: column;
  gap: 3px;
}
.module-flyout-title {
  padding: 8px 10px 10px;
  color: #94a3b8;
  font-size: 12px;
  font-weight: 600;
  border-bottom: 1px solid #334155;
  margin-bottom: 3px;
}
.module-flyout-item {
  min-height: 40px;
  padding: 0 10px;
  border: 0;
  border-radius: 7px;
  background: transparent;
  color: #cbd5e1;
  font: inherit;
  text-align: left;
  cursor: grab;
  display: flex;
  align-items: center;
  justify-content: space-between;
}
.module-flyout-item:active { cursor: grabbing; }
.module-flyout-item:hover,
.module-flyout-item:focus-visible {
  outline: none;
  color: #f8fafc;
  background: #26334a;
}
.module-flyout-item.is-active {
  color: #7dd3fc;
  background: #24344d;
  font-weight: 600;
}
.module-flyout-badge {
  color: #fbbf24;
  font-size: 11px;
}
.topbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  background: #fff;
  border-bottom: 1px solid #e5e7eb;
}
.topbar-right {
  display: flex;
  align-items: center;
  gap: 18px;
}
.topbar-left { display: flex; align-items: center; gap: 10px; }
.page-back { border: 1px solid #dbe2ea; border-radius: 8px; padding: 8px 13px; background: #fff; color: #334155; cursor: pointer; white-space: nowrap; }
.page-back:hover { color: #176b87; border-color: #8fc5d3; background: #f3fafc; }
.side { flex-shrink: 0; }
.navigation-toggle { display: none; border: 1px solid #dbe2ea; border-radius: 8px; padding: 8px 12px; background: white; color: #334155; cursor: pointer; white-space: nowrap; }
.topbar { justify-content: space-between; }
.content { background: #f3f6fa; }
.content--procurement,
.content--logistics {
  --el-color-primary: #4ac1ff;
  --el-color-primary-light-3: #7fd2ff;
  --el-color-primary-light-5: #a5e0ff;
  --el-color-primary-light-7: #c9edff;
  --el-color-primary-light-8: #ddf4ff;
  --el-color-primary-light-9: #eefaff;
  --el-color-success: #1fbf6c;
  --el-color-success-light-9: #eefbf4;
  --el-text-color-primary: #141817;
  --el-bg-color: #fff;
  background: #f5f7fb;
}
:is(.content--procurement, .content--logistics) :deep(.workspace-heading) {
  border-color: #d5edf7;
  background: linear-gradient(120deg, #eefaff 0%, #fff 62%, #effcf5 100%);
}
:is(.content--procurement, .content--logistics) :deep(.module-chip) {
  border-color: #9bdcff;
  color: #138fc9;
  background: #eefaff;
}
:is(.content--procurement, .content--logistics) :deep(.el-table) {
  --el-table-header-bg-color: #eef9fe;
  --el-table-header-text-color: #24323a;
  --el-table-row-hover-bg-color: #f0fbf6;
}
:is(.content--procurement, .content--logistics) :deep(.el-card) {
  border-color: #dfeaf0;
  border-radius: 12px;
  background: #fff;
  box-shadow: 0 10px 28px rgb(20 24 23 / 5%);
}
:is(.content--procurement, .content--logistics) :deep(.el-radio-button__inner) {
  border-color: #d8e8ef;
  color: #53636d;
}
:is(.content--procurement, .content--logistics) :deep(.el-radio-button__original-radio:checked + .el-radio-button__inner) {
  border-color: #4ac1ff;
  background: #4ac1ff;
  color: #141817;
  box-shadow: -1px 0 0 0 #4ac1ff;
}
:global(body.operations-theme) {
  --el-color-primary: #4ac1ff;
  --el-color-primary-light-3: #7fd2ff;
  --el-color-primary-light-5: #a5e0ff;
  --el-color-primary-light-7: #c9edff;
  --el-color-primary-light-8: #ddf4ff;
  --el-color-primary-light-9: #eefaff;
  --el-color-success: #1fbf6c;
  --el-color-success-light-9: #eefbf4;
  --el-text-color-primary: #141817;
}
:global(body.operations-theme .el-dialog),
:global(body.operations-theme .el-drawer) {
  border: 1px solid #dfeaf0;
  background: #fff;
  box-shadow: 0 18px 48px rgb(20 24 23 / 14%);
}
@media (max-width: 1000px) {
  .shell { position: relative; }
  .side { display: none; }
  .side.side-open { display: flex; position: absolute; top: 60px; bottom: 0; left: 0; height: calc(100% - 60px); z-index: 100; box-shadow: 8px 0 24px #0f172a26; }
  .navigation-toggle { display: block; margin-right: auto; }
  .content { padding: 16px; }
  .topbar { padding: 0 16px; gap: 12px; }
}

</style>
