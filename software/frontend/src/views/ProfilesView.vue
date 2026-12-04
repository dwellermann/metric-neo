<template>
  <div class="page">
    <WCard>
      <template #header>
        <div class="header">
          <span class="mdi mdi-pistol"></span>
          <span>{{ t('profiles.title') }}</span>
        </div>
      </template>

      <template #header-extra>
        <WButton variant="primary" :disabled="loading" @click="showCreateModal = true">
          {{ t('profiles.createNew') || 'New Profile' }}
        </WButton>
      </template>

      <!-- Profiles Table -->
      <WTable :columns="columns" :data="profiles" :pagination="false" />
    </WCard>

    <!-- Create Profile Modal -->
    <WModal v-model:show="showCreateModal" :title="t('profiles.createNew') || 'New Profile'">
      <WForm ref="createFormRef" :model="createForm" :rules="formRules">
        <WFormItem :label="t('profiles.name') || 'Name'" path="name">
          <WInput v-model="createForm.name" placeholder="e.g., My Rifle" />
        </WFormItem>
        <WFormItem :label="t('profiles.category') || 'Category'" path="category">
          <WSelect v-model="createForm.category" :options="categoryOptions" />
        </WFormItem>
        <WFormItem :label="t('profiles.barrelLength') || 'Barrel Length (mm)'" path="barrelLength">
          <WNumberField v-model="createForm.barrelLength" :min="0" />
        </WFormItem>
        <WFormItem :label="t('profiles.triggerWeight') || 'Trigger Weight (g)'" path="triggerWeight">
          <WNumberField v-model="createForm.triggerWeight" :min="0" />
        </WFormItem>
        <WFormItem :label="t('profiles.sightHeight') || 'Sight Height (mm)'" path="sightHeight">
          <WNumberField v-model="createForm.sightHeight" :min="0" />
        </WFormItem>
        <WDivider />
        <WFormItem :label="t('profiles.hasOptics') || 'Has Optics'" path="hasOptics">
          <WSwitch v-model="createForm.hasOptics" />
        </WFormItem>
        <div v-if="createForm.hasOptics">
          <WFormItem :label="t('profiles.opticType') || 'Optic Type'" path="opticType">
            <WSelect v-model="createForm.opticType" :options="opticTypeOptions" />
          </WFormItem>
          <WFormItem :label="t('profiles.modelName') || 'Model Name'" path="modelName">
            <WInput v-model="createForm.modelName" />
          </WFormItem>
          <WFormItem :label="t('profiles.opticWeight') || 'Weight (g)'" path="opticWeight">
            <WNumberField v-model="createForm.opticWeight" :min="0" />
          </WFormItem>
          <WFormItem :label="t('profiles.minMagnification') || 'Min Magnification'" path="minMagnification">
            <WNumberField v-model="createForm.minMagnification" :min="0" :step="0.1" />
          </WFormItem>
          <WFormItem :label="t('profiles.maxMagnification') || 'Max Magnification'" path="maxMagnification">
            <WNumberField v-model="createForm.maxMagnification" :min="0" :step="0.1" />
          </WFormItem>
        </div>
      </WForm>

      <template #footer>
        <WSpace>
          <WButton variant="quiet" @click="showCreateModal = false">{{ t('common.cancel') || 'Cancel' }}</WButton>
          <WButton variant="primary" :disabled="creating" @click="handleCreateProfile">
            {{ t('common.create') || 'Create' }}
          </WButton>
        </WSpace>
      </template>
    </WModal>

    <!-- Edit Profile Modal -->
    <WModal v-model:show="showEditModal" :title="t('profiles.editProfile') || 'Edit Profile'">
      <WForm v-if="editingProfile" ref="editFormRef" :model="editForm" :rules="editFormRules">
        <WFormItem :label="t('profiles.name') || 'Name'" path="name">
          <WInput v-model="editForm.name" />
        </WFormItem>
        <WFormItem :label="t('profiles.category') || 'Category'" path="category">
          <WSelect v-model="editForm.category" :options="categoryOptions" />
        </WFormItem>
        <WFormItem :label="t('profiles.barrelLength') || 'Barrel Length (mm)'" path="barrelLength">
          <WNumberField v-model="editForm.barrelLength" :min="0" />
        </WFormItem>
        <WFormItem :label="t('profiles.triggerWeight') || 'Trigger Weight (g)'" path="triggerWeight">
          <WNumberField v-model="editForm.triggerWeight" :min="0" />
        </WFormItem>
        <WFormItem :label="t('profiles.sightHeight') || 'Sight Height (mm)'" path="sightHeight">
          <WNumberField v-model="editForm.sightHeight" :min="0" />
        </WFormItem>
        <WDivider />
        <WFormItem :label="t('profiles.hasOptics') || 'Has Optics'" path="hasOptics">
          <WSwitch v-model="editForm.hasOptics" />
        </WFormItem>
        <div v-if="editForm.hasOptics">
          <WFormItem :label="t('profiles.selectOptic') || 'Select Optic'" path="sightId">
            <WSelect v-model="editForm.sightId" :options="sightOptions" />
          </WFormItem>
        </div>
        <WDivider />
        <WFormItem :label="t('profiles.twistRate') || 'Twist Rate (mm)'" path="twistRate">
          <WNumberField v-model="editForm.twistRate" :min="0" :step="0.1" />
        </WFormItem>
      </WForm>

      <template #footer>
        <WSpace>
          <WButton variant="quiet" @click="showEditModal = false">{{ t('common.cancel') || 'Cancel' }}</WButton>
          <WButton variant="primary" :disabled="saving" @click="handleSaveProfile">
            {{ t('common.save') || 'Save' }}
          </WButton>
        </WSpace>
      </template>
    </WModal>
  </div>
