<script setup lang="ts">
import { MessagePlugin, type PrimaryTableCol } from "tdesign-vue-next";
import { onMounted, ref, watch } from "vue";
import { useRoute } from "vue-router";

import { createTodo, deleteTodo, listTodos, updateTodo, type Todo } from "@/api/todos";

const route = useRoute();
const keyword = ref("");
const doneFilter = ref("");
const title = ref("");
const todos = ref<Todo[]>([]);
const loading = ref(false);

const columns: PrimaryTableCol<Todo>[] = [
  { colKey: "done", title: "完成", width: 80 },
  { colKey: "title", title: "标题" },
  { colKey: "created_at", title: "创建时间", width: 180 },
  { colKey: "op", title: "操作", width: 80 },
];

watch(
  () => route.query.done,
  (value) => {
    doneFilter.value = typeof value === "string" ? value : "";
    void load();
  },
);

onMounted(() => {
  const value = route.query.done;
  doneFilter.value = typeof value === "string" ? value : "";
  void load();
});

async function load() {
  loading.value = true;
  try {
    todos.value = await listTodos({
      keyword: keyword.value.trim(),
      done: doneFilter.value,
    });
  } catch (err) {
    MessagePlugin.error(err instanceof Error ? err.message : "加载失败");
  } finally {
    loading.value = false;
  }
}

async function addTodo() {
  try {
    await createTodo(title.value);
    title.value = "";
    await load();
  } catch (err) {
    MessagePlugin.error(err instanceof Error ? err.message : "添加失败");
  }
}

async function toggle(row: Todo, checked: boolean) {
  try {
    await updateTodo(row.id, { done: checked });
    await load();
  } catch (err) {
    MessagePlugin.error(err instanceof Error ? err.message : "更新失败");
  }
}

async function remove(row: Todo) {
  try {
    await deleteTodo(row.id);
    await load();
  } catch (err) {
    MessagePlugin.error(err instanceof Error ? err.message : "删除失败");
  }
}

function formatTime(value: string): string {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) {
    return "";
  }
  const pad = (n: number) => String(n).padStart(2, "0");
  return (
    date.getFullYear() +
    "-" +
    pad(date.getMonth() + 1) +
    "-" +
    pad(date.getDate()) +
    " " +
    pad(date.getHours()) +
    ":" +
    pad(date.getMinutes())
  );
}
</script>

<template>
  <t-space direction="vertical" size="medium" style="width: 100%">
    <t-space>
      <t-input v-model="keyword" placeholder="按标题搜索" style="width: 240px" @enter="load" />
      <t-button theme="primary" @click="load">搜索</t-button>
    </t-space>
    <t-radio-group v-model="doneFilter" variant="default-filled" @change="load">
      <t-radio-button value="">全部</t-radio-button>
      <t-radio-button value="false">未完成</t-radio-button>
      <t-radio-button value="true">已完成</t-radio-button>
    </t-radio-group>
    <t-space>
      <t-input v-model="title" placeholder="新待办标题" style="width: 320px" @enter="addTodo" />
      <t-button theme="primary" @click="addTodo">添加</t-button>
    </t-space>
    <t-table
      row-key="id"
      :data="todos"
      :columns="columns"
      :loading="loading"
      :empty="keyword || doneFilter ? '没有匹配的待办' : '暂无待办'"
    >
      <template #done="{ row }">
        <t-checkbox :checked="row.done" @change="(checked: boolean) => toggle(row, checked)" />
      </template>
      <template #created_at="{ row }">
        {{ formatTime(row.created_at) }}
      </template>
      <template #op="{ row }">
        <t-link theme="danger" hover="color" @click="remove(row)">删除</t-link>
      </template>
    </t-table>
    <p class="count">共 {{ todos.length }} 条</p>
  </t-space>
</template>

<style scoped>
.count {
  margin: 0;
  color: var(--td-text-color-secondary, #86909c);
}
</style>
