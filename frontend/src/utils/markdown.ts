// 轻量 Markdown 渲染：先转义 HTML，防止备注中的脚本注入。
export function escapeHtml(input: string): string {
  return input
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;")
    .replace(/'/g, "&#39;");
}

function safeUrl(url: string): string {
  return /^https?:\/\//i.test(url) ? url : "#";
}

function inline(text: string): string {
  return text
    .replace(/\*\*([^*]+)\*\*/g, "<strong>$1</strong>")
    .replace(/(^|[^*])\*([^*]+)\*/g, "$1<em>$2</em>")
    .replace(/`([^`]+)`/g, "<code>$1</code>")
    .replace(/\[([^\]]+)\]\((https?:\/\/[^\s)]+)\)/g, '<a href="$2" target="_blank" rel="noopener noreferrer">$1</a>')
    .replace(/(^|[\s(])(https?:\/\/[^\s<)]+)/g, '$1<a href="$2" target="_blank" rel="noopener noreferrer">$2</a>');
}

/** 渲染备注 Markdown（受支持的子集）。 */
export function renderMarkdown(source: string): string {
  const escaped = escapeHtml(source ?? "");
  const lines = escaped.split(/\r?\n/);
  const html: string[] = [];
  let listOpen = false;
  for (const line of lines) {
    const trimmed = line.trim();
    if (/^#{1,3}\s/.test(trimmed)) {
      if (listOpen) {
        html.push("</ul>");
        listOpen = false;
      }
      const level = trimmed.match(/^#+/)![0].length;
      html.push(`<h${level}>${inline(trimmed.replace(/^#+\s/, ""))}</h${level}>`);
      continue;
    }
    if (/^[-*]\s+/.test(trimmed)) {
      if (!listOpen) {
        html.push("<ul>");
        listOpen = true;
      }
      html.push(`<li>${inline(trimmed.replace(/^[-*]\s+/, ""))}</li>`);
      continue;
    }
    if (listOpen) {
      html.push("</ul>");
      listOpen = false;
    }
    if (trimmed === "") {
      html.push("<br/>");
      continue;
    }
    html.push(`<p>${inline(line)}</p>`);
  }
  if (listOpen) html.push("</ul>");
  return html.join("");
}

/** 判断字符串中是否包含可点击链接。 */
export function hasLink(text: string): boolean {
  return /https?:\/\//i.test(text ?? "");
}

export function firstLink(text: string): string {
  const match = (text ?? "").match(/https?:\/\/[^\s]+/i);
  return match ? safeUrl(match[0]) : "";
}