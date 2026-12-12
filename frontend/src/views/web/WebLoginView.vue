<script setup lang="ts">
// Web 登录页：品牌信息 + 登录表单容器，桌面端访问时回到主界面。
import { onMounted } from "vue";
import { useRouter } from "vue-router";
import { useI18n } from "vue-i18n";
import AppIcon from "../../components/common/AppIcon.vue";
import AppLogo from "../../components/common/AppLogo.vue";
import WebLoginForm from "../../components/web/WebLoginForm.vue";
import { useWebText } from "../../components/web/useWebText";
import { isDesktop } from "../../platform";

const router = useRouter();
const { t } = useI18n();
const w = useWebText();

onMounted(() => {
  if (isDesktop) void router.replace("/");
});
</script>

<template>
  <div class="login-page">
    <section class="card">
      <header class="brand">
        <div class="mark"><AppLogo :size="34" /></div>
        <div class="brand-text">
          <strong>{{ t("app.name") }}</strong>
          <span>{{ t("app.tagline") }}</span>
        </div>
      </header>

      <h1>{{ w("loginTitle") }}</h1>
      <p class="subtitle">{{ w("loginSubtitle") }}</p>

      <WebLoginForm />

      <p class="foot">{{ w("loginStorageHint") }}</p>
      <p class="foot muted">{{ w("localDataKept") }}</p>
    </section>
  </div>
</template>

<style scoped>
.login-page {
  height: 100%;
  overflow: auto;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 24px 16px;
  background: var(--bg);
}
.card {
  width: min(440px, 100%);
  padding: 22px 24px 18px;
  border: 1px solid var(--border);
  border-radius: 12px;
  background: var(--bg-elevated);
  box-shadow: var(--shadow-md);
}
.brand {
  display: flex;
  align-items: center;
  gap: 10px;
  padding-bottom: 14px;
}
.mark {
  width: 34px;
  height: 34px;
  border-radius: 9px;
  overflow: hidden;
  display: flex;
  align-items: center;
  justify-content: center;
  flex: none;
}
.brand-text {
  display: flex;
  flex-direction: column;
  min-width: 0;
}
.brand-text strong {
  font-size: calc(14px * var(--fs-scale, 1));
}
.brand-text span {
  font-size: calc(11.5px * var(--fs-scale, 1));
  color: var(--text-muted);
}
h1 {
  margin: 0;
  font-size: calc(18px * var(--fs-scale, 1));
  font-weight: 600;
}
.subtitle {
  margin: 6px 0 14px;
  font-size: calc(12.5px * var(--fs-scale, 1));
  line-height: 1.55;
  color: var(--text-secondary);
}
.foot {
  margin: 12px 0 0;
  font-size: calc(11px * var(--fs-scale, 1));
  line-height: 1.5;
  color: var(--text-muted);
}
.muted {
  color: var(--text-muted);
}
@media (max-width: 520px) {
  .login-page {
    padding: 12px;
    align-items: flex-start;
  }
  .card {
    padding: 18px 16px 14px;
  }
}
</style>