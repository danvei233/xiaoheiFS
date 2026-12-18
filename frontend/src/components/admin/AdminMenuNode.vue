<template>
  <t-menu-item v-if="!hasChildren" :key="node.key" :value="node.key" :class="itemClass">
    <component v-if="node.icon" :is="node.icon" />
    <span>{{ node.label }}</span>
  </t-menu-item>

  <t-submenu v-else :key="node.key" :value="node.key">
    <template #title>
      <component v-if="node.icon" :is="node.icon" />
      <span>{{ node.label }}</span>
    </template>
    <AdminMenuNode v-for="child in node.children" :key="child.key" :node="child" :variant="variant" />
  </t-submenu>
</template>

<script setup lang="ts">
import { computed } from "vue";

defineOptions({ name: "AdminMenuNode" });

type MenuNode = {
  key: string;
  label: string;
  icon?: unknown;
  children?: MenuNode[];
};

const props = defineProps<{
  node: MenuNode;
  variant?: "default" | "drawer";
}>();

const hasChildren = computed(() => Array.isArray(props.node.children) && props.node.children.length > 0);
const itemClass = computed(() => (props.variant === "drawer" ? "drawer-menu-item" : undefined));
</script>