</template>

<script setup>
import { ref, computed, h, onMounted } from 'vue';
import { useI18n } from 'vue-i18n';
import { getBinding } from '../api.js';
import { useDialog } from '../composables/confirm.js';
import { useMessage } from '../composables/message.js';
import { WButton, WCard, WForm, WFormItem, WInput, WNumberField, WModal, WSelect, WTable, WSpace, WSwitch, WDivider } from '../components/ui';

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

const profiles = ref([]);
const sights = ref([]);
const loading = ref(true);
const creating = ref(false);
const saving = ref(false);

const showCreateModal = ref(false);
const showEditModal = ref(false);
const editingProfile = ref(null);

const createFormRef = ref(null);
const editFormRef = ref(null);

const categoryOptions = [
  { label: 'Air Rifle', value: 'air_rifle' },
  { label: 'Air Pistol', value: 'air_pistol' },
  { label: 'Bow', value: 'bow' },
  { label: 'Firearm', value: 'firearm' },
];

const opticTypeOptions = [
  { label: 'Scope', value: 'scope' },
  { label: 'Red Dot', value: 'red_dot' },
  { label: 'Diopter', value: 'diopter' },
  { label: 'Open Sights', value: 'open_sights' },
];

const sightOptions = computed(() =>
  sights.value.map((sight) => ({
    label: `${sight.modelName} (${sight.type})`,
    value: sight.id,
  }))
);

const createForm = ref({
  name: '',
  category: 'air_rifle',
  barrelLength: 0,
  triggerWeight: 0,
  sightHeight: 0,
  hasOptics: false,
  opticType: 'scope',
  modelName: '',
  opticWeight: 0,
  minMagnification: 1,
  maxMagnification: 10,
});

const editForm = ref({
  name: '',
  category: 'air_rifle',
  barrelLength: 0,
  triggerWeight: 0,
  sightHeight: 0,
  hasOptics: false,
  sightId: null,
  twistRate: null,
});

const formRules = {
  name: {
    required: true,
    message: t('validation.required') || 'Name is required',
    trigger: 'blur',
  },
  modelName: {
    required: (rule, value) => {
      if (createForm.value.hasOptics && !value) {
        return new Error(t('validation.required') || 'Model name is required');
      }
      return true;
    },
    trigger: 'blur',
  },
};

