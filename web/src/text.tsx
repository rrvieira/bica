import type { ReactNode } from 'react'
import { bareURL } from './format'

/** Where @handles and #hashtags of a text lead. */
export type Network = 'x' | 'instagram' | 'none'

const profiles: Record<Network, ((h: string) => string) | null> = {
  x: (h) => `https://x.com/${h}`,
  instagram: (h) => `https://www.instagram.com/${h}/`,
  none: null,
}

const hashtags: Record<Network, ((t: string) => string) | null> = {
  x: (t) => `https://x.com/hashtag/${encodeURIComponent(t)}`,
  instagram: (t) => `https://www.instagram.com/explore/tags/${encodeURIComponent(t)}/`,
  none: null,
}

// An address ends before trailing punctuation.
const urlSource = String.raw`https?:\/\/[^\s<>]*[^\s<>.,;:!?'")\]]`
const plainTokens = new RegExp(String.raw`(${urlSource})|(?<![\w@])@([A-Za-z0-9_.]{1,30}[A-Za-z0-9_])|(?<![\w#&])#([\p{L}\p{N}_]+)`, 'gu')

function link(href: string, children: ReactNode, key: number | string) {
  return (
    <a key={key} href={href} target="_blank" rel="noreferrer" className="text-link">
      {children}
    </a>
  )
}

/** Shows an address shortly, as X does: without its scheme, cut after 26
 *  characters. */
function shortURL(url: string): string {
  const s = bareURL(url)
  return s.length > 26 ? `${s.slice(0, 26)}…` : s
}

/** Plain text, its line breaks kept, in which addresses, and @handles and
 *  #hashtags of the network, are links. */
export function PlainText({ text, network = 'none' }: { text: string; network?: Network }) {
  const parts: ReactNode[] = []
  let last = 0
  for (const m of text.matchAll(plainTokens)) {
    const [whole, url, handle, tag] = m
    const at = m.index
    const profile = profiles[network]
    const hashtag = hashtags[network]
    let node: ReactNode = null
    if (url) node = link(url, shortURL(url), at)
    else if (handle && profile) node = link(profile(handle), `@${handle}`, at)
    else if (tag && hashtag) node = link(hashtag(tag), `#${tag}`, at)
    if (!node) continue
    parts.push(text.slice(last, at), node)
    last = at + whole.length
  }
  parts.push(text.slice(last))
  return <span className="plain-text">{parts}</span>
}

const inlineTokens = new RegExp(
  [
    String.raw`\[([^\]]+)\]\((https?:\/\/[^\s)]+)\)`, // [text](url)
    String.raw`\*\*([^*]+)\*\*`, // **bold**
    String.raw`(?<![\w*])\*([^*\s](?:[^*]*[^*\s])?)\*(?![\w*])`, // *italics*
    String.raw`(?<![\w_])_([^_\s](?:[^_]*[^_\s])?)_(?![\w_])`, // _italics_
    String.raw`~~([^~]+)~~`, // ~~struck~~
    String.raw`\x60([^\x60]+)\x60`, // `code`
    `(${urlSource})`,
  ].join('|'),
  'gu',
)

function inline(text: string, keyPrefix: string): ReactNode[] {
  const parts: ReactNode[] = []
  let last = 0
  for (const m of text.matchAll(inlineTokens)) {
    const [whole, linkText, linkURL, bold, italic1, italic2, struck, code, url] = m
    const at = m.index
    const key = `${keyPrefix}-${at}`
    parts.push(text.slice(last, at))
    if (linkURL) parts.push(link(linkURL, inline(linkText, key), key))
    else if (bold) parts.push(<strong key={key}>{inline(bold, key)}</strong>)
    else if (italic1 || italic2) parts.push(<em key={key}>{inline(italic1 || italic2, key)}</em>)
    else if (struck) parts.push(<s key={key}>{inline(struck, key)}</s>)
    else if (code) parts.push(<code key={key}>{code}</code>)
    else if (url) parts.push(link(url, url.replace(/^https?:\/\//, ''), key))
    last = at + whole.length
  }
  parts.push(text.slice(last))
  return parts
}

/** Lines of a paragraph, joined by line breaks. */
function lines(text: string, key: string): ReactNode[] {
  return text.split('\n').flatMap((line, i) => (i === 0 ? inline(line, `${key}-${i}`) : [<br key={`${key}-br${i}`} />, ...inline(line, `${key}-${i}`)]))
}

const listItem = /^\s*(?:[-*+]|\d+[.)])\s+/

/** The Markdown of Reddit and of articles' bodies: paragraphs, quotes,
 *  lists, links, bold, italics and code. HTML in it is shown as text. */
export function Markdown({ text, className }: { text: string; className?: string }) {
  const blocks = text.replace(/\r\n/g, '\n').split(/\n\s*\n/)
  return (
    <div className={`markdown${className ? ` ${className}` : ''}`}>
      {blocks.map((block, i) => {
        const key = `b${i}`
        const rows = block.split('\n')
        if (rows.every((r) => r.trimStart().startsWith('>'))) {
          const inner = rows.map((r) => r.trimStart().replace(/^>\s?/, '')).join('\n')
          return <blockquote key={key}>{lines(inner, key)}</blockquote>
        }
        if (rows.every((r) => listItem.test(r))) {
          const ordered = /^\s*\d/.test(rows[0])
          const items = rows.map((r, j) => <li key={j}>{inline(r.replace(listItem, ''), `${key}-${j}`)}</li>)
          return ordered ? <ol key={key}>{items}</ol> : <ul key={key}>{items}</ul>
        }
        const heading = /^#{1,6}\s+(.*)$/.exec(block)
        if (heading && rows.length === 1) {
          return (
            <p key={key} className="markdown-heading">
              {inline(heading[1], key)}
            </p>
          )
        }
        return <p key={key}>{lines(block, key)}</p>
      })}
    </div>
  )
}
