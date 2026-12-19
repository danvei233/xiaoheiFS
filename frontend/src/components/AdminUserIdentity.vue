<script setup>
import AccountAvatar from '@/components/AccountAvatar.vue';
import { computed, inject, watch } from 'vue';
const props = defineProps({ id: [Number, String] });
const { hasPermission, identities, requestIdentity } = inject('adminConsole');
const uid = computed(() => Number(props.id));
const allowed = computed(() => hasPermission('user.list'));
const user = computed(() => allowed.value && identities.get(uid.value));
watch([uid, allowed], ([id, canRead]) => {
  if (canRead && Number.isSafeInteger(id) && id > 0) requestIdentity(id);
}, { immediate: true });
</script>

<template>
  <span v-if="uid > 0" class="customer">
    <AccountAvatar v-if="user" :account="user" size="26px" />
    <span>
      <span v-if="user" class="name" :title="user.username">{{ user.username }}</span>
      <span class="uid">ID {{ uid }}</span>
    </span>
  </span>
  <span v-else>—</span>
</template>

<style scoped>
.customer { display: inline-flex; align-items: center; gap: 8px; max-width: 100%; vertical-align: middle; text-align: left; }
.customer .t-avatar { flex: none; }
.customer > span:last-child { min-width: 0; }
.name { display: block; line-height: 20px; color: var(--td-text-color-primary); overflow-wrap: anywhere; white-space: normal; }
.uid { display: block; line-height: 17px; font-size: 12px; color: var(--td-text-color-secondary); }
</style>
