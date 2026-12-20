<script setup lang="ts">
import { english, t, message, title } from "./i18n";
import Device from "./Device.vue";
import { ref, computed, onMounted, watch } from "vue";
import {
  Plus,
  Settings,
  History,
  FolderOpen,
  ChevronLeft,
  X,
  Monitor,
  Laptop,
  Check,
  Ellipsis,
  ArrowDownLeft,
  ArrowUpRight,
  Radio,
  Wifi,
  FolderPlus,
  ChevronRight,
} from "lucide-vue-next";
type Peer = {
  Kind: string;
  ID: string;
  Name: string;
  OS: string;
  Seen: number;
  Addr: string;
  Code: string;
  Until: number;
};
type RecordItem = {
  When: string;
  Title: string;
  Status: string;
  PeerID: string;
  Done: number;
  Total: number;
};
type State = {
  kind: string;
  draftShortcut?: string;
  shortcut: string;
  shortcutID: string;
  shortcutError: string;
  classic: boolean;
  modern: boolean;
  me: Peer;
  language: string;
  english: boolean;
  now: number;
  started: number;
  verified: Record<string, number>;
  near: Record<string, Peer>;
  friends: Record<string, Peer>;
  pending: Record<string, Peer>;
  history: RecordItem[];
  ips: string[];
  startup: boolean;
  private: boolean;
  sound: boolean;
  notify: boolean;
  inbox: string;
  preferred: string;
};
const kinds: Record<string, string> = {
  macbook: "MacBook",
  macmini: "Mac mini",
  imac: "iMac",
  macstudio: "Mac Studio",
  macpro: "Mac Pro",
  mac: "Mac",
  desktop: "Windows 台式机",
  laptop: "Windows 笔记本",
};
function kind(p: Peer) {
  if (p.Kind) return p.Kind;
  const n = p.Name.toLowerCase().replaceAll(" ", "");
  return (
    Object.keys(kinds).find((k) => n.includes(k)) ||
    (p.OS === "darwin" ? "mac" : "desktop")
  );
}
const recording = ref(false);
const modifiers = computed(() =>
  Array.from(
    { length: state.value?.me.OS === "darwin" ? 15 : 7 },
    (_, i) => i + 1,
  )
    .filter((mask) => mask !== 4)
    .map((mask) =>
      ["Ctrl", "Alt", "Shift", "Cmd"]
        .filter((_, i) => mask & (1 << i))
        .join("+"),
    ),
);
const mainKeys = [
  ..."ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789",
  ...Array.from({ length: 12 }, (_, i) => "F" + (i + 1)),
];
const modifier = computed({
  get: () => letter.value.split("+").slice(0, -1).join("+"),
  set: (m: string) => {
    letter.value = m + "+" + letter.value.split("+").pop();
  },
});
const mainKey = computed({
  get: () => letter.value.split("+").pop()!,
  set: (k: string) => {
    letter.value = modifier.value + "+" + k;
  },
});
function startRecording(e: MouseEvent) {
  (e.currentTarget as HTMLButtonElement).focus();
  recording.value = true;
}
function capture(e: KeyboardEvent) {
  if (!recording.value || e.key === "Tab") return;
  e.preventDefault();
  e.stopPropagation();
  if (e.key === "Escape") {
    recording.value = false;
    return;
  }
  if (e.repeat || ["Shift", "Control", "Meta", "Alt"].includes(e.key)) return;
  const key = e.code.replace(/^(Key|Digit)/, "");
  const mods = [
    e.ctrlKey ? "Ctrl" : "",
    e.altKey ? "Alt" : "",
    e.shiftKey ? "Shift" : "",
    e.metaKey ? "Cmd" : "",
  ].filter(Boolean);
  if (
    !(e.ctrlKey || e.altKey || e.metaKey) ||
    !/^([A-Z0-9]|F([1-9]|1[0-2]))$/.test(key) ||
    (e.metaKey && state.value?.me.OS !== "darwin")
  ) {
    warn("请按修饰键和一个字母、数字或 F1–F12");
    return;
  }
  letter.value = [...mods, key].join("+");
  recording.value = false;
}
const letter = ref("Ctrl+J"),
  target = ref(""),
  enabled = ref(false),
  model = ref("");
