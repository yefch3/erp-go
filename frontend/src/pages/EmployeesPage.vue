<template>
  <div class="business-workspace business-list">
    <BasicDataEmployeeNav />
    <el-card shadow="never" class="business-list-panel employee-card">
      <div class="business-list-toolbar filters">
        <div class="filter-toolbar">
          <div class="filter-fields">
            <el-input
              v-model="keyword"
              :aria-label="t('employees.searchPlaceholder')"
              :placeholder="t('employees.searchPlaceholder')"
              clearable
              @keyup.enter="reload"
              @clear="reload"
            />
            <el-select v-model="departmentId" :aria-label="t('employees.allDepartments')" :placeholder="t('employees.allDepartments')" clearable @change="reload">
              <el-option v-for="d in departments" :key="d.id" :value="d.id" :label="d.name" />
            </el-select>
            <el-select v-if="canReadRoles" v-model="roleId" :aria-label="t('employees.allRoles')" :placeholder="t('employees.allRoles')" clearable @change="reload">
              <el-option v-for="r in roles" :key="r.id" :value="r.id" :label="r.name" />
            </el-select>
          </div>
          <div class="filter-actions">
            <el-button :aria-expanded="moreFiltersOpen" aria-controls="employee-extra-filters" @click="moreFiltersOpen = !moreFiltersOpen">
              {{ t('employees.moreFilters') }}<span v-if="extraFilterCount" class="filter-count">({{ extraFilterCount }})</span>
              <span class="dropdown-arrow" aria-hidden="true">{{ moreFiltersOpen ? '▴' : '▾' }}</span>
            </el-button>
            <el-button @click="resetFilters">{{ t('employees.resetFilters') }}</el-button>
            <el-button type="primary" @click="reload">{{ t('common.query') }}</el-button>
          </div>
        </div>
        <div v-show="moreFiltersOpen" id="employee-extra-filters" class="extra-filters">
          <el-select v-model="managerId" :aria-label="t('employees.allManagers')" :placeholder="t('employees.allManagers')" clearable filterable @change="reload">
            <el-option v-for="e in employeeOptions" :key="e.id" :value="e.id" :label="e.name" />
          </el-select>
          <el-select v-model="employmentStatus" :aria-label="t('employees.employmentStatus')" :placeholder="t('employees.employmentStatus')" clearable @change="reload">
            <el-option value="ACTIVE" :label="t('employees.onDuty')" />
            <el-option value="INACTIVE" :label="t('employees.left')" />
          </el-select>
          <el-select v-model="accountStatus" :aria-label="t('employees.accountStatus')" :placeholder="t('employees.accountStatus')" clearable @change="reload">
            <el-option value="ACTIVE" :label="t('employees.activated')" />
            <el-option value="PENDING" :label="t('employees.awaitingActivation')" />
            <el-option value="NONE" :label="t('employees.accountUnopened')" />
          </el-select>
        </div>
      </div>
      <div class="list-actions">
        <span v-if="selected.length" class="selection-count">{{ t('employees.selectedEmployees', { n: selected.length }) }}</span>
        <el-button v-if="canWrite && invitable.length" @click="inviteSelected">{{ t('employees.inviteSelected', { n: invitable.length }) }}</el-button>
        <el-button v-if="canGrant && selected.length" @click="openBatchRoles">{{ t('employees.assignRolesBatch', { n: selected.length }) }}</el-button>
        <el-button v-if="canWrite" @click="importOpen = true">{{ t('employees.import') }}</el-button>
        <el-button v-if="canWrite" type="primary" @click="openCreate">{{ t('employees.create') }}</el-button>
      </div>

      <el-table
        ref="table"
        :data="employees" @sort-change="listSort.change"
        v-loading="loading"
        :row-key="(row: Employee) => row.id"
        class="business-list-table employee-table"
        stripe
        @selection-change="onSelect"
      >
        <!-- The selection serves two batch acts now: inviting (only rows an
             invitation could go to) and role assignment (anybody, for an
             administrator who may grant). Each batch action filters the
             selection down to the rows it can act on. -->
        <el-table-column
          v-if="canWrite || canGrant"
          type="selection"
          width="48"
          class-name="employee-selection-column"
          label-class-name="employee-selection-column"
          :selectable="(row: Employee) => canInvite(row) || canGrant"
        />
        <el-table-column sortable="custom" prop="name" :label="t('employees.employeeInfo')" min-width="240">
          <template #header><span class="employee-left-heading">{{ t('employees.employeeInfo') }}</span></template>
          <template #default="{ row }">
            <div class="employee-info">
              <el-button link type="primary" class="employee-name" @click="openDetails(row)">{{ row.name }}</el-button>
              <span v-if="row.email" class="sub employee-email">{{ row.email }}</span>
            </div>
          </template>
        </el-table-column>
        <el-table-column sortable="custom" prop="organization" :label="t('employees.organization')" min-width="180">
          <template #header><span class="employee-left-heading">{{ t('employees.organization') }}</span></template>
          <template #default="{ row }">
            <div class="cell-stack">
              <span>{{ row.departmentName || '—' }}</span>
              <span class="sub">{{ row.position || t('employees.noPosition') }}</span>
            </div>
          </template>
        </el-table-column>
        <el-table-column sortable="custom" prop="manager" :label="t('employees.manager')" min-width="130">
          <template #header><span class="employee-left-heading">{{ t('employees.manager') }}</span></template>
          <template #default="{ row }"><span class="sub manager-name">{{ row.managerName || '—' }}</span></template>
        </el-table-column>
        <el-table-column :label="t('employees.accountStatus')" min-width="148">
          <template #header><span class="employee-left-heading">{{ t('employees.accountStatus') }}</span></template>
          <template #default="{ row }">
            <div class="cell-stack activation-cell">
              <!-- 有登录名就是已激活：users 里的一行只在有人有权设了密码时才
                   存在（管理员开的、或本人点邀请链接设的）。从前只认
                   emailVerified，管理员手动开的账号会被标成「未邀请」，而那个人
                   明明登得进。 -->
              <el-tag v-if="row.username || row.emailVerified" type="success" size="small">
                {{ t('employees.activated') }}
              </el-tag>
              <el-tag v-else-if="Number(row.inviteExpiresAt)" type="warning" size="small">
                {{ t('employees.awaitingActivation') }}
              </el-tag>
              <el-tag v-else type="info" size="small">{{ t('employees.notInvited') }}</el-tag>
              <span v-if="row.username" class="sub">{{ t('employees.usernameValue', { username: row.username }) }}</span>
            </div>
          </template>
        </el-table-column>
        <el-table-column sortable="custom" prop="status" :label="t('employees.employmentStatus')" min-width="100" align="center">
          <template #default="{ row }">
            <el-tag :type="row.status === 'ACTIVE' ? 'success' : 'info'" size="small">
              {{ row.status === 'ACTIVE' ? t('employees.onDuty') : t('employees.left') }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column v-if="canWrite" :label="t('common.actions')" width="100" fixed="right" align="center">
          <template #default="{ row }">
            <div class="row-actions">
              <el-dropdown trigger="click" @command="(command: string) => handleRowCommand(command, row)">
                <el-button link type="primary">{{ t('employees.moreActions') }}<span class="dropdown-arrow" aria-hidden="true">▾</span></el-button>
                <template #dropdown>
                  <!-- Two labelled sections. 账号 acts on the login (who can
                       get in and how); 人事 acts on the employment fact. They
                       used to sit in one flat list, and 标记离职 next to
                       发送邀请 read as if both were account switches. -->
                  <el-dropdown-menu>
                    <el-dropdown-item command="edit">{{ t('common.edit') }}</el-dropdown-item>
                    <el-dropdown-item command="changes">{{ t('employees.changes') }}</el-dropdown-item>
                    <el-dropdown-item disabled class="menu-section" divided>{{ t('employees.sectionAccount') }}</el-dropdown-item>
                    <el-dropdown-item v-if="canGrant" command="roles">{{ t('employees.roles') }}</el-dropdown-item>
                    <el-dropdown-item v-if="canInvite(row)" command="invite">
                      {{ Number(row.inviteExpiresAt) ? t('employees.reinvite') : t('employees.invite') }}
                    </el-dropdown-item>
                    <!-- Reset over a mailed link for everyone with a proved
                         mailbox — no administrator ever sees the password.
                         The typed-password reset survives only for username
                         accounts, where a link has nowhere to go. -->
                    <el-dropdown-item v-if="row.username && row.emailVerified" command="resetLink">
                      {{ t('employees.sendResetLink') }}
                    </el-dropdown-item>
                    <el-dropdown-item v-else-if="row.username" command="resetPassword">
                      {{ t('employees.resetPassword') }}
                    </el-dropdown-item>
                    <el-dropdown-item v-else command="openAccount">
                      {{ t('employees.openAccount') }}
                    </el-dropdown-item>
                    <el-dropdown-item v-if="row.username" command="revoke">{{ t('employees.revokeSessions') }}</el-dropdown-item>
                    <el-dropdown-item disabled class="menu-section" divided>{{ t('employees.sectionEmployment') }}</el-dropdown-item>
                    <el-dropdown-item v-if="row.status === 'ACTIVE'" command="leave" class="danger-action">
                      {{ t('employees.markLeft') }}
                    </el-dropdown-item>
                    <el-dropdown-item v-else command="reinstate">{{ t('employees.reinstate') }}</el-dropdown-item>
                  </el-dropdown-menu>
                </template>
              </el-dropdown>
            </div>
          </template>
        </el-table-column>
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

    <ImportEmployeesDialog v-model:open="importOpen" @imported="reload" />


    <!-- What actually happened, per person. A batch of eighty is exactly the
         case where "已发送" as a single toast is useless: the useful answer is
         which three did not go and why. -->
    <el-dialog v-model="batchOpen" :title="t('employees.batchResult')" width="min(620px, calc(100vw - 24px))">
      <div class="summary">{{ t('employees.batchSummary', { sent: batchSent, failed: batchFailed.length }) }}</div>
      <el-table v-if="batchFailed.length" :data="batchFailedSort.rows(batchFailed)" @sort-change="batchFailedSort.change" max-height="360" size="small">
        <el-table-column sortable="custom" prop="name" :label="t('employees.name')" width="120" />
        <el-table-column sortable="custom" prop="email" :label="t('employees.email')" width="200" />
        <el-table-column sortable="custom" prop="reason" :label="t('employees.batchReason')" min-width="220" />
      </el-table>
      <template #footer>
        <el-button type="primary" @click="batchOpen = false">{{ t('common.close') }}</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="createOpen" :title="editing ? t('employees.edit') : t('employees.create')" width="min(720px, calc(100vw - 24px))">
      <el-form :model="form" label-width="96px" class="employee-form">
        <div class="grid employee-form-grid">
          <el-form-item :label="t('employees.code')" required>
            <el-input v-model="form.code" placeholder="E003" />
          </el-form-item>
          <el-form-item :label="t('employees.name')" required>
            <el-input v-model="form.name" />
          </el-form-item>
          <el-form-item :label="t('employees.englishName')">
            <el-input v-model="form.englishName" />
          </el-form-item>
          <el-form-item :label="t('employees.department')" required>
            <el-select v-model="form.departmentId" style="width: 100%">
              <el-option v-for="d in activeDepartments" :key="d.id" :value="d.id" :label="d.name" />
            </el-select>
          </el-form-item>
          <el-form-item :label="t('employees.position')">
            <el-input v-model="form.position" />
          </el-form-item>
          <el-form-item>
            <template #label>
              <span class="field-label">
                {{ t('employees.country') }}
                <el-tooltip :content="t('employees.countryHint')" placement="top">
                  <span class="field-help" tabindex="0">?</span>
                </el-tooltip>
              </span>
            </template>
            <!-- 名字是浏览器按读者的语言给的（lib/countries），存的只是两位码。 -->
            <el-select v-model="form.countryCode" clearable filterable style="width: 100%">
              <el-option v-for="c in countryOptions(locale)" :key="c.code" :value="c.code" :label="c.name" />
            </el-select>
          </el-form-item>
          <el-form-item>
            <template #label>
              <span class="field-label">
                {{ t('employees.manager') }}
                <el-tooltip :content="t('employees.managerHint')" placement="top">
                  <span class="field-help" tabindex="0">?</span>
                </el-tooltip>
              </span>
            </template>
            <el-select v-model="form.managerId" clearable filterable style="width: 100%"
                       :placeholder="t('employees.managerNone')">
              <el-option v-for="e in managerCandidates" :key="e.id" :value="e.id" :label="`${e.code} · ${e.name}`" />
            </el-select>
          </el-form-item>
          <el-form-item :label="t('employees.email')">
            <el-input v-model="form.email" />
          </el-form-item>
          <el-form-item :label="t('employees.phone')">
            <el-input v-model="form.phone" />
          </el-form-item>
          <el-form-item :label="t('employees.hireDate')">
            <el-date-picker v-model="form.hireDate" type="date" value-format="YYYY-MM-DD" style="width: 100%" />
          </el-form-item>
          <el-form-item v-if="editing" :label="t('employees.leaveDate')">
            <el-date-picker v-model="form.leaveDate" type="date" value-format="YYYY-MM-DD" clearable style="width: 100%" />
          </el-form-item>
          <el-form-item :label="t('employees.remark')" class="wide">
            <el-input v-model="form.remark" type="textarea" :rows="2" />
          </el-form-item>
        </div>
        <template v-if="!editing">
          <el-divider class="form-divider" />
          <div class="section-heading">
            <span class="section-title">{{ t('employees.accountSection') }}</span>
            <span class="section-hint">{{ t('employees.accountHint') }}</span>
          </div>
        </template>
        <div v-if="!editing" class="grid employee-form-grid account-grid">
          <el-form-item :label="t('employees.username')">
            <el-input v-model="form.username" autocomplete="off" />
          </el-form-item>
          <el-form-item :label="t('employees.initialPassword')" class="wide">
            <div class="pw-field">
              <el-input v-model="form.initialPassword" type="password" show-password autocomplete="new-password" />
              <!-- 规则摆在输入框底下，边打边对。context 是这个人身上攻击者
                   已经知道的那几样——密码里带着它们，是猜的人第一个会试的。 -->
              <PasswordRules
                :password="form.initialPassword"
                :context="[form.name, form.code, form.username, form.email]"
              />
            </div>
          </el-form-item>
        </div>
      </el-form>
      <template #footer>
        <el-button @click="createOpen = false">{{ t('common.cancel') }}</el-button>
        <el-button type="primary" :loading="saving" @click="save">{{ t('common.save') }}</el-button>
      </template>
    </el-dialog>

    <el-drawer v-model="changesOpen" :title="t('employees.changes')" :size="viewportWidth < 620 ? '100%' : '520px'">
      <el-timeline>
        <el-timeline-item v-for="item in changes" :key="item.id" :timestamp="formatTime(item.createdAt)">
          {{ item.action }} · {{ t('employees.operator') }} #{{ item.operatorId }}
          <el-collapse class="change-values">
            <el-collapse-item :title="t('departments.changeValues')">
              <div>{{ t('departments.before') }}</div><pre>{{ prettyJSON(item.beforeJson) }}</pre>
              <div>{{ t('departments.after') }}</div><pre>{{ prettyJSON(item.afterJson) }}</pre>
            </el-collapse-item>
          </el-collapse>
        </el-timeline-item>
      </el-timeline>
      <el-empty v-if="!changes.length" :description="t('employees.noChanges')" />
    </el-drawer>

    <el-dialog v-model="rolesOpen" :title="t('employees.assignRoles')" width="min(440px, calc(100vw - 24px))">
      <p class="target">{{ current?.name }}</p>
      <el-checkbox-group v-model="selectedRoles" class="role-list">
        <el-checkbox v-for="r in roles" :key="r.id" :value="r.id" :label="`${r.name}（${r.code}）`" />
      </el-checkbox-group>
      <template #footer>
        <el-button @click="rolesOpen = false">{{ t('common.cancel') }}</el-button>
        <el-button type="primary" :loading="saving" @click="saveRoles">{{ t('common.save') }}</el-button>
      </template>
    </el-dialog>

    <!-- Invitation with the roles decided up front. Assigning after
         activation gave every new employee a stretch of owning an account
         that could do nothing; choosing here closes that window — the mail
         can be opened seconds after it is sent. Optional on purpose: a
         re-invite must be possible without touching roles at all. -->
    <el-dialog v-model="inviteOpen" :title="inviteTitle" width="min(480px, calc(100vw - 24px))">
      <p class="target">{{ inviteText }}</p>
      <template v-if="canGrant && roles.length">
        <el-divider />
        <p class="sub">{{ t('employees.inviteRolesHint') }}</p>
        <el-checkbox-group v-model="inviteRoleIds" class="role-list">
          <el-checkbox v-for="r in roles" :key="r.id" :value="r.id" :label="`${r.name}（${r.code}）`" />
        </el-checkbox-group>
      </template>
      <template #footer>
        <el-button @click="inviteOpen = false">{{ t('common.cancel') }}</el-button>
        <el-button type="primary" :loading="invitingNow" @click="confirmInvite">
          {{ t('employees.sendInvite') }}
        </el-button>
      </template>
    </el-dialog>

    <!-- Roles for a whole selection at once. Append is the default and the
         common case (a hiring wave shares one岗位); replace is for cleanups
         and says exactly what it does. -->
    <el-dialog
      v-model="batchRolesOpen"
      :title="t('employees.assignRolesBatch', { n: selected.length })"
      width="min(480px, calc(100vw - 24px))"
    >
      <el-radio-group v-model="batchRolesMode" class="batch-mode">
        <el-radio value="append">{{ t('employees.rolesAppend') }}</el-radio>
        <el-radio value="replace">{{ t('employees.rolesReplace') }}</el-radio>
      </el-radio-group>
      <el-checkbox-group v-model="batchRoleIds" class="role-list">
        <el-checkbox v-for="r in roles" :key="r.id" :value="r.id" :label="`${r.name}（${r.code}）`" />
      </el-checkbox-group>
      <template #footer>
        <el-button @click="batchRolesOpen = false">{{ t('common.cancel') }}</el-button>
        <el-button type="primary" :loading="saving" @click="saveBatchRoles">{{ t('common.save') }}</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="passwordOpen" :title="passwordTitle" width="min(420px, calc(100vw - 24px))">
      <p class="target">{{ current?.name }}</p>
      <el-form label-width="100px">
        <el-form-item v-if="accountMode" :label="t('employees.username')">
          <el-input v-model="accountForm.username" autocomplete="off" />
        </el-form-item>
        <el-form-item :label="t('employees.newPassword')">
          <div class="pw-field">
            <el-input v-model="accountForm.password" type="password" show-password autocomplete="new-password" />
            <PasswordRules
              :password="accountForm.password"
              :context="[current?.name, current?.code, accountForm.username, current?.email]"
            />
          </div>
        </el-form-item>
      </el-form>
      <!-- Because this password was typed by you, not chosen by them: it
           opens exactly one door — the change-password form at first login. -->
      <p class="sub">{{ t('employees.typedPasswordHint') }}</p>
      <template #footer>
        <el-button @click="passwordOpen = false">{{ t('common.cancel') }}</el-button>
        <el-button type="primary" :loading="saving" @click="savePassword">{{ t('common.save') }}</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { useTableSort } from '../lib/tableSort'
import { computed, onMounted, onUnmounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox, type TableInstance } from 'element-plus'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import { del, get, post, put, quietErrors } from '../api'
import { useAuthStore } from '../stores/auth'
import ImportEmployeesDialog from '../components/ImportEmployeesDialog.vue'
import BasicDataEmployeeNav from '../components/BasicDataEmployeeNav.vue'
import { createEmployeeBody, updateEmployeeBody, validateEmployeeForm } from '../lib/iamForms'
import PasswordRules from '../components/PasswordRules.vue'
import { countryOptions } from '../lib/countries'
import { batchRolesVerdict, singleRolesVerdict } from '../lib/roleAssignment'

const listSort = useTableSort(() => { page.value = 1; void load() })
const batchFailedSort = useTableSort()

interface Department { id: string; name: string; status: string }
interface Role { id: string; code: string; name: string }
interface Change { id: string; action: string; operatorId: string; createdAt: string; beforeJson: string; afterJson: string }
interface Employee {
  id: string
  code: string
  name: string
  departmentId: string
  departmentName: string
  position: string
  email: string
  phone: string
  status: string
  username: string
  roleIds: string[]
  managerId: string
  managerName: string
  emailVerified: boolean
  // Unix seconds, as a string: int64 over JSON. 0 or absent means no
  // invitation is outstanding.
  inviteExpiresAt: string
  englishName: string
  hireDate: string
  leaveDate: string
  remark: string
  countryCode: string
  version: number
}

const EMPTY_FORM = {
  code: '', name: '', departmentId: '', position: '', email: '', phone: '',
  username: '', initialPassword: '', managerId: '',
  englishName: '', hireDate: '', leaveDate: '', remark: '', countryCode: '', version: 0, id: '',
}

const { t, locale } = useI18n()
const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const canWrite = auth.can('iam:employee:write')
const canGrant = auth.can('iam:role:write')
const canReadRoles = auth.can('iam:role:read')

const employees = ref<Employee[]>([])
const departments = ref<Department[]>([])
const roles = ref<Role[]>([])
const selectedRoles = ref<string[]>([])
const current = ref<Employee | null>(null)
const total = ref(0)
const page = ref(Math.max(1, Number(route.query.page) || 1))
const pageSize = 100
const keyword = ref(String(route.query.keyword ?? ''))
const departmentId = ref(String(route.query.department_id ?? ''))
const managerId = ref(String(route.query.manager_id ?? ''))
const roleId = ref(String(route.query.role_id ?? ''))
const employmentStatus = ref(String(route.query.employment_status ?? ''))
const accountStatus = ref(String(route.query.account_status ?? ''))
const moreFiltersOpen = ref(false)
const extraFilterCount = computed(() => [managerId.value, employmentStatus.value, accountStatus.value].filter(Boolean).length)
const loading = ref(false)
const saving = ref(false)
// Which row's invitation is in flight, not a plain boolean: the spinner
// belongs on the button that was clicked, and a shared flag would spin all of
// them.
const inviting = ref('')
const createOpen = ref(false)
const editing = ref(false)
const changesOpen = ref(false)
const changes = ref<Change[]>([])
const importOpen = ref(false)
const table = ref<TableInstance>()
const selected = ref<Employee[]>([])
const batchOpen = ref(false)
const batchSent = ref(0)
const batchFailed = ref<{ name: string; email: string; reason: string }[]>([])
const viewportWidth = ref(window.innerWidth)

// Who an invitation could actually reach: still employed, and not already in.
// Used both for the row button and for which rows may be ticked, so the two
// can never disagree about who is invitable.
function canInvite(row: Employee): boolean {
  return !row.emailVerified && row.status === 'ACTIVE'
}
const invitable = computed(() => selected.value.filter(canInvite))

function onSelect(rows: Employee[]) {
  selected.value = rows
}
const rolesOpen = ref(false)
const passwordOpen = ref(false)
const accountMode = ref(false)
const form = reactive({ ...EMPTY_FORM })
const accountForm = reactive({ username: '', password: '' })
const passwordTitle = computed(() =>
  accountMode.value ? t('employees.openAccount') : t('employees.resetPassword'),
)
const employeeOptions = ref<Employee[]>([])
const activeDepartments = computed(() => departments.value.filter((d) => d.status === 'ACTIVE'))
const managerCandidates = computed(() => employeeOptions.value.filter((e) => e.status === 'ACTIVE' && e.id !== form.id))

let listGeneration = 0
async function load() {
  const generation = ++listGeneration

  loading.value = true
  try {
    // 将筛选和页码写入地址，刷新或分享当前页面时仍保持同一组结果。
    const query = Object.fromEntries(Object.entries({
      page: page.value > 1 ? String(page.value) : '', keyword: keyword.value,
      department_id: departmentId.value, manager_id: managerId.value, role_id: roleId.value,
      employment_status: employmentStatus.value, account_status: accountStatus.value,
    }).filter(([, value]) => value))
    router.replace({ query })
    const data = await get<{ employees: Employee[]; meta: { total: string } }>('/employees', {
      ...listSort.params(), page: page.value, page_size: pageSize, keyword: keyword.value, department_id: departmentId.value,
      manager_id: managerId.value, role_id: roleId.value,
      employment_status: employmentStatus.value, account_status: accountStatus.value,
    })
    if (generation !== listGeneration) return;
    employees.value = data.employees ?? []
    total.value = Number(data.meta.total)
  } finally {
    if (generation === listGeneration) loading.value = false
  }
}

function reload() {
  page.value = 1
  load()
}

function resetFilters() {
  keyword.value = ''
  departmentId.value = ''
  managerId.value = ''
  roleId.value = ''
  employmentStatus.value = ''
  accountStatus.value = ''
  reload()
}

function handleRowCommand(command: string, row: Employee) {
  switch (command) {
    case 'edit': void openEdit(row); break
    case 'changes': void openChanges(row); break
    case 'roles': void openRoles(row); break
    case 'invite': void invite(row); break
    case 'openAccount': openAccount(row); break
    case 'resetPassword': openReset(row); break
    case 'resetLink': void sendResetLink(row); break
    case 'revoke': void revokeSessions(row); break
    case 'leave': void deactivate(row); break
    case 'reinstate': void reinstate(row); break
  }
}

// 员工详情是一个**独立的页面**，不是列表上滑出来的抽屉。
//
// 抽屉的毛病和邮件页当初换掉抽屉时是同一批：没有自己的地址，所以刷新不了、
// 后退键没用、发不了链接给同事，而且四个标签页的内容只能挤在更窄的一列里看。
// 详情页还多一样抽屉给不了的——上级和下属点得进去，抽屉里开不出第二个抽屉。
function openDetails(row: Employee) {
  router.push(`/basic/employees/${row.id}`)
}

function updateViewportWidth() {
  viewportWidth.value = window.innerWidth
}

function openCreate() {
  editing.value = false
  Object.assign(form, EMPTY_FORM)
  createOpen.value = true
}

// 编辑前重新读取详情，确保版本号和直属上级等字段不是列表中的旧数据。
async function openEdit(row: Employee) {
  const data = await get<{ employee: Employee }>(`/employees/${row.id}`)
  const employee = data.employee
  editing.value = true
  Object.assign(form, {
    ...EMPTY_FORM, ...employee,
    departmentId: employee.departmentId || '', managerId: employee.managerId || '',
  })
  createOpen.value = true
}

async function save() {
  const validationError = validateEmployeeForm(form, editing.value)
  if (validationError) {
    // 密码那几条的文案挂在 passwordPolicy 底下：每个设密码的页面都在用它们
    // （激活、忘记密码、顶栏改密码、我的资料），不该只属于员工页。
    ElMessage.warning(t(
      validationError.startsWith('password_')
        ? `passwordPolicy.${validationError}`
        : `employees.${validationError}`,
    ))
    return
  }
  saving.value = true
  try {
    if (editing.value) {
      await put(`/employees/${form.id}`, updateEmployeeBody(form))
    } else {
      await post('/employees', createEmployeeBody(form))
    }
    ElMessage.success(t(editing.value ? 'employees.updated' : 'employees.created'))
    createOpen.value = false
    load()
  } finally {
    saving.value = false
  }
}

async function openChanges(row: Employee) {
  const data = await get<{ changes: Change[] }>(`/employees/${row.id}/changes`)
  changes.value = data.changes ?? []
  changesOpen.value = true
}
function formatTime(value: string) { return value ? new Date(value).toLocaleString() : '' }
function prettyJSON(value: string) { try { return JSON.stringify(JSON.parse(value || '{}'), null, 2) } catch { return value } }

async function openRoles(row: Employee) {
  current.value = row
  const data = await get<{ employee: Employee }>(`/employees/${row.id}`)
  selectedRoles.value = data.employee.roleIds ?? []
  rolesOpen.value = true
}

async function saveRoles() {
  // 全取消偶尔是有意的（离职前收权），所以是问一句，不是拦死。
  if (singleRolesVerdict(selectedRoles.value) === 'confirmClear') {
    await ElMessageBox.confirm(
      t('employees.rolesClearConfirm', { name: current.value?.name ?? '' }),
      t('employees.confirmTitle'),
      { type: 'warning' },
    )
  }
  saving.value = true
  try {
    await post(`/employees/${current.value?.id}/roles`, { roleIds: selectedRoles.value })
    ElMessage.success(t('employees.rolesSaved'))
    rolesOpen.value = false
    load()
  } finally {
    saving.value = false
  }
}

function openAccount(row: Employee) {
  current.value = row
  accountMode.value = true
  accountForm.username = ''
  accountForm.password = ''
  passwordOpen.value = true
}

function openReset(row: Employee) {
  current.value = row
  accountMode.value = false
  accountForm.username = row.username
  accountForm.password = ''
  passwordOpen.value = true
}

async function savePassword() {
  if (!accountForm.password || (accountMode.value && !accountForm.username)) {
    ElMessage.warning(t('employees.accountIncomplete'))
    return
  }
  saving.value = true
  try {
    if (accountMode.value) {
      await post(`/employees/${current.value?.id}/account`, {
        username: accountForm.username, initialPassword: accountForm.password,
      })
      ElMessage.success(t('employees.accountOpened'))
    } else {
      await post(`/employees/${current.value?.id}/password`, { newPassword: accountForm.password })
      ElMessage.success(t('employees.passwordReset'))
    }
    passwordOpen.value = false
    load()
  } finally {
    saving.value = false
  }
}

// Sending the invitation, single or batch, goes through one dialog: it
// states what is about to be sent (mail leaves this administrator's own
// address — an action with a visible outside, not a form save) and lets the
// roles be chosen in the same breath, so the account never exists in the
// usable-but-powerless state.
const inviteOpen = ref(false)
const inviteTargets = ref<Employee[]>([])
const inviteRoleIds = ref<string[]>([])
const invitingNow = ref(false)

const inviteTitle = computed(() => {
  const targets = inviteTargets.value
  if (targets.length > 1) return t('employees.inviteSelected', { n: targets.length })
  const again = Number(targets[0]?.inviteExpiresAt) > 0
  return t(again ? 'employees.reinvite' : 'employees.invite')
})
const inviteText = computed(() => {
  const targets = inviteTargets.value
  if (targets.length > 1) return t('employees.confirmInviteMany', { n: targets.length })
  const one = targets[0]
  if (!one) return ''
  const again = Number(one.inviteExpiresAt) > 0
  return t(again ? 'employees.confirmReinvite' : 'employees.confirmInvite', {
    name: one.name, email: one.email,
  })
})

function invite(row: Employee) {
  inviteTargets.value = [row]
  inviteRoleIds.value = []
  inviteOpen.value = true
}

function inviteSelected() {
  inviteTargets.value = invitable.value
  inviteRoleIds.value = []
  inviteOpen.value = true
}

async function confirmInvite() {
  const targets = inviteTargets.value
  if (!targets.length) return
  invitingNow.value = true
  try {
    // Roles first: the mail can be opened seconds after it is sent, and the
    // point of choosing roles here is that activation lands on a working
    // account. Left empty, roles are not touched — a re-invite is about the
    // link, not the key ring.
    if (canGrant && inviteRoleIds.value.length) {
      for (const e of targets) {
        await post(`/employees/${e.id}/roles`, { roleIds: inviteRoleIds.value })
      }
    }
    if (targets.length === 1) {
      inviting.value = targets[0].id
      await post(`/employees/${targets[0].id}/invite`, {})
      ElMessage.success(t('employees.invited', { email: targets[0].email }))
    } else {
      const d = await post<{
        sent: number
        results: { name: string; email: string; sent: boolean; reason: string }[]
      }>('/employees/invite-batch', { employeeIds: targets.map((e) => e.id) })
      batchSent.value = Number(d.sent ?? 0)
      batchFailed.value = (d.results ?? []).filter((r) => !r.sent)
      // The dialog opens either way. "全部发送成功" is worth seeing after
      // eighty sends, and it is the only confirmation that the count was
      // what was meant.
      batchOpen.value = true
      table.value?.clearSelection()
    }
    inviteOpen.value = false
    load()
  } finally {
    inviting.value = ''
    invitingNow.value = false
  }
}

// Roles for the whole selection. Append unions with what each person already
// holds; replace sets exactly the chosen set. Per-row requests, quiet, with
// one report at the end — half the reasons one row fails are about that row.
const batchRolesOpen = ref(false)
const batchRolesMode = ref<'append' | 'replace'>('append')
const batchRoleIds = ref<string[]>([])

function openBatchRoles() {
  batchRolesMode.value = 'append'
  batchRoleIds.value = []
  batchRolesOpen.value = true
}

async function saveBatchRoles() {
  const targets = selected.value
  if (!targets.length) return
  // 2026-09-18：替换模式、一个角色没勾、点了保存——四个销售的角色被清空。
  // 规矩在 lib/roleAssignment：没勾不许存；替换会拿掉原有的，先确认。
  const verdict = batchRolesVerdict(batchRolesMode.value, batchRoleIds.value)
  if (verdict === 'pickOne') {
    ElMessage.warning(t('employees.rolesPickOne'))
    return
  }
  if (verdict === 'confirmReplace') {
    await ElMessageBox.confirm(
      t('employees.rolesReplaceConfirm', { n: targets.length }),
      t('employees.confirmTitle'),
      { type: 'warning' },
    )
  }
  saving.value = true
  try {
    let failed = 0
    for (const e of targets) {
      try {
        let ids = batchRoleIds.value
        if (batchRolesMode.value === 'append') {
          // The list rows do not carry roleIds — only the detail endpoint
          // does — and a union against that empty list would quietly turn
          // append into replace, stripping whatever the person already
          // held. Read the truth per person before writing.
          const d = await get<{ employee: { roleIds: string[] } }>(`/employees/${e.id}`, undefined, quietErrors)
          ids = Array.from(new Set([...(d.employee.roleIds ?? []), ...batchRoleIds.value]))
        }
        await post(`/employees/${e.id}/roles`, { roleIds: ids }, quietErrors)
      } catch {
        failed++
      }
    }
    batchRolesOpen.value = false
    if (failed) {
      ElMessage.warning(t('employees.rolesAssignPartial', { ok: targets.length - failed, fail: failed }))
    } else {
      ElMessage.success(t('employees.rolesAssigned', { n: targets.length }))
    }
    table.value?.clearSelection()
    load()
  } finally {
    saving.value = false
  }
}

async function deactivate(row: Employee) {
  await ElMessageBox.confirm(t('employees.confirmLeave', { name: row.name }), t('employees.confirmTitle'))
  await del(`/employees/${row.id}`)
  ElMessage.success(t('employees.markedLeft'))
  load()
}

// Confirmed, because it is not undoable and it interrupts somebody: whoever
// is holding that session is thrown back to the login page mid-task.
// The administrator's 忘记密码-on-your-behalf: mails a one-time link, so no
// administrator ever holds a password that is not their own. Confirmed first
// because it puts a mail in somebody's inbox from this operator's address.
async function sendResetLink(row: Employee) {
  await ElMessageBox.confirm(
    t('employees.confirmResetLink', { name: row.name, email: row.email }),
    t('employees.sendResetLink'),
  )
  await post(`/employees/${row.id}/reset-link`, {})
  ElMessage.success(t('employees.resetLinkSent', { email: row.email }))
}

async function revokeSessions(row: Employee) {
  await ElMessageBox.confirm(
    t('employees.confirmRevoke', { name: row.name }),
    t('employees.revokeSessions'),
  )
  await post(`/employees/${row.id}/revoke-sessions`)
  ElMessage.success(t('employees.sessionsRevoked', { name: row.name }))
}

async function reinstate(row: Employee) {
  await post(`/employees/${row.id}/activate`)
  ElMessage.success(t('employees.reinstated'))
  load()
}

onMounted(async () => {
  window.addEventListener('resize', updateViewportWidth)
  load()
  departments.value = (await get<{ departments: Department[] }>('/departments')).departments ?? []
  employeeOptions.value = (await get<{ employees: Employee[] }>('/employees', { page: 1, page_size: 200 })).employees ?? []
  if (canReadRoles) {
    roles.value = (await get<{ roles: Role[] }>('/roles')).roles ?? []
  }
  // 从详情页按「编辑」过来的。表单只有这一份，详情页不再摆一份同样的——
  // 一个表单两处维护，迟早只有一处会被改对。地址里带着 ?edit=，
  // 所以这个跳转本身也是可分享、可后退的。
  const wantEdit = String(route.query.edit ?? '')
  if (wantEdit) {
    const row = employees.value.find((r) => r.id === wantEdit)
    if (row) {
      await openEdit(row)
    } else {
      // 列表这一页里没有他（在第 3 页、或者被筛掉了）。直接按 id 取一次，
      // 不然从详情页点编辑会静默地什么都不发生。
      try {
        const d = await get<{ employee: Employee }>(`/employees/${wantEdit}`)
        await openEdit(d.employee)
      } catch {
        ElMessage.warning(t('employees.notFound'))
      }
    }
    // 用过就从地址里去掉，否则刷新一次又弹一遍。
    router.replace({ path: '/basic/employees' })
  }
})
onUnmounted(() => window.removeEventListener('resize', updateViewportWidth))
</script>

<style scoped>
/* 输入框和它底下那份规则清单是一件事，竖着摞。 */
.pw-field {
  width: 100%;
}
.change-values pre { white-space: pre-wrap; word-break: break-all; font-size: 12px; }
.breadcrumb {
  margin-bottom: 12px;
  font-size: 13px;
}
.page-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 16px;
}
.page-head h2 {
  font-size: 22px;
  font-weight: 600;
  margin: 0;
}
.employee-card {
  overflow: hidden;
}
.employee-card :deep(.el-card__body) {
  padding: 0;
}
.filters {
  display: grid;
  gap: 8px;
  padding: 10px 14px;
  border-bottom: 1px solid var(--el-border-color-lighter);
}
.filter-toolbar {
  display: flex;
  align-items: center;
  gap: 8px;
}
.filter-fields {
  min-width: 0;
  flex: 1;
  display: grid;
  grid-template-columns: minmax(180px, 1.5fr) repeat(2, minmax(110px, 1fr));
  gap: 8px;
}
.extra-filters {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 8px;
  padding: 8px;
  background: #f8fafc;
  border-radius: 6px;
}
.filter-fields :deep(.el-select),
.filter-fields :deep(.el-input),
.extra-filters :deep(.el-select) {
  width: 100%;
}
.filter-actions {
  display: flex;
  flex: none;
  flex-wrap: wrap;
  gap: 8px;
}
.filter-actions :deep(.el-button + .el-button) { margin-left: 0; }
.filter-count { margin-inline-start: 3px; color: var(--el-color-primary); }
.selection-count { margin-inline-end: auto; font-size: 13px; color: var(--el-text-color-secondary); }
.employee-table {
  width: calc(100% - 40px);
  margin: 16px 20px 0;
}
.employee-table :deep(th.el-table__cell) {
  background: #f8fafc;
  color: #64748b;
  font-weight: 600;
}
.employee-table :deep(.el-table__row td.el-table__cell) {
  padding: 15px 0;
}
.pager {
  padding: 16px 20px 18px;
  justify-content: flex-end;
}
.grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  column-gap: 12px;
}
.employee-form-grid {
  align-items: start;
  column-gap: 28px;
}
.employee-form-grid :deep(.el-form-item) {
  margin-bottom: 18px;
}
.employee-form-grid :deep(.el-form-item__label) {
  padding-right: 12px;
}
.field-label {
  display: inline-flex;
  align-items: center;
  gap: 5px;
}
.field-help {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 16px;
  height: 16px;
  border: 1px solid var(--el-border-color);
  border-radius: 50%;
  color: var(--el-text-color-secondary);
  font-size: 11px;
  line-height: 1;
  cursor: help;
}
.form-divider {
  margin: 6px 0 14px;
}
.section-heading {
  display: flex;
  align-items: baseline;
  gap: 10px;
  margin: 0 0 14px;
  padding-left: 4px;
}
.section-title {
  color: var(--el-text-color-primary);
  font-weight: 600;
}
.section-hint {
  color: var(--el-text-color-secondary);
  font-size: 12px;
}
.account-grid :deep(.el-form-item) {
  margin-bottom: 4px;
}
.sub {
  color: var(--el-text-color-secondary);
  font-size: 12px;
}
.cell-stack {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 2px;
  line-height: 1.4;
}
.employee-info {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  text-align: left;
  gap: 5px;
}
.employee-left-heading { display: block; text-align: left; }
.manager-name { display: block; text-align: left; margin-inline-end: 14px; }
.employee-table :deep(.employee-selection-column > .cell) {
  display: flex;
  justify-content: center;
}
.employee-email { overflow-wrap: anywhere; }
.employee-name {
  padding: 0;
  height: auto;
  font-weight: 600;
}
.activation-cell {
  gap: 6px;
}
.row-actions {
  display: flex;
  align-items: center;
  justify-content: center;
}
.dropdown-arrow {
  margin-left: 3px;
  font-size: 14px;
}
:global(.menu-section.el-dropdown-menu__item.is-disabled) {
  font-size: 12px;
  color: var(--el-text-color-secondary);
  cursor: default;
  padding-top: 2px;
  padding-bottom: 2px;
}
:global(.danger-action) {
  color: var(--el-color-danger) !important;
}
.head-actions {
  display: flex;
  gap: 10px;
}
.summary {
  margin-bottom: 12px;
  font-size: 13px;
  color: var(--el-text-color-regular);
}
.hint {
  margin-left: 8px;
  font-weight: 400;
  font-size: 12px;
  color: var(--el-text-color-secondary);
}
.batch-mode {
  margin-bottom: 12px;
}
.target {
  margin: 0 0 12px;
  color: var(--el-text-color-regular);
}
.role-list {
  display: flex;
  flex-direction: column;
  gap: 6px;
}
@media (max-width: 900px) {
  .page-head {
    align-items: flex-start;
    gap: 12px;
  }
  .head-actions {
    flex-wrap: wrap;
    justify-content: flex-end;
  }
  .filter-toolbar {
    align-items: stretch;
    flex-direction: column;
  }
  .filter-fields {
    grid-template-columns: repeat(2, minmax(140px, 1fr));
  }
  .filter-actions {
    justify-content: flex-end;
  }
  .employee-table {
    width: calc(100% - 24px);
    margin: 12px 12px 0;
  }
  .pager {
    padding: 14px 12px 16px;
  }
}
@media (max-width: 620px) {
  .page-head {
    flex-direction: column;
  }
  .head-actions {
    width: 100%;
    justify-content: flex-start;
  }
  .filters {
    padding: 14px 12px;
  }
  .filter-fields, .extra-filters {
    grid-template-columns: minmax(0, 1fr);
  }
  .filter-actions > :deep(.el-button) {
    flex: 1;
  }
  .grid {
    grid-template-columns: 1fr;
  }
  .employee-form-grid {
    column-gap: 0;
  }
  .section-heading {
    align-items: flex-start;
    flex-direction: column;
    gap: 4px;
  }
}
.list-actions{display:flex;align-items:center;justify-content:flex-end;flex-wrap:wrap;gap:8px;padding:8px 14px 0}.list-actions :deep(.el-button+.el-button){margin-left:0}.employee-table{width:calc(100% - 28px);margin:10px 14px 0}.employee-table :deep(th.el-table__cell){height:36px;padding:4px 0;font-size:12px}.employee-table :deep(.el-table__row td.el-table__cell){padding:6px 0;font-size:12px}.employee-table :deep(.cell-stack){gap:1px}.employee-table :deep(.sub){font-size:11px}.pager{padding:8px 14px 10px}
@media(max-width:620px){.list-actions{justify-content:stretch}.list-actions :deep(.el-button){flex:1}}
</style>
