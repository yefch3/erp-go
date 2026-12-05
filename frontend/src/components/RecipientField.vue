<template>
  <div class="recip-field" @keydown.capture="onRecipientKeydown">
    <!-- 输入框和它那几颗按钮**排在同一行**。
         从前按钮另起一行（「从通讯录选择 · 已选 N 人 · 清空」），三个收件
         人格子就是三条这样的行，写信框上半截被它们撑得要往下拉才看得见
         正文。竖着排的东西横着排得下：输入框会收缩，按钮定宽，窗子窄到
         挤不下时再折行（flex-wrap），也就回到从前那个样子。

         「已选 N 人」和「清空」只在真选了人时出现：0 个人的时候那两样
         什么都没说。 -->
    <div class="bar">
    <!-- One field, three ways in: type an address nobody has recorded, type a
         prefix and pick a suggestion, or open the address book and tick.
         Gmail's To field works this way and people expect it to. -->
    <el-select
      ref="picker"
      v-model="picked"
      multiple
      filterable
      remote
      :allow-create="allowCustomAddress"
      :default-first-option="allowCustomAddress"
      :debounce="0"
      :reserve-keyword="false"
      :remote-method="search"
      :loading="searching"
      :placeholder="t('recipients.placeholder')"
      :aria-label="label"
      :fit-input-width="true"
      popper-class="recipient-suggestion-popper"
      class="picker"
      @change="onChange"
      @visible-change="onPickerVisibility"
    >
      <el-option
        v-for="c in availableSuggestions"
        :key="c.email"
        :label="c.email"
        :value="c.email"
        class="recipient-option"
      >
        <div class="opt" :title="c.email">
          <span v-if="c.name && c.name !== c.email" class="opt-name">{{ c.name }}</span>
          <span class="opt-mail">{{ c.email }}</span>
          <span v-if="c.customerName" class="opt-company">{{ c.customerName }}</span>
          <span v-else-if="c.lastContactAt" class="opt-company">{{ t('recipients.mailHistory') }}</span>
        </div>
      </el-option>
      <template #empty>
        <div class="empty" role="status">
          {{ t(searching ? 'recipients.searching' : searchFailed ? 'recipients.searchFailed' : keyword ? 'recipients.noSuggestions' : 'recipients.typeToSearch') }}
        </div>
      </template>
    </el-select>

      <el-button size="small" class="book" @click="bookOpen = true">
        {{ t('recipients.fromBook') }}
      </el-button>
      <!-- 一个人的时候不数：那一颗令牌就在旁边摆着，「已选 1 人」一个字
           都没多说，却占着这一行的宽。 -->
      <span v-if="modelValue.length > 1" class="count">
        {{ t('emails.selectedCount', { n: modelValue.length }) }}
      </span>
      <span v-if="unknownCount > 0" class="warn">
        {{ t('recipients.unknownWarning', { n: unknownCount }) }}
      </span>
      <el-button v-if="modelValue.length" size="small" link @click="clearAll">
        {{ t('emails.clearSelection') }}
      </el-button>
      <!-- 写信框把「抄送」「密送」两颗开关放在这里（只有收件人那一格用得上）：
           它们和收件人是同一件事的三面，挤在同一行才不多占一行。 -->
      <slot name="extra" />
    </div>

    <el-dialog v-model="bookOpen" :title="t('recipients.book')" width="760px" append-to-body>
      <!-- Countries first, because "everyone in Brazil" is a different act
           from "find Klaus" and the two should not be typed into the same box.
           Each chip says how many people it stands for, not how many
           companies: twelve companies with nineteen contacts between them is a
           nineteen-message send, and the number somebody reads is the number
           they should be held to.

           A chip filters the table rather than adding straight to the field.
           It used to add nineteen people on one click and announce it in a
           toast, which meant the only way to find out who they were was to
           read nineteen tokens afterwards — and by then it had happened.
           Now the country's people appear in the list below, already ticked,
           and nothing is committed until 添加所选. Seeing the names before
           agreeing to write to them is the whole point. -->
      <div v-if="countries.length" class="country-strip">
        <div class="strip-head">
          <span class="strip-title">{{ t('recipients.byCountry') }}</span>
          <!-- Whole company first, because that is the default and the order
               of the two buttons is itself a statement about which one is
               ordinary. -->
          <el-radio-group v-model="countryScope" size="small">
            <el-radio-button value="all">{{ t('recipients.scopeAll') }}</el-radio-button>
            <el-radio-button value="primary">{{ t('recipients.scopePrimary') }}</el-radio-button>
          </el-radio-group>
          <span class="strip-hint">{{ t(`recipients.scopeHint_${countryScope}`) }}</span>
        </div>
        <div v-if="pickedCountries.size" class="strip-foot">
          {{ t('recipients.countryFilterOn', { n: book.length }) }}
          <el-button link type="primary" size="small" @click="clearCountryFilter">
            {{ t('recipients.countryFilterClear') }}
          </el-button>
        </div>
        <div class="chips">
          <!-- A toggle, not a fire-and-forget button. Clicking Brazil and then
               wondering whether it worked — or whether you clicked it twice —
               is the state this replaces: the chip now says whether that
               country is on the list, and clicking it again takes them off.
               aria-pressed rather than a colour alone, because "which ones did
               I pick" must not be a question only a sighted user can answer. -->
          <el-button
            v-for="g in countries"
            :key="chipKey(g)"
            size="small"
            class="chip"
            :class="{ on: isCountryOn(g) }"
            :type="isCountryOn(g) ? 'primary' : ''"
            :aria-pressed="isCountryOn(g)"
            :loading="addingCountry === chipKey(g)"
            :disabled="countAdded(g) === 0 && !isCountryOn(g)"
            @click="toggleCountry(g)"
          >
            <span v-if="isCountryOn(g)" class="tick" aria-hidden="true">✓</span>
            {{ g.code ? countryName(g.code, locale) : t('recipients.noCountry') }}
            <span class="chip-n">{{ countAdded(g) }}</span>
          </el-button>
        </div>
      </div>

      <div class="book-bar">
        <el-input
          v-model="bookKeyword"
          :placeholder="t('emails.searchContacts')"
          clearable
          style="width: 260px"
          @keyup.enter="searchFromBar"
          @clear="searchFromBar"
        />
        <el-button @click="searchFromBar">{{ common('query') }}</el-button>
        <el-button link type="primary" @click="selectAllInBook">
          {{ t('emails.selectAll') }}
        </el-button>
      </div>
      <!-- row-key, because the rows are now replaced under the table whenever a
           country filter changes. Without it el-table tracks rows by position:
           filtering five contacts down to three left Diego rendering Ana's
           "primary" tag, because he had landed on the row she used to occupy.
           An address is unique in this list and is the natural identity. -->
      <el-table
        ref="bookTable"
        :data="book"
        row-key="email"
        height="320"
        size="small"
        v-loading="loadingBook"
        @selection-change="onBookSelection"
      >
        <el-table-column type="selection" width="42" />
        <el-table-column :label="t('emails.contact')" min-width="130">
          <template #default="{ row }">
            <span>{{ row.name }}</span>
            <el-tag v-if="row.isPrimary" size="small" effect="plain" class="tagm">
              {{ t('emails.primary') }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="email" :label="t('emails.email')" min-width="190" />
        <el-table-column prop="customerName" :label="t('emails.customer')" min-width="170" />
        <el-table-column :label="t('emails.country')" width="110">
          <template #default="{ row }">
            {{ row.countryCode ? countryName(row.countryCode, locale) : row.country }}
          </template>
        </el-table-column>
      </el-table>
      <template #footer>
        <el-button @click="bookOpen = false">{{ common('cancel') }}</el-button>
        <el-button type="primary" @click="addFromBook">
          {{ t('recipients.addChosen', { n: bookChosen.length }) }}
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import type { SelectInstance } from 'element-plus'
import { useI18n } from 'vue-i18n'
import { get, quietErrors } from '../api'
import { countryName } from '../lib/countries'
import { currentToken, tokenForMailbox } from '../lib/mailUnlock'
import { mergeRecipientSuggestions, recipientEmailKey as emailKey, type RecipientSuggestion } from '../lib/recipientSuggestions'

export interface Recipient {
  contactId?: string
  name: string
  email: string
  customerId?: string
  customerName: string
  country?: string
  countryCode?: string
}

/** One country and how big a send to it would be. */
interface CountryGroup {
  code: string
  customerCount: string
  contactCount: string
  oneEachCount: string
}

const props = defineProps<{ modelValue: Recipient[]; label?: string; accountId?: number }>()
const emit = defineEmits<{ 'update:modelValue': [Recipient[]] }>()

const { t, locale } = useI18n()
const common = (k: string) => t(`common.${k}`)

const picked = ref<string[]>([])
const picker = ref<SelectInstance>()
const pickerOpen = ref(false)
const keyword = ref('')
const suggestions = ref<RecipientSuggestion[]>([])
const searching = ref(false)
const searchFailed = ref(false)
const bookOpen = ref(false)
const book = ref<Recipient[]>([])
const bookKeyword = ref('')
const loadingBook = ref(false)
const bookChosen = ref<Recipient[]>([])
const bookTable = ref()
const countries = ref<CountryGroup[]>([])
// The whole company by default.
//
// The first version defaulted to one contact per customer, reasoning that
// over-sending is the mistake you apologise for. That reads the wrong way
// round for this trade: the counterparty here is a *company*, the buyer, the
// shipping clerk and the boss all expect to be on the thread, and copying the
// team is ordinary rather than intrusive. The expensive mistake is the quiet
// one — the price update that never reached the person who decides.
//
// Both are still real intentions, so the choice stays; only which one you get
// without thinking about it has changed.
const countryScope = ref<'primary' | 'all'>('all')
const addingCountry = ref('')

// How many people this chip would actually add, which is not the same as how
// many companies are in the country.
function countAdded(g: CountryGroup): number {
  return Number(countryScope.value === 'all' ? g.contactCount : g.oneEachCount)
}

// Everything ever seen, keyed by address, so a token keeps its contact
// details after the suggestion list has moved on to another query.
const known = new Map<string, Recipient>()

const isTypedAddress = (email: string) => /^[^\s@<>,;]+@[^\s@<>,;]+\.[^\s@<>,;]+$/.test(email)
const allowCustomAddress = computed(() => isTypedAddress(keyword.value))
const availableSuggestions = computed(() => {
  const selected = new Set(picked.value.map(emailKey))
  return suggestions.value.filter((c) => !selected.has(emailKey(c.email)))
})

// An address typed by hand resolves no contact name, so {{contact_name}}
// would land in the needs-attention queue at send time. Warning now costs a
// glance; finding out later costs a re-send.
const unknownCount = computed(() => props.modelValue.filter((r) => !r.name).length)

watch(() => props.modelValue, syncFromModel, { deep: true, immediate: true })
watch(() => props.accountId, () => {
  known.clear()
  syncFromModel()
  search(keyword.value)
}, { flush: 'sync' })

function syncFromModel() {
  props.modelValue.forEach((r) => known.set(emailKey(r.email), r))
  const next = props.modelValue.map((r) => r.email)
  if (next.join('\u0000') !== picked.value.join('\u0000')) picked.value = next
}

const DEBOUNCE_MS = 180
let searchTimer: ReturnType<typeof setTimeout> | undefined
let searchSeq = 0

function resetSearch() {
  if (searchTimer) clearTimeout(searchTimer)
  // Invalidate an older response as soon as the text changes, during the debounce too.
  searchSeq++
  keyword.value = ''
  suggestions.value = []
  searching.value = false
  searchFailed.value = false
}

function search(query: string) {
  resetSearch()
  const q = query.trim()
  if (!q) return
  keyword.value = q
  searching.value = true
  const mine = searchSeq
  searchTimer = setTimeout(() => void runSearch(q, mine), DEBOUNCE_MS)
}

async function runSearch(q: string, mine: number) {
  const accountId = props.accountId || 0
  const proof = accountId > 0 ? tokenForMailbox(accountId) || currentToken() : ''
  const [book, history] = await Promise.allSettled([
    get<{ contacts: Recipient[] }>('/mailing-contacts', { keyword: q, suggest: true }, quietErrors),
    proof
      ? get<{ contacts: RecipientSuggestion[] }>('/mail-recipient-suggestions', { account_id: accountId, keyword: q },
        { ...quietErrors, timeout: 3000, headers: { 'X-Mail-Unlock': proof } })
      : Promise.resolve({ contacts: [] as RecipientSuggestion[] }),
  ])
  if (mine !== searchSeq) return
  const fromBook = book.status === 'fulfilled' ? book.value.contacts ?? [] : []
  const fromHistory = history.status === 'fulfilled' ? history.value.contacts ?? [] : []
  suggestions.value = mergeRecipientSuggestions(fromBook, fromHistory, q)
  fromBook.forEach((c) => known.set(emailKey(c.email), c))
  searchFailed.value = book.status === 'rejected' && suggestions.value.length === 0
  searching.value = false
}

function onPickerVisibility(open: boolean) {
  pickerOpen.value = open
  if (!open) resetSearch()
}

async function onRecipientKeydown(event: KeyboardEvent) {
  if (event.isComposing || !(event.target instanceof HTMLInputElement)) return
  const email = event.target.value.trim()
  const addTypedAddress = event.key === 'Enter' && isTypedAddress(email)
  if (!addTypedAddress && !(event.key === 'Escape' && pickerOpen.value)) return
  const activeOption = event.target.getAttribute('aria-activedescendant')
  if (addTypedAddress && pickerOpen.value && activeOption && document.getElementById(activeOption)) return
  event.preventDefault()
  event.stopPropagation()
  // Enter can arrive before Element Plus has rendered the free-form option.
  if (addTypedAddress) onChange([...picked.value, email])
  picker.value?.blur()
  await nextTick()
  picker.value?.focus()
}

onBeforeUnmount(resetSearch)

// el-select hands back plain strings — both the ones picked from suggestions
// and the ones typed freehand. Anything we have a contact for keeps its
// details; the rest become a bare address, which is exactly what it is.
function onChange(emails: string[]) {
  const existing = new Map(props.modelValue.map((r) => [emailKey(r.email), r]))
  const recipients = new Map<string, Recipient>()
  for (const email of emails) {
    const key = emailKey(email)
    if (recipients.has(key)) continue
    const suggested = suggestions.value.find((c) => emailKey(c.email) === key)
    const contact = existing.get(key) ?? suggested ?? known.get(key)
    if (contact) recipients.set(key, { ...contact, customerName: contact.customerName ?? '' })
    else if (isTypedAddress(key)) recipients.set(key, { name: '', email: key, customerName: '' })
  }
  const next = [...recipients.values()]
  picked.value = next.map((r) => r.email)
  if (emails.some((email) => !existing.has(emailKey(email)))) resetSearch()
  emit('update:modelValue', next)
}

function clearAll() {
  picked.value = []
  emit('update:modelValue', [])
}

async function loadBook() {
  loadingBook.value = true
  try {
    book.value = pickedCountries.value.size ? await countryContacts() : await searchContacts()
    book.value.forEach((c) => known.set(emailKey(c.email), c))
    // Everything a country filter brought in starts ticked, so "everyone in
    // Brazil" is still one decision — but a visible one, with names attached
    // and an untick next to each. Rows the person is already writing to are
    // ticked too: leaving them clear would read as "these will be dropped".
    await nextTick()
    const already = new Set(props.modelValue.map((r) => emailKey(r.email)))
    book.value.forEach((c) => {
      if (pickedCountries.value.size || already.has(emailKey(c.email))) {
        bookTable.value?.toggleRowSelection(c, true)
      }
    })
  } finally {
    loadingBook.value = false
  }
}

// The two ways of finding somebody, kept apart. Searching is for "find Klaus";
// the chips are for "everyone in Brazil". Mixing them would need a rule for
// what a keyword means inside a country filter, and every answer to that is a
// surprise to somebody.
async function searchContacts(): Promise<Recipient[]> {
  const d = await get<{ contacts: Recipient[] }>('/mailing-contacts', {
    keyword: bookKeyword.value,
  })
  return d.contacts ?? []
}

// One request per selected country, merged and de-duplicated. A contact
// belongs to one customer and a customer to one country, so overlap is not
// expected — the de-duplication is here because "not expected" is not the same
// as "cannot happen", and a doubled row would be ticked twice and sent twice.
async function countryContacts(): Promise<Recipient[]> {
  const lists = await Promise.all(
    [...pickedCountries.value].map((key) =>
      get<{ contacts: Recipient[] }>('/mailing-contacts/by-country', {
        code: key === 'none' ? '' : key,
        scope: countryScope.value,
      }).then((d) => d.contacts ?? []),
    ),
  )
  const seen = new Set<string>()
  const out: Recipient[] = []
  lists.flat().forEach((c) => {
    const key = emailKey(c.email)
    if (seen.has(key)) return
    seen.add(key)
    out.push(c)
  })
  return out
}

watch(bookOpen, (open) => {
  if (!open) return
  loadBook()
  void loadCountries()
})

async function loadCountries() {
  const d = await get<{ countries: CountryGroup[] }>('/customer-countries')
  countries.value = d.countries ?? []
}

// A country chip filters the list below; it does not send anybody anything.
//
// Selecting one puts that country's people in the table, already ticked, and
// nothing leaves the dialog until 添加所选. The earlier version added them to
// the field on the spot and said so in a toast — which is the wrong shape for
// a decision this size: nineteen people arrived as nineteen tokens and the
// only way to check who they were was to read them all back afterwards.
const pickedCountries = ref<Set<string>>(new Set())

function chipKey(g: CountryGroup) {
  return g.code || 'none'
}

function isCountryOn(g: CountryGroup): boolean {
  return pickedCountries.value.has(chipKey(g))
}

async function toggleCountry(g: CountryGroup) {
  const key = chipKey(g)
  const next = new Set(pickedCountries.value)
  if (next.has(key)) {
    next.delete(key)
  } else {
    next.add(key)
  }
  pickedCountries.value = next
  // Deliberately silent. A toast on every press was noise on an action whose
  // whole result is visible in the table a centimetre below it.
  addingCountry.value = key
  try {
    await loadBook()
  } finally {
    addingCountry.value = ''
  }
}

// Searching drops the country filter rather than searching inside it. Both
// are ways of finding people and holding both at once needs a rule nobody
// asked for; dropping it is at least visible, because the chips go dark.
function searchFromBar() {
  pickedCountries.value = new Set()
  void loadBook()
}

function clearCountryFilter() {
  pickedCountries.value = new Set()
  void loadBook()
}

// Changing what a chip stands for changes who is in the table, so the list is
// rebuilt. The ticks go with it — they described the old membership.
watch(countryScope, () => {
  if (pickedCountries.value.size) void loadBook()
})

function onBookSelection(rows: Recipient[]) {
  bookChosen.value = rows
}

function selectAllInBook() {
  book.value.forEach((r) => bookTable.value?.toggleRowSelection(r, true))
}

// Adds rather than replaces, and de-duplicates: picking the same contact
// twice from two searches should not send them two copies. Shared by the
// address book and the country chips so both obey the same rule.
function mergeIn(incoming: Recipient[]): number {
  const merged = [...props.modelValue]
  const seen = new Set(merged.map((r) => emailKey(r.email)))
  let added = 0
  incoming.forEach((c) => {
    const key = emailKey(c.email)
    if (seen.has(key)) return
    seen.add(key)
    merged.push(c)
    known.set(key, c)
    added++
  })
  if (added > 0) emit('update:modelValue', merged)
  return added
}

function addFromBook() {
  mergeIn(bookChosen.value)
  bookOpen.value = false
}
</script>

<style scoped>
.recip-field {
  width: 100%;
}
/* 输入框会收缩（min-width: 0 是前提，flex 子项默认不肯缩到内容宽度以下），
   按钮定宽。挤不下时整条折行，按钮回到下面那一行，和从前一样能用。 */
.picker {
  flex: 1 1 180px;
  min-width: 0;
}
.book {
  flex: none;
}
.recipient-option {
  height: auto;
  min-height: 34px;
  padding: 7px 10px;
  line-height: 1.4;
  white-space: normal;
  overflow-wrap: anywhere;
}
:global(.recipient-suggestion-popper .el-select-dropdown__wrap) {
  max-height: min(300px, 42vh);
}
.opt {
  display: flex;
  align-items: baseline;
  flex-wrap: wrap;
  gap: 2px 6px;
  font-size: 12px;
}
.opt > span {
  min-width: 0;
}
.opt-name {
  font-weight: 500;
}
.opt-company {
  color: var(--el-text-color-secondary);
}
.empty {
  padding: 10px 20px;
  font-size: 12px;
  color: var(--el-text-color-secondary);
}
.bar {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
}
.count {
  font-size: 12px;
  color: var(--el-text-color-secondary);
}
.warn {
  font-size: 12px;
  color: var(--el-color-warning);
}
.country-strip {
  margin-bottom: 12px;
  padding: 10px 12px;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 6px;
  background: var(--el-fill-color-lighter);
}
.strip-head {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-bottom: 8px;
}
.strip-title {
  font-size: 13px;
  font-weight: 600;
}
.strip-hint {
  font-size: 12px;
  color: var(--el-text-color-secondary);
}
.chips {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}
.chip-n {
  margin-left: 5px;
  padding: 0 5px;
  border-radius: 8px;
  background: var(--el-color-primary-light-8);
  color: var(--el-color-primary);
  font-size: 11px;
}
/* On a lit chip the count sits on a filled background, so the light tint it
   uses when the chip is plain would disappear into it. */
.chip.on .chip-n {
  background: rgba(255, 255, 255, 0.25);
  color: #fff;
}
.tick {
  margin-right: 3px;
  font-weight: 700;
}
.strip-foot {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-top: 8px;
  color: var(--el-text-color-secondary);
  font-size: 12px;
}
.book-bar {
  display: flex;
  gap: 10px;
  margin-bottom: 12px;
}
.tagm {
  margin-left: 6px;
}
</style>
