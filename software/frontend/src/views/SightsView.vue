<template>
  <div class="page">
        <div class="view-head">
      <h1 class="view-title"><span class="mdi mdi-target"></span>{{ t('sights.title') || 'Sights' }}</h1>
      <div class="view-actions"><WButton variant="primary" @click="showCreateModal = true" :disabled="loading">
          
          {{ t('common.add') || 'Add' }}
        </WButton></div>
    </div>
    <WCard>

      <!-- Loading State -->
      <div v-if="loading" style="padding: 40px; text-align: center;">
        <WSpin />
      </div>

      <!-- Empty State -->
      <WEmpty v-else-if="sights.length === 0" :description="t('common.noData') || 'No sights'" />

      <!-- Sights Table -->
      <WTable v-else :columns="columns" :data="sights" :pagination="false" />
    </WCard>

    <!-- Create Sight Modal -->
    <WModal v-model:show="showCreateModal"  :title="t('sights.createNew') || 'New Sight'">
      <WForm ref="createFormRef" :model="createForm" :rules="formRules">
        <WFormItem :label="t('sights.type') || 'Type'" path="type">
          <WSelect v-model="createForm.type" :options="typeOptions" />
        </WFormItem>
        <WFormItem :label="t('sights.modelName') || 'Model Name'" path="modelName">
          <WInput v-model="createForm.modelName" placeholder="e.g., Leupold Mark 5HD" />
        </WFormItem>
        <WFormItem :label="t('sights.weight') || 'Weight (g)'" path="weight">
          <WNumberField v-model="createForm.weight" :min="0" :step="1" />
        </WFormItem>
        <WFormItem :label="t('sights.minMagnification') || 'Min Magnification'" path="minMagnification">
          <WNumberField v-model="createForm.minMagnification" :min="0" :step="0.1" />
        </WFormItem>
        <WFormItem :label="t('sights.maxMagnification') || 'Max Magnification'" path="maxMagnification">
          <WNumberField v-model="createForm.maxMagnification" :min="0" :step="0.1" />
        </WFormItem>
      </WForm>

      <template #footer>
        <WSpace>
          <WButton @click="showCreateModal = false">{{ t('common.cancel') || 'Cancel' }}</WButton>
          <WButton variant="primary" @click="handleCreateSight" :disabled="creating">
            {{ t('common.create') || 'Create' }}
          </WButton>
        </WSpace>
      </template>
    </WModal>

    <!-- Edit Sight Modal -->
    <WModal v-model:show="showEditModal"  :title="t('sights.edit') || 'Edit Sight'">
      <WForm v-if="editingSight" ref="editFormRef" :model="editForm" :rules="formRules">
        <WFormItem :label="t('sights.type') || 'Type'" path="type">
          <WSelect v-model="editForm.type" :options="typeOptions" />
        </WFormItem>
        <WFormItem :label="t('sights.modelName') || 'Model Name'" path="modelName">
          <WInput v-model="editForm.modelName" />
        </WFormItem>
        <WFormItem :label="t('sights.weight') || 'Weight (g)'" path="weight">
          <WNumberField v-model="editForm.weight" :min="0" :step="1" />
        </WFormItem>
        <WFormItem :label="t('sights.minMagnification') || 'Min Magnification'" path="minMagnification">
          <WNumberField v-model="editForm.minMagnification" :min="0" :step="0.1" />
        </WFormItem>
        <WFormItem :label="t('sights.maxMagnification') || 'Max Magnification'" path="maxMagnification">
          <WNumberField v-model="editForm.maxMagnification" :min="0" :step="0.1" />
        </WFormItem>
      </WForm>

      <template #footer>
        <WSpace>
          <WButton @click="showEditModal = false">{{ t('common.cancel') || 'Cancel' }}</WButton>
          <WButton variant="primary" @click="handleSaveSight" :disabled="saving">
            {{ t('common.save') || 'Save' }}
          </WButton>
        </WSpace>
      </template>
    </WModal>
  </div>
