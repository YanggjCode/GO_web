<script setup lang="ts">
import { MessagePlugin } from "tdesign-vue-next";
import { onMounted, ref } from "vue";
import { useRouter } from "vue-router";

import { listTodos } from "@/api/todos";

const router = useRouter();
const total = ref(0);
const openCount = ref(0);
const doneCount = ref(0);

onMounted(async () => {
  try {
    const todos = await listTodos();
    total.value = todos.length;
    doneCount.value = todos.filter((item) => item.done).length;
    openCount.value = total.value - doneCount.value;
  } catch (err) {
    MessagePlugin.error(err instanceof Error ? err.message : "加载失败");
  }
});

function jump(done: string) {
  void router.push({ path: "/todos", query: done ? { done } : {} });
}
</script>

<template>
  <t-row :gutter="16">
    <t-col :span="4">
      <t-card class="stat" hover-shadow @click="jump('')">
        <p class="label">全部</p>
        <p class="value">{{ total }}</p>
      </t-card>
    </t-col>
    <t-col :span="4">
      <t-card class="stat" hover-shadow @click="jump('false')">
        <p class="label">未完成</p>
        <p class="value">{{ openCount }}</p>
      </t-card>
    </t-col>
    <t-col :span="4">
      <t-card class="stat" hover-shadow @click="jump('true')">
        <p class="label">已完成</p>
        <p class="value">{{ doneCount }}</p>
      </t-card>
    </t-col>
  </t-row>
  <p class="hint">点卡片会跳到对应筛选后的待办列表。</p>
</template>

<style scoped>
.stat {
  cursor: pointer;
}
.label {
  margin: 0;
  color: var(--td-text-color-secondary, #86909c);
}
.value {
  margin: 8px 0 0;
  font-size: 28px;
  font-weight: 700;
  color: var(--td-brand-color, #0052d9);
}
.hint {
  margin: 16px 0 0;
  color: var(--td-text-color-secondary, #86909c);
}
</style>
