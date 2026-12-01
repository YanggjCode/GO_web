<script setup lang="ts">
import { MessagePlugin, type FormProps } from "tdesign-vue-next";
import { reactive, ref } from "vue";
import { useRouter } from "vue-router";

import { login } from "@/api/auth";
import { setToken } from "@/api/token";

const router = useRouter();
const loading = ref(false);
const form = reactive({
  username: "demo",
  password: "123456",
});

const onSubmit: FormProps["onSubmit"] = async ({ validateResult, firstError }) => {
  if (validateResult !== true || firstError) {
    return;
  }
  loading.value = true;
  try {
    const data = await login(form.username.trim(), form.password);
    setToken(data.token);
    await router.push("/overview");
  } catch (err) {
    MessagePlugin.error(err instanceof Error ? err.message : "登录失败");
  } finally {
    loading.value = false;
  }
}
</script>

<template>
  <div class="login-page">
    <t-card class="login-card" title="登录">
      <p class="sub">第 9 步：Vue + TDesign。账号 demo / 123456，对照 other / 123456。</p>
      <t-form :data="form" @submit="onSubmit">
        <t-form-item label="用户名" name="username">
          <t-input v-model="form.username" autocomplete="username" />
        </t-form-item>
        <t-form-item label="密码" name="password">
          <t-input v-model="form.password" type="password" autocomplete="current-password" />
        </t-form-item>
        <t-form-item>
          <t-button theme="primary" type="submit" block :loading="loading">登录</t-button>
        </t-form-item>
      </t-form>
    </t-card>
  </div>
</template>

<style scoped>
.login-page {
  min-height: 100vh;
  display: grid;
  place-items: center;
  background: linear-gradient(160deg, #001529 0%, #0b4a9b 100%);
}
.login-card {
  width: min(400px, calc(100% - 32px));
}
.sub {
  margin: 0 0 16px;
  color: var(--td-text-color-secondary, #86909c);
  font-size: 13px;
}
</style>