</template>

<script setup>
import { ref, h, onMounted } from 'vue';
import { useI18n } from 'vue-i18n';

const { t } = useI18n();
const dialog = useDialog();
const message = useMessage();

// Helper to get Wails bindings - they're injected at runtime
import { getBinding } from '../api.js';
import { useDialog } from '../composables/confirm.js';
import { useMessage } from '../composables/message.js';
import { WButton, WCard, WEmpty, WForm, WFormItem, WGrid, WGi, WInput, WNumberField, WSelect, WSpace, WSpin, WSwitch, WTable, WTag, WText, WDivider, WAlert, WCode, WModal } from '../components/ui';

// Helper to parse Wails Result data (handles double-stringification)
const parseWailsResult = (result) => {
  if (!result?.data) return result;

  if (Array.isArray(result.data)) {
    const parsed = {
      ...result,
      data: result.data.map((item) => {
        const stringified = JSON.stringify(item);
        if (stringified.includes('\\\"') || (stringified.startsWith('"{') && stringified.endsWith('}"'))) {
          try {
            const firstParse = typeof item === 'string' ? item : JSON.parse(item);
            const secondParse = JSON.parse(firstParse);
            return secondParse;
          } catch (e) {
            return item;
          }
        }

        if (typeof item === 'string') {
          try {
            return JSON.parse(item);
          } catch (e) {
            return item;
          }
        }

        return item;
      }),
    };
    return parsed;
  } else if (typeof result.data === 'string') {
    try {
      return {
        ...result,
        data: JSON.parse(result.data)
      };
    } catch (e) {
      return result;
    }
  }
  return result;
};

const sights = ref([]);
const loading = ref(true);
const creating = ref(false);
const saving = ref(false);

const showCreateModal = ref(false);
const showEditModal = ref(false);
const editingSight = ref(null);

const createFormRef = ref(null);
const editFormRef = ref(null);

const typeOptions = [
  { label: 'Scope', value: 'scope' },
  { label: 'Red Dot', value: 'red_dot' },
  { label: 'Diopter', value: 'diopter' },
  { label: 'Open Sights', value: 'open_sights' },
];

const createForm = ref({
  type: 'scope',
  modelName: '',
  weight: 0,
  minMagnification: 1,
  maxMagnification: 10,
});

const editForm = ref({
  type: 'scope',
  modelName: '',
  weight: 0,
  minMagnification: 1,
  maxMagnification: 10,
});

const formRules = {
  modelName: {
    required: true,
    message: t('validation.required') || 'Model name is required',
    trigger: 'blur',
  },
  type: {
    required: true,
    message: t('validation.required') || 'Type is required',
    trigger: 'change',
  },
};

const columns = [
  {
    title: t('sights.type') || 'Type',
    key: 'type',
    render: (row) => {
      const typeMap = {
        scope: 'Scope',
        red_dot: 'Red Dot',
        diopter: 'Diopter',
        open_sights: 'Open Sights',
      };
      return typeMap[row.type] || row.type;
    },
  },
  {
    title: t('sights.modelName') || 'Model',
    key: 'modelName',
  },
  {
    title: t('sights.weight') || 'Weight',
    key: 'weightG',
    render: (row) => row.weightG ? `${row.weightG.toFixed(0)} g` : '-',
  },
  {
    title: t('sights.magnification') || 'Magnification',
    key: 'magnification',
    render: (row) => {
      if (row.minMagnification && row.maxMagnification) {
        return `${row.minMagnification.toFixed(1)}x - ${row.maxMagnification.toFixed(1)}x`;
      }
      return '-';
    },
  },
  {
    title: 'Actions',
    key: 'actions',
    align: 'center',
    render: (row) => h(WSpace, null, {
      default: () => [
        h(
          NButton,
          {
            variant: 'quiet',
            variant: 'primary',
            size: 'small',
            onClick: () => openEditModal(row),
          },
          { default: () => h('span', { class: 'mdi mdi-pencil' }) }
        ),
        h(
          NButton,
          {
            variant: 'quiet',
            variant: 'danger',
            size: 'small',
            onClick: () => handleDeleteSight(row),
          },
          { default: () => h('span', { class: 'mdi mdi-delete' }) }
        ),
      ],
    }),
  },
];