const editFormRules = {
  name: {
    required: true,
    message: t('validation.required') || 'Name is required',
    trigger: 'blur',
  },
  category: {
    required: true,
    message: t('validation.required') || 'Category is required',
    trigger: 'change',
  },
  sightId: {
    required: (rule, value) => {
      if (editForm.value.hasOptics && !value) {
        return new Error(t('validation.required') || 'Optic is required');
      }
      return true;
    },
    trigger: 'change',
  },
};

const columns = [
  {
    title: t('profiles.name') || 'Name',
    key: 'name',
  },
  {
    title: t('profiles.category') || 'Category',
    key: 'category',
    render: (row) => row.category?.replace(/_/g, ' ') || '-',
  },
  {
    title: t('profiles.barrelLength') || 'Barrel',
    key: 'barrelLengthMM',
    render: (row) => row.barrelLengthMM ? `${row.barrelLengthMM.toFixed(1)} mm` : '-',
  },
  {
    title: t('profiles.triggerWeight') || 'Trigger',
    key: 'triggerWeightG',
    render: (row) => row.triggerWeightG ? `${row.triggerWeightG.toFixed(1)} g` : '-',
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
          onClick: () => handleDeleteProfile(row),
        }, { default: () => h('span', { class: 'mdi mdi-delete' }) }),
      ],
    }),
  },
];

// Load profiles
const loadProfiles = async () => {
  loading.value = true;
  try {
    const fn = getBinding('ProfileListProfiles');
    if (!fn) {
      profiles.value = [];
      return;
    }
    const result = await fn();
    const parsed = parseWailsResult(result);
    if (parsed?.success) {
      profiles.value = parsed.data || [];
    } else {
      message.error(parsed?.error || t('common.error') || 'Error loading profiles');
    }
  } catch (err) {
    message.error(err.message || 'Failed to load profiles');
  } finally {
    loading.value = false;
  }
};

// Load sights
const loadSights = async () => {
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
    }
  } catch (err) {
    // ignore for now
  }
};