const bridge = (window as any).go.main.Desktop;
const state = ref<State>(),
  page = ref("home"),
  sheet = ref(""),
  error = ref(""),
  ip = ref(""),
  name = ref(""),
  folder = ref(""),
  selected = ref<Peer>(),
  busy = ref(false),
  drag = ref("");
const peers = computed(() => Object.values(state.value?.friends || {}));
const nearby = computed(() =>
  Object.values(state.value?.near || {}).filter(
    (p) => !state.value!.friends[p.ID] && p.Seen > state.value!.now - 24,
  ),
);
const request = computed(() =>
  Object.values(state.value?.pending || {}).find(
    (p) => p.Until > state.value!.now,
  ),
);
const statusLabel = {
  online: "在线",
  checking: "正在确认连接",
  offline: "离线",
};
function presence(p: Peer): keyof typeof statusLabel {
  const s = state.value!;
  const at = s.verified[p.ID];
  if (at && s.now - at < 12) return "online";
  if ((at && s.now - at < 25) || s.now - s.started < 10 || s.now - p.Seen < 10)
    return "checking";
  return "offline";
}
const current = (p: Peer) =>
  state.value?.history?.find((v) => v.PeerID === p.ID && v.Status === "传输中");
const pct = (v: RecordItem) =>
  Math.floor((100 * v.Done) / Math.max(1, v.Total));
const size = (n: number) =>
  n < 1024
    ? n + " B"
    : n < 1048576
      ? (n / 1024).toFixed(1) + " KB"
      : (n / 1048576).toFixed(1) + " MB";
