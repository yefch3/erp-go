<template>
  <button type="button" class="table-sort-button" @click.stop="sort.toggle(field)">
    <slot /><span aria-hidden="true" :class="{ active: sort.direction(field) }">{{ sort.indicator(field) }}</span>
  </button>
</template>

<script setup lang="ts">
import type { useTableSort } from '../lib/tableSort'
defineProps<{ sort: Pick<ReturnType<typeof useTableSort>, 'direction' | 'toggle' | 'indicator'>; field: string }>()
</script>

<style scoped>
.table-sort-button { border: 0; padding: 0; background: none; cursor: pointer; color: inherit; font: inherit; }
.table-sort-button span { margin-left: 3px; font-size: 10px; color: var(--el-text-color-placeholder); }
.table-sort-button span.active { color: var(--el-color-primary); }
</style>
