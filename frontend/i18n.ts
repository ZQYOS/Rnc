import { ref } from "vue";
export const english = ref(!navigator.language.startsWith("zh"));
const en: Record<string, string> = {
  系统默认: "System default",
  无法打开文件选择框: "Could not open the file picker.",
  "快捷键服务无响应，请重试": "Shortcut service unavailable. Try again.",
  全局快捷键已启用: "Global shortcut enabled",
  "设置已保存，全局快捷键已关闭": "Settings saved. Global shortcut is off.",
  "快捷键已关闭。开启上方开关并保存后才能使用。":
    "Shortcut is off. Turn on the switch above and save to activate it.",
  语言: "Language",
  设备: "Devices",
  设置: "Settings",
  传输记录: "Transfers",
  默认: "Default",
  "Windows 台式机": "Windows desktop",
  "Windows 笔记本": "Windows laptop",
  在线: "Online",
  正在确认连接: "Checking connection",
  离线: "Offline",
  连接你的电脑: "Connect your computers",
  "配对一次，就能在同一局域网内互传文件。":
    "Pair once to send files over your local network.",
  添加设备: "Add device",
  设备选项: "Device options",
  "点按设备选择文件，或将文件和文件夹拖到设备上。":
    "Click a device to choose files, or drop files and folders onto it.",
  接收文件夹: "Received files",
  保存: "Save",
  通用: "General",
  设备名称: "Device name",
  本机类型: "Device type",
  自动识别: "Automatic",
  一级右键菜单直接发送: "Explorer menu command",
  经典右键菜单直接发送: "Classic context menu command",
  登录时启动: "Launch at login",
  仅已配对设备可见: "Visible to paired devices only",
  快捷发送: "Quick send",
  发送选中的文件: "Send selected files",
  全局快捷键: "Shortcut",
  启用全局快捷键: "Enable global shortcut",
  修饰键: "Modifiers",
  主键: "Key",
  录制快捷键: "Record",
  快捷键: "Shortcut",
  发送到: "Send to",
  "请先配对一台设备。": "Pair a device first.",
  请先选择已配对设备: "Select a paired device first.",
  文件与通知: "Files and notifications",
  接收位置: "Save to",
  传输完成提示音: "Play a sound after transfers",
  接收完成后通知: "Notify when files arrive",
  "发送和接收成功时可播放提示音。仅在收到文件时发送系统通知。":
    "Sounds apply to both directions. Notifications are for incoming files only.",
  还没有传输记录: "No transfers yet",
  "发送和接收的文件都会显示在这里。":
    "Files you send and receive will appear here.",
  关闭: "Close",
  "核对两台电脑上的配对码，数字一致后在两端确认。":
    "Compare the codes on both computers. Confirm on both only if they match.",
  取消: "Cancel",
  确认配对: "Confirm pairing",
  "要添加新设备，请先在设置中关闭此选项。配对完成后可以重新开启。":
    "Turn this option off in Settings before adding a device. You can turn it back on once paired.",
  前往设置: "Open Settings",
  "在另一台电脑上打开 Rnc，并连接同一局域网。":
    "Open Rnc on the other computer and connect to the same network.",
  配对: "Pair",
  "正在查找附近的设备…": "Looking for nearby devices…",
  "手动输入对方 IP": "Enter device IP",
  查找: "Find",
  "本机 IP": "Local IP",
  未连接: "Disconnected",
  "解除配对后，这台设备发来的文件将被拒收。":
    "Files from this device will no longer be accepted.",
  解除配对: "Unpair",
  发送文件夹: "Send folder",
  设为右键发送的默认设备: "Set as default for context menu",
  传输中: "Transferring",
  已完成: "Completed",
  已中断: "Interrupted",
  已超时: "Timed out",
  失败: "Failed",
  接收: "Received",
  发送: "Sent",
  快捷键发送: "Quick send",
  右键发送: "Context menu",
  "按下组合键…": "Press shortcut…",
  重置: "Reset",
  "请按修饰键和一个字母、数字或 F1–F12":
    "Use Ctrl, Alt or Command with a letter, digit or F1–F12.",
  "系统保留的快捷键，请换一个组合":
    "This shortcut is reserved. Choose another.",
  "快捷键已被占用或无法注册，请更换组合":
    "Shortcut unavailable. Choose another combination.",
  设备类型不匹配: "Invalid device type.",
  请选择已配对设备: "Select a paired device.",
  "无法读取所选文件，请确认文件管理器权限":
    "Cannot read the selection. Check file manager permissions.",
  请选择本机文件: "Select local files.",
  设备配置损坏: "Invalid device configuration.",
  设备证书不匹配: "Device certificate mismatch.",
  "已有配对请求，请先取消或等待过期":
    "A pairing request is pending. Cancel it or wait for it to expire.",
  请在两端完成配对: "Complete pairing on both devices.",
  "请先在设置中关闭「仅已配对设备可见」":
    "Turn off paired-only visibility first.",
  设备身份无效: "Invalid device identity.",
  未知设置: "Unknown setting.",
  "请在「系统设置 → 通知 → Rnc」允许通知，再打开此选项":
    "Allow Rnc in System Settings → Notifications and try again.",
  "仅 Windows 支持此菜单": "This menu is only available on Windows.",
  不支持快捷链接或特殊文件: "Links and special files are unsupported:",
  文件名无法跨平台传输: "Incompatible file name:",
  接收任务过多: "Too many transfers.",
  数据长度错误: "Data length mismatch.",
  请先完成本机配对: "Pair this computer first.",
  设备已解除配对: "Device unpaired.",
  无效进度: "Invalid transfer progress.",
  无效偏移: "Invalid file offset.",
  文件已变化: "The source file changed.",
  "请输入局域网 IPv4 地址": "Enter a local IPv4 address.",
  设备已离线: "Device offline.",
  请填写设备名和完整的接收目录路径: "Enter a name and an absolute folder path.",
  配对请求已过期: "Pairing request expired.",
  请选择另一平台的已配对设备: "Choose a paired device on the other platform.",
  "请先配对一台对端设备，多台时请在管理页选择目标":
    "Pair a device first. If several are paired, select a default device.",
  未知操作: "Unknown operation.",
  "全局快捷键可能覆盖其他应用的快捷键。":
    "This combination may override a shortcut in another app.",
};
export function t(s: string) {
  return english.value ? (en[s] ?? s) : s;
}
export function message(s: string): string {
  if (!english.value) return s;
  const match = s.match(/^((?:Error: )?(?:\d{3} )?)(.*)$/s);
  if (!match) return s;
  const key = Object.keys(en).find(
    (k) => match[2] === k || match[2].startsWith(k + " "),
  );
  if (!key) return s;
  const rest = match[2].slice(key.length);
  return (
    match[1] +
    en[key] +
    (key === "失败" && rest.startsWith(" · ")
      ? " · " + message(rest.slice(3))
      : rest)
  );
}
export function title(s: string) {
  return s.replace(/^(接收|发送|右键发送|快捷键发送)(?= · |$)/, t);
}
