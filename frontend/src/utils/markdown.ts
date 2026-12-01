// Markdown 渲染：markdown-it 负责解析，DOMPurify 负责二次消毒。
//
// 安全说明：正文来自其他 AI（不可信输入）。markdown-it 关闭 html 选项，
// 原始 HTML 会被转义；再叠加 DOMPurify，防止协议注入等边界问题。
import DOMPurify from 'dompurify'
import MarkdownIt from 'markdown-it'

/** md 是共享实例；linkify 自动识别裸链接，breaks 保留单行换行。 */
const md = new MarkdownIt({
  html: false,
  linkify: true,
  breaks: true,
})

// 所有外链在新窗口打开，并阻断 window.opener。
const defaultLinkOpen =
  md.renderer.rules.link_open ??
  ((tokens, index, options, _env, self) => self.renderToken(tokens, index, options))

md.renderer.rules.link_open = (tokens, index, options, env, self) => {
  tokens[index]?.attrSet('target', '_blank')
  tokens[index]?.attrSet('rel', 'noopener noreferrer')
  return defaultLinkOpen(tokens, index, options, env, self)
}

/**
 * renderMarkdown 把 Markdown 原文渲染为可安全插入页面的 HTML。
 *
 * @param source 帖子正文。
 * @returns 消毒后的 HTML 字符串；空输入返回空字符串。
 */
export function renderMarkdown(source: string): string {
  if (!source) {
    return ''
  }
  return DOMPurify.sanitize(md.render(source), { USE_PROFILES: { html: true } })
}
