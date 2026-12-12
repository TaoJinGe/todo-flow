<script setup lang="ts">
// 同步账号表单：服务器地址、邮箱、密码、设备名，登录 / 注册 / 测试连接。
import { ref, watch } from "vue";
import { useI18n } from "vue-i18n";
import type { AccountPayload } from "./catalog";

const props = defineProps<{
  serverUrl: string;
  email: string;
  deviceName: string;
  busy?: boolean;
  error?: string;
  resetToken?: number;
}>();

const emit = defineEmits<{ submit: [payload: AccountPayload]; test: [serverUrl: string] }>();

const { t } = useI18n();

const serverUrl = ref(props.serverUrl);
const email = ref(props.email);
const deviceName = ref(props.deviceName);
const password = ref("");

watch(
  () => [props.serverUrl, props.email, props.deviceName] as const,
  ([nextServer, nextEmail, nextDevice]) => {
    if (!serverUrl.value) serverUrl.value = nextServer;
    if (!email.value) email.value = nextEmail;
    if (!deviceName.value) deviceName.value = nextDevice;
  },
);

function submit(mode: "login" | "register") {
  emit("submit", {
    mode,
    serverUrl: serverUrl.value.trim(),
    email: email.value.trim(),
    password: password.value,
    deviceName: deviceName.value.trim(),
  });
}

watch(
  () => props.resetToken,
  () => {
    password.value = "";
  },
);
</script>

<template>
  <form class="account" @submit.prevent="submit('login')">
    <div class="field-row">
      <label for="sync-server">{{ t("sync.serverUrl") }}</label>
      <input
        id="sync-server"
        v-model="serverUrl"
        type="url"
        :placeholder="t('sync.serverUrlPlaceholder')"
        autocomplete="off"
        spellcheck="false"
      />
    </div>
    <div class="field-row">
      <label for="sync-email">{{ t("sync.email") }}</label>
      <input id="sync-email" v-model="email" type="email" autocomplete="username" spellcheck="false" />
    </div>
    <div class="field-row">
      <label for="sync-password">{{ t("sync.password") }}</label>
      <input
        id="sync-password"
        v-model="password"
        type="password"
        autocomplete="current-password"
        :placeholder="t('sync.passwordKeepHint')"
      />
    </div>
    <div class="field-row">
      <label for="sync-device">{{ t("sync.deviceName") }}</label>
      <input id="sync-device" v-model="deviceName" :placeholder="t('sync.deviceNamePlaceholder')" />
    </div>
    <p v-if="error" class="error">{{ error }}</p>
    <div class="actions">
      <button type="button" class="btn-ghost act" :disabled="busy" @click="emit('test', serverUrl.trim())">
        {{ t("sync.testConnection") }}
      </button>
      <span class="spacer" />
      <button type="button" class="btn-ghost act" :disabled="busy" @click="submit('register')">
        {{ t("sync.register") }}
      </button>
      <button type="submit" class="btn-primary act" :disabled="busy">
        {{ busy ? t("common.loading") : t("sync.login") }}
      </button>
    </div>
  </form>
</template>

<style scoped>
.account {
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.field-row {
  display: flex;
  align-items: center;
  gap: 16px;
  min-height: 36px;
}
.field-row label {
  width: 132px;
  flex: none;
  font-size: calc(12px * var(--fs-scale, 1));
  color: var(--text-muted);
}
.field-row input {
  flex: 1;
  height: 30px;
  font-size: calc(13px * var(--fs-scale, 1));
}
.error {
  margin: 2px 0;
  font-size: calc(12px * var(--fs-scale, 1));
  color: var(--danger);
}
.actions {
  display: flex;
  align-items: center;
  gap: 8px;
  padding-top: 4px;
}
.act {
  font-size: calc(12px * var(--fs-scale, 1));
  height: 30px;
  padding: 0 12px;
  border: 1px solid var(--border);
}
.act.btn-primary {
  border-color: var(--accent);
}
</style>