// Load sights
const loadSights = async () => {
  loading.value = true;
  try {
    const fn = getBinding('SightListSights');
    if (!fn) {
      sights.value = [];
      return;
    }
    const result = await fn();
    const parsed = parseWailsResult(result);
    if (parsed?.success) {
      sights.value = parsed.data || [];
    } else {
      message.error(parsed?.error || t('common.error') || 'Error loading sights');
    }
  } catch (err) {
    message.error(err.message || 'Failed to load sights');
  } finally {
    loading.value = false;
  }
};

// Create sight
const handleCreateSight = async () => {
  if (!createFormRef.value) return;

  try {
    await createFormRef.value.validate();
    creating.value = true;

    const fn = getBinding('SightCreateSight');
    if (!fn) {
      message.error('Backend not ready');
      return;
    }

    const result = await fn(
      createForm.value.type,
      createForm.value.modelName,
      createForm.value.weight,
      createForm.value.minMagnification,
      createForm.value.maxMagnification
    );

    if (result?.success) {
      message.success(t('common.created') || 'Sight created');
      showCreateModal.value = false;
      createForm.value = {
        type: 'scope',
        modelName: '',
        weight: 0,
        minMagnification: 1,
        maxMagnification: 10,
      };
      await loadSights();
    } else {
      message.error(result?.error);
    }
  } catch (err) {
    message.error(err.message);
  } finally {
    creating.value = false;
  }
};

// Open edit modal
const openEditModal = (sight) => {
  editingSight.value = sight;
  editForm.value = {
    type: sight.type || 'scope',
    modelName: sight.modelName || '',
    weight: sight.weightG || 0,
    minMagnification: sight.minMagnification || 1,
    maxMagnification: sight.maxMagnification || 10,
  };
  showEditModal.value = true;
};

// Save sight
const handleSaveSight = async () => {
  if (!editingSight.value) return;

  try {
    if (editFormRef.value) {
      await editFormRef.value.validate();
    }
    saving.value = true;

    const fn = getBinding('SightUpdateSight');
    if (!fn) {
      message.error('Backend not ready');
      return;
    }

    const result = await fn(
      editingSight.value.id,
      editForm.value.type,
      editForm.value.modelName,
      editForm.value.weight,
      editForm.value.minMagnification,
      editForm.value.maxMagnification
    );

    if (result?.success) {
      message.success(t('common.saved') || 'Sight updated');
      showEditModal.value = false;
      await loadSights();
    } else {
      message.error(result?.error);
    }
  } catch (err) {
    message.error(err.message);
  } finally {
    saving.value = false;
  }
};

// Delete sight
const handleDeleteSight = (sight) => {
  dialog.warning({
    title: t('common.delete') || 'Delete',
    content: `${t('common.deleteConfirm') || 'Delete'} "${sight.modelName}"?`,
    positiveText: t('common.delete') || 'Delete',
    negativeText: t('common.cancel') || 'Cancel',
    onPositiveClick: async () => {
      try {
        const fn = getBinding('SightDeleteSight');
        if (!fn) {
          message.error('Backend not ready');
          return;
        }
        const result = await fn(sight.id);
        if (result?.success) {
          message.success(t('common.deleted') || 'Deleted');
          await loadSights();
        } else {
          message.error(result?.error);
        }
      } catch (err) {
        message.error(err.message);
      }
    },
  });
};

// Load on mount
onMounted(async () => {
  await loadSights();
});
</script>

<style scoped>
.page { }

.header {
  display: flex;
  align-items: center;
  gap: 12px;
  font-weight: 600;
}

.header .mdi {
  font-size: 1.2rem;
}
</style>