// Create profile
const handleCreateProfile = async () => {
  if (!createFormRef.value) return;

  try {
    await createFormRef.value.validate();
    creating.value = true;

    const fn = getBinding('ProfileCreateProfile');
    if (!fn) {
      message.error('Backend not ready');
      return;
    }

    const result = await fn(
      createForm.value.name,
      createForm.value.category,
      createForm.value.barrelLength,
      createForm.value.triggerWeight,
      createForm.value.sightHeight
    );

    if (result?.success) {
      if (createForm.value.hasOptics) {
        const setOptic = getBinding('ProfileSetOptic');
        if (!setOptic) {
          message.error('Backend not ready');
          return;
        }
        const opticResult = await setOptic(
          result.data.id,
          createForm.value.opticType,
          createForm.value.modelName,
          createForm.value.opticWeight,
          createForm.value.minMagnification,
          createForm.value.maxMagnification
        );
        if (!opticResult?.success) {
          message.error(opticResult?.error);
          return;
        }
      }
      message.success(t('common.created') || 'Profile created');
      showCreateModal.value = false;
      createForm.value = {
        name: '',
        category: 'air_rifle',
        barrelLength: 0,
        triggerWeight: 0,
        sightHeight: 0,
        hasOptics: false,
        opticType: 'scope',
        modelName: '',
        opticWeight: 0,
        minMagnification: 1,
        maxMagnification: 10,
      };
      await loadProfiles();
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
const openEditModal = (profile) => {
  editingProfile.value = profile;
  editForm.value = {
    name: profile.name || '',
    category: profile.category || 'air_rifle',
    barrelLength: profile.barrelLengthMM || 0,
    triggerWeight: profile.triggerWeightG || 0,
    sightHeight: profile.sightHeightMM || 0,
    hasOptics: !!profile.optic || !!profile.opticID,
    sightId: profile.opticID || null,
    twistRate: profile.twistRateMM || null,
  };
  showEditModal.value = true;
};

// Save profile (optics + twist rate)
const handleSaveProfile = async () => {
  if (!editingProfile.value) return;

  try {
    if (editFormRef.value) {
      await editFormRef.value.validate();
    }
    saving.value = true;

    const updateFn = getBinding('ProfileUpdateProfile');
    if (!updateFn) {
      message.error('Backend not ready');
      return;
    }

    const updateResult = await updateFn(
      editingProfile.value.id,
      editForm.value.name,
      editForm.value.category,
      editForm.value.barrelLength,
      editForm.value.triggerWeight,
      editForm.value.sightHeight
    );
    if (!updateResult?.success) {
      message.error(updateResult?.error);
      return;
    }

    // Handle optics linking/removal
    if (editForm.value.hasOptics) {
      // Benutzer will Optik, aber hat keine ausgewählt
      if (!editForm.value.sightId) {
        // Falls vorher eine Optik da war, entfernen
        if (editingProfile.value.optic || editingProfile.value.opticID) {
          const fn = getBinding('ProfileRemoveOptic');
          if (!fn) {
            message.error('Backend not ready');
            return;
          }
          const removeResult = await fn(editingProfile.value.id);
          if (!removeResult?.success) {
            message.error(removeResult?.error);
            return;
          }
        }
      } else {
        // Benutzer hat eine Optik ausgewählt
        const fn = getBinding('ProfileLinkOpticByID');
        if (!fn) {
          message.error('Backend not ready');
          return;
        }
        const opticResult = await fn(editingProfile.value.id, editForm.value.sightId);
        if (!opticResult?.success) {
          message.error(opticResult?.error);
          return;
        }
      }
    } else {
      // Benutzer hat hasOptics auf false gesetzt - Optik entfernen
      if (editingProfile.value.optic || editingProfile.value.opticID) {
        const fn = getBinding('ProfileRemoveOptic');
        if (!fn) {
          message.error('Backend not ready');
          return;
        }
        const removeResult = await fn(editingProfile.value.id);
        if (!removeResult?.success) {
          message.error(removeResult?.error);
          return;
        }
      }
    }

    // Handle twist rate
    if (editForm.value.twistRate !== null && editForm.value.twistRate !== undefined) {
      const fn = getBinding('ProfileSetTwistRate');
      if (!fn) {
        message.error('Backend not ready');
        return;
      }
      const twistResult = await fn(editingProfile.value.id, editForm.value.twistRate);
      if (!twistResult?.success) {
        message.error(twistResult?.error);
        return;
      }
    } else if (editingProfile.value.twistRateMM !== null && editingProfile.value.twistRateMM !== undefined) {
      const fn = getBinding('ProfileRemoveTwistRate');
      if (!fn) {
        message.error('Backend not ready');
        return;
      }
      const twistResult = await fn(editingProfile.value.id);
      if (!twistResult?.success) {
        message.error(twistResult?.error);
        return;
      }
    }

    message.success(t('common.saved') || 'Profile updated');
    showEditModal.value = false;
    await loadProfiles();
  } catch (err) {
    message.error(err.message);
  } finally {
    saving.value = false;
  }
};

// Delete profile
const handleDeleteProfile = (profile) => {
  dialog.warning({
    title: t('common.delete') || 'Delete',
    content: `${t('common.deleteConfirm') || 'Delete'} "${profile.name}"?`,
    positiveText: t('common.delete') || 'Delete',
    negativeText: t('common.cancel') || 'Cancel',
    onPositiveClick: async () => {
      try {
        const fn = getBinding('ProfileDeleteProfile');
        if (!fn) {
          message.error('Backend not ready');
          return;
        }
        const result = await fn(profile.id);
        if (result?.success) {
          message.success(t('common.deleted') || 'Deleted');
          await loadProfiles();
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
  await loadProfiles();
});
</script>

<style scoped>
.page {
  max-width: 1200px;
  margin: 0 auto;
}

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
