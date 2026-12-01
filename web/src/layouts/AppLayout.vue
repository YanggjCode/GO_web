<script setup lang="ts">
import { onMounted, ref } from "vue";
import { useRoute, useRouter } from "vue-router";

import { fetchMe } from "@/api/auth";
import { clearToken } from "@/api/token";

const route = useRoute();
const router = useRouter();
const username = ref("");

onMounted(async () => {
  const me = await fetchMe();
  username.value = me.username;
});

function onMenuChange(value: string | number) {
  void router.push(String(value));
}

function logout() {
  clearToken();
  void router.push("/login");
}
</script>

<template>
  <t-layout class="shell">
    <t-aside width="220px" class="aside">
      <div class="brand">GO_web</div>
      <t-menu theme="dark" :value="route.path" @change="onMenuChange">
        <t-menu-item value="/overview">概览</t-menu-item>
        <t-menu-item value="/todos">待办</t-menu-item>
      </t-menu>
    </t-aside>
    <t-layout>
      <t-header class="header">
        <h1>{{ route.name === "todos" ? "待办" : "概览" }}</h1>
        <div class="header-right">
          <span>{{ username }}</span>
          <t-button variant="outline" theme="default" @click="logout">退出</t-button>
        </div>
      </t-header>
      <t-content class="content">
        <router-view />
      </t-content>
    </t-layout>
  </t-layout>
</template>

<style scoped>
.shell {
  min-height: 100vh;
}
.aside {
  background: #001529;
}
.brand {
  color: #fff;
  font-size: 18px;
  font-weight: 700;
  padding: 20px 16px 12px;
}
.header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  background: #fff;
  border-bottom: 1px solid var(--td-component-border, #e7e7e7);
  padding: 0 24px;
}
.header h1 {
  margin: 0;
  font-size: 18px;
  font-weight: 600;
}
.header-right {
  display: flex;
  align-items: center;
  gap: 12px;
}
.content {
  padding: 24px;
  background: #f3f3f3;
}
</style>