const done = ref<Record<string, boolean>>({});
let timer: number;
function warn(e: unknown) {
  error.value = message(String(e).trim());
  clearTimeout(timer);
  timer = window.setTimeout(() => (error.value = ""), 4800);
}
async function refresh() {
  const next: State = JSON.parse(await bridge.Call({ Op: "state" }));
  if (state.value) {
    const previous = state.value.history || [];
    for (const v of next.history || []) {
      if (
        v.PeerID &&
        v.Status === "已完成" &&
        !previous.some(
          (r) =>
            r.When === v.When && r.Title === v.Title && r.Status === v.Status,
        )
      ) {
        done.value[v.PeerID] = true;
        setTimeout(() => delete done.value[v.PeerID], 2100);
      }
    }
  }
  english.value = next.english ?? !navigator.language.startsWith("zh");
  document.documentElement.lang = english.value ? "en" : "zh-CN";
  state.value = next;
}
watch(recording, (On) => {
  bridge.Call({ Op: "recordShortcut", On }).catch(warn);
});
window.addEventListener("blur", () => (recording.value = false));
async function poll() {
  if (recording.value)
    bridge.Call({ Op: "recordShortcut", On: true }).catch(warn);
  try {
    await refresh();
  } catch (e) {
    warn(e);
  } finally {
    setTimeout(poll, 850);
  }
}
async function act(Op: string, data: object = {}) {
  if (busy.value) return false;
  busy.value = true;
  try {
    await bridge.Call({ Op, ...data });
    await refresh();
    return true;
  } catch (e) {
    warn(e);
    return false;
  } finally {
    busy.value = false;
  }
}
async function toggle(
  key: "classic" | "private" | "notify" | "sound" | "startup",
  event: Event,
) {
  const input = event.target as HTMLInputElement;
  const on = input.checked;
  input.checked = !on;
  if (await act(key, { On: on })) input.checked = on;
}
function navigate(next: string) {
  sheet.value = "";
  recording.value = false;
  page.value = next;
  if (next === "settings") {
    enabled.value = !!state.value!.shortcut;
    letter.value =
      state.value!.shortcut || state.value!.draftShortcut || "Ctrl+J";
    if (letter.value.length === 1) letter.value = "Ctrl+" + letter.value;
    target.value =
      state.value!.shortcutID ||
      state.value!.preferred ||
      peers.value[0]?.ID ||
      "";
    model.value = state.value!.kind || "";
    name.value = state.value!.me.Name;
    folder.value = state.value!.inbox;
  }
}
async function pick(p: Peer, dir = false) {
  sheet.value = "";
  try {
    const paths = await bridge.Pick(dir, english.value);
    if (paths?.length) await act("send", { ID: p.ID, Paths: paths });
  } catch (e) {
    warn(e);
  }
}
async function choose() {
  try {
    const paths = await bridge.Pick(true, english.value);
    if (paths?.length) folder.value = paths[0];
  } catch (e) {
    warn(e);
  }
}
function details(p: Peer) {
  selected.value = p;
  sheet.value = "device";
}
async function confirmPair(ok: boolean) {
  const p = request.value!;
  if (await act(ok ? "accept" : "cancel", { ID: p.ID, Code: p.Code }))
    sheet.value = "";
}
const shortcutFailure = ref("");
watch([letter, enabled, page], () => (shortcutFailure.value = ""));
async function awaitSave() {
  if (enabled.value && !target.value) {
    warn("请先选择已配对设备");
    return;
  }
  if (
    await act("settings", {
      Name: name.value,
      Inbox: folder.value,
      Kind: model.value,
      Code: enabled.value ? letter.value : "",
      DraftShortcut: letter.value,
      ID: enabled.value ? target.value : "",
    })
  ) {
    navigate("home");
    warn(
      enabled.value
        ? t("全局快捷键已启用") + " · " + letter.value
        : t("设置已保存，全局快捷键已关闭"),
    );
  } else if (enabled.value && !busy.value) shortcutFailure.value = error.value;
}
async function changeDevice(op: string) {
  if (await act(op, { ID: selected.value!.ID })) sheet.value = "";
}
onMounted(() => {
  poll();
  (window as any).runtime.OnFileDrop(
    (x: number, y: number, paths: string[]) => {
      const id = document
        .elementFromPoint(x, y)
        ?.closest<HTMLElement>("[data-peer]")?.dataset.peer;
      drag.value = "";
      if (
        id &&
        paths?.length &&
        page.value === "home" &&
        !sheet.value &&
        !request.value
      )
        act("send", { ID: id, Paths: paths });
    },
    true,
  );
  window.addEventListener("keydown", (e) => {
    if (e.key === "Escape" && !request.value) {
      if (sheet.value) sheet.value = "";
      else navigate("home");
    }
  });
});
</script>

