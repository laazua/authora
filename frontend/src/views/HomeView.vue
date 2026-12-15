<script setup lang="ts">
import { useRouter } from "vue-router";
import { useAuthStore } from "../stores/auth";

const auth = useAuthStore();
const router = useRouter();

async function onLogout() {
  await auth.logout();
  await router.replace("/login");
}
</script>

<template>
  <main style="max-width: 800px; margin: 40px auto; font-family: sans-serif;">
    <header style="display:flex; justify-content:space-between; align-items:center; gap:16px;">
      <div>
        <h1 style="margin:0;">Authora</h1>
        <p style="margin:4px 0 0; color:#555;">Identity & access platform</p>
      </div>
      <button type="button" @click="onLogout">退出登录</button>
    </header>

    <section style="margin-top:24px;">
      <h2>当前用户</h2>
      <p v-if="auth.user">
        {{ auth.user.display_name }} ({{ auth.user.username }}) · {{ auth.user.status }}
      </p>
      <p v-else>未加载用户信息。</p>
    </section>

    <section style="margin-top:24px;">
      <h2>Authora 权限</h2>
      <ul v-if="auth.permissions.length">
        <li v-for="p in auth.permissions" :key="`${p.resource_code}:${p.action_code}`">
          {{ p.resource_code }}:{{ p.action_code }}
        </li>
      </ul>
      <p v-else>当前无权限。</p>
    </section>
  </main>
</template>
