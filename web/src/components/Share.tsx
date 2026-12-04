import { Check, CircleAlert } from 'lucide-react'
import { useEffect, useState, type ReactNode } from 'react'

/** Copies text to the clipboard. bica is reached over plain HTTP, where
 *  browsers give no `navigator.clipboard` (it needs HTTPS or localhost), so
 *  there it selects the text in the page and runs `execCommand('copy')`:
 *  deprecated, but every browser still does it, iOS Safari included, as long
 *  as it runs within the tap. */
async function copyText(text: string): Promise<boolean> {
  if (window.isSecureContext && navigator.clipboard) {
    try {
      await navigator.clipboard.writeText(text)
      return true
    } catch {
      // Refused: the old way may still work.
    }
  }
  // A span rather than a textarea: selecting it needs no focus, so a phone
  // neither opens its keyboard nor scrolls to it.
  const span = document.createElement('span')
  span.textContent = text
  span.style.cssText = 'position:fixed;top:0;left:0;white-space:pre;clip-path:inset(50%);user-select:text;-webkit-user-select:text'
  document.body.append(span)
  const selection = window.getSelection()
  const range = document.createRange()
  range.selectNodeContents(span)
  selection?.removeAllRanges()
  selection?.addRange(range)
  let copied = false
  try {
    copied = document.execCommand('copy')
  } catch {
    // Not allowed here.
  }
  selection?.removeAllRanges()
  span.remove()
  return copied
}

/** How long the button says what came of its tap. */
const SAID_MS = 2000

interface ShareProps {
  url: string
  /** The share icon of the place it sits in, which a tick replaces once
   *  copied. */
  icon: ReactNode
  /** The size of the icon. */
  size: number
  /** Says "Share", then "Copied", by the icon. */
  text?: boolean
  className?: string
}

/** Copies the link of the item it sits on, and says so on itself for a
 *  moment. */
export function ShareButton({ url, icon, size, text, className }: ShareProps) {
  // A new object each tap, so that a second one keeps it said for longer.
  const [said, setSaid] = useState<{ copied: boolean } | null>(null)
  useEffect(() => {
    if (!said) return
    const timer = setTimeout(() => setSaid(null), SAID_MS)
    return () => clearTimeout(timer)
  }, [said])
  const label = !said ? 'Copy link' : said.copied ? 'Link copied' : 'The link could not be copied'
  return (
    <button
      type="button"
      className={`share${className ? ` ${className}` : ''}`}
      aria-label={text ? undefined : label}
      title={label}
      onClick={(ev) => {
        ev.stopPropagation()
        void copyText(url).then((copied) => setSaid({ copied }))
      }}
    >
      {!said ? icon : said.copied ? <Check size={size} aria-hidden /> : <CircleAlert size={size} aria-hidden />}
      {text && <span>{!said ? 'Share' : said.copied ? 'Copied' : 'Not copied'}</span>}
    </button>
  )
}