<template>
  <main v-if="state">
    <header>
      <button v-if="page !== 'home'" class="back" @click="navigate('home')">
        <ChevronLeft />{{ t("设备") }}
      </button>
      <b>{{
        page === "home"
          ? "Rnc"
          : page === "settings"
            ? t("设置")
            : t("传输记录")
      }}</b>
      <button
        v-if="page === 'home'"
        class="round gear"
        :title="t('设置')"
        @click="navigate('settings')"
      >
        <Settings />
      </button>
    </header>
    <Transition name="fade" mode="out-in">
      <section v-if="page === 'home'" key="home" class="home">
        <div class="identity" :title="t(kinds[kind(state.me)])">
          <Device :kind="kind(state.me)" />
          <span class="dot" :class="{ disconnected: !state.ips?.length }"></span
          >{{ state.me.Name }}
        </div>
        <div v-if="!peers.length" class="empty">
          <div class="scene">
            <div class="computer"><i /></div>
            <div class="computer laptop"><i /></div>
            <div class="signal"><Wifi /></div>
          </div>
          <h1>{{ t("连接你的电脑") }}</h1>
          <p>{{ t("配对一次，就能在同一局域网内互传文件。") }}</p>
          <button class="primary" @click="sheet = 'add'">
            <Plus />{{ t("添加设备") }}
          </button>
        </div>
        <template v-else>
          <div class="devices">
            <article
              v-for="p in peers"
              :key="p.ID"
              :class="{ hover: drag === p.ID }"
              @contextmenu.prevent="details(p)"
            >
              <button
                class="device"
                :data-peer="p.ID"
                :title="t(statusLabel[presence(p)])"
                :aria-label="p.Name + ' · ' + t(statusLabel[presence(p)])"
                @click="pick(p)"
                @dragover.prevent="drag = p.ID"
                @dragleave="drag = ''"
                @drop.prevent="drag = ''"
              >
                <span class="halo" :class="presence(p)">
                  <Device :kind="kind(p)" />
                  <svg v-if="current(p)" class="meter" viewBox="0 0 100 100">
                    <circle
                      cx="50"
                      cy="50"
                      r="48"
                      fill="none"
                      stroke="currentColor"
                      stroke-width="2.5"
                      pathLength="100"
                      :stroke-dasharray="pct(current(p)!) + ' 100'"
                    />
                  </svg>
                  <span v-else-if="done[p.ID]" class="success"><Check /></span>
                  <span v-else class="presence" aria-hidden="true"></span>
                </span>
                <b>{{ p.Name }}</b>
                <small>{{
                  [
                    current(p) ? pct(current(p)!) + "%" : "",
                    state.preferred === p.ID ? t("默认") : "",
                  ]
                    .filter(Boolean)
                    .join(" · ") || " "
                }}</small>
              </button>
              <button
                class="round more"
                @click="details(p)"
                :title="t('设备选项')"
              >
                <Ellipsis />
              </button>
            </article>
            <button class="device add" @click="sheet = 'add'">
              <span class="halo"><Plus /></span><b>{{ t("添加设备") }}</b
              ><small>&nbsp;</small>
            </button>
          </div>
          <p>{{ t("点按设备选择文件，或将文件和文件夹拖到设备上。") }}</p>
        </template>
        <footer>
          <button @click="act('open')">
            <FolderOpen />{{ t("接收文件夹") }}</button
          ><button @click="navigate('history')">
            <History />{{ t("传输记录") }}
          </button>
        </footer>
      </section>
      <section
        v-else-if="page === 'settings'"
        key="settings"
        class="panel prefs"
      >
        <div class="prefs-actions">
          <button
            class="primary"
            :disabled="!name.trim() || busy"
            @click="awaitSave()"
          >
            {{ t("保存") }}
          </button>
        </div>
        <h3>{{ t("通用") }}</h3>
        <div class="group">
          <label
            >{{ t("语言")
            }}<select
              :value="state.language || ''"
              @change="
                act('language', {
                  Code: ($event.target as HTMLSelectElement).value,
                })
              "
            >
              <option value="">{{ t("系统默认") }}</option>
              <option value="zh">简体中文</option>
              <option value="en">English</option>
            </select></label
          >
          <label
            >{{ t("设备名称") }}<input v-model="name" maxlength="50"
          /></label>
          <label
            >{{ t("本机类型")
            }}<select v-model="model">
              <option value="">{{ t("自动识别") }}</option>
              <option
                v-for="k in state.me.OS === 'darwin'
                  ? ['macbook', 'macmini', 'imac', 'macstudio', 'macpro']
                  : ['desktop', 'laptop']"
                :key="k"
                :value="k"
              >
                {{ t(kinds[k]) }}
              </option>
            </select></label
          >
          <label v-if="state.me.OS === 'windows'"
            >{{
              state.modern
                ? t("一级右键菜单直接发送")
                : t("经典右键菜单直接发送")
            }}<input
              class="toggle"
              type="checkbox"
              :checked="state.classic"
              :disabled="busy"
              @change="toggle('classic', $event)"
          /></label>
          <label
            >{{ t("登录时启动")
            }}<input
              class="toggle"
              type="checkbox"
              :checked="state.startup"
              :disabled="busy"
              @change="toggle('startup', $event)"
          /></label>
          <label
            >{{ t("仅已配对设备可见")
            }}<input
              class="toggle"
              type="checkbox"
              :disabled="busy"
              :checked="state.private"
              @change="toggle('private', $event)"
          /></label>
        </div>
        <h3>{{ t("快捷发送") }}</h3>
        <div class="group">
          <label
            >{{ t("启用全局快捷键")
            }}<input
              class="toggle"
              type="checkbox"
              v-model="enabled"
              :disabled="!peers.length"
          /></label>
          <div class="keyrow">
            <span>{{ t("全局快捷键") }}</span>
            <select v-model="modifier" :aria-label="t('修饰键')">
              <option v-for="m in modifiers" :key="m" :value="m">
                {{ m }}
              </option>
            </select>
            +
            <select v-model="mainKey" :aria-label="t('主键')">
              <option v-for="k in mainKeys" :key="k">{{ k }}</option>
            </select>
            <button
              class="recorder"
              :class="{ recording }"
              @click="startRecording"
              @blur="recording = false"
              @keydown="capture"
            >
              {{
                recording ? t("按下组合键…") : t("录制快捷键")
              }}</button><button @click="letter = 'Ctrl+J'">
              {{ t("重置") }}
            </button>
          </div>
          <label v-if="peers.length"
            >{{ t("发送到")
            }}<select v-model="target">
              <option v-for="p in peers" :key="p.ID" :value="p.ID">
                {{ p.Name }}
              </option>
            </select></label
          >
        </div>
        <p v-if="!peers.length">{{ t("请先配对一台设备。") }}</p>
        <p v-else-if="!enabled">
          {{ t("快捷键已关闭。开启上方开关并保存后才能使用。") }}
        </p>
        <p v-else-if="enabled">
          {{
            english
              ? "Global shortcut. Sends selected items from Finder or File Explorer. Otherwise opens a file picker."
              : "全局快捷键。在访达或资源管理器中直接发送选中项，其他情况下打开文件选择框。"
          }}
          <span
            v-if="/^(Ctrl|Cmd)\+[ACVXZSTNWFQJ]$/.test(letter)"
            class="bad"
            >{{ t("全局快捷键可能覆盖其他应用的快捷键。") }}</span
          >
        </p>
        <p role="alert" v-if="shortcutFailure" class="bad">
          {{ letter }} · {{ shortcutFailure }}
        </p>
        <p
          v-else-if="
            state.shortcutError && enabled && letter === state.shortcut
          "
          class="bad"
        >
          {{ message(state.shortcutError) }}
        </p>
        <h3>{{ t("文件与通知") }}</h3>
        <div class="group">
          <button @click="choose">
            {{ t("接收位置") }}<span :title="folder">{{ folder }}</span
            ><ChevronRight />
          </button>
          <label
            >{{ t("传输完成提示音")
            }}<input
              class="toggle"
              type="checkbox"
              :disabled="busy"
              :checked="state.sound"
              @change="toggle('sound', $event)"
          /></label>
          <label
            >{{ t("接收完成后通知")
            }}<input
              class="toggle"
              type="checkbox"
              :disabled="busy"
              :checked="state.notify"
              @change="toggle('notify', $event)"
          /></label>
        </div>
        <p>
          {{ t("发送和接收成功时可播放提示音。仅在收到文件时发送系统通知。") }}
        </p>
        <small>Rnc 0.5.3 · {{ state.ips?.join(" / ") }}</small>
      </section>
      <section v-else key="history" class="panel">
        <div v-if="!state.history?.length" class="empty">
          <History />
          <h2>{{ t("还没有传输记录") }}</h2>
          <p>{{ t("发送和接收的文件都会显示在这里。") }}</p>
        </div>
        <div v-else class="group">
          <div class="row" v-for="(v, i) in state.history" :key="i">
            <component
              :is="v.Title.startsWith('接收') ? ArrowDownLeft : ArrowUpRight"
            />
            <div class="grow">
              {{ title(v.Title)
              }}<small
                >{{ v.When }} · {{ size(v.Done) }} / {{ size(v.Total) }}</small
              >
              <progress
                v-if="v.Status === '传输中'"
                :value="v.Done"
                :max="v.Total || 1"
              />
            </div>
            <small
              class="status"
              :class="{ bad: v.Status.startsWith('失败') }"
              >{{ message(v.Status) }}</small
            >
          </div>
        </div>
      </section>
    </Transition>
    <Transition name="pop">
      <div class="veil" v-if="sheet || request" @click.self="sheet = ''">
        <div class="dialog" role="dialog" aria-modal="true">
          <button
            v-if="!request"
            class="round close"
            :title="t('关闭')"
            @click="sheet = ''"
          >
            <X />
          </button>
          <template v-if="request"
            ><Radio class="feature" />
            <h2>
              {{
                english
                  ? "Pair with " + request.Name
                  : "与 " + request.Name + " 配对"
              }}
            </h2>
            <strong>{{ request.Code }}</strong>
            <p>{{ t("核对两台电脑上的配对码，数字一致后在两端确认。") }}</p>
            <div class="actions">
              <button @click="confirmPair(false)">
                {{ t("取消") }}</button><button
                class="primary"
                @click="confirmPair(true)"
              >
                {{ t("确认配对") }}
              </button>
            </div></template
          >
          <template v-else-if="sheet === 'add' && state.private"
            ><Radio class="feature" />
            <h2>{{ t("仅已配对设备可见") }}</h2>
            <p>
              {{
                t(
                  "要添加新设备，请先在设置中关闭此选项。配对完成后可以重新开启。",
                )
              }}
            </p>
            <button class="primary" @click="navigate('settings')">
              {{ t("前往设置") }}
            </button></template
          >
          <template v-else-if="sheet === 'add'">
            <Radio class="feature" />
            <h2>{{ t("添加设备") }}</h2>
            <p>{{ t("在另一台电脑上打开 Rnc，并连接同一局域网。") }}</p>
            <div class="list">
              <button
                v-for="p in nearby"
                :key="p.ID"
                @click="act('pair', { ID: p.ID })"
              >
                <Device :kind="kind(p)" /><span class="grow">{{ p.Name }}</span
                >{{ t("配对") }}
              </button>
              <p v-if="!nearby.length" class="search">
                {{ t("正在查找附近的设备…") }}
              </p>
            </div>
            <form @submit.prevent="act('add', { IP: ip })">
              <input
                required
                :placeholder="t('手动输入对方 IP')"
                v-model="ip"
              /><button :disabled="busy">{{ t("查找") }}</button>
            </form>
            <small
              >{{ t("本机 IP") }} ·
              {{ state.ips?.join(" / ") || t("未连接") }}</small
            >
          </template>
          <template v-else-if="selected">
            <h2>{{ selected.Name }}</h2>
            <small>{{ t(kinds[kind(selected)]) }}</small>
            <template v-if="sheet === 'forget'"
              ><p>{{ t("解除配对后，这台设备发来的文件将被拒收。") }}</p>
              <div class="actions">
                <button @click="sheet = 'device'">
                  {{ t("取消") }}</button><button
                  class="bad"
                  @click="changeDevice('forget')"
                >
                  {{ t("解除配对") }}
                </button>
              </div></template
            >
            <div class="list" v-else>
              <button @click="pick(selected, true)">
                <FolderPlus />{{ t("发送文件夹") }}</button
              ><button
                v-if="selected.OS !== state.me.OS"
                @click="changeDevice('default')"
              >
                <Check />{{ t("设为右键发送的默认设备") }}</button
              ><button class="bad" @click="sheet = 'forget'">
                {{ t("解除配对") }}
              </button>
            </div>
          </template>
        </div>
      </div>
    </Transition>
  </main>
  <div v-if="error" class="notice" @click="error = ''">{{ error }}</div>
</template>
