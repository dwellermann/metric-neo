<script setup>
// WTable — Datentabelle mit Sortierung + optionaler Pagination (ersetzt n-data-table).
// columns: [{ title, key, render?(row), sortable?, align? }], data: array,
// pagination: false | { pageSize?: number }
import { computed, ref, h } from 'vue';

// Rendert Zellen: col.render(row) kann String ODER VNode (h(...)) liefern
const CellContent = (props) => {
  const v = props.col.render ? props.col.render(props.row, props.index) : props.row[props.col.key];
  if (v !== null && typeof v === 'object' && v.__v_isVNode) return v;
  return v === null || v === undefined ? '' : String(v);
};
CellContent.props = ['row', 'col', 'index'];

const props = defineProps({
  columns: { type: Array, required: true },
  data: { type: Array, default: () => [] },
  pagination: { type: [Boolean, Object], default: false },
  rowKey: { type: String, default: 'id' },
});

const sortKey = ref(null);
const sortDir = ref('none'); // none | asc | desc
const page = ref(1);

const sorted = computed(() => {
  if (!sortKey.value || sortDir.value === 'none') return props.data;
  const dir = sortDir.value === 'asc' ? 1 : -1;
  return [...props.data].sort((a, b) => {
    const va = a[sortKey.value];
    const vb = b[sortKey.value];
    if (va === vb) return 0;
    if (va === null || va === undefined) return 1;
    if (vb === null || vb === undefined) return -1;
    return va < vb ? -dir : dir;
  });
});

const pageSize = computed(() => {
  if (props.pagination && typeof props.pagination === 'object' && props.pagination.pageSize) {
    return props.pagination.pageSize;
  }
  return 10;
});
const paged = computed(() => {
  if (props.pagination === false) return sorted.value;
  const start = (page.value - 1) * pageSize.value;
  return sorted.value.slice(start, start + pageSize.value);
});
const pageCount = computed(() => Math.max(1, Math.ceil(sorted.value.length / pageSize.value)));

function toggleSort(col) {
  if (!col.sortable) return;
  if (sortKey.value !== col.key) {
    sortKey.value = col.key;
    sortDir.value = 'asc';
  } else if (sortDir.value === 'asc') {
    sortDir.value = 'desc';
  } else if (sortDir.value === 'desc') {
    sortKey.value = null;
    sortDir.value = 'none';
  }
}


</script>

<template>
  <div class="wm-table-wrap">
    <table class="wm-table">
      <thead>
        <tr>
          <th
            v-for="col in columns"
            :key="col.key"
            :style="{ textAlign: col.align || 'left', width: col.width ? col.width + 'px' : undefined }"
          >
            <button
              v-if="col.sortable"
              type="button"
              :data-sort="sortKey === col.key ? sortDir : 'none'"
              :aria-label="`Sortieren nach ${col.title}`"
              @click="toggleSort(col)"
            >
              {{ col.title }}
            </button>
            <template v-else>{{ col.title }}</template>
          </th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="(row, i) in paged" :key="row[rowKey] ?? i">
          <td
            v-for="col in columns"
            :key="col.key"
            :style="{ textAlign: col.align || 'left', width: col.width ? col.width + 'px' : undefined }"
            :class="{ 'wm-data': col.mono }"
          >
            <CellContent :row="row" :col="col" :index="i" />
          </td>
        </tr>
        <tr v-if="paged.length === 0">
          <td :colspan="columns.length">
            <div class="wm-empty"><slot name="empty">Keine Daten</slot></div>
          </td>
        </tr>
      </tbody>
    </table>
    <div v-if="pagination !== false && sorted.length > pageSize" class="wm-table-footer">
      <span class="wm-meta">{{ sorted.length }} Einträge · Seite {{ page }}/{{ pageCount }}</span>
      <div class="wm-row">
        <button class="wm-btn wm-btn--quiet wm-btn--small" :disabled="page <= 1" @click="page--">← Zurück</button>
        <button class="wm-btn wm-btn--quiet wm-btn--small" :disabled="page >= pageCount" @click="page++">Weiter →</button>
      </div>
    </div>
  </div>
</template>
