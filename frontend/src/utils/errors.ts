// 可本地化错误：code 对应 locales 中的 errors.* 或 web.* 键。
export class LocalizedError extends Error {
  readonly code: string;
  readonly params: Record<string, unknown>;

  constructor(code: string, params: Record<string, unknown> = {}) {
    super(code);
    this.name = "LocalizedError";
    this.code = code;
    this.params = params;
  }
}

export function localizedError(code: string, params: Record<string, unknown> = {}): LocalizedError {
  return new LocalizedError(code, params);
}

export function isLocalizedError(err: unknown): err is LocalizedError {
  return err instanceof LocalizedError;
}