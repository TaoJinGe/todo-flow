<script setup lang="ts">
// Web 登录 / 注册表单：服务器地址、邮箱、密码、设备名、测试连接与登录态建立。
import { computed, onMounted, ref } from "vue";
import { useRouter } from "vue-router";
import { useI18n } from "vue-i18n";
import { useWebText } from "./useWebText";
import { isDesktop } from "../../platform";
import { errorText, useSettingsStore } from "../../stores/settings";
import { useSyncStore } from "../../stores/sync";
import { useUiStore } from "../../stores/ui";

type Mode = "login" | "register";

const router = useRouter();
const { t } = useI18n();
const w = useWebText();
const settings = useSettingsStore();
const sync = useSyncStore();
const ui = useUiStore();

const mode = ref<Mode>("login");
const serverUrl = ref("");
const email = ref("");
const password = ref("");
const deviceName = ref("");
const busy = ref(false);
const testing = ref(false);
const error = ref("");
const notice = ref("");

const actionLabel = computed(() => (mode.value === "login" ? w("loginAction") : w("registerAction")));

onMounted(async () => {
  if (isDesktop) return;
  if (!settings.loaded) await settings.load();
  if (!serverUrl.value) serverUrl.value = settings.values["sync.serverURL"] ?? "";
  if (!email.value) email.value = settings.values["sync.email"] ?? "";
  if (!deviceName.value) deviceName.value = settings.values["sync.deviceName"] || w("browserDevice");
});

function switchMode(next: Mode) {
  if (mode.value === next) return;
  mode.value = next;
  error.value = "";
  notice.value = "";
}

function validate(): string {
  if (!serverUrl.value.trim()) return t("sync.needServerUrl");
  if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email.value.trim())) return w("invalidEmail");
  if (!password.value) return w("passwordRequired");
  if (password.value.length < 8) return w("passwordTooShort");
  return "";
}

async function submit() {
  const message = validate();
  if (message) {
    error.value = message;
    return;
  }
  busy.value = true;
  error.value = "";
  notice.value = "";
  try {
    const server = serverUrl.value.trim();
    const account = email.value.trim();
    if (mode.value === "login") {
      await sync.login(server, account, password.value, deviceName.value.trim());
    } else {
      await sync.register(server, account, password.value, deviceName.value.trim());
    }
    password.value = "";
    ui.toast(t(mode.value === "login" ? "sync.loginSuccess" : "sync.registerSuccess"), "success");
    await router.replace("/");
  } catch (err) {
    error.value = errorText(err);
  } finally {
    busy.value = false;
  }
}

async function testConnection() {
  error.value = "";
  notice.value = "";
  if (!serverUrl.value.trim()) {
    error.value = t("sync.needServerUrl");
    return;
  }
  testing.value = true;
  try {
    await sync.testConnection(serverUrl.value.trim());
    notice.value = w("testOk");
  } catch (err) {
    error.value = errorText(err);
  } finally {
    testing.value = false;
  }
}
</script>

<template>
  <div class="tabs" role="tablist">
    <button
      type="button"
      class="tab"
      :class="{ active: mode === 'login' }"
      role="tab"
      :aria-selected="mode === 'login'"
      @click="switchMode('login')"
    >
      {{ t("sync.login") }}
    </button>
    <button
      type="button"
      class="tab"
      :class="{ active: mode === 'register' }"
      role="tab"
      :aria-selected="mode === 'register'"
      @click="switchMode('register')"
    >
      {{ t("sync.register") }}
    </button>
  </div>

  <form class="form" @submit.prevent="submit">
    <label class="field">
      <span>{{ t("sync.serverUrl") }}</span>
      <input
        v-model="serverUrl"
        type="url"
        required
        autocomplete="off"
        spellcheck="false"
        :placeholder="t('sync.serverUrlPlaceholder')"
      />
    </label>
    <p class="hint">{{ w("serverHint") }}</p>

    <label class="field">
      <span>{{ t("sync.email") }}</span>
      <input
        v-model="email"
        type="email"
        required
        autocomplete="username"
        spellcheck="false"
        placeholder="name@example.com"
      />
    </label>

    <label class="field">
      <span>{{ t("sync.password") }}</span>
      <input
        v-model="password"
        type="password"
        required
        :autocomplete="mode === 'login' ? 'current-password' : 'new-password'"
        :placeholder="mode === 'register' ? w('passwordHint') : ''"
      />
    </label>
    <p v-if="mode === 'register'" class="hint">{{ w("registerHint") }}</p>

    <label class="field">
      <span>{{ t("sync.deviceName") }}</span>
      <input v-model="deviceName" autocomplete="off" :placeholder="w('browserDevice')" />
    </label>

    <p v-if="error" class="message error" role="alert">{{ error }}</p>
    <p v-else-if="notice" class="message notice">{{ notice }}</p>

    <div class="actions">
      <button type="button" class="btn-ghost" :disabled="busy || testing" @click="testConnection">
        {{ testing ? w("testing") : t("sync.testConnection") }}
      </button>
      <button type="submit" class="btn-primary" :disabled="busy || testing">
        {{ busy ? t("common.loading") : actionLabel }}
      </button>
    </div>
  </form>
</template>

<style scoped>
.tabs {
  display: flex;
  gap: 4px;
  padding: 3px;
  border-radius: 8px;
  background: var(--bg);
  border: 1px solid var(--border);
  margin-bottom: 14px;
}
.tab {
  flex: 1;
  height: 30px;
  font-size: calc(12.5px * var(--fs-scale, 1));
  color: var(--text-secondary);
  border-radius: 6px;
}
.tab.active {
  background: var(--bg-active);
  color: var(--text);
  font-weight: 500;
}
.form {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.field {
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.field > span {
  font-size: calc(12px * var(--fs-scale, 1));
  color: var(--text-muted);
}
.field input {
  width: 100%;
  height: 34px;
}
.hint {
  margin: 0;
  font-size: calc(11.5px * var(--fs-scale, 1));
  line-height: 1.5;
  color: var(--text-muted);
}
.message {
  margin: 2px 0 0;
  padding: 7px 9px;
  border-radius: 7px;
  font-size: calc(12px * var(--fs-scale, 1));
  line-height: 1.5;
  word-break: break-word;
}
.message.error {
  color: var(--danger);
  background: color-mix(in srgb, var(--danger) 10%, transparent);
  border: 1px solid color-mix(in srgb, var(--danger) 32%, transparent);
}
.message.notice {
  color: var(--success);
  background: color-mix(in srgb, var(--success) 10%, transparent);
  border: 1px solid color-mix(in srgb, var(--success) 32%, transparent);
}
.actions {
  display: flex;
  gap: 8px;
  padding-top: 6px;
}
.actions button {
  height: 34px;
  font-size: calc(13px * var(--fs-scale, 1));
}
.actions .btn-ghost {
  flex: 1;
  border: 1px solid var(--border);
}
.actions .btn-primary {
  flex: 1.3;
  border: 1px solid var(--accent);
}
</style>