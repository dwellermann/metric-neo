<template>
  <div class="page">
        <div class="view-head">
      <h1 class="view-title"><span class="mdi mdi-ammunition"></span>{{ t('projectiles.title') }}</h1>
      <div class="view-actions"><WButton variant="primary" :disabled="loading" @click="showCreateModal = true">
          <span class="mdi mdi-plus"></span>
          {{ t('common.add') || 'Add' }}
        </WButton></div>
    </div>
    <WCard>

      <!-- Loading State -->
      <div v-if="loading" style="padding: 40px; text-align: center;">
        <WSpin />
      </div>

      <!-- Empty State -->
      <WEmpty v-else-if="projectiles.length === 0" :description="t('common.noData') || 'No projectiles'" />

      <!-- Projectiles Table -->
      <WTable v-else :columns="columns" :data="projectiles" :pagination="false" />
    </WCard>

    <!-- Create Projectile Modal -->
    <WModal v-model:show="showCreateModal" :title="t('projectiles.createNew') || 'New Projectile'">
      <WForm ref="createFormRef" :model="createForm" :rules="formRules">
        <WFormItem :label="t('projectiles.name') || 'Name'" path="name">
          <WInput v-model="createForm.name" placeholder="e.g., .308 Match" />
        </WFormItem>
        <WFormItem :label="t('projectiles.weight') || 'Weight (g)'" path="weight">
          <WNumberField v-model="createForm.weight" :min="0" :step="0.001" />
        </WFormItem>
        <WFormItem :label="t('projectiles.bc') || 'BC'" path="bc">
          <WNumberField v-model="createForm.bc" :min="0" :max="1" :step="0.001" />
        </WFormItem>
        <WFormItem :label="t('projectiles.diameter') || 'Kaliber (mm)'" path="diameterMM">
          <WNumberField v-model="createForm.diameterMM" :min="0" :step="0.01" />
        </WFormItem>
        <WFormItem :label="t('projectiles.bcDragModel') || 'BC-Modell'" path="bcDragModel">
          <WSelect v-model="createForm.bcDragModel" :options="[{ label: 'G1', value: 'G1' }, { label: 'G7', value: 'G7' }]" />
        </WFormItem>
      </WForm>

      <template #footer>
        <WSpace>
          <WButton variant="quiet" @click="showCreateModal = false">{{ t('common.cancel') || 'Cancel' }}</WButton>
          <WButton variant="primary" :disabled="creating" @click="handleCreateProjectile">
            {{ t('common.create') || 'Create' }}
          </WButton>
        </WSpace>
      </template>
    </WModal>

    <!-- Edit Projectile Modal -->
    <WModal v-model:show="showEditModal" :title="t('projectiles.edit') || 'Edit Projectile'">
      <WForm v-if="editingProjectile" ref="editFormRef" :model="editForm" :rules="formRules">
        <WFormItem :label="t('projectiles.name') || 'Name'" path="name">
          <WInput v-model="editForm.name" />
        </WFormItem>
        <WFormItem :label="t('projectiles.weight') || 'Weight (g)'" path="weight">
          <WNumberField v-model="editForm.weight" :min="0" :step="0.001" />
        </WFormItem>
        <WFormItem :label="t('projectiles.bc') || 'BC'" path="bc">
          <WNumberField v-model="editForm.bc" :min="0" :max="1" :step="0.001" />
        </WFormItem>
        <WFormItem :label="t('projectiles.diameter') || 'Kaliber (mm)'" path="diameterMM">
          <WNumberField v-model="editForm.diameterMM" :min="0" :step="0.01" />
        </WFormItem>
        <WFormItem :label="t('projectiles.bcDragModel') || 'BC-Modell'" path="bcDragModel">
          <WSelect v-model="editForm.bcDragModel" :options="[{ label: 'G1', value: 'G1' }, { label: 'G7', value: 'G7' }]" />
        </WFormItem>
      </WForm>

      <template #footer>
        <WSpace>
          <WButton variant="quiet" @click="showEditModal = false">{{ t('common.cancel') || 'Cancel' }}</WButton>
          <WButton variant="primary" :disabled="saving" @click="handleSaveProjectile">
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
import { getBinding } from '../api.js';
import { useDialog } from '../composables/confirm.js';
import { useMessage } from '../composables/message.js';
import { WButton, WCard, WEmpty, WForm, WFormItem, WInput, WNumberField, WModal, WTable, WSpin, WSpace } from '../components/ui';

const { t } = useI18n();
const dialog = useDialog();
const message = useMessage();

// Helper to parse Wails Result data (handles double-stringification)
const parseWailsResult = (result) => {
  if (!result?.data) return result;

  if (Array.isArray(result.data)) {
    return {
      ...result,
      data: result.data.map((item) => {
        if (typeof item === 'string') {
          try { return JSON.parse(item); } catch (e) { return item; }
        }
        return item;
      }),
    };
  } else if (typeof result.data === 'string') {
    try {
      return { ...result, data: JSON.parse(result.data) };
    } catch (e) {
      return result;
    }
  }
  return result;
};

const projectiles = ref([]);
const loading = ref(true);
const creating = ref(false);
const saving = ref(false);

