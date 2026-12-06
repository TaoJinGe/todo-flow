// 运行环境判断：只有 Wails 宿主注入 environment 时才视为桌面端。
export function isWebRuntime(): boolean {
  if (typeof window === "undefined") return false;
  const wails = (window as unknown as {
    _wails?: { environment?: { OS?: string; Arch?: string } };
  })._wails;
  return !(wails?.environment && (wails.environment.OS || wails.environment.Arch));
}