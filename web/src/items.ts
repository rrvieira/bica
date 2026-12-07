/** The id of the item at a place of a section, which a search's result
 *  opens the day at. */
export const itemId = (key: string, item: number) => `item-${key}-${item}`

/** The address's hash that opens a day at an item (`#reddit/3`), and at its
 *  comments when what was searched is only there (`#reddit/3/comments`). */
export const itemHash = (key: string, item: number, inComments = false) => `#${key}/${item}${inComments ? '/comments' : ''}`

/** The item a search's result opens the day at, and whether what was
 *  searched is only in its comments. */
export interface Found {
  id: string
  inComments: boolean
}

/** The item the address names (`itemHash`), as a search's result opens the
 *  day at it. */
export function addressedItem(): Found | undefined {
  const [key, item, at] = window.location.hash.slice(1).split('/')
  return item === undefined ? undefined : { id: itemId(key, Number(item)), inComments: at === 'comments' }
}