const showCreateModal = ref(false);
const showEditModal = ref(false);
const editingProjectile = ref(null);

const createFormRef = ref(null);
const editFormRef = ref(null);

const createForm = ref({
  name: '',
  weight: 0,
  bc: 0.5,
  diameterMM: 4.5,
  bcDragModel: 'G1',
});

const editForm = ref({
  name: '',
  weight: 0,
  bc: 0.5,
  diameterMM: 4.5,
  bcDragModel: 'G1',
});

const formRules = {
  name: {
    required: true,
    message: t('validation.required') || 'Name is required',
    trigger: 'blur',
  },
};

const columns = [
  {
    title: t('projectiles.name') || 'Name',
    key: 'name',
  },
  {
    title: t('projectiles.weight') || 'Weight',
    key: 'weightGrams',
    render: (row) => row.weightGrams ? `${row.weightGrams.toFixed(3)} g` : '-',
  },
  {
    title: t('projectiles.bc') || 'BC',
    key: 'bc',
    render: (row) => row.bc ? `${row.bc.toFixed(3)} ${row.bcDragModel === 'G7' ? 'G7' : 'G1'}` : '-',
  },
  {
    title: t('projectiles.diameter') || 'Ø (mm)',
    key: 'diameterMM',
    render: (row) => row.diameterMM ? `${row.diameterMM.toFixed(2)}` : '-',
    mono: true,
  },
  {
    title: 'Actions',
    key: 'actions',
    align: 'center',
    render: (row) => h(WSpace, { size: 8 }, {
      default: () => [
        h(WButton, {
          variant: 'quiet',
          size: 'small',
          onClick: () => openEditModal(row),
        }, { default: () => h('span', { class: 'mdi mdi-pencil' }) }),
        h(WButton, {
          variant: 'danger',
          size: 'small',
          onClick: () => handleDeleteProjectile(row),
        }, { default: () => h('span', { class: 'mdi mdi-delete' }) }),
      ],
    }),
  },
];

// Load projectiles
const loadProjectiles = async () => {
  loading.value = true;
  try {
    const fn = getBinding('ProjectileListProjectiles');
    if (!fn) {
      projectiles.value = [];
      return;
    }
    const result = await fn();
    const parsed = parseWailsResult(result);
    if (parsed?.success) {
      projectiles.value = parsed.data || [];
    } else {
      message.error(parsed?.error || t('common.error') || 'Error loading projectiles');
    }
  } catch (err) {
    message.error(err.message || 'Failed to load projectiles');
  } finally {
    loading.value = false;
  }
};

// Create projectile
const handleCreateProjectile = async () => {
  if (!createFormRef.value) return;

  try {
    await createFormRef.value.validate();
    creating.value = true;

    const fn = getBinding('ProjectileCreateProjectile');
    if (!fn) {
      message.error('Backend not ready');
      return;
    }

    const result = await fn(
      createForm.value.name,
      createForm.value.weight,
      createForm.value.bc,
      createForm.value.diameterMM,
      createForm.value.bcDragModel
    );

    if (result?.success) {
      message.success(t('common.created') || 'Projectile created');
      showCreateModal.value = false;
      createForm.value = {
        name: '',
        weight: 0,
        bc: 0.5,
        diameterMM: 4.5,
        bcDragModel: 'G1',
      };
      await loadProjectiles();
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
const openEditModal = (projectile) => {
  editingProjectile.value = projectile;
  editForm.value = {
    name: projectile.name || '',
    weight: projectile.weightGrams || 0,
    bc: projectile.bc || 0.5,
    diameterMM: projectile.diameterMM || 4.5,
    bcDragModel: projectile.bcDragModel || 'G1',
  };
  showEditModal.value = true;
};

// Save projectile
const handleSaveProjectile = async () => {
  if (!editingProjectile.value) return;

  try {
    if (editFormRef.value) {
      await editFormRef.value.validate();
    }
    saving.value = true;

    const fn = getBinding('ProjectileUpdateProjectile');
    if (!fn) {
      message.error('Backend not ready');
      return;
    }

    const result = await fn(
      editingProjectile.value.id,
      editForm.value.name,
      editForm.value.weight,
      editForm.value.bc,
      editForm.value.diameterMM,
      editForm.value.bcDragModel
    );
    if (result?.success) {
      message.success(t('common.saved') || 'Projectile updated');
      showEditModal.value = false;
      await loadProjectiles();
    } else {
      message.error(result?.error);
    }
  } catch (err) {
    message.error(err.message);
  } finally {
    saving.value = false;
  }
};

// Delete projectile
const handleDeleteProjectile = (projectile) => {
  dialog.warning({
    title: t('common.delete') || 'Delete',
    content: `${t('common.deleteConfirm') || 'Delete'} "${projectile.name}"?`,
    positiveText: t('common.delete') || 'Delete',
    negativeText: t('common.cancel') || 'Cancel',
    onPositiveClick: async () => {
      try {
        const fn = getBinding('ProjectileDeleteProjectile');
        if (!fn) {
          message.error('Backend not ready');
          return;
        }
        const result = await fn(projectile.id);
        if (result?.success) {
          message.success(t('common.deleted') || 'Deleted');
          await loadProjectiles();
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
  await loadProjectiles();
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
