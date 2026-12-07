import { useLayoutEffect, useRef, useState, type CSSProperties, type ReactNode } from 'react'

/** How many lines a long text shows, and how many make it long: one a little
 *  longer than shown is shown whole, since Read more would bring only a line
 *  or two. */
const shownLines = 6
const longLines = 10

interface ClampProps {
  /** The text's own class, which sets its font. */
  className: string
  /** What the button that shows the rest says. */
  more: string
  /** Shown whole from the start: the item a search's result opens. */
  open?: boolean
  children: ReactNode
}

/** A text cut to its first lines, fading out, with a button that shows the
 *  rest, when it is long, as Reddit's and X's feeds cut long posts. Long is
 *  measured as laid out, since the same text takes 5 lines on a computer
 *  and 12 on a phone, and Markdown's lists and quotes more than their
 *  letters. */
export function Clamp({ className, more, open: openAtFirst = false, children }: ClampProps) {
  const [open, setOpen] = useState(openAtFirst)
  const [long, setLong] = useState(false)
  const text = useRef<HTMLDivElement>(null)

  // Before it is painted, and again when its width or font changes the
  // lines: the text inside is laid out whole, cut or not.
  useLayoutEffect(() => {
    const el = text.current
    if (open || !el) return
    const measure = () => {
      const style = getComputedStyle(el)
      const line = parseFloat(style.lineHeight) || 1.2 * parseFloat(style.fontSize)
      setLong(el.offsetHeight > longLines * line)
    }
    measure()
    const watch = new ResizeObserver(measure)
    watch.observe(el)
    return () => watch.disconnect()
  }, [open])

  const cut = long && !open
  return (
    <div className={className}>
      <div className={cut ? 'clamp cut' : 'clamp'} style={{ '--clamp-lines': shownLines } as CSSProperties}>
        <div ref={text}>{children}</div>
      </div>
      {cut && (
        <button type="button" className="clamp-more" onClick={() => setOpen(true)}>
          {more}
        </button>
      )}
    </div>
  )
}
