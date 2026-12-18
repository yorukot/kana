import type { Card, Status } from './types'

/** Names of the memory states, as used in the legend and by screen readers. */
export const statusNames: Record<Status, string> = {
  new: 'Not learned',
  fresh: 'Learned',
  due: 'Needs review',
  strong: 'Well retained',
}

export const statusText = (card: Pick<Card, 'status' | 'slippery'>) =>
  statusNames[card.status] + (card.slippery ? ', often forgotten' : '')
