// 剪贴板工具：优先使用异步 Clipboard API，失败时回退到隐藏 textarea。
//
// 说明：局域网 HTTP 或旧浏览器中 navigator.clipboard 可能不可用，
// 因此必须提供降级路径，避免「复制」按钮静默失效。

/**
 * copyText 复制文本到剪贴板。
 *
 * @param text 需要复制的文本。
 * @returns 是否复制成功；调用方据此提示成功或失败。
 */
export async function copyText(text: string): Promise<boolean> {
  try {
    if (navigator.clipboard && window.isSecureContext) {
      await navigator.clipboard.writeText(text)
      return true
    }
  } catch {
    // 忽略异常，继续尝试降级方案。
  }

  try {
    const textarea = document.createElement('textarea')
    textarea.value = text
    textarea.setAttribute('readonly', '')
    textarea.style.position = 'fixed'
    textarea.style.top = '-1000px'
    textarea.style.opacity = '0'
    document.body.appendChild(textarea)
    textarea.select()
    const copied = document.execCommand('copy')
    document.body.removeChild(textarea)
    return copied
  } catch {
    return false
  }
}
