<script setup lang="ts">
import { ref } from "vue";
import { useRouter, useRoute } from "vue-router";
import { useAuthStore } from "../stores/auth";

const auth = useAuthStore();
const router = useRouter();
const route = useRoute();

const username = ref("");
const password = ref("");
const error = ref("");
const loading = ref(false);

async function onSubmit() {
  error.value = "";
  loading.value = true;
  try {
    await auth.login(username.value, password.value);
    const redirect = typeof route.query.redirect === "string" ? route.query.redirect : "/";
    await router.replace(redirect);
  } catch {
    error.value = "登录失败，请检查用户名或密码。";
  } finally {
    loading.value = false;
  }
}
</script>

<template>
  <main style="max-width: 360px; margin: 80px auto; font-family: sans-serif;">
    <h1>Authora 登录</h1>
    <form @submit.prevent="onSubmit">
      <label style="display:block; margin: 12px 0 4px;">
        用户名
        <input v-model="username" required autocomplete="username" style="display:block; width:100%; padding:8px;" />
      </label>
      <label style="display:block; margin: 12px 0 4px;">
        密码
        <input v-model="password" type="password" required autocomplete="current-password" style="display:block; width:100%; padding:8px;" />
      </label>
      <p v-if="error" role="alert" style="color:#b00020;">{{ error }}</p>
      <button type="submit" :disabled="loading" style="margin-top:16px; padding:8px 16px;">
        {{ loading ? "登录中..." : "登录" }}
      </button>
    </form>
  </main>
</template>